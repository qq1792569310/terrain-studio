package app

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/sceneimport"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

type playbackAsset struct {
	key    render.AssetKey
	source render.LogicalSourceKey
}
type playbackDefinition struct {
	sequences       []mdx.ClassicSequenceInfo
	defaultSequence int32
	// RIBB沿独立播放控制器推进，不使用普通Birth默认预览循环。
	ribbon bool
}
type playbackAnchor struct {
	asset    playbackAsset
	sequence int32
	frame    int32
	timeline int64
	// 预置死亡外观：锁在所选Death序列末帧，不随时间、倍率或循环标志推进，也不接受逐对象seek。
	hold bool
	// 仅默认单Birth普通装饰预览覆盖非循环方式；显式逐对象控制会清除此位。
	previewLoop bool
}

// 普通对象的首个锚点：死亡外观取Death类序列末帧并锁定，其余取默认序列起点。
func initialAnchor(o render.Object, key playbackAsset, d playbackDefinition, timeline int64) (playbackAnchor, error) {
	if o.DeathAppearance {
		sequence := sceneimport.DeathSequence(d.sequences)
		s, err := sequenceByID(d, sequence)
		if err != nil {
			return playbackAnchor{}, fmt.Errorf("死亡外观对象缺少Death类序列：%w", err)
		}
		return playbackAnchor{asset: key, sequence: sequence, frame: s.End, timeline: timeline, hold: true}, nil
	}
	s, err := sequenceByID(d, d.defaultSequence)
	if err != nil {
		return playbackAnchor{}, err
	}
	previewLoop := false
	if o.DoodadVisibility && !d.ribbon && s.Flags&1 != 0 && s.End > s.Start && strings.EqualFold(strings.TrimSpace(s.Name), "Birth") {
		compiled := 0
		for _, sequence := range d.sequences {
			if sequence.Compiled {
				compiled++
			}
		}
		previewLoop = compiled == 1
	}
	return playbackAnchor{asset: key, sequence: d.defaultSequence, frame: s.Start, timeline: timeline, previewLoop: previewLoop}, nil
}

// 所有可变字段只在C owner改变；HTTP只在C短读锁下读取。
type playbackClock struct {
	water                   *waterClock
	docID                   string
	revision                uint64
	lastSerial, readySerial uint64
	readyRevision           uint64
	dirty                   bool
	timelineUS              int64
	fractionUS              float64
	globalOffset            uint32
	paused, suspended       bool
	speed                   float64
	lastNow                 time.Time
	assets                  map[playbackAsset]playbackDefinition
	objects                 map[render.ObjectID]playbackAnchor
	ordinaryBindings        *ordinaryFrameBindings
	// 仅显式GlobalElapsedMS命令改变代；常态逐GLBS余数由原controller推进。
	ribbonGlobalRevision uint64
	ribbonGlobalValue    uint32
	ribbonPublished      map[render.ObjectID]mdx.ModelPublicationInfo
	scalarPublished      scalarObservations
}

func newPlaybackClock(scene render.InitialScene) (*playbackClock, error) {
	c := &playbackClock{docID: scene.DocID, revision: 1, speed: 1, dirty: true, assets: map[playbackAsset]playbackDefinition{}, objects: map[render.ObjectID]playbackAnchor{}}
	if c.docID == "" {
		return nil, errors.New("模型时钟缺少文档身份")
	}
	for _, model := range scene.Models {
		metadata, _, err := modelPlaybackDefinition(model)
		if err != nil {
			return nil, err
		}
		id := playbackAsset{model.Key, model.SourceKey}
		if _, exists := c.assets[id]; exists {
			return nil, errors.New("模型时钟目录源身份重复")
		}
		c.assets[id] = metadata
	}
	for _, object := range scene.Objects {
		if err := c.add(object); err != nil {
			return nil, err
		}
	}
	return c, nil
}

func (c *playbackClock) timelineMS() int64 { return c.timelineUS / 1000 }
func (c *playbackClock) globalMS() uint32  { return c.globalOffset + uint32(c.timelineMS()) }
func (c *playbackClock) snapshot(pending bool) PlaybackSnapshot {
	if c == nil {
		return PlaybackSnapshot{}
	}
	return PlaybackSnapshot{DocID: c.docID, SimulationRevision: c.revision, LastSampleSerial: c.lastSerial, ReadySampleSerial: c.readySerial, TimelineMS: c.timelineMS(), GlobalElapsedMS: c.globalMS(), Paused: c.paused, Suspended: c.suspended, Pending: pending, Speed: c.speed}
}

// 每owner轮只积分一次；冻结期间仍更新walltime基点，恢复不追补隐藏dt。
func (c *playbackClock) advanceModel(now time.Time, suspended bool) error {
	if c == nil {
		return nil
	}
	if c.lastNow.IsZero() || suspended || c.suspended || c.paused {
		c.lastNow, c.suspended = now, suspended
		return nil
	}
	dt := now.Sub(c.lastNow)
	if dt < 0 {
		return errors.New("模型单调时钟倒退")
	}
	value := float64(dt)/float64(time.Microsecond)*c.speed + c.fractionUS
	if math.IsNaN(value) || math.IsInf(value, 0) || value >= float64(math.MaxInt64-c.timelineUS) {
		return errors.New("模型时间容量已用尽")
	}
	whole := int64(math.Trunc(value))
	if whole/1000 != 0 || (c.timelineUS+whole)/1000 != c.timelineUS/1000 {
		c.dirty = true
	}
	c.timelineUS += whole
	c.fractionUS = value - float64(whole)
	c.lastNow, c.suspended = now, false
	return nil
}

// 模型与水共享一次wall输入；水失败不发布半次模型积分。
func (c *playbackClock) advance(now time.Time, suspended bool) error {
	if c == nil {
		return nil
	}
	next := *c
	if err := next.advanceModel(now, suspended); err != nil {
		return err
	}
	if c.water != nil {
		candidate := *c.water
		changed, err := candidate.advance(now, suspended || c.paused)
		if err != nil {
			c.water.rejected = candidate.rejected
			return err
		}
		next.water = &candidate
		next.dirty = next.dirty || changed
	}
	*c = next
	return nil
}

// 冷登记/恢复可能同步耗时；下一真实owner tick先换wall基点，再开始后续积分。
// 使用本轮唯一now，不把登记耗时补入水或模型，也不重置已接纳的类型相位。
func (c *playbackClock) installed(now time.Time) {
	c.lastNow, c.suspended = now, true
	c.water.rebase(now, true)
}

func sequenceByID(d playbackDefinition, id int32) (mdx.ClassicSequenceInfo, error) {
	if id == -1 && d.defaultSequence == -1 {
		return mdx.ClassicSequenceInfo{Start: 0, End: 0}, nil
	}
	for _, s := range d.sequences {
		if int64(s.Index) == int64(id) && s.Compiled {
			if s.End < s.Start {
				return s, errors.New("动作结束早于开始")
			}
			return s, nil
		}
	}
	return mdx.ClassicSequenceInfo{}, fmt.Errorf("动作索引%d不属于该定义的编译有效序列", id)
}
func (c *playbackClock) add(o render.Object) error {
	if o.ShadowOnly {
		return nil
	}
	key := playbackAsset{o.Asset, o.ModelSourceKey}
	d, ok := c.assets[key]
	if !ok {
		return errors.New("对象时钟引用未知模型源")
	}
	if _, exists := c.objects[o.ID]; exists {
		return errors.New("对象时钟身份已存在")
	}
	a, err := initialAnchor(o, key, d, c.timelineMS())
	if err != nil {
		return err
	}
	c.objects[o.ID] = a
	c.ordinaryBindings = nil
	return nil
}

func resolveAnchor(anchor playbackAnchor, d playbackDefinition, timeline int64, global uint32) (mdx.ClassicTime, error) {
	s, err := sequenceByID(d, anchor.sequence)
	if err != nil {
		return mdx.ClassicTime{}, err
	}
	if timeline < anchor.timeline {
		return mdx.ClassicTime{}, errors.New("模型锚点来自未来时间")
	}
	// GLBS仍随文档global推进；只有本序列局部帧锁定。
	if anchor.hold {
		return mdx.ClassicTime{Sequence: anchor.sequence, FrameMS: anchor.frame, GlobalElapsedMS: global}, nil
	}
	if anchor.sequence == -1 {
		return mdx.ClassicTime{Sequence: -1, GlobalElapsedMS: global}, nil
	}
	elapsed := timeline - anchor.timeline
	if elapsed == 0 {
		return mdx.ClassicTime{Sequence: anchor.sequence, FrameMS: anchor.frame, GlobalElapsedMS: global}, nil
	}
	span := int64(s.End) - int64(s.Start)
	base := int64(anchor.frame) - int64(s.Start)
	var frame int64
	if s.Flags&1 != 0 && !anchor.previewLoop || span == 0 {
		if elapsed > int64(s.End)-int64(anchor.frame) {
			frame = int64(s.End)
		} else {
			frame = int64(anchor.frame) + elapsed
		}
	} else {
		frame = int64(s.Start) + (base%span+elapsed%span)%span
	}
	return mdx.ClassicTime{Sequence: anchor.sequence, FrameMS: int32(frame), GlobalElapsedMS: global}, nil
}

type frozenModelTimes struct {
	clock    *playbackClock
	timeline int64
	global   uint32
}

// 只在Prepare同步调用内借用；owner在返回前不改objects，绝不跨flight留此值。
func (t frozenModelTimes) ResolveClassicTime(id render.ObjectID, asset render.AssetKey) (mdx.ClassicTime, error) {
	a, ok := t.clock.objects[id]
	if !ok || a.asset.key != asset {
		return mdx.ClassicTime{}, errors.New("采样对象/generation/资源身份已过期")
	}
	return t.resolveAnchoredTime(a)
}

func (t frozenModelTimes) resolveAnchoredTime(anchor playbackAnchor) (mdx.ClassicTime, error) {
	d, ok := t.clock.assets[anchor.asset]
	if !ok {
		return mdx.ClassicTime{}, errors.New("采样缺少冷定义")
	}
	return resolveAnchor(anchor, d, t.timeline, t.global)
}

// 恢复时低频深拷贝锚点；定义元数据只读，不在普通tick复制全对象。
func (c *playbackClock) clone() *playbackClock {
	if c == nil {
		return nil
	}
	v := *c
	v.water = c.water.clone()
	v.ordinaryBindings = nil
	v.objects = make(map[render.ObjectID]playbackAnchor, len(c.objects))
	for id, a := range c.objects {
		v.objects[id] = a
	}
	return &v
}

func (c *playbackClock) plan(delta render.ChangeSet) (map[render.ObjectID]*playbackAnchor, error) {
	if delta.DocID != c.docID {
		return nil, errors.New("模型时钟收到跨文档作者事件")
	}
	adds := map[render.ObjectID]render.Object{}
	updates := map[render.ObjectID]render.ObjectUpdate{}
	for _, o := range delta.Upsert {
		adds[o.ID] = o
	}
	for _, o := range delta.Updated {
		updates[o.After.ID] = o
	}
	events := delta.ObjectEvents
	if len(events) == 0 {
		for _, id := range delta.Remove {
			events = append(events, render.ObjectEvent{Kind: render.ObjectEventRemove, ID: id})
		}
		for _, o := range delta.Upsert {
			events = append(events, render.ObjectEvent{Kind: render.ObjectEventAdd, ID: o.ID})
		}
		for _, o := range delta.Updated {
			events = append(events, render.ObjectEvent{Kind: render.ObjectEventUpdate, ID: o.After.ID})
		}
	}
	// 有限事件先规划，成功前不改活锚点，避免B失败后C半更新。
	changes := map[render.ObjectID]*playbackAnchor{}
	for _, event := range events {
		switch event.Kind {
		case render.ObjectEventRemove:
			changes[event.ID] = nil
		case render.ObjectEventAdd:
			o, ok := adds[event.ID]
			if !ok {
				return nil, errors.New("模型时钟新增事件正文缺失")
			}
			if o.ShadowOnly {
				changes[o.ID] = nil
				continue
			}
			key := playbackAsset{o.Asset, o.ModelSourceKey}
			d, ok := c.assets[key]
			if !ok {
				return nil, errors.New("新增模型没有冷定义")
			}
			a, err := initialAnchor(o, key, d, c.timelineMS())
			if err != nil {
				return nil, err
			}
			changes[o.ID] = &a
		case render.ObjectEventUpdate:
			u, ok := updates[event.ID]
			if !ok {
				return nil, errors.New("模型时钟变换正文缺失")
			}
			if u.After.ShadowOnly {
				changes[event.ID] = nil
				continue
			}
			key := playbackAsset{u.After.Asset, u.After.ModelSourceKey}
			if a, ok := c.objects[event.ID]; ok && a.asset == key && a.hold == u.After.DeathAppearance {
				continue
			}
			d, ok := c.assets[key]
			if !ok {
				return nil, errors.New("变换模型没有冷定义")
			}
			a, err := initialAnchor(u.After, key, d, c.timelineMS())
			if err != nil {
				return nil, err
			}
			changes[event.ID] = &a
		default:
			return nil, errors.New("未知模型作者事件")
		}
	}
	return changes, nil
}
func (c *playbackClock) commit(changes map[render.ObjectID]*playbackAnchor) {
	c.dirty = true
	if len(changes) == 0 {
		return
	}
	objects := make(map[render.ObjectID]playbackAnchor, len(c.objects)+len(changes))
	for id, anchor := range c.objects {
		objects[id] = anchor
	}
	for id, a := range changes {
		if a == nil {
			delete(objects, id)
		} else {
			objects[id] = *a
		}
	}
	c.objects, c.ordinaryBindings = objects, nil
}
func (c *playbackClock) apply(delta render.ChangeSet) error {
	changes, err := c.plan(delta)
	if err != nil {
		return err
	}
	c.commit(changes)
	return nil
}
