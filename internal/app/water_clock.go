package app

import (
	"errors"
	"fmt"
	"math"
	"time"

	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/sceneimport"
	"terrainstudiokaijuv3/internal/war3/water"
)

type waterRejectedStep struct {
	DeltaMS uint64
	Reason  string
}

// 唯一owner持可变phase；原规则不可变。毫秒tick来自同wall now，绝不借模型timeline。
type waterClock struct {
	catalog          render.AssetKey
	deformation      render.WaterDeformationMode
	definitions      []*water.PhaseDefinition
	rows             []string
	states, prepared []render.WaterPhaseState
	readySerial      uint64
	anchor           time.Time
	previousMS       uint64
	first, frozen    bool
	lastDeltaMS      uint32
	rejected         *waterRejectedStep
}

func newWaterClock(source *render.WaterSource) (*waterClock, error) {
	if source == nil {
		return nil, nil
	}
	if source.Deformation != render.WaterDeformationNoneInPreview || len(source.Definitions) != 1 || len(source.Phase.Types) != 1 {
		return nil, errors.New("普通水clock要求完整首类型与显式无运行形变")
	}
	hash, err := render.WaterCatalogHash(*source)
	if err != nil {
		return nil, err
	}
	if hash != source.Phase.CatalogHash {
		return nil, errors.New("水clock冷目录hash不匹配")
	}
	w := &waterClock{catalog: hash, deformation: source.Deformation, first: true}
	for n, d := range source.Definitions {
		if d.TypeIndex != uint32(n) || d.Cells == 0 || d.Cells > math.MaxInt32 || len(d.Frames) == 0 || uint64(len(d.Frames)) > math.MaxInt32 {
			return nil, errors.New("水clock类型/帧数超出原int32域")
		}
		definition, e := water.CompilePhase(water.PhaseRules{Cells: int32(d.Cells), Min: d.Motion.Min, Max: d.Motion.Max, Rate: d.Motion.Rate, Reverse: d.Motion.ReverseUV, TextureCount: int32(len(d.Frames)), TextureOffset: d.TextureOffset, TextureRate: d.TextureRate})
		if e != nil {
			return nil, e
		}
		initial := definition.InitialState()
		expected := render.WaterPhaseState{Definition: d.Key, Offset: initial.Offset, Direction: initial.Direction, TextureTime: initial.TextureTime, TextureIndex: initial.TextureIndex}
		if !sameWaterPhase(source.Phase.Types[n], expected) {
			return nil, errors.New("新Doc水clock必须从真实构造态创建，不能重解暖相位")
		}
		w.definitions = append(w.definitions, definition)
		w.rows = append(w.rows, d.RowID)
		w.states = append(w.states, expected)
	}
	return w, nil
}
func sameWaterPhase(a, b render.WaterPhaseState) bool {
	if a.Definition != b.Definition || a.UpdateSerial != b.UpdateSerial || a.Direction != b.Direction || a.TextureIndex != b.TextureIndex || math.Float32bits(a.TextureTime) != math.Float32bits(b.TextureTime) {
		return false
	}
	for n := range a.Offset {
		if math.Float32bits(a.Offset[n]) != math.Float32bits(b.Offset[n]) {
			return false
		}
	}
	return true
}
func (w *waterClock) clone() *waterClock {
	if w == nil {
		return nil
	}
	v := *w
	v.states = append([]render.WaterPhaseState(nil), w.states...)
	v.prepared = append([]render.WaterPhaseState(nil), w.prepared...)
	if w.rejected != nil {
		r := *w.rejected
		v.rejected = &r
	}
	return &v
}
func (w *waterClock) rebase(now time.Time, frozen bool) {
	if w == nil {
		return
	}
	w.anchor = now
	w.previousMS = 0
	w.frozen = frozen
	w.lastDeltaMS = 0
}
func (w *waterClock) reject(delta uint64, err error) error {
	if w.rejected == nil {
		w.rejected = &waterRejectedStep{DeltaMS: delta, Reason: err.Error()}
	}
	return fmt.Errorf("普通水更新未接纳（deltaMS=%d），相位保留：%w", delta, err)
}

// 先计算全部类型的私有候选，再一次接受。暂停完全跳过，不以Advance(0)冒恒等。
func (w *waterClock) advance(now time.Time, frozen bool) (bool, error) {
	if w == nil {
		return false, nil
	}
	w.lastDeltaMS = 0
	if w.rejected != nil {
		if frozen {
			w.rebase(now, true)
			return false, nil
		}
		return false, errors.New(w.rejected.Reason)
	}
	if !w.anchor.IsZero() && now.Sub(w.anchor) < 0 {
		return false, w.reject(0, errors.New("水单调anchor倒退"))
	}
	if frozen {
		w.rebase(now, true)
		return false, nil
	}
	if w.frozen {
		w.rebase(now, false)
		if !w.first {
			return false, nil
		}
	}
	var delta, elapsed uint64
	if w.first || w.anchor.IsZero() {
		elapsed = 0
		delta = 0
	} else {
		elapsed = uint64(now.Sub(w.anchor) / time.Millisecond)
		if elapsed < w.previousMS {
			return false, w.reject(0, errors.New("水毫秒tick倒退"))
		}
		delta = elapsed - w.previousMS
	}
	if delta > math.MaxUint32 {
		return false, w.reject(delta, errors.New("水单次毫秒差超出uint32；未截断"))
	}
	seconds := water.SecondsFromMilliseconds(uint32(delta))
	next := make([]render.WaterPhaseState, len(w.states))
	for n, previous := range w.states {
		if previous.UpdateSerial == math.MaxUint64 {
			return false, w.reject(delta, errors.New("水实际更新序号已用尽"))
		}
		input := water.PhaseState{Offset: previous.Offset, Direction: previous.Direction, TextureTime: previous.TextureTime, TextureIndex: previous.TextureIndex}
		candidate, err := w.definitions[n].Advance(input, seconds)
		if err != nil {
			return false, w.reject(delta, fmt.Errorf("类型%d：%w", n, err))
		}
		next[n] = render.WaterPhaseState{Definition: previous.Definition, UpdateSerial: previous.UpdateSerial + 1, Offset: candidate.Offset, Direction: candidate.Direction, TextureTime: candidate.TextureTime, TextureIndex: candidate.TextureIndex}
	}
	if w.first || w.anchor.IsZero() {
		w.anchor = now
	}
	w.previousMS = elapsed
	w.lastDeltaMS = uint32(delta)
	w.first = false
	w.states = next
	return true, nil
}
func (w *waterClock) input() *render.WaterFrameInput {
	if w == nil {
		return nil
	}
	return &render.WaterFrameInput{CatalogHash: w.catalog, Types: append([]render.WaterPhaseState(nil), w.states...)}
}
func (w *waterClock) markPrepared(serial uint64) {
	if w == nil {
		return
	}
	w.readySerial = serial
	w.prepared = append(w.prepared[:0], w.states...)
}
func (w *waterClock) snapshot() WaterSnapshot {
	if w == nil {
		return WaterSnapshot{}
	}
	out := WaterSnapshot{Present: true, CatalogHash: w.catalog, Deformation: w.deformation, ReadySampleSerial: w.readySerial, Types: make([]WaterTypeSnapshot, len(w.states))}
	if w.rejected != nil {
		out.Error = w.rejected.Reason
	}
	for n, state := range w.states {
		out.Types[n] = WaterTypeSnapshot{TypeIndex: uint32(n), RowID: w.rows[n], Accepted: state}
		if n < len(w.prepared) {
			out.Types[n].Prepared = w.prepared[n]
		}
	}
	return out
}

// 同Doc恢复只替换GPU拥有者。已接受phase、原时基/首update标志和失败step均保持。
func prepareWaterRecovery(clock *waterClock, fresh *sceneimport.Prepared) error {
	if fresh == nil {
		return errors.New("水恢复缺少冷资源")
	}
	if clock == nil {
		if fresh.Scene.Water != nil {
			return errors.New("同Doc恢复新增了未审定水目录")
		}
		return nil
	}
	if fresh.Scene.Water == nil {
		return errors.New("同Doc恢复丢失水目录")
	}
	hash, err := render.WaterCatalogHash(*fresh.Scene.Water)
	if err != nil {
		return err
	}
	if hash != clock.catalog || fresh.Scene.Water.Phase.CatalogHash != clock.catalog {
		return errors.New("同Doc恢复水定义/槽/profile目录改变")
	}
	if clock.rejected != nil {
		return fmt.Errorf("水未接纳的更新仍待处理，不能通过恢复丢弃deltaMS=%d：%s", clock.rejected.DeltaMS, clock.rejected.Reason)
	}
	source := *fresh.Scene.Water
	source.Phase = *clock.input()
	fresh.Scene.Water = &source
	clock.prepared = nil
	clock.readySerial = 0
	return nil
}
