package sceneimport

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"os"
	"path"
	"reflect"
	"strings"
	"unsafe"

	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/blp"
	"terrainstudiokaijuv3/internal/war3/mdx"
	"terrainstudiokaijuv3/internal/war3/units"
)

// 原生没有这种硬上限；R81b起提到1GiB优先覆盖大图，仍保留上限拦病态输入。与app侧effectColdLimit联动。
const ModelColdLimitBytes uint64 = 1 << 30
const ModelCompileMaxWorkSteps uint64 = 1 << 26

// 三项是本候选当前仍存活正文的绝对值，不是三个独立同额预算。
type ModelPreparationCost struct{ EncodedBytes, WorkspaceBytes, RetainedBytes uint64 }
type ModelPreparationCredit interface {
	Set(ModelPreparationCost) error
}
type ModelPreparationBudgetError struct {
	Stage           string
	Required, Limit uint64
}

func (e *ModelPreparationBudgetError) Error() string {
	return fmt.Sprintf("模型资源分配前预算拒绝：%s需%d，上限%d", e.Stage, e.Required, e.Limit)
}

type modelPreparationBudget struct {
	credit      ModelPreparationCredit
	cost        ModelPreparationCost
	limit       uint64
	billed      map[any]uint64
	directories map[modelIdentity]*modelColdDirectory
	// 本次准备的内容寻址纯计算记录；见rebuildMemo。
	memo *rebuildMemo
}
type modelColdAllocation struct {
	identity any
	bytes    uint64
}

// 独立非零leaf只拥有本次真实目录，不回指bank、credit或Prepared。
type modelColdDirectory struct {
	asset   render.ModelAsset
	sources []ResourceSource
}

func (p *Prepared) VisitModelColdAllocations(yield func(identity any, bytes uint64) error) error {
	if p == nil || yield == nil {
		return errors.New("模型冷分配收据/visitor无效")
	}
	for _, v := range p.modelColdAllocations {
		if e := yield(v.identity, v.bytes); e != nil {
			return e
		}
	}
	return nil
}

// 按需候选继承实际共享叶，不继承旧收据数组，避免每次追加都保留整条收据历史。
func (b *modelPreparationBudget) inheritModelColdReceipt(previous *Prepared) (uint64, error) {
	var shared uint64
	for _, allocation := range previous.modelColdAllocations {
		if allocation.identity == unsafe.SliceData(previous.modelColdAllocations) {
			continue
		}
		var err error
		shared, err = modelSum(shared, allocation.bytes)
		if err != nil {
			return 0, err
		}
		b.billed[allocation.identity] = allocation.bytes
		if directory, ok := allocation.identity.(*modelColdDirectory); ok {
			b.directories[modelIdentity{directory.asset.Key, directory.asset.SourceKey}] = directory
		}
	}
	return shared, nil
}

func (i *importer) freezeModelColdReceipt(p *Prepared) error {
	b := i.modelBank()
	count := uint64(len(b.billed)) + 1
	size, e := modelMul(count, uint64(unsafe.Sizeof(modelColdAllocation{})))
	if e != nil {
		return e
	}
	c := b.cost
	c.RetainedBytes, e = modelSum(c.RetainedBytes, size)
	if e != nil {
		return e
	}
	if e = b.set(c); e != nil {
		return e
	}
	rows := make([]modelColdAllocation, int(count))
	n := 0
	for id, v := range b.billed {
		rows[n] = modelColdAllocation{id, v}
		n++
	}
	rows[n] = modelColdAllocation{unsafe.SliceData(rows), size}
	p.modelColdAllocations = rows
	p.ModelPreparationCost = b.cost
	return nil
}

type modelPreparationStage struct {
	bank    *modelPreparationBudget
	held    uint64
	sources map[string]ResourceSource
}
type modelPreparedSourceKey struct{ Path, Source, SHA string }

func (s *modelPreparationStage) add(n uint64) error {
	c := s.bank.cost
	v, e := modelSum(c.WorkspaceBytes, n)
	if e != nil {
		return e
	}
	c.WorkspaceBytes = v
	if e = s.bank.set(c); e != nil {
		return e
	}
	s.held += n
	return nil
}
func (s *modelPreparationStage) release(n uint64) {
	if n > s.held {
		panic("模型临时信用重复归还")
	}
	s.held -= n
	c := s.bank.cost
	c.WorkspaceBytes -= n
	_ = s.bank.set(c)
}
func modelSum(v ...uint64) (uint64, error) {
	var n uint64
	for _, x := range v {
		if x > math.MaxUint64-n {
			return 0, errors.New("模型资源成本加法溢出")
		}
		n += x
	}
	return n, nil
}
func modelMul(a, b uint64) (uint64, error) {
	if b != 0 && a > math.MaxUint64/b {
		return 0, errors.New("模型资源成本乘法溢出")
	}
	return a * b, nil
}
func modelCredit(values []ModelPreparationCredit) (*modelPreparationBudget, error) {
	if len(values) > 1 {
		return nil, errors.New("模型冷准备只能有一个受信信用owner")
	}
	b := &modelPreparationBudget{limit: ModelColdLimitBytes, billed: map[any]uint64{}, directories: map[modelIdentity]*modelColdDirectory{}}
	if len(values) == 1 {
		v := values[0]
		if v == nil {
			return nil, errors.New("模型冷信用不能显式为nil")
		}
		r := reflect.ValueOf(v)
		if (r.Kind() == reflect.Pointer || r.Kind() == reflect.Interface || r.Kind() == reflect.Func || r.Kind() == reflect.Map || r.Kind() == reflect.Slice) && r.IsNil() {
			return nil, errors.New("模型冷信用不能为typed nil")
		}
		b.credit = v
	}
	return b, nil
}
func (b *modelPreparationBudget) set(c ModelPreparationCost) error {
	n, e := modelSum(c.EncodedBytes, c.WorkspaceBytes, c.RetainedBytes)
	if e != nil {
		return e
	}
	if n > b.limit {
		return &ModelPreparationBudgetError{"联合encoded/workspace/retained", n, b.limit}
	}
	if b.credit != nil {
		if e = b.credit.Set(c); e != nil {
			return e
		}
	}
	b.cost = c
	return nil
}
func (i *importer) modelBank() *modelPreparationBudget {
	if i.modelBudget == nil {
		i.modelBudget, _ = modelCredit(nil)
	}
	return i.modelBudget
}
func (b *modelPreparationBudget) hold(kind string, n uint64) (func(), error) {
	c := b.cost
	var p *uint64
	if kind == "encoded" {
		p = &c.EncodedBytes
	} else {
		p = &c.WorkspaceBytes
	}
	v, e := modelSum(*p, n)
	if e != nil {
		return nil, e
	}
	*p = v
	if e = b.set(c); e != nil {
		return nil, e
	}
	live := true
	return func() {
		if live {
			live = false
			c := b.cost
			if kind == "encoded" {
				c.EncodedBytes -= n
			} else {
				c.WorkspaceBytes -= n
			}
			_ = b.set(c)
		}
	}, nil
}
func (b *modelPreparationBudget) restore(c ModelPreparationCost) { _ = b.set(c) }

// 编码正文移交时把原读取额度原子转入候选工作区，避免重复扣同一正文。
type modelEncodedLease struct {
	bank    *modelPreparationBudget
	bytes   uint64
	release func()
}

func (h *modelEncodedLease) close() {
	if h.release != nil {
		release := h.release
		h.release = nil
		release()
	}
}

func (h *modelEncodedLease) transfer(stage *modelPreparationStage, bytes uint64) error {
	c := h.bank.cost
	c.EncodedBytes -= h.bytes
	var err error
	c.WorkspaceBytes, err = modelSum(c.WorkspaceBytes, bytes)
	if err != nil {
		return err
	}
	held, err := modelSum(stage.held, bytes)
	if err != nil {
		return err
	}
	if err = h.bank.set(c); err != nil {
		return err
	}
	h.release = nil
	stage.held = held
	return nil
}

// DNC沿现冷信用把预扣workspace原子转为实际唯一分配，不另建配额。
func (i *importer) billDNC(roots []mdx.DNCBudgetRoot, workspace uint64, additions map[any]uint64) error {
	b := i.modelBank()
	if additions == nil {
		additions = map[any]uint64{}
	}
	if err := mdx.VisitDNCAllocations(roots, func(identity any, bytes uint64) error {
		if previous, present := additions[identity]; present && previous != bytes {
			return errors.New("DNC同分配身份尺寸漂移")
		}
		additions[identity] = bytes
		return nil
	}); err != nil {
		return err
	}
	if workspace > b.cost.WorkspaceBytes {
		return errors.New("DNC兑现超过已预扣workspace")
	}
	cost := b.cost
	cost.WorkspaceBytes -= workspace
	for identity, bytes := range additions {
		if previous, present := b.billed[identity]; present {
			if previous != bytes {
				return errors.New("DNC冷分配身份尺寸漂移")
			}
		} else {
			var err error
			cost.RetainedBytes, err = modelSum(cost.RetainedBytes, bytes)
			if err != nil {
				return err
			}
		}
	}
	if err := b.set(cost); err != nil {
		return err
	}
	for identity, bytes := range additions {
		b.billed[identity] = bytes
	}
	return nil
}

// 缺Size能力不得读正文探大小；尺寸和Read必须指向同一真实胜出源。
func (i *importer) modelRead(name string) ([]byte, func(), error) {
	return i.modelReadUsing(name, i.read)
}

func (i *importer) modelReadUsing(name string, read func(string) ([]byte, error)) ([]byte, func(), error) {
	name = strings.ReplaceAll(strings.TrimSpace(name), "/", `\`)
	if i.ctx != nil {
		if e := i.ctx.Err(); e != nil {
			return nil, nil, e
		}
	}
	sized, ok := i.doc.(interface{ OriginalMemberSize(string) (uint64, error) })
	if !ok {
		return nil, nil, fmt.Errorf("模型源%s没有地图只读尺寸能力", name)
	}
	n, e := sized.OriginalMemberSize(name)
	origin := "map"
	if errors.Is(e, editdoc.ErrMemberNotFound) {
		if !i.game.Has(name) {
			return nil, nil, fmt.Errorf("%w：%s", ErrMissing, name)
		}
		game, yes := i.game.(interface {
			SizeSource(string) (uint64, string, error)
		})
		if !yes {
			return nil, nil, fmt.Errorf("模型源%s没有客户端只读尺寸能力", name)
		}
		n, origin, e = game.SizeSource(name)
		if errors.Is(e, os.ErrNotExist) {
			return nil, nil, fmt.Errorf("%w：%s", ErrMissing, name)
		}
	}
	if e != nil {
		return nil, nil, &ResourceReadError{Path: name, Source: origin, Cause: e}
	}
	if n > uint64(^uint(0)>>1) {
		return nil, nil, errors.New("模型源尺寸不能由本机int索引")
	}
	release, e := i.modelBank().hold("encoded", n)
	if e != nil {
		return nil, nil, e
	}
	if i.modelStage != nil {
		if e = i.modelStage.add(uint64(unsafe.Sizeof(ResourceSource{})) + uint64(len(name)+len(origin))*2 + 320); e != nil {
			release()
			return nil, nil, e
		}
	}
	data, e := read(name)
	if e != nil {
		release()
		return nil, nil, e
	}
	actual := i.source(name)
	if uint64(len(data)) != n || actual.Source != origin {
		release()
		return nil, nil, fmt.Errorf("模型资源%s在Size与Read之间来源/尺寸漂移：%s/%d→%s/%d", name, origin, n, actual.Source, len(data))
	}
	if i.modelStage != nil {
		if i.modelStage.sources == nil {
			i.modelStage.sources = map[string]ResourceSource{}
		}
		i.modelStage.sources[actual.Path] = actual
	}
	return data, release, nil
}

func (i *importer) modelReadClassicTextureLease(name string) ([]byte, *modelEncodedLease, error) {
	read := i.read
	// 仅接纳文档自身的独占原成员合同；方法提升或同名泛地图能力仍走普通读取。
	if document, ok := i.doc.(*editdoc.Document); ok {
		read = func(name string) ([]byte, error) {
			return i.readWithOriginal(name, document.ReadOriginalTextureView)
		}
	}
	data, release, err := i.modelReadUsing(name, read)
	if err != nil {
		return nil, nil, err
	}
	return data, &modelEncodedLease{bank: i.modelBank(), bytes: uint64(len(data)), release: release}, nil
}

// 岸浪模型候选需明确区分真实缺席和失败查询，不借布尔Has或纹理回退语义。
func (i *importer) modelReadShore(name string) ([]byte, func(), error) {
	name = strings.ReplaceAll(strings.TrimSpace(name), "/", `\`)
	if i.ctx != nil {
		if err := i.ctx.Err(); err != nil {
			return nil, nil, err
		}
	}
	sized, ok := i.doc.(interface{ OriginalMemberSize(string) (uint64, error) })
	if !ok {
		return nil, nil, fmt.Errorf("岸浪模型源%s没有地图只读尺寸能力", name)
	}
	n, err := sized.OriginalMemberSize(name)
	origin := "map"
	var reader interface {
		HasSource(string) (bool, string, error)
		SizeSource(string) (uint64, string, error)
		ReadSource(string) ([]byte, string, error)
	}
	if err == editdoc.ErrMemberNotFound {
		var capable bool
		reader, capable = i.game.(interface {
			HasSource(string) (bool, string, error)
			SizeSource(string) (uint64, string, error)
			ReadSource(string) ([]byte, string, error)
		})
		if !capable {
			return nil, nil, fmt.Errorf("岸浪模型源%s缺少严格客户端来源能力", name)
		}
		present, selected, queryErr := reader.HasSource(name)
		if queryErr != nil {
			return nil, nil, &ResourceReadError{Path: name, Source: selected, Cause: queryErr}
		}
		if !present {
			if selected != "" {
				return nil, nil, fmt.Errorf("岸浪模型%s缺席查询仍带胜出来源", name)
			}
			return nil, nil, fmt.Errorf("%w：%s", errShoreCandidateMissing, name)
		}
		n, origin, err = reader.SizeSource(name)
		if err != nil {
			return nil, nil, &ResourceReadError{Path: name, Source: origin, Cause: err}
		}
		if selected == "" || origin != selected {
			return nil, nil, fmt.Errorf("岸浪模型%s存在性与尺寸来源漂移：%s→%s", name, selected, origin)
		}
	} else if err != nil {
		return nil, nil, &ResourceReadError{Path: name, Source: origin, Cause: err}
	}
	if n > uint64(^uint(0)>>1) {
		return nil, nil, errors.New("岸浪模型源尺寸不能由本机int索引")
	}
	release, err := i.modelBank().hold("encoded", n)
	if err != nil {
		return nil, nil, err
	}
	if i.modelStage != nil {
		names, e := modelSum(uint64(len(name)), uint64(len(origin)))
		if e != nil {
			release()
			return nil, nil, e
		}
		names, e = modelMul(names, 2)
		if e != nil {
			release()
			return nil, nil, e
		}
		upper, e := modelSum(uint64(unsafe.Sizeof(ResourceSource{})), names, 320)
		if e != nil {
			release()
			return nil, nil, e
		}
		if e = i.modelStage.add(upper); e != nil {
			release()
			return nil, nil, e
		}
	}
	var data []byte
	readOrigin := origin
	if reader == nil {
		data, err = i.doc.ReadOriginalMember(name)
	} else {
		data, readOrigin, err = reader.ReadSource(name)
	}
	if err != nil {
		release()
		return nil, nil, &ResourceReadError{Path: name, Source: readOrigin, Cause: err}
	}
	if readOrigin != origin || uint64(len(data)) != n {
		release()
		return nil, nil, fmt.Errorf("岸浪模型%s在Size与Read之间来源/尺寸漂移：%s/%d→%s/%d", name, origin, n, readOrigin, len(data))
	}
	i.record(name, origin, data)
	actual := i.source(name)
	if i.modelStage != nil {
		if i.modelStage.sources == nil {
			i.modelStage.sources = map[string]ResourceSource{}
		}
		i.modelStage.sources[actual.Path] = actual
	}
	return data, release, nil
}

// 岸浪槽冷叶在单次信用更新中从工作区兑换为retained，避免活分配漏账。
func (i *importer) billShoreSlots(slots []ShoreSlot, stage *modelPreparationStage) error {
	if stage == nil || stage.bank != i.modelBank() {
		return errors.New("岸浪槽缺少工作区信用")
	}
	additions := make(map[any]uint64, 1+len(slots)*5)
	if p := unsafe.SliceData(slots); p != nil && cap(slots) != 0 {
		n, err := modelMul(uint64(cap(slots)), uint64(unsafe.Sizeof(ShoreSlot{})))
		if err != nil {
			return err
		}
		additions[p] = n
	}
	for _, slot := range slots {
		for _, value := range []string{slot.Requested, slot.Selected, slot.Source.Path, slot.Source.Source, slot.Source.SHA256} {
			if len(value) == 0 {
				continue
			}
			key := unsafe.StringData(value)
			size := uint64(len(value))
			if old, ok := additions[key]; ok && old != size {
				return errors.New("岸浪槽同一字符串身份尺寸漂移")
			}
			additions[key] = size
		}
	}
	b := i.modelBank()
	cost := b.cost
	if stage.held > cost.WorkspaceBytes {
		return errors.New("岸浪槽工作区信用不一致")
	}
	cost.WorkspaceBytes -= stage.held
	for key, size := range additions {
		if old, ok := b.billed[key]; ok {
			if old != size {
				return &ModelPreparationBudgetError{"岸浪槽同分配身份尺寸漂移", size, old}
			}
			continue
		}
		var err error
		cost.RetainedBytes, err = modelSum(cost.RetainedBytes, size)
		if err != nil {
			return err
		}
	}
	if err := b.set(cost); err != nil {
		return err
	}
	stage.held = 0
	for key, size := range additions {
		b.billed[key] = size
	}
	return nil
}

// 计真实FX、通用shore及新纯可视提供者固定正文；原纯Classic正文仍归renderer目录预算。
func (i *importer) billModel(asset render.ModelAsset, shore bool) error {
	b := i.modelBank()
	additions := map[any]uint64{}
	// 只补新无五类provider目录；旧混GEOS源不因此迁入另一冷预算域。
	providerOnly := asset.Definition == nil && asset.PRE2 == nil && asset.Ribbon == nil && asset.Attachments == nil && asset.PREM == nil && (asset.Events != nil && asset.Events.Info().VisualCount != 0 || asset.Lights != nil && asset.Lights.Info().LightCount != 0)
	tracked := asset.PRE2 != nil || asset.Ribbon != nil || asset.Attachments != nil || asset.PREM != nil || providerOnly || shore || len(i.attachmentLoadStack) != 0
	if tracked && asset.Definition != nil {
		additions[asset.Definition] = asset.Definition.Info().RetainedBytes
	}
	if asset.PRE2 != nil {
		additions[asset.PRE2] = asset.PRE2.Info().RetainedBytes
	}
	if asset.Ribbon != nil {
		additions[asset.Ribbon] = asset.Ribbon.Info().RetainedBytes
	}
	if asset.Attachments != nil {
		additions[asset.Attachments] = asset.Attachments.Info().RetainedBytes
	}
	if asset.Lights != nil {
		additions[asset.Lights] = asset.Lights.Info().RetainedBytes
	}
	if asset.PREM != nil {
		additions[asset.PREM] = asset.PREM.Info().RetainedBytes
	}
	if asset.Events != nil {
		additions[asset.Events] = asset.Events.Info().RetainedBytes
	}
	textures := map[render.AssetKey]bool{}
	for _, v := range asset.Textures {
		textures[v.Texture] = true
	}
	for _, v := range asset.PRE2Textures {
		textures[v.Binding.Texture] = true
	}
	for _, v := range asset.RibbonTextures {
		textures[v.Binding.Texture] = true
	}
	var directory *modelColdDirectory
	if tracked {
		for key := range textures {
			t, ok := i.textures[key]
			if !ok {
				return errors.New("模型固定资源缺实际纹理正文")
			}
			if id, bytes := t.ModelBLP1Allocation(); id != nil {
				additions[id] = bytes
			}
			if p := unsafe.SliceData(t.Levels); p != nil && cap(t.Levels) != 0 {
				additions[p] = uint64(cap(t.Levels)) * uint64(unsafe.Sizeof(t.Levels[0]))
			}
			for _, l := range t.Levels {
				if p := unsafe.SliceData(l.Pixels); p != nil && cap(l.Pixels) != 0 {
					additions[p] = uint64(cap(l.Pixels))
				}
			}
		}
		id := modelIdentity{asset.Key, asset.SourceKey}
		directory = b.directories[id]
		if directory == nil {
			sourceCount := 0
			if i.modelStage != nil {
				sourceCount = len(i.modelStage.sources)
			}
			n, e := modelMul(uint64(sourceCount), uint64(unsafe.Sizeof(ResourceSource{})))
			if e != nil {
				return e
			}
			if i.modelStage != nil {
				if e = i.modelStage.add(n + uint64(unsafe.Sizeof(modelColdDirectory{}))); e != nil {
					return e
				}
			}
			directory = &modelColdDirectory{asset: asset, sources: make([]ResourceSource, 0, sourceCount)}
			if i.modelStage != nil {
				for _, s := range i.modelStage.sources {
					directory.sources = append(directory.sources, s)
				}
			}
		}
		additions[directory] = uint64(unsafe.Sizeof(*directory))
		if p := unsafe.SliceData(directory.sources); p != nil && cap(directory.sources) != 0 {
			additions[p] = uint64(cap(directory.sources)) * uint64(unsafe.Sizeof(ResourceSource{}))
		}
		if p := unsafe.SliceData(asset.Textures); p != nil && cap(asset.Textures) != 0 {
			additions[p] = uint64(cap(asset.Textures)) * uint64(unsafe.Sizeof(render.ModelTextureBinding{}))
		}
		if p := unsafe.SliceData(asset.PRE2Textures); p != nil && cap(asset.PRE2Textures) != 0 {
			additions[p] = uint64(cap(asset.PRE2Textures)) * uint64(unsafe.Sizeof(render.PRE2TextureBinding{}))
		}
		if p := unsafe.SliceData(asset.RibbonTextures); p != nil && cap(asset.RibbonTextures) != 0 {
			additions[p] = uint64(cap(asset.RibbonTextures)) * uint64(unsafe.Sizeof(render.RibbonTextureBinding{}))
		}
		if p := unsafe.SliceData(asset.AttachmentModels); p != nil && cap(asset.AttachmentModels) != 0 {
			additions[p] = uint64(cap(asset.AttachmentModels)) * uint64(unsafe.Sizeof(render.AttachmentModelBinding{}))
		}
		if p := unsafe.SliceData(asset.PREMModels); p != nil && cap(asset.PREMModels) != 0 {
			additions[p] = uint64(cap(asset.PREMModels)) * uint64(unsafe.Sizeof(render.PREMModelBinding{}))
		}
		if p := unsafe.SliceData(asset.EventResources); p != nil && cap(asset.EventResources) != 0 {
			additions[p] = uint64(cap(asset.EventResources)) * uint64(unsafe.Sizeof(render.EventResourceBinding{}))
		}
		if p := unsafe.SliceData(asset.Unsupported); p != nil && cap(asset.Unsupported) != 0 {
			additions[p] = uint64(cap(asset.Unsupported)) * uint64(unsafe.Sizeof(render.UnsupportedFeature{}))
		}
		for _, v := range asset.Unsupported {
			for _, s := range []string{v.Feature, v.Detail} {
				if len(s) > 0 {
					additions[unsafe.StringData(s)] = uint64(len(s))
				}
			}
		}
		for _, v := range directory.sources {
			for _, s := range []string{v.Path, v.Source, v.SHA256} {
				if len(s) > 0 {
					additions[unsafe.StringData(s)] = uint64(len(s))
				}
			}
		}
	}
	c := b.cost
	if i.modelStage != nil {
		c.WorkspaceBytes -= i.modelStage.held
	}
	for k, n := range additions {
		if old, ok := b.billed[k]; ok {
			if old != n {
				return &ModelPreparationBudgetError{"同分配身份尺寸漂移", n, old}
			}
		} else {
			var e error
			c.RetainedBytes, e = modelSum(c.RetainedBytes, n)
			if e != nil {
				return e
			}
		}
	}
	if e := b.set(c); e != nil {
		return e
	}
	if i.modelStage != nil {
		i.modelStage.held = 0
	}
	for k, n := range additions {
		b.billed[k] = n
	}
	if directory != nil {
		b.directories[modelIdentity{asset.Key, asset.SourceKey}] = directory
	}
	return nil
}

// 新只读目录按实际分配入既有模型冷账；显示槽正文只归Document计量。
func (i *importer) billUnitItemCatalog(catalog *UnitItemCatalog) error {
	if catalog == nil {
		return nil
	}
	additions := map[any]uint64{catalog: uint64(unsafe.Sizeof(*catalog))}
	if catalog.File != nil {
		additions[catalog.File] = uint64(unsafe.Sizeof(*catalog.File))
		if p := unsafe.SliceData(catalog.File.Placements); p != nil && cap(catalog.File.Placements) != 0 {
			additions[p] = uint64(cap(catalog.File.Placements)) * uint64(unsafe.Sizeof(units.Placement{}))
		}
	}
	if p := unsafe.SliceData(catalog.Entries); p != nil && cap(catalog.Entries) != 0 {
		additions[p] = uint64(cap(catalog.Entries)) * uint64(unsafe.Sizeof(UnitItemEntry{}))
	}
	if p := unsafe.SliceData(catalog.Cells); p != nil && cap(catalog.Cells) != 0 {
		additions[p] = uint64(cap(catalog.Cells)) * uint64(unsafe.Sizeof(UnitItemCellEntry{}))
	}
	if p := unsafe.SliceData(catalog.Sources); p != nil && cap(catalog.Sources) != 0 {
		additions[p] = uint64(cap(catalog.Sources)) * uint64(unsafe.Sizeof(ResourceSource{}))
	}
	if p := unsafe.SliceData(catalog.GroundImages); p != nil && cap(catalog.GroundImages) != 0 {
		additions[p] = uint64(cap(catalog.GroundImages)) * uint64(unsafe.Sizeof(GroundImageEntry{}))
	}
	for _, entry := range catalog.GroundImages {
		for _, value := range []string{entry.Name, entry.Reason} {
			if len(value) > 0 {
				additions[unsafe.StringData(value)] = uint64(len(value))
			}
		}
	}
	for _, entry := range catalog.Entries {
		for _, value := range []string{entry.MoveType, entry.AnimProps, entry.TeamColorSource, entry.Reason} {
			if len(value) > 0 {
				additions[unsafe.StringData(value)] = uint64(len(value))
			}
		}
	}
	for _, source := range catalog.Sources {
		for _, value := range []string{source.Path, source.Source, source.SHA256} {
			if len(value) > 0 {
				additions[unsafe.StringData(value)] = uint64(len(value))
			}
		}
	}
	b := i.modelBank()
	cost := b.cost
	for identity, n := range additions {
		if old, found := b.billed[identity]; found {
			if old != n {
				return errors.New("单位只读目录同分配身份尺寸漂移")
			}
			continue
		}
		var err error
		cost.RetainedBytes, err = modelSum(cost.RetainedBytes, n)
		if err != nil {
			return err
		}
	}
	if err := b.set(cost); err != nil {
		return err
	}
	for identity, n := range additions {
		b.billed[identity] = n
	}
	return nil
}

// 报价沿实际decoder分配域：较大JPEG再crop，不能只看BLP DIB尺寸。
type modelTextureQuote struct{ Retained, Workspace uint64 }

// 首用仅解实选原级；此前级的像素仍存活，本级沿原报价计解码峰值。
func modelBLP1Workspace(name string, raw []byte, levels []rendering.TextureMipRGBA, flags uint32) (uint64, error) {
	selected := len(levels)
	if selected == 0 {
		return 0, errors.New("模型BLP1没有原级")
	}
	if flags&3 <= 1 || flags&16 != 0 {
		selected = 1
	}
	descriptors, err := modelMul(uint64(selected), uint64(unsafe.Sizeof(rendering.TextureMipRGBA{})))
	if err != nil {
		return 0, err
	}
	var held, peak uint64
	for level := 0; level < selected; level++ {
		q, e := modelTextureHeaderQuote(name, raw, level)
		if e != nil {
			return 0, e
		}
		current, e := modelSum(descriptors, held, q.Retained, q.Workspace, 256)
		if e != nil {
			return 0, e
		}
		peak = max(peak, current)
		held, e = modelSum(held, q.Retained)
		if e != nil {
			return 0, e
		}
	}
	return peak, nil
}

func modelJPEGQuote(header, scan []byte) (uint64, uint64, error) {
	// 顺序解析两段，避免为预读SOF先拼整份JPEG。
	at := func(p int) byte {
		if p < len(header) {
			return header[p]
		}
		return scan[p-len(header)]
	}
	size := len(header) + len(scan)
	if size < 2 || at(0) != 255 || at(1) != 216 {
		return 0, 0, errors.New("JPEG缺SOI")
	}
	var w, h, ncomp, maxH, maxV uint64
	var hs, vs [4]uint64
	for p := 2; p < size; {
		if at(p) != 255 {
			return 0, 0, errors.New("JPEG标记流非法")
		}
		for p < size && at(p) == 255 {
			p++
		}
		if p >= size {
			return 0, 0, errors.New("JPEG标记截断")
		}
		tag := at(p)
		p++
		if tag == 0xd9 || tag == 0xda {
			break
		}
		if tag == 0xd8 || tag == 0x01 || tag >= 0xd0 && tag <= 0xd7 {
			continue
		}
		if p+2 > size {
			return 0, 0, errors.New("JPEG长度截断")
		}
		n := int(at(p))<<8 | int(at(p+1))
		if n < 2 || n > size-p {
			return 0, 0, errors.New("JPEG段越界")
		}
		if tag == 0xc0 || tag == 0xc1 || tag == 0xc2 {
			if w != 0 || n < 8 || at(p+2) != 8 {
				return 0, 0, errors.New("JPEG SOF不支持/重复")
			}
			h = uint64(at(p+3))<<8 | uint64(at(p+4))
			w = uint64(at(p+5))<<8 | uint64(at(p+6))
			ncomp = uint64(at(p + 7))
			if w == 0 || h == 0 || w*h > 1<<24 || ncomp < 1 || ncomp > 4 || uint64(n) < 8+ncomp*3 {
				return 0, 0, errors.New("JPEG SOF尺寸/分量无效")
			}
			maxH, maxV = 1, 1
			for j := uint64(0); j < ncomp; j++ {
				hv := at(p + 9 + int(j)*3)
				hs[j], vs[j] = uint64(hv>>4), uint64(hv&15)
				if hs[j] < 1 || hs[j] > 4 || vs[j] < 1 || vs[j] > 4 {
					return 0, 0, errors.New("JPEG采样因子无效")
				}
				maxH = max(maxH, hs[j])
				maxV = max(maxV, vs[j])
			}
		}
		p += n
	}
	if w == 0 {
		return 0, 0, errors.New("JPEG缺有效SOF")
	}
	pixels := w * h
	rgba := pixels * 4
	// 系数/分量/上采样/标准JPEG并存的保守实际域上界，不冒heap实测。
	var blocks uint64
	for j := uint64(0); j < ncomp; j++ {
		bx := (w*hs[j] + maxH*8 - 1) / (maxH * 8)
		by := (h*vs[j] + maxV*8 - 1) / (maxV * 8)
		blocks += bx * by
	}
	work, e := modelSum(uint64(size)*2+32, blocks*64*8, pixels*(ncomp*3+8), 65536)
	return rgba, work, e
}
func modelTextureHeaderQuote(name string, raw []byte, level int) (modelTextureQuote, error) {
	q := modelTextureQuote{}
	rawDecode := level < 0
	if rawDecode {
		level = 0
	}
	if !strings.EqualFold(path.Ext(name), ".blp") && path.Ext(name) != "" {
		if level != 0 || len(raw) < 18 {
			return q, errors.New("TGA头截断或级数无效")
		}
		w, h := uint64(binary.LittleEndian.Uint16(raw[12:])), uint64(binary.LittleEndian.Uint16(raw[14:]))
		if w == 0 || h == 0 || w*h > 1<<26 {
			return q, errors.New("TGA尺寸越界")
		}
		q.Retained = w * h * 4
		if raw[2] == 9 || raw[2] == 10 {
			q.Workspace = w*h*uint64(max(1, int(raw[16])/8)) + 128*4
		}
		return q, nil
	}
	info, e := blp.Probe(raw)
	if e != nil {
		return q, e
	}
	if info.Version != 1 || level < 0 || level >= 16 || len(raw) < 156 {
		return q, errors.New("模型原mip仅接受BLP1")
	}
	w, h := uint64(info.Width), uint64(info.Height)
	for j := 0; j < level; j++ {
		w, h = max(uint64(1), w/2), max(uint64(1), h/2)
	}
	q.Retained = w * h * 4
	off, n := uint64(binary.LittleEndian.Uint32(raw[28+level*4:])), uint64(binary.LittleEndian.Uint32(raw[92+level*4:]))
	if off == 0 || n == 0 || off > uint64(len(raw)) || n > uint64(len(raw))-off {
		return q, errors.New("BLP mip声明越界")
	}
	if info.Kind == blp.KindJPEG {
		if len(raw) < 160 {
			return q, errors.New("BLP共享JPEG头截断")
		}
		hn := uint64(binary.LittleEndian.Uint32(raw[156:]))
		if hn > uint64(len(raw))-160 || off < 160+hn {
			return q, errors.New("BLP共享JPEG头越界")
		}
		rgba, work, err := modelJPEGQuote(raw[160:160+hn], raw[off:off+n])
		otherRGBA, otherWork, otherErr := modelJPEGQuote(nil, raw[off:off+n])
		if err != nil {
			rgba, work, err = otherRGBA, otherWork, otherErr
		} else if otherErr == nil {
			work, err = modelSum(work, otherWork)
			rgba = max(rgba, otherRGBA)
		}
		if err != nil {
			return q, err
		}
		if rawDecode {
			q.Retained = rgba
		}
		q.Workspace, err = modelSum(work, rgba, q.Retained)
		if err != nil {
			return q, err
		}
	}
	return q, nil
}

// 首分配前预留所选级的真实像素和解码临时；成功正文由调用方继续持信用。
func (s *modelPreparationStage) textureLevel(name string, raw []byte, level int, decode func() (*blp.Image, error)) (*blp.Image, error) {
	q, e := modelTextureHeaderQuote(name, raw, level)
	if e != nil {
		return nil, textureContentError{e}
	}
	peak, e := modelSum(q.Retained, q.Workspace, 256)
	if e != nil {
		return nil, e
	}
	if e = s.add(peak); e != nil {
		return nil, e
	}
	image, e := decode()
	if e != nil {
		s.release(peak)
		return nil, e
	}
	actual := uint64(cap(image.Pix))
	if actual > q.Retained {
		s.release(peak)
		return nil, errors.New("模型纹理实际像素超过分配前报价")
	}
	s.release(peak - actual)
	return image, nil
}

// 验证不持有像素；原RGBA额度只作Workspace临时预留，移交或去重后由调用方退回。
func (s *modelPreparationStage) validateJPEGLevel(name string, raw []byte, level int, validate func() (int, int, error)) (int, int, error) {
	q, e := modelTextureHeaderQuote(name, raw, level)
	if e != nil {
		return 0, 0, textureContentError{e}
	}
	peak, e := modelSum(q.Retained, q.Workspace, 256)
	if e != nil {
		return 0, 0, e
	}
	if e = s.add(peak); e != nil {
		return 0, 0, e
	}
	w, h, e := validate()
	if e != nil {
		s.release(peak)
		return 0, 0, e
	}
	s.release(peak - q.Retained)
	return w, h, nil
}

// 固定的小目录在fork前报价；所有分支共用同一bank，失败回滚不泄漏半份资源。
func (i *importer) forkModelCredit() (func(), error) {
	n, e := modelMul(uint64(len(i.textures)+len(i.models)+len(i.modelCache)+len(i.textureCache)+len(i.classicTextureCache)+len(i.sources)+len(i.modelConsumer)+len(i.modelOrder))+uint64(len(i.modelBank().billed)+len(i.modelBank().directories)), 512)
	if e != nil {
		return nil, e
	}
	return i.modelBank().hold("workspace", n+4096)
}
