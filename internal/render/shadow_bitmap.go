package render

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math"
	"sort"

	"kaijuengine.com/rendering"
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
	state := FixedShadowState{DocID: s.docID, Revision: s.revision, Width: t.Width, Height: t.Height, Center: [2]float32(s.terrain.layout.NativeOrigin()), LayoutKey: AssetKey(s.terrain.layout.Info().Key), DefinitionHash: s.shade.definitionHash, Runtime: append([]byte(nil), s.shade.runtime...), terrainBoundary: s.terrainBoundary}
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
		s.models[model.Key] = &modelGPU{box: b, definition: model.Definition, pre2: model.PRE2, ribbon: model.Ribbon}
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
	for at, value := range cp.Runtime {
		if value&17 != s.shade.runtime[at]&17 {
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
	work := &sceneData{terrain: s.terrain, shade: s.shade, models: historyModels, objects: make(map[ObjectID]*objectGPU), slots: make(map[uint32]ObjectID), indices: make(map[ObjectID]int)}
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
	boundary, err := terrainRecoveryBase(input)
	if err != nil {
		return err
	}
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
		patch, err := s.shade.planFixed(s.terrain, events)
		if err != nil {
			return err
		}
		for at, value := range patch.runtime {
			s.shade.runtime[at] = value
		}
		for at, value := range patch.combined {
			s.shade.combined[at] = value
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

func (p *shadowPatch) planCombined(s *shadeData, columns int) {
	affected := make(map[int]bool, len(p.runtime)*4)
	for at := range p.runtime {
		x, y := at%s.width, at/s.width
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
	chunks := make(map[int]bool)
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
