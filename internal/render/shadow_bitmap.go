package render

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math"
	"sort"

	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/editdoc"
)

func shadowDefinitionHash(masks map[AssetKey]FixedShadowMask) (out AssetKey) {
	keys := make([]AssetKey, 0, len(masks))
	for key := range masks {
		keys = append(keys, key)
	}
	sort.Slice(keys, func(i, j int) bool { return bytes.Compare(keys[i][:], keys[j][:]) < 0 })
	h := sha256.New()
	h.Write([]byte("v3/fixed-shadow-definitions/v1\x00"))
	var words [16]byte
	for _, key := range keys {
		m := masks[key]
		h.Write(key[:])
		binary.LittleEndian.PutUint32(words[:4], m.Width)
		binary.LittleEndian.PutUint32(words[4:8], m.Height)
		binary.LittleEndian.PutUint32(words[8:12], uint32(m.AnchorX))
		binary.LittleEndian.PutUint32(words[12:16], uint32(m.AnchorY))
		h.Write(words[:])
		h.Write(m.Mask)
	}
	copy(out[:], h.Sum(nil))
	return
}

func shadowStateIntegrity(state FixedShadowState) (out AssetKey) {
	h := sha256.New()
	h.Write([]byte("v3/fixed-shadow-state/v1\x00"))
	word := func(n uint64) { var b [8]byte; binary.LittleEndian.PutUint64(b[:], n); h.Write(b[:]) }
	if state.terrainBoundary != (terrainBoundary{}) {
		h.Write([]byte("terrain-order/1"))
		word(state.terrainBoundary.mode)
		word(state.terrainBoundary.order)
	}
	var terrain bytes.Buffer
	writeTerrainBoundary(&terrain, state.terrainBoundary)
	h.Write(terrain.Bytes())
	word(uint64(len(state.DocID)))
	h.Write([]byte(state.DocID))
	word(state.Revision)
	word(uint64(state.Width))
	word(uint64(state.Height))
	for _, n := range state.Center {
		word(uint64(math.Float32bits(n)))
	}
	h.Write(state.DefinitionHash[:])
	h.Write(state.LayoutKey[:])
	word(uint64(len(state.Runtime)))
	h.Write(state.Runtime)
	if m := state.markerBasis; m.present {
		h.Write([]byte("marker-warm-basis/1"))
		for _, key := range []AssetKey{m.native, m.last, m.chain, m.layout, m.profile, m.shade, m.tile, m.tileProfile, m.targetRole, m.queryRole} {
			h.Write(key[:])
		}
		for _, flag := range []bool{m.known, m.canonical} {
			if flag {
				word(1)
			} else {
				word(0)
			}
		}
		word(m.order)
		word(uint64(m.width))
		word(uint64(m.height))
		word(uint64(m.stride))
	}
	word(uint64(len(state.Objects)))
	for _, o := range state.Objects {
		word(uint64(o.ID.Slot))
		word(uint64(o.ID.Generation))
		h.Write(o.Asset[:])
		h.Write(o.ModelSourceKey[:])
		h.Write(o.ShadowMask[:])
		if o.ShadowOnly {
			word(1)
		} else {
			word(0)
		}
		if o.DoodadVisibility {
			h.Write([]byte("doodad-visibility/1\x00"))
		}
		for _, n := range o.World {
			word(uint64(math.Float32bits(n)))
		}
		h.Write(o.Appearance.DefinitionRGB[:])
		word(uint64(o.Appearance.Opacity))
		for _, n := range o.Appearance.EffectiveScale {
			word(uint64(math.Float32bits(n)))
		}
	}
	copy(out[:], h.Sum(nil))
	return
}

func snapshotFixedShadow(s *sceneData) FixedShadowState {
	t := s.terrain.source
	state := FixedShadowState{DocID: s.docID, Revision: s.revision, Width: t.Width, Height: t.Height, Center: [2]float32(s.terrain.layout.NativeOrigin()), LayoutKey: AssetKey(s.terrain.layout.Info().Key), DefinitionHash: s.shade.definitionHash, Runtime: append([]byte(nil), s.shade.runtime...), terrainBoundary: s.terrainBoundary, markerBasis: s.shade.marker}
	for _, id := range s.order {
		state.Objects = append(state.Objects, s.objects[id].object)
	}
	state.Integrity = shadowStateIntegrity(state)
	return state
}

// 只由owner在恢复之前调用；GPU失败不使仍有效的CPU历史丢失，Close后不可再导出。
func (r *Renderer) ExportFixedShadowState() (FixedShadowState, error) {
	r.mu.Lock()
	closed := r.closed
	r.mu.Unlock()
	if closed {
		return FixedShadowState{}, ErrClosed
	}
	if r.scene == nil {
		return FixedShadowState{}, ErrNotOpen
	}
	return snapshotFixedShadow(r.scene), nil
}

// 首次GPU Open失败时也能保留真实冷base；此函数没有GPU操作，输入只读、返回值独立拥有。
// 仅冷准备/恢复调用，不能用作每次编辑的旁路全图快照。
func NewFixedShadowState(input InitialScene) (FixedShadowState, error) {
	if input.DocID == "" || input.Revision == 0 {
		return FixedShadowState{}, ErrInvalidInput
	}
	if err := validateAttachmentCatalog(input.Models); err != nil {
		return FixedShadowState{}, err
	}
	textures := make(map[AssetKey]rendering.SceneResourceRef, len(input.Textures))
	for _, texture := range input.Textures {
		textures[texture.Key] = rendering.SceneResourceRef{}
	}
	state, ground, catalog, err := prepareTerrainState(input)
	if err != nil {
		return FixedShadowState{}, err
	}
	t, err := newTerrainWithNative(input.Terrain, input.Ground, textures, input.NativePoints, state)
	if err != nil {
		return FixedShadowState{}, err
	}
	t.groundDefinition = ground
	t.catalog = catalog
	shade, err := newShade(t, input.Shade)
	if err != nil {
		return FixedShadowState{}, err
	}
	shade.masks, err = ownShadowMasks(input.ShadowMasks)
	if err != nil {
		return FixedShadowState{}, err
	}
	shade.definitionHash = shadowDefinitionHash(shade.masks)
	s := &sceneData{docID: input.DocID, revision: input.Revision, terrain: t, shade: shade, models: make(map[AssetKey]*modelGPU), objects: make(map[ObjectID]*objectGPU), slots: make(map[uint32]ObjectID), indices: make(map[ObjectID]int)}
	s.terrainBoundary, err = terrainRecoveryFinal(input)
	if err != nil {
		return FixedShadowState{}, err
	}
	for _, model := range input.Models {
		b, err := validateModel(model, textures)
		if err != nil {
			return FixedShadowState{}, err
		}
		if _, ok := s.models[model.Key]; ok {
			if !sameModelDefinitions(s.models[model.Key], model) {
				return FixedShadowState{}, fmt.Errorf("%w：模型内容身份冲突", ErrConflict)
			}
			continue
		}
		s.models[model.Key] = &modelGPU{box: b, definition: model.Definition, pre2: model.PRE2, ribbon: model.Ribbon, attachments: model.Attachments, prem: model.PREM}
	}
	for _, o := range input.Objects {
		if _, ok := s.slots[o.ID.Slot]; ok {
			return FixedShadowState{}, fmt.Errorf("%w：恢复对象slot重复", ErrInvalidInput)
		}
		v, err := validateObject(o, s.models)
		if err != nil {
			return FixedShadowState{}, err
		}
		s.objects[o.ID], s.slots[o.ID.Slot], s.indices[o.ID] = v, o.ID, len(s.order)
		s.order = append(s.order, o.ID)
	}
	if err := s.restoreFixedShadow(input); err != nil {
		return FixedShadowState{}, err
	}
	return snapshotFixedShadow(s), nil
}

func validateMarkerCheckpoint(b terrainMarkerBasis, t *terrainData) error {
	if !b.present || t == nil || t.native == nil || t.state == nil || !t.state.Scheduled() || b.native != nativePointsKey(t.native) || b.layout != AssetKey(t.layout.Info().Key) || b.order != t.state.ScheduleInfo().Order || uint64(b.width) != uint64(t.source.Width-1)*4 || uint64(b.height) != uint64(t.source.Height-1)*4 || b.stride != b.width || b.chain == (AssetKey{}) || b.shade == (AssetKey{}) || b.known && b.last == (AssetKey{}) || b.canonical && (!b.known || b.last != b.native) {
		return fmt.Errorf("%w：marker checkpoint实际warm来源不完整", ErrConflict)
	}
	q := t.state.NativeTileQueryInfo()
	if b.tile != AssetKey(q.StateKey) || b.tileProfile != AssetKey(q.SourceProfileKey) || b.targetRole != AssetKey(q.TargetRoleKey) || b.queryRole != AssetKey(q.QueryRoleKey) {
		return fmt.Errorf("%w：marker checkpoint逻辑query来源不同", ErrConflict)
	}
	return nil
}

func (s *sceneData) restoreFixedShadow(input InitialScene) error {
	cp := input.FixedShadowState
	if cp == nil {
		if len(input.PendingShadowChanges) != 0 {
			return fmt.Errorf("%w：未接纳tail缺少原CPU影子base", ErrConflict)
		}
		return s.shade.initializeFixed(s.terrain, input.Objects)
	}
	t := s.terrain.source
	origin := s.terrain.layout.NativeOrigin()
	if cp.DocID != input.DocID || cp.Revision == 0 || cp.Revision > input.Revision || cp.Width != t.Width || cp.Height != t.Height || math.Float32bits(cp.Center[0]) != math.Float32bits(origin[0]) || math.Float32bits(cp.Center[1]) != math.Float32bits(origin[1]) || cp.LayoutKey != AssetKey(s.terrain.layout.Info().Key) || cp.DefinitionHash != s.shade.definitionHash || len(cp.Runtime) != len(s.shade.runtime) || shadowStateIntegrity(*cp) != cp.Integrity {
		return fmt.Errorf("%w：影子checkpoint的文档/版本/地图域/定义或完整性不匹配", ErrConflict)
	}
	boundary, err := terrainRecoveryBase(input)
	if err != nil {
		return err
	}
	baseTerrain := *s.terrain
	if input.CliffRecovery != nil {
		baseTerrain.state, baseTerrain.native = input.CliffRecovery.state, input.CliffRecovery.nativePoints
	}
	if cp.markerBasis.present {
		if input.CliffRecovery == nil || input.CliffRecovery.info.DocID != cp.DocID || input.CliffRecovery.info.Revision != cp.Revision {
			return fmt.Errorf("%w：marker warm恢复缺同一Cliff checkpoint", ErrConflict)
		}
		if err = validateMarkerCheckpoint(cp.markerBasis, &baseTerrain); err != nil {
			return err
		}
	}
	mask := byte(17)
	if cp.markerBasis.present {
		mask = 1
	}
	// 冷基础取当前作者SHD；未接纳tail里的显式烘焙之前，checkpoint应持各像素首次净变化的前态。
	pre := map[int]byte{}
	for _, delta := range input.PendingShadowChanges {
		for _, c := range delta.SavedShadow {
			if _, ok := pre[int(c.Index)]; !ok {
				pre[int(c.Index)] = savedBit(c.Before)
			}
		}
	}
	for at, value := range cp.Runtime {
		base := s.shade.runtime[at]
		if b, ok := pre[at]; ok {
			base = base&^1 | b
		}
		if value&mask != base&mask {
			return fmt.Errorf("%w：影子checkpoint的SavedSHD/boundary基底改变", ErrConflict)
		}
		n := int((value>>1)&7) + int(value&1)
		level := 0
		if n != 0 {
			level = min(32*(n+2), 240) & 224
		}
		if value&224 != byte(level) {
			return fmt.Errorf("%w：影子checkpoint计数/强度不一致", ErrInvalidInput)
		}
	}
	copy(s.shade.runtime, cp.Runtime)
	copy(s.shade.combined, cp.Runtime)
	smoothShadeIndices(s.shade.combined, s.shade.width, s.shade.height)
	if cp.markerBasis.present {
		s.shade.marker = cp.markerBasis
		// LUT与手工开关可合法重绑；实际warm正文和其来源链仍来自CP。
		s.shade.marker.shade = markerShadeKey(s.shade.source)
	} else if baseTerrain.native != nil && baseTerrain.state != nil && baseTerrain.state.Scheduled() {
		// 旧CP没有独立marker来源，不能因字节恰与冷结果相等补签已知warm。
		s.shade.marker = coldTerrainMarkerBasis(&baseTerrain, s.shade.source)
		s.shade.marker.known, s.shade.marker.canonical = false, false
		s.shade.marker.last = AssetKey{}
	}
	historyModels := make(map[AssetKey]*modelGPU, len(s.models))
	for key, model := range s.models {
		historyModels[key] = model
	}
	rememberHistorical := func(o Object) {
		if !o.ShadowOnly && o.Asset != (AssetKey{}) && historyModels[o.Asset] == nil {
			// 已被tail删除的旧mesh不应强迫重新上传；此占位只验证历史身份/仿射矩阵。
			// 最终活对象仍与实际已登记的s.objects逐项比较，绝不将占位装入GPU目录。
			historyModels[o.Asset] = &modelGPU{}
		}
	}
	for _, o := range cp.Objects {
		rememberHistorical(o)
	}
	for _, delta := range input.PendingShadowChanges {
		for _, o := range delta.Upsert {
			rememberHistorical(o)
		}
		for _, update := range delta.Updated {
			rememberHistorical(update.After)
		}
	}
	work := &sceneData{terrain: &baseTerrain, shade: s.shade, models: historyModels, objects: make(map[ObjectID]*objectGPU), slots: make(map[uint32]ObjectID), indices: make(map[ObjectID]int)}
	for _, o := range cp.Objects {
		if _, ok := work.slots[o.ID.Slot]; ok {
			return fmt.Errorf("%w：影子checkpoint对象slot重复", ErrInvalidInput)
		}
		v, err := validateObject(o, historyModels)
		if err != nil {
			return err
		}
		if err := s.shade.validateObject(o); err != nil {
			return err
		}
		work.objects[o.ID], work.slots[o.ID.Slot], work.indices[o.ID] = v, o.ID, len(work.order)
		work.order = append(work.order, o.ID)
	}
	revision := cp.Revision
	for _, delta := range input.PendingShadowChanges {
		boundary, err = validateTerrainEvent(delta, input.DocID, revision, boundary)
		if err != nil {
			return fmt.Errorf("未接纳影子tail版本遗漏、重复或乱序：%w", err)
		}
		changes, err := planObjects(delta, work.objects, work.slots, work.models)
		if err != nil {
			return err
		}
		events, err := planObjectEvents(delta, work.objects, changes)
		if err != nil {
			return err
		}
		afterNative, err := nativeAfterChange(delta, work.terrain.native)
		if err != nil {
			return err
		}
		patch, err := s.shade.planFixed(work.terrain, events)
		if err != nil {
			return err
		}
		if err = patch.planTerrainMarker(s.shade, work.terrain, delta.TerrainPlan); err != nil {
			return err
		}
		if err = patch.planSaved(s.shade, delta.SavedShadow, s.terrain.columns); err != nil {
			return err
		}
		for at, value := range patch.runtime {
			s.shade.runtime[at] = value
		}
		for at, value := range patch.combined {
			s.shade.combined[at] = value
		}
		if patch.markerUpdated {
			s.shade.marker = patch.marker
		}
		baseTerrain.native = afterNative
		if delta.TerrainPlan != nil && delta.TerrainPlan.AfterSurface() != nil {
			baseTerrain.state = delta.TerrainPlan.AfterSurface()
		}
		work.publishObjectEvents(events)
		revision = delta.Revision
	}
	if revision != input.Revision || len(work.objects) != len(s.objects) {
		return fmt.Errorf("%w：影子恢复未覆盖目标作者版本/对象目录", ErrConflict)
	}
	for id, object := range s.objects {
		other, ok := work.objects[id]
		if !ok || other.object != object.object {
			return fmt.Errorf("%w：影子恢复最终对象与作者冷准备不一致", ErrConflict)
		}
	}
	if s.shade.marker.present && (s.shade.marker.native != nativePointsKey(s.terrain.native) || s.terrain.state == nil || s.shade.marker.order != s.terrain.state.ScheduleInfo().Order) {
		return fmt.Errorf("%w：marker warm tail未覆盖最终Native/Order", ErrConflict)
	}
	// 保留既有运行目录顺序；不因资源重建把普通透明遍历偷偷换为冷DOO序。
	s.order, s.indices, s.slots = work.order, work.indices, work.slots
	s.shadowRestoreRevision, s.shadowReplayCount = cp.Revision, uint64(len(input.PendingShadowChanges))
	return nil
}

// 本表只接收资源层按54AD40完成活态destructible资格及原像素解码的定义。
// 5495D0是死态谓词；真正manager slot81为54F710恒真，不能将死态作为正门。
func ownShadowMasks(input []FixedShadowMask) (map[AssetKey]FixedShadowMask, error) {
	out := make(map[AssetKey]FixedShadowMask, len(input))
	for _, m := range input {
		if m.Key == (AssetKey{}) || m.Width == 0 || m.Height == 0 || uint64(m.Width)*uint64(m.Height) != uint64(len(m.Mask)) || m.AnchorX < 0 || m.AnchorY < 0 || uint64(m.AnchorX) >= uint64(m.Width) || uint64(m.AnchorY) >= uint64(m.Height) {
			return nil, fmt.Errorf("%w：固定影子尺寸、anchor或内容身份", ErrInvalidInput)
		}
		if _, ok := out[m.Key]; ok {
			return nil, fmt.Errorf("%w：固定影子定义重复", ErrInvalidInput)
		}
		for _, b := range m.Mask {
			if b != 0 && b != 255 {
				return nil, fmt.Errorf("%w：固定影子必须为原alpha>128解码后的0/255 mask", ErrInvalidInput)
			}
		}
		m.Mask = append([]byte(nil), m.Mask...)
		out[m.Key] = m
	}
	return out, nil
}

func (s *shadeData) validateObject(o Object) error {
	if o.ShadowMask != (AssetKey{}) {
		if _, ok := s.masks[o.ShadowMask]; !ok {
			return fmt.Errorf("%w：对象固定影子定义未驻留", ErrUnsupported)
		}
	}
	return nil
}

// 原561EB0通过矩形范围和_ftol量化，不能复用模型ObjectLUT的半格/magic65536。
func fixedShadowOrigin(t *terrainData, o Object, m FixedShadowMask) (int64, int64, error) {
	axis := func(position, origin float32, cells uint32, anchor int32) (int64, error) {
		span := float64(cells) * 128
		q := (float64(position) - float64(origin)) * float64(uint64(cells)*4) / span
		if math.IsNaN(q) || math.IsInf(q, 0) || q < math.MinInt32 || q > math.MaxInt32 {
			return 0, fmt.Errorf("%w：固定影子投影超出原有符号整数域", ErrUnsupported)
		}
		return int64(math.Trunc(q)) - int64(anchor), nil
	}
	origin := t.layout.NativeOrigin()
	x, err := axis(o.World[12], origin[0], t.source.Width-1, m.AnchorX)
	if err != nil {
		return 0, 0, err
	}
	y, err := axis(o.World[14], origin[1], t.source.Height-1, m.AnchorY)
	return x, y, err
}

func fixedShadowValue(v byte, add bool) byte {
	count := (v >> 1) & 7
	if add {
		if count == 7 {
			return v
		}
		count++
	} else {
		if count == 0 {
			return v
		}
		count--
	}
	v = v&0xf1 | count<<1
	n := int(count) + int(v&1)
	intensity := 0
	if n != 0 {
		intensity = min(32*(n+2), 240)
	}
	return v&31 | byte(intensity&224)
}

func (s *shadeData) stamp(t *terrainData, o Object, add bool, read func(int) byte, write func(int, byte), stats *ShadowUpdateStats) error {
	if o.ShadowMask == (AssetKey{}) {
		return nil
	}
	m, ok := s.masks[o.ShadowMask]
	if !ok {
		return fmt.Errorf("%w：固定影子定义未驻留", ErrUnsupported)
	}
	bx, by, err := fixedShadowOrigin(t, o, m)
	if err != nil {
		return err
	}
	x0, y0 := max(int64(0), bx), max(int64(0), by)
	x1, y1 := min(int64(s.width), bx+int64(m.Width)), min(int64(s.height), by+int64(m.Height))
	for y := y0; y < y1; y++ {
		// 原cache正文顶部首行，目标worldY递增时反读源行。
		sourceRow := int64(m.Height) - 1 - (y - by)
		for x := x0; x < x1; x++ {
			if stats != nil {
				stats.MaskPixels++
			}
			if m.Mask[sourceRow*int64(m.Width)+x-bx] == 0 {
				continue
			}
			at := int(y)*s.width + int(x)
			before := read(at)
			if after := fixedShadowValue(before, add); after != before {
				write(at, after)
			}
		}
	}
	return nil
}

func (s *shadeData) initializeFixed(t *terrainData, objects []Object) error {
	for _, o := range objects {
		if err := s.validateObject(o); err != nil {
			return err
		}
		if err := s.stamp(t, o, true, func(i int) byte { return s.runtime[i] }, func(i int, b byte) { s.runtime[i] = b }, nil); err != nil {
			return err
		}
	}
	copy(s.combined, s.runtime)
	smoothShadeIndices(s.combined, s.width, s.height)
	return nil
}

type plannedObjectEvent struct {
	kind          ObjectEventKind
	before, after *objectGPU
	mask          ObjectChangeMask
}

// 显式事件表必须完整引用三类正文；本函数不排序，不将所有remove提前。
func planObjectEvents(delta ChangeSet, current, changes map[ObjectID]*objectGPU) ([]plannedObjectEvent, error) {
	byID := make(map[ObjectID]plannedObjectEvent, len(changes))
	required := false
	for _, id := range delta.Remove {
		byID[id] = plannedObjectEvent{kind: ObjectEventRemove, before: current[id]}
	}
	for _, o := range delta.Upsert {
		byID[o.ID] = plannedObjectEvent{kind: ObjectEventAdd, before: current[o.ID], after: changes[o.ID]}
	}
	for _, u := range delta.Updated {
		byID[u.Before.ID] = plannedObjectEvent{kind: ObjectEventUpdate, before: current[u.Before.ID], after: changes[u.After.ID], mask: u.ChangeMask}
	}
	for _, e := range byID {
		if e.before != nil && e.before.object.ShadowMask != (AssetKey{}) || e.after != nil && e.after.object.ShadowMask != (AssetKey{}) {
			required = true
		}
	}
	events := delta.ObjectEvents
	if len(events) == 0 && !required {
		// 仅兼容旧无固定贡献调用；新含bshd事务不能依赖隐式分组次序。
		for _, id := range delta.Remove {
			events = append(events, ObjectEvent{ObjectEventRemove, id})
		}
		for _, o := range delta.Upsert {
			events = append(events, ObjectEvent{ObjectEventAdd, o.ID})
		}
		for _, u := range delta.Updated {
			events = append(events, ObjectEvent{ObjectEventUpdate, u.Before.ID})
		}
	}
	if len(events) != len(byID) {
		return nil, fmt.Errorf("%w：对象事件表缺失或数量不完整", ErrInvalidInput)
	}
	out := make([]plannedObjectEvent, 0, len(events))
	seen := make(map[ObjectID]bool, len(events))
	for _, event := range events {
		e, ok := byID[event.ID]
		if !ok || seen[event.ID] || event.Kind != e.kind {
			return nil, fmt.Errorf("%w：对象事件引用、类别或重复", ErrInvalidInput)
		}
		seen[event.ID] = true
		out = append(out, e)
	}
	return out, nil
}

// runtime/combined仅保存本次稀疏最终差分；资源齐备前不写live数组。
type shadowPatch struct {
	runtime, combined map[int]byte
	chunks            []int
	keys              map[int]AssetKey
	textures          map[AssetKey]rendering.SceneResourceRef
	bindings          map[bindingKey]rendering.SceneResourceRef
	uses              map[AssetKey]int
	stats             ShadowUpdateStats
	marker            terrainMarkerBasis
	markerUpdated     bool
}

func (s *shadeData) planFixed(t *terrainData, events []plannedObjectEvent) (*shadowPatch, error) {
	p := &shadowPatch{runtime: make(map[int]byte), combined: make(map[int]byte), keys: make(map[int]AssetKey), textures: make(map[AssetKey]rendering.SceneResourceRef), bindings: make(map[bindingKey]rendering.SceneResourceRef), uses: make(map[AssetKey]int)}
	read := func(i int) byte {
		if b, ok := p.runtime[i]; ok {
			return b
		}
		return s.runtime[i]
	}
	write := func(i int, b byte) {
		if b == s.runtime[i] {
			delete(p.runtime, i)
		} else {
			p.runtime[i] = b
		}
	}
	for _, e := range events {
		for _, o := range []*objectGPU{e.before, e.after} {
			if o != nil {
				if err := s.validateObject(o.object); err != nil {
					return nil, err
				}
			}
		}
		active := e.before != nil && e.before.object.ShadowMask != (AssetKey{}) || e.after != nil && e.after.object.ShadowMask != (AssetKey{})
		if !active {
			continue
		}
		p.stats.Events++
		if e.kind == ObjectEventUpdate && e.mask&(ObjectChangePosition|ObjectChangeDefinition) == 0 {
			continue
		}
		// 原565C60→作者写入→565D60，每一个对象的拆挂相邻完成。
		if e.before != nil {
			if err := s.stamp(t, e.before.object, false, read, write, &p.stats); err != nil {
				return nil, err
			}
		}
		if e.after != nil {
			if err := s.stamp(t, e.after.object, true, read, write, &p.stats); err != nil {
				return nil, err
			}
		}
	}
	p.stats.TouchedCells = uint64(len(p.runtime))
	p.planCombined(s, t.columns)
	return p, nil
}

func seamPeer(v, limit int) (int, bool) {
	if v > 0 && v%16 == 0 {
		return v - 1, true
	}
	if (v+1)%16 == 0 && v+1 < limit {
		return v + 1, true
	}
	return 0, false
}

func (p *shadowPatch) raw(s *shadeData, at int) byte {
	if v, ok := p.runtime[at]; ok {
		return v
	}
	return s.runtime[at]
}

type terrainMarkerC0Reader interface {
	Info() editdoc.TerrainMarkerC0Info
	C0(slot uint32) (uint32, error)
}

// 按原560280的实际矩形消费，不把热调用改写为最终Native的冷重建。
func (p *shadowPatch) markerRefresh(s *shadeData, r editdoc.TerrainMarkerRefresh, native terrainMarkerC0Reader) error {
	set, clearRect := r.SetSourceCellRect, r.ClearRawRect
	if native == nil {
		return fmt.Errorf("%w：marker实际Native或Set矩形不符", ErrConflict)
	}
	info := native.Info()
	if info.Key != r.ReadNativeKey || info.Width != uint32(s.width/4)+1 || info.Height != uint32(s.height/4)+1 || info.SetSourceCellRect != set || set[0] > set[2] || set[1] > set[3] || set[2] > uint32(s.width/4) || set[3] > uint32(s.height/4) {
		return fmt.Errorf("%w：marker实际Native或Set矩形不符", ErrConflict)
	}
	var want [4]uint32
	if int64(set[0])*4+3 < int64(set[2])*4-3 && int64(set[1])*4+3 < int64(set[3])*4-3 {
		want = [4]uint32{set[0]*4 + 3, set[1]*4 + 3, set[2]*4 - 3, set[3]*4 - 3}
	}
	if clearRect != want {
		return fmt.Errorf("%w：marker清域与真实热算子不符", ErrConflict)
	}
	// 关闭shade的合法旧输入不额外读取C0，也不将未取得的marker签成已知零图。
	if !s.source.ShadowEnabled {
		return nil
	}
	write := func(at int, value byte) {
		if value == s.runtime[at] {
			delete(p.runtime, at)
		} else {
			p.runtime[at] = value
		}
	}
	for y := clearRect[1]; y < clearRect[3]; y++ {
		for x := clearRect[0]; x < clearRect[2]; x++ {
			at := int(y)*s.width + int(x)
			write(at, p.raw(s, at)&^16)
		}
	}
	for y := set[1]; y < set[3]; y++ {
		for x := set[0]; x < set[2]; x++ {
			value, err := native.C0(y*info.Width + x)
			if err != nil {
				return err
			}
			if value&0xc0 == 0 {
				continue
			}
			// 四个边界开关只向Set内部长；空Clear也必须保留这一段。
			x0, y0 := max(int(set[0])*4, int(x)*4-1), max(int(set[1])*4, int(y)*4-1)
			x1, y1 := min(int(set[2])*4, int(x)*4+5), min(int(set[3])*4, int(y)*4+5)
			for yy := y0; yy < y1; yy++ {
				for xx := x0; xx < x1; xx++ {
					at := yy*s.width + xx
					write(at, p.raw(s, at)|16)
				}
			}
		}
	}
	return nil
}

// BoundNative推进不等于刷新；旧height/M没有真实call时保留warm正文和最后刷新来源。
func (p *shadowPatch) planTerrainMarker(s *shadeData, t *terrainData, plan *editdoc.TerrainPlan) error {
	if plan == nil {
		return nil
	}
	if err := validateTerrainConsumerSeals(plan); err != nil {
		return err
	}
	before, after := t.native, planNativeAfter(plan, t.native)
	state := plan.AfterSurface()
	b := s.marker
	if !b.present {
		if _, ok := plan.MarkerTraceInfo(); !ok {
			return nil
		}
		b = coldTerrainMarkerBasis(t, s.source)
		// 不能凭临时生成的小值声称旧runtime来自冷Native。
		b.known, b.canonical = false, false
	}
	if !b.present || before == nil || after == nil || state == nil || b.native != nativePointsKey(before) || b.layout != AssetKey(t.layout.Info().Key) || b.order != t.state.ScheduleInfo().Order || b.width != uint32(s.width) || b.height != uint32(s.height) || b.stride != b.width {
		return fmt.Errorf("%w：marker warm前驱/布局/Order不符", ErrConflict)
	}
	info, ok := plan.MarkerTraceInfo()
	if ok {
		i := plan.Info()
		if info.DocID != i.DocID || info.CommandID != i.CommandID || info.Kind != i.Kind || info.EventKind != i.EventKind || info.BaseRevision != i.BaseRevision || info.Revision != i.Revision || info.ParentStagesKey != i.StagesKey || info.BeforeOrder != i.BeforeOrder || info.AfterOrder != i.AfterOrder || info.BeforeNativeKey != before.Info().Key || info.AfterNativeKey != after.Info().Key || info.LayoutKey != [32]byte(b.layout) || info.CoordinateProfile != editdoc.TerrainMarkerNativeC0Shade4x || info.SourceProfileKey == ([32]byte{}) || info.TraceKey == ([32]byte{}) || info.VertexWidth != before.Info().Width || info.VertexHeight != before.Info().Height || info.CellWidth+1 != info.VertexWidth || info.CellHeight+1 != info.VertexHeight || uint64(info.CellWidth)*4 != uint64(info.GridWidth) || uint64(info.CellHeight)*4 != uint64(info.GridHeight) || info.GridWidth != b.width || info.GridHeight != b.height || info.RowStrideBytes != b.stride || info.RefreshCount == 0 || info.PrefixCount == 0 || info.PrefixCount > info.RefreshCount || b.profile != (AssetKey{}) && b.profile != AssetKey(info.SourceProfileKey) {
			return fmt.Errorf("%w：marker trace父身份/坐标profile不符", ErrConflict)
		}
		var visits terrainByteBudget
		priorRaw, priorChunks := uint64(len(p.runtime)), uint64(len(p.chunks))
		var clearVisits, setVisits uint64
		lastOrder := info.BeforeOrder
		h := sha256.New()
		h.Write([]byte("v3/marker-warm-refresh/1"))
		h.Write(b.chain[:])
		h.Write(info.TraceKey[:])
		for ordinal := uint32(0); ordinal < info.RefreshCount; ordinal++ {
			r, err := plan.MarkerRefreshAt(ordinal)
			if err != nil {
				return err
			}
			native, err := plan.MarkerRefreshC0(ordinal)
			if err != nil {
				return err
			}
			if r.Ordinal != ordinal || r.PrefixIndex >= info.PrefixCount || r.Source < editdoc.TerrainMarkerNothingImmediate || r.Source > editdoc.TerrainMarkerCompositeHistoryTarget || r.BeforeOrder < info.BeforeOrder || r.AfterOrder < r.BeforeOrder || r.AfterOrder < lastOrder || r.AfterOrder > info.AfterOrder || r.SourceTraceKey == ([32]byte{}) || native == nil || native.Info().Key != r.ReadNativeKey || native.Info().SourceSHA != before.Info().SourceSHA || native.Info().InitializationKey != before.Info().InitializationKey {
				return fmt.Errorf("%w：marker真实call/prefix次序不符", ErrConflict)
			}
			if err = p.markerRefresh(s, r, native); err != nil {
				return err
			}
			c, q := r.ClearRawRect, r.SetSourceCellRect
			cv, sv := uint64(c[2]-c[0])*uint64(c[3]-c[1]), uint64(q[2]-q[0])*uint64(q[3]-q[1])
			visits.add(cv, 1)
			visits.add(sv, 36)
			if visits.err != nil || clearVisits > ^uint64(0)-cv || setVisits > ^uint64(0)-sv {
				return ErrUnsupported
			}
			clearVisits += cv
			setVisits += sv
			h.Write(r.SourceTraceKey[:])
			h.Write(r.ReadNativeKey[:])
			lastOrder = r.AfterOrder
			if s.source.ShadowEnabled {
				b.last = AssetKey(r.ReadNativeKey)
			}
		}
		if clearVisits > info.ClearPixelVisitsUpper || setVisits > info.SetCellVisitsUpper || uint64(len(p.runtime)) > priorRaw+info.RawUniqueUpper {
			return fmt.Errorf("%w：marker实际工作超过已封报价", ErrConflict)
		}
		if s.source.ShadowEnabled {
			copy(b.chain[:], h.Sum(nil))
		}
		b.profile = AssetKey(info.SourceProfileKey)
		// 热矩形仅承诺实际call；不能据局部刷新补造全图canonical证明。
		b.canonical = false
		p.stats.TouchedCells = uint64(len(p.runtime))
		p.planCombined(s, t.columns)
		if uint64(len(p.chunks)) > priorChunks+info.TextureChunkUpper {
			return fmt.Errorf("%w：marker纹理块超过已封报价", ErrConflict)
		}
	} else if nativePointsKey(after) != b.native {
		b.canonical = false
	}
	b.native, b.order = nativePointsKey(after), state.ScheduleInfo().Order
	b.shade = markerShadeKey(s.source)
	b.bindTile(state)
	p.marker, p.markerUpdated = b, true
	return nil
}

func (p *shadowPatch) planCombined(s *shadeData, columns int) {
	clear(p.combined)
	p.chunks = p.chunks[:0]
	// 每个raw最多带出4个seam格，但总数不超过整张网格；容量提示按此封顶，整图维护不再预分配4倍网格。
	affected := make(map[int]bool, min(len(p.runtime)*4, s.width*s.height))
	chunks := make(map[int]bool)
	for at := range p.runtime {
		x, y := at%s.width, at/s.width
		if s.source.BoundaryEnabled && (p.runtime[at]^s.runtime[at])&16 != 0 {
			chunks[y/16*columns+x/16] = true
		}
		ys := []int{y}
		if peer, ok := seamPeer(y, s.height); ok {
			ys = append(ys, peer)
		}
		for _, yy := range ys {
			affected[yy*s.width+x] = true
			if peer, ok := seamPeer(x, s.width); ok {
				affected[yy*s.width+peer] = true
			}
		}
	}
	yValue := func(x, y int) byte {
		a := p.raw(s, y*s.width+x)
		if peer, ok := seamPeer(y, s.height); ok {
			return byte((int(a) + int(p.raw(s, peer*s.width+x))) / 2)
		}
		return a
	}
	for at := range affected {
		x, y := at%s.width, at/s.width
		v := yValue(x, y)
		if peer, ok := seamPeer(x, s.width); ok {
			v = byte((int(v) + int(yValue(peer, y))) / 2)
		}
		if v != s.combined[at] {
			p.combined[at] = v
			chunks[y/16*columns+x/16] = true
		}
	}
	p.stats.CombinedCells = uint64(len(affected))
	for chunk := range chunks {
		p.chunks = append(p.chunks, chunk)
	}
	sort.Ints(p.chunks)
	p.stats.TouchedChunks = uint64(len(p.chunks))
}

func (p *shadowPatch) chunkPixels(s *shadeData, chunk, columns int) []byte {
	x0, y0 := chunk%columns*16, chunk/columns*16
	pixels := make([]byte, 16*16*4)
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			at := min(s.height-1, y0+y)*s.width + min(s.width-1, x0+x)
			value := s.combined[at]
			if v, ok := p.combined[at]; ok {
				value = v
			}
			row := 0
			if s.source.BoundaryEnabled && p.raw(s, at)&16 != 0 {
				row = 1
			}
			color := s.source.LUT[row][value]
			copy(pixels[(y*16+x)*4:], color[:])
		}
	}
	return pixels
}
