package render

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"sort"
	"unsafe"

	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/war3/cliff"
)

// 等待真实维护是正常背压，不是渲染故障；旧flight仍按原身份完成。
var ErrTerrainScopePending = errors.New("地形等待同作用域的实际维护")

type TerrainApplyQuote struct {
	Identity                                         TerrainBudgetIdentity
	CommandID                                        string
	AfterRevision, AfterOrder                        uint64
	AfterSurfaceKey, AfterBlightKey, AfterPaletteKey AssetKey
	AfterWaterCatalog                                AssetKey
	AfterWaterCreated                                bool
	CandidateWaterTypeCount                          uint32
	AfterNativePointsKey                             AssetKey
	AfterCliffPaletteKey, AfterCliffCatalogKey       AssetKey
	AfterSpecialRuntimeKey, AfterSpecialAuthorKey    AssetKey
	RetainedBytes                                    uint64
	// 含Retained，排C桥接bundle、A共享根及Plan.R。
	PeakBytes uint64
}

// 必要下界与C完整前缀账互补；不能用此处漏D的下界代替worker信用。
func (r *Renderer) checkTerrainOwnerBudget(owned, peak uint64) error {
	var b terrainByteBudget
	s := r.scene
	if s == nil || s.terrain == nil || s.terrain.state == nil {
		return ErrNotOpen
	}
	b.add(s.terrain.state.Cost().OwnedBytes, 1)
	if s.blight != nil && s.blight.source.State != nil {
		b.add(s.blight.source.State.Cost().OwnedBytes, 1)
	}
	b.add(owned, 1)
	b.add(peak, 1)
	return b.check("实际Before、B辅助及本阶段额外峰值")
}

// 只读已封小成本和现有目录。所有getter、候选map、转换或GPU登记均在本门后。
func (r *Renderer) QuoteTerrainApply(delta ChangeSet) (TerrainApplyQuote, error) {
	var q TerrainApplyQuote
	id, e := r.terrainBudgetIdentity()
	if e != nil {
		return q, e
	}
	s, p := r.scene, delta.TerrainPlan
	if s.terrainMaterials == nil || p == nil || s.blight == nil || s.blight.source.State == nil || delta.terrainBinding == nil || delta.terrainBinding.plan != p {
		return q, ErrConflict
	}
	if e = validateTerrainConsumerSeals(p); e != nil {
		return q, e
	}
	i := p.Info()
	if delta.DocID != id.DocID || delta.BaseRevision != id.Revision || delta.Revision != i.Revision || i.BeforeOrder != id.Order || delta.terrainBinding.beforeOrder != id.Order || delta.terrainBinding.afterOrder != i.AfterOrder || i.BeforeAuthorKey != s.terrain.state.AuthorKey() || i.BeforePaletteKey != s.terrain.state.PaletteKey() || i.BeforeSchedule != s.terrain.state.ScheduleInfo() {
		return q, ErrConflict
	}
	if _, e = validateSpecialTerrainPlan(p, s.terrain.state, s.terrain.cliffResources); e != nil {
		return q, e
	}
	if e = validateTerrainBudgetBefore(p, s.terrain.state, s.blight.source.State); e != nil {
		return q, e
	}
	q = TerrainApplyQuote{Identity: id, CommandID: i.CommandID, AfterRevision: i.Revision, AfterOrder: i.AfterOrder, AfterSurfaceKey: AssetKey(i.AfterSurfaceKey), AfterBlightKey: AssetKey(i.AfterBlightKey), AfterPaletteKey: AssetKey(i.AfterPaletteKey)}
	created, e := r.candidateWaterCreated(p)
	if e != nil {
		return q, e
	}
	q.AfterWaterCreated = created
	if created {
		if s.waterResources == nil {
			return q, fmt.Errorf("%w：候选水类型缺潜在目录", ErrConflict)
		}
		q.AfterWaterCatalog = s.waterResources.info.CatalogHash
		q.CandidateWaterTypeCount = 1
	}
	native, e := nativeAfterChange(delta, s.terrain.native)
	if e != nil {
		return q, e
	}
	q.AfterNativePointsKey = nativePointsKey(native)
	q.AfterCliffPaletteKey, q.AfterCliffCatalogKey, _ = cliffStateIdentities(p.AfterSurface())
	q.AfterSpecialRuntimeKey, q.AfterSpecialAuthorKey = specialStateKeys(p.AfterSurface())
	var types uint32
	types = q.CandidateWaterTypeCount
	retained, peak, e := terrainPlanWorkspace(p, types)
	if e != nil {
		return TerrainApplyQuote{}, e
	}
	var work terrainByteBudget
	renderWork := p.BudgetRenderWork()
	marker, markerWork := p.MarkerTraceInfo()
	if renderWork.RetireReferenceCount != 0 || renderWork.WaterChunks != 0 || markerWork && marker.TextureChunkUpper != 0 {
		// 追加退休目录时旧buffer仍活；此owner实际前缀不属于纯Plan helper。
		work.add(uint64(len(r.pendingRetire)), 2*uint64(unsafe.Sizeof(rendering.SceneResourceRef{})))
	}
	if markerWork && marker.TextureChunkUpper != 0 && r.target != nil {
		for _, bindings := range r.target.textureBindings {
			work.add(uint64(len(bindings)), 4*uint64(unsafe.Sizeof(rendering.SceneResourceRef{})))
		}
		for _, page := range r.modelPages {
			if page != nil {
				work.add(uint64(len(page.cliffBindings)), 4*uint64(unsafe.Sizeof(rendering.SceneResourceRef{})))
			}
		}
	}
	// 对象与固定影子事件可能与scheduled同笔；只为真实输入事件预扣，clean不复制全图。
	events := max(len(delta.ObjectEvents), len(delta.Upsert)+len(delta.Updated)+len(delta.Remove))
	if events != 0 {
		work.add(uint64(len(s.objects)+events), uint64(unsafe.Sizeof(objectGPU{}))+256)
		terrainTokenBytes(&work, s.modelTokens)
		if s.shade != nil {
			work.add(uint64(len(s.shade.runtime)), 256)
			work.add(uint64(len(s.shade.keys)), 2048)
		}
		for _, m := range s.models {
			if m != nil && m.definition != nil {
				work.add(m.definition.Info().RetainedBytes, 2)
			}
		}
	}
	if work.err != nil {
		return TerrainApplyQuote{}, work.err
	}
	q.RetainedBytes = retained
	work.add(peak, 1)
	q.PeakBytes = work.bytes
	if e = work.check("B Apply新增峰值"); e != nil {
		return TerrainApplyQuote{}, e
	}
	return q, nil
}

// 同一只读公式供实际Apply及恢复完整tail预扣；返回值已含Retained，不包含A根/R/C桥接。
// 对象目录/模型变化的工作区由真实ChangeSet及C候选对象镜像另计。
func TerrainPlanWorkspaceBytes(p *editdoc.TerrainPlan, waterTypeCount uint32) (uint64, error) {
	_, peak, e := terrainPlanWorkspace(p, waterTypeCount)
	return peak, e
}

func terrainPlanWorkspace(p *editdoc.TerrainPlan, waterTypeCount uint32) (uint64, uint64, error) {
	if p == nil || p.AfterSurface() == nil || !p.AfterSurface().Scheduled() {
		return 0, 0, ErrInvalidInput
	}
	if e := validateTerrainConsumerSeals(p); e != nil {
		return 0, 0, e
	}
	i := p.Info()
	if waterTypeCount > 1 {
		return 0, 0, ErrUnsupported
	}
	if info, ok, e := readTerrainPlanWaterState(p); e != nil {
		return 0, 0, e
	} else if ok {
		waterTypeCount = 0
		if info.after {
			waterTypeCount = 1
		}
	}
	var kept, work terrainByteBudget
	if marker, ok := p.MarkerTraceInfo(); ok {
		area := uint64(marker.GridWidth) * uint64(marker.GridHeight)
		if marker.GridWidth == 0 || marker.GridHeight == 0 || marker.RowStrideBytes != marker.GridWidth || marker.RawUniqueUpper > area || marker.CombinedSeamUpper > area || marker.TextureChunkUpper > uint64(p.AfterSurface().ScheduleInfo().PhysicalCount) {
			return 0, 0, fmt.Errorf("%w：marker纯值工作上界不符", ErrConflict)
		}
		// 每项按真实map计：map[int]byte/bool每8槽一组136B，扩容后装载率不低于7/16，约39B/项。
		// raw只进runtime；seam进affected（容量提示已封顶于area）与combined两张表；各留约1.6倍余量。
		work.add(marker.RawUniqueUpper, 64)
		work.add(marker.CombinedSeamUpper, 128)
		work.add(marker.TextureChunkUpper, 4096)
		kept.add(marker.TextureChunkUpper, 2048)
	}
	palette := uint64(p.AfterSurface().RuntimeGroundCount())
	kept.add(1, uint64(unsafe.Sizeof(terrainMaterialData{})))
	kept.add(palette, 2*(4+4+uint64(unsafe.Sizeof(GroundTexture{}))))
	if i.EventKind == editdoc.TerrainEventMaintenance {
		kept.add(uint64(i.AfterSchedule.PhysicalCount), 2)
		work.add(uint64(i.AfterSchedule.PhysicalCount), uint64(unsafe.Sizeof(cliff.ChunkSchedule{})))
	}
	// E已含净点128B转换目录及规范getter；B额外并存副本仍另计，排C已持那一份。
	work.add(i.ExportBytes, 3)
	work.add(4096, 1)
	activation, e := waterActivationBytes(p, waterTypeCount)
	if e != nil {
		return 0, 0, e
	}
	kept.add(activation, 1)
	work.add(activation, 1)
	renderWork := p.BudgetRenderWork()
	if renderWork.GroundChunks > uint64(i.AfterSchedule.PhysicalCount) || renderWork.WaterChunks > uint64(i.AfterSchedule.PhysicalCount) {
		return 0, 0, ErrConflict
	}
	// 同一Plan最终集合封口：cache重入无Touched仍构造，clean则没有正文转换。
	// 一块为4x4 cell；每cell最多四种角材质，实际group最坏每record独立。
	perGround := uint64(16*4) * (4*uint64(unsafe.Sizeof(rendering.Vertex{})) + 6*4 + uint64(unsafe.Sizeof(terrainGroup{})))
	perGround += 16*(4*uint64(unsafe.Sizeof(rendering.Vertex{}))+6*4) + uint64(unsafe.Sizeof(terrainChunk{}))
	kept.add(renderWork.GroundChunks, perGround*2)
	work.add(renderWork.GroundChunks, 16*4*uint64(unsafe.Sizeof(groundRecord{}))*2+2048)
	kept.add(renderWork.SurfaceExportBytes, 2)
	kept.add(renderWork.BlightExportBytes, 2)
	work.add(renderWork.SurfaceExportBytes, 8)
	work.add(renderWork.BlightExportBytes, 5)
	work.add(renderWork.RetireReferenceCount, 4*uint64(unsafe.Sizeof(rendering.SceneResourceRef{})))
	if waterTypeCount != 0 && renderWork.WaterChunks != 0 {
		var water terrainByteBudget
		water.add(1, uint64(unsafe.Sizeof(waterChunk{})))
		water.add(uint64(waterTypeCount), uint64(unsafe.Sizeof(waterGeometry{}))+16*(4*(uint64(unsafe.Sizeof(rendering.Vertex{}))+4)+6*4))
		if water.err != nil {
			return 0, 0, water.err
		}
		kept.add(renderWork.WaterChunks, water.bytes)
		kept.add(renderWork.WaterChunks, water.bytes)
		work.add(renderWork.WaterChunks, water.bytes)
		work.add(renderWork.WaterChunks, water.bytes)
		work.add(renderWork.WaterChunks, uint64(waterTypeCount)*4*uint64(unsafe.Sizeof(rendering.SceneResourceRef{})))
	}
	work.add(renderWork.GroundChunks, 2048)
	work.add(renderWork.WaterChunks, 2048)
	if kept.err != nil {
		return 0, 0, kept.err
	}
	if work.err != nil {
		return 0, 0, work.err
	}
	retained := kept.bytes
	kept.add(work.bytes, 1)
	return retained, kept.bytes, kept.check("B计划新增工作区")
}

// 此摘要只封已接纳前缀，不提供可写驻留表、几何全文或新的诊断端点。
type TerrainScopeStatus struct {
	DesiredScopeKey, AcceptedScopeKey                       AssetKey
	AuthorKey, PaletteKey, MaterialUniverseKey              AssetKey
	ScheduleKey, DerivedKey, PendingKey, CoverageKey        AssetKey
	Order, RequiredAuthorOrder, VisibleExecutedThroughOrder uint64
	Tick                                                    uint32
	ResidentCount, PendingCount                             uint32
	ScopePending                                            bool
}

func scheduleCamera(view ViewState, epoch uint64) (cliff.ScheduleCamera, error) {
	var out cliff.ScheduleCamera
	if epoch == 0 || view.Width == 0 || view.Height == 0 || !view.NativeCamera.Present {
		return out, fmt.Errorf("%w：调度必须来自实际SetView的相机/视口", ErrInvalidInput)
	}
	out.ProfileKey = cliff.Key(sha256.Sum256([]byte("v3/view-projection-scope/1\x00")))
	out.ViewRevision, out.CameraRevision, out.ViewEpoch = view.Revision, view.Revision, epoch
	out.Width, out.Height = view.Width, view.Height
	out.View, out.Projection = view.View, view.Projection
	out.Eye, out.Target, out.Direction = view.NativeCamera.Eye, view.NativeCamera.Target, view.NativeCamera.Direction
	m := multiply(view.Projection, view.View)
	inv, ok := inverseWaterMatrix(m)
	if !ok {
		return out, fmt.Errorf("%w：地形调度相机不可逆", ErrInvalidInput)
	}
	var b bytes.Buffer
	b.WriteString("v3/schedule-camera/1\x00")
	b.Write(out.ProfileKey[:])
	for _, n := range []uint64{out.ViewRevision, out.ViewEpoch, out.CameraRevision, uint64(out.Width), uint64(out.Height)} {
		_ = binary.Write(&b, binary.LittleEndian, n)
	}
	for _, matrix := range [][16]float32{out.View, out.Projection} {
		for _, n := range matrix {
			if !finite(n) {
				return out, ErrInvalidInput
			}
			waterFloat(&b, n)
		}
	}
	for _, v := range [][3]float32{out.Eye, out.Target, out.Direction} {
		for _, n := range v {
			if !finite(n) {
				return out, ErrInvalidInput
			}
			waterFloat(&b, n)
		}
	}
	lo, hi := [2]float32{float32(math.Inf(1)), float32(math.Inf(1))}, [2]float32{float32(math.Inf(-1)), float32(math.Inf(-1))}
	for i := 0; i < 8; i++ {
		clip := [4]float64{-1, -1, 0, 1}
		if i&1 != 0 {
			clip[0] = 1
		}
		if i&2 != 0 {
			clip[1] = 1
		}
		if i&4 != 0 {
			clip[2] = 1
		}
		var p [4]float64
		for row := 0; row < 4; row++ {
			for col := 0; col < 4; col++ {
				p[row] += inv[col*4+row] * clip[col]
			}
		}
		if p[3] == 0 {
			return out, fmt.Errorf("%w：地形调度远角非有限", ErrInvalidInput)
		}
		xyz := [3]float32{float32(p[0] / p[3]), float32(p[2] / p[3]), float32(p[1] / p[3])}
		for _, n := range xyz {
			if !finite(n) {
				return out, ErrInvalidInput
			}
			waterFloat(&b, n)
		}
		for a := 0; a < 2; a++ {
			lo[a] = min(lo[a], xyz[a])
			hi[a] = max(hi[a], xyz[a])
		}
	}
	out.Rect = [4]float32{lo[0], lo[1], hi[0], hi[1]}
	for i := 0; i < 6; i++ {
		var q [4]float32
		for c := 0; c < 4; c++ {
			switch i {
			case 0:
				q[c] = -(m[c*4+3] + m[c*4])
			case 1:
				q[c] = m[c*4] - m[c*4+3]
			case 2:
				q[c] = -(m[c*4+3] + m[c*4+1])
			case 3:
				q[c] = m[c*4+1] - m[c*4+3]
			case 4:
				q[c] = -m[c*4+2]
			case 5:
				q[c] = m[c*4+2] - m[c*4+3]
			}
		}
		out.Planes[i] = [4]float32{q[0], q[2], q[1], q[3]}
		for a, n := range out.Planes[i] {
			if !finite(n) {
				return out, ErrInvalidInput
			}
			waterFloat(&b, n)
			if a < 3 && math.Signbit(float64(n)) {
				out.CornerSelection[i][a] = 1
			}
		}
	}
	for _, n := range out.Rect {
		waterFloat(&b, n)
	}
	for _, v := range out.CornerSelection {
		b.Write(v[:])
	}
	out.SourceKey = cliff.Key(sha256.Sum256(b.Bytes()))
	return out, nil
}

func schedulePolicy(bootstrap cliff.Key) cliff.SchedulePolicy {
	var b bytes.Buffer
	b.WriteString("v3/terrain-editor-policy/1\x00")
	b.Write(bootstrap[:])
	b.Write([]byte{1, 1})
	return cliff.SchedulePolicy{Key: cliff.Key(sha256.Sum256(b.Bytes())), BootstrapKey: bootstrap, EditorPathingEnabled: true, EvictInactiveEnabled: true}
}

func (r *Renderer) desiredTerrainScope(view ViewState, epoch uint64) (cliff.ScheduleCamera, cliff.Key, error) {
	if r.scene == nil || r.scene.terrainMaterials == nil {
		return cliff.ScheduleCamera{}, cliff.Key{}, nil
	}
	c, e := scheduleCamera(view, epoch)
	if e != nil {
		return cliff.ScheduleCamera{}, cliff.Key{}, e
	}
	scope, e := cliff.ScheduleScopeKey(c, schedulePolicy(r.scene.terrainMaterials.summary.BootstrapKey))
	return c, scope, e
}

// 只由owner冻结机会；Order/Tick由唯一Document worker开始时取真实前驱并分配。
func (r *Renderer) FreezeTerrainSchedule() (cliff.ScheduleRequest, error) {
	var out cliff.ScheduleRequest
	if e := r.ownerReady(); e != nil {
		return out, e
	}
	if r.scene == nil {
		return out, ErrNotOpen
	}
	if r.scene.terrainMaterials == nil {
		return out, ErrUnsupported
	}
	if r.terrainCycle == math.MaxUint64 {
		return out, ErrConflict
	}
	r.terrainCycle++
	out = cliff.ScheduleRequest{CycleSerial: r.terrainCycle, Camera: r.terrainCamera, Policy: schedulePolicy(r.scene.terrainMaterials.summary.BootstrapKey)}
	return out, nil
}

func (r *Renderer) terrainScopeStatus() TerrainScopeStatus {
	if r.scene == nil || r.scene.terrainMaterials == nil {
		return TerrainScopeStatus{}
	}
	s := r.scene.terrainMaterials.summary
	b := r.scene.terrainBoundary
	return TerrainScopeStatus{DesiredScopeKey: AssetKey(r.terrainDesired), AcceptedScopeKey: AssetKey(s.ScopeKey), AuthorKey: b.author, PaletteKey: b.palette, MaterialUniverseKey: b.universe, ScheduleKey: AssetKey(s.Key), DerivedKey: AssetKey(s.DerivedKey), PendingKey: AssetKey(s.PendingKey), CoverageKey: AssetKey(s.CoverageKey), Order: b.order, RequiredAuthorOrder: s.RequiredAuthorOrder, VisibleExecutedThroughOrder: s.VisibleExecutedThroughOrder, Tick: s.Tick, ResidentCount: s.ResidentCount, PendingCount: s.PendingCount, ScopePending: s.ScopeKey == (cliff.Key{}) || s.ScopeKey != r.terrainDesired || s.VisibleExecutedThroughOrder < s.RequiredAuthorOrder || s.CoverageKey == (cliff.Key{})}
}

func (r *Renderer) TerrainScopeReady() bool { return !r.terrainScopeStatus().ScopePending }

func (r *Renderer) terrainResident(index int) bool {
	if r.scene.terrainMaterials == nil {
		return true
	}
	// 常驻小位表由成功Apply候选一次发布，不在帧中复制A调度正文。
	return index >= 0 && index < len(r.scene.terrainMaterials.resident) && r.scene.terrainMaterials.resident[index]
}

func writeTerrainBoundary(b *bytes.Buffer, v terrainBoundary) {
	if v.mode < 2 {
		return
	}
	b.WriteString("terrain-boundary/2\x00")
	for _, k := range []AssetKey{v.author, v.palette, v.universe, v.schedule, v.derived, v.pending, v.scope, v.bootstrap, v.coverage} {
		b.Write(k[:])
	}
	for _, n := range []uint64{v.required, v.visible} {
		_ = binary.Write(b, binary.LittleEndian, n)
	}
}

func terrainBoundaryFromState(s *cliff.State, universe cliff.Key) terrainBoundary {
	q := s.ScheduleInfo()
	return terrainBoundary{mode: 2, order: q.Order, author: AssetKey(s.AuthorKey()), palette: AssetKey(s.PaletteKey()), universe: AssetKey(universe), schedule: AssetKey(q.Key), derived: AssetKey(q.DerivedKey), pending: AssetKey(q.PendingKey), scope: AssetKey(q.ScopeKey), bootstrap: AssetKey(q.BootstrapKey), coverage: AssetKey(q.CoverageKey), required: q.RequiredAuthorOrder, visible: q.VisibleExecutedThroughOrder}
}

func scheduledIDs(m map[int]bool, cache []bool) []cliff.ChunkID {
	out := make([]cliff.ChunkID, 0, len(m))
	for i := range m {
		if i >= 0 && i < len(cache) && cache[i] {
			out = append(out, cliff.ChunkID(i))
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

func terrainChunkRefs(c terrainChunk) []rendering.SceneResourceRef {
	out := make([]rendering.SceneResourceRef, 0, len(c.groups)+1)
	for _, g := range c.groups {
		if g.geometry.Valid() {
			out = append(out, g.geometry)
		}
	}
	if c.shadeGeometry.Valid() {
		out = append(out, c.shadeGeometry)
	}
	return out
}

func (r *Renderer) applyScheduledTerrain(delta ChangeSet) (err error) {
	s := r.scene
	quote, e := r.QuoteTerrainApply(delta)
	if e != nil {
		return e
	}
	owned, e := r.terrainOwnedBytes()
	if e != nil {
		return e
	}
	// 与外层C同owner连续窗口一致；在本函数第一处getter/map分配之前预扣。
	var lower terrainByteBudget
	lower.add(quote.PeakBytes, 1)
	lower.add(delta.TerrainPlan.Info().RetainedBytes, 1)
	lower.add(delta.TerrainPlan.Info().ExportBytes, 1)
	lower.add(max(delta.TerrainPlan.BudgetBeforeCosts().DocumentOwnedBytes, delta.TerrainPlan.BudgetAfterCosts().DocumentOwnedBytes), 1)
	lower.add(max(delta.TerrainPlan.BudgetBeforeCosts().NativeOwnedBytes, delta.TerrainPlan.BudgetAfterCosts().NativeOwnedBytes), 1)
	if lower.err != nil {
		return lower.err
	}
	if e = r.checkTerrainOwnerBudget(owned, lower.bytes); e != nil {
		return e
	}
	afterNative, e := nativeAfterChange(delta, s.terrain.native)
	if e != nil {
		return e
	}
	if e = validateNativeNet(delta.Terrain, s.terrain.native, afterNative); e != nil {
		return e
	}
	if e = validateCliffPrefixPlan(delta.TerrainPlan, s.terrain.state, s.terrain.cliffResources); e != nil {
		return e
	}
	if e = validateTerrainBatch(delta.TerrainPlan, s.terrain.state, s.blight.source.State, s.terrain.native, s.terrain.cliffResources); e != nil {
		return e
	}
	if created, e := planWaterCreated(delta.TerrainPlan, s.water != nil); e != nil {
		return e
	} else if created != quote.AfterWaterCreated {
		return fmt.Errorf("%w：水候选与完整ensure消费不同", ErrConflict)
	}
	boundary, e := validateTerrainEvent(delta, s.docID, s.revision, s.terrainBoundary)
	if e != nil {
		return e
	}
	if e = s.terrain.validateDirty(delta.Dirty); e != nil {
		return e
	}
	specialProof, e := validateSpecialTerrainPlan(delta.TerrainPlan, s.terrain.state, s.terrain.cliffResources)
	if e != nil {
		return e
	}
	_, compositeAuthor := delta.TerrainPlan.CompositeInfo()
	// 私有组合seal已逐位校真来源；借旧局部patch入口接纳其C0/ramp域，不改写旧Kind/Ramp标量。
	// 受信水/崖水尾作者与宿主桥同样不封byte4：原崖尾清无效ramp、深浅水平整均可清ramp位。
	waterAuthor := waterPlanAllowsWrite(delta.TerrainPlan)
	points, e := s.terrain.planPatchWithSpecial(delta.Terrain, specialProof, true, delta.TerrainPlan.Info().Ramp || compositeAuthor || waterAuthor, waterAuthor)
	if e != nil {
		return e
	}
	surface, cost, e := s.terrain.planDerived(delta, points.points)
	if e != nil {
		return e
	}
	blightMath, e := planBlightUpdate(s, delta, points.points, surface, cost, afterNative)
	if e != nil {
		return e
	}
	materials, e := s.terrainMaterials.plan(delta, surface.Next)
	if e != nil {
		return e
	}
	joint, e := jointTerrainInstanceBytes(cost, blightMath.Cost)
	if e != nil {
		return e
	}
	own := materials.candidateBytes(len(materials.state.GroundIDs), delta.TerrainPlan.Info().EventKind == editdoc.TerrainEventMaintenance) + uint64(len(s.terrain.source.Points))*7
	if own > cliff.InstanceBudgetBytes || joint > cliff.InstanceBudgetBytes-own {
		return fmt.Errorf("%w：材质表与同体派生联合实例预算", ErrUnsupported)
	}
	sp := delta.TerrainPlan.SchedulePatch()
	if sp.After != delta.TerrainPlan.Info().AfterSchedule || sp.Before != delta.TerrainPlan.Info().BeforeSchedule || sp.Next != surface.Next {
		return fmt.Errorf("%w：实际调度动作并非同体Plan", ErrConflict)
	}
	nextTerrain := *s.terrain
	nextTerrain.state = surface.Next
	nextTerrain.native = afterNative
	nextTerrain.catalog = s.terrain.afterCliffCatalog(delta.TerrainPlan)
	nextTerrain.waterPreview = quote.AfterWaterCreated
	nextTerrain.stamp = surface.Next.Info().GroundStamp
	materials.installPalette(&nextTerrain)
	objects, e := planObjects(delta, s.objects, s.slots, s.models)
	if e != nil {
		return e
	}
	events, e := planObjectEvents(delta, s.objects, objects)
	if e != nil {
		return e
	}
	if e = prepareObjectShades(events, &nextTerrain, s.shade); e != nil {
		return e
	}
	tokens := s.modelTokens
	if len(events) != 0 {
		tokens, e = s.stageModelInstances(events)
		if e != nil {
			return e
		}
	}
	shadow, e := s.shade.planFixed(s.terrain, events)
	if e != nil {
		return e
	}
	if e = shadow.planTerrainMarker(s.shade, s.terrain, delta.TerrainPlan); e != nil {
		return e
	}
	if e = shadow.planSaved(s.shade, delta.SavedShadow, s.terrain.columns); e != nil {
		return e
	}
	groundSet, cliffSet, blightSet := map[int]bool{}, map[int]bool{}, map[int]bool{}
	for _, i := range append(append([]cliff.ChunkID(nil), sp.Rebuilt...), sp.CacheCreated...) {
		groundSet[int(i)] = true
		cliffSet[int(i)] = true
		blightSet[int(i)] = true
	}
	if delta.TerrainPlan.Info().EventKind == editdoc.TerrainEventMaintenance {
		for _, cell := range surface.ChangedSurfaceCells {
			x, y := int(cell)%int(s.terrain.source.Width-1), int(cell)/int(s.terrain.source.Width-1)
			groundSet[y/4*s.terrain.columns+x/4] = true
		}
		for _, id := range surface.Touched {
			cliffSet[int(id)] = true
		}
		for _, id := range blightChangedIDs(blightMath) {
			blightSet[int(id)] = true
		}
		for _, id := range sp.BlightChunks {
			blightSet[int(id)] = true
		}
	}
	for _, a := range sp.Actions {
		if a.Kind == cliff.ScheduleMaterial || a.Kind == cliff.ScheduleHeight {
			groundSet[int(a.Chunk)] = true
		}
	}
	var refs []rendering.SceneResourceRef
	defer func() {
		if err != nil {
			err = errors.Join(err, r.retire(refs))
		}
	}()
	chunks := make(map[int]terrainChunk)
	var retired []rendering.SceneResourceRef
	for _, id := range scheduledIDs(groundSet, materials.cache) {
		i := int(id)
		c := nextTerrain.buildDerivedChunk(i, surface.Next)
		if e = r.registerChunk(i, &c, &refs, s.shade.source.ShadowEnabled); e != nil {
			return e
		}
		chunks[i] = c
		retired = append(retired, terrainChunkRefs(s.chunks[i])...)
	}
	cp, e := r.prepareCliffChunks(s.cliffs, surface.Next, scheduledIDs(cliffSet, materials.cache), cost, &refs, s.shade.source.ShadowEnabled)
	if e != nil {
		return e
	}
	cp.stats.NativeVisits = uint64(len(surface.NativeVisits))
	cp.stats.ReverseVisits = uint64(len(surface.ReverseVisits))
	cp.stats.CopiedBytes = surface.CopiedBytes
	bp, e := r.prepareBlightChunks(s.blight, blightMath.Next, scheduledIDs(blightSet, materials.cache), cost, blightMath.Cost, &refs)
	if e != nil {
		return e
	}
	candidateScene := *s
	candidateScene.terrain = &nextTerrain
	candidateScene.terrainMaterials = materials
	waterNext := s.water
	if waterNext == nil && quote.AfterWaterCreated {
		waterNext, e = s.waterResources.activate(&candidateScene)
		if e != nil {
			return e
		}
	}
	var wp *waterPatch
	if waterNext != nil {
		candidateScene.water = waterNext
		wp, e = waterNext.planScheduled(r, &candidateScene, points.points, sp, materials.cache, &refs, cost, blightMath.Cost)
		if e != nil {
			return e
		}
	}
	for _, id := range sp.CacheRetired {
		i := int(id)
		if i < 0 || i >= len(materials.cache) {
			return ErrConflict
		}
		if materials.cache[i] {
			continue
		}
		if _, ok := chunks[i]; !ok {
			retired = append(retired, terrainChunkRefs(s.chunks[i])...)
			chunks[i] = terrainChunk{}
		}
		if old := s.cliffs.chunks[i]; old != nil {
			for _, g := range old.geometries {
				cp.retire = append(cp.retire, g.ref)
				cp.stats.GeometryRetired++
			}
			cp.chunks[i] = nil
		}
		if s.blight != nil && s.blight.chunks[i] != nil {
			old := s.blight.chunks[i]
			if old.geometry.Valid() {
				bp.retire = append(bp.retire, old.geometry)
				bp.stats.GeometryRetired++
			}
			bp.chunks[i] = nil
		}
	}
	groundImages, e := r.planGroundImages(s, surface.Next, groundImageDirty(s.terrain, surface, delta.Terrain), &refs, newGroundWater(waterNext, &nextTerrain, points.points), delta)
	if e != nil {
		return e
	}
	createdGeometry := len(refs)
	if e = shadow.stageTextures(r, &refs); e != nil {
		return e
	}
	for _, c := range chunks {
		for _, g := range c.groups {
			key := g.texture
			if e = shadow.stageBinding(r, [4]AssetKey{key, key, key, key}, r.target.pipelines[pipelineKey{terrain: true, blend: g.blend}], &refs); e != nil {
				return e
			}
		}
	}
	if bp != nil && bp.next.Cost().QuadCount > 0 {
		key := s.blight.source.Texture.Texture
		if e = shadow.stageBinding(r, [4]AssetKey{key, key, key, key}, r.target.blightPipeline, &refs); e != nil {
			return e
		}
	}
	// 全部候选已成功；接下来只发布只读目录，不执行可能失败的资源操作。
	for i, c := range chunks {
		s.chunks[i] = c
	}
	retired = append(retired, cp.retire...)
	cp.commit(s.cliffs)
	if bp != nil {
		retired = append(retired, bp.retire...)
		bp.commit(s.blight)
	}
	if wp != nil {
		retired = append(retired, wp.retire...)
		wp.commit(waterNext)
	}
	s.water = waterNext
	retired = append(retired, s.groundImages.commit(groundImages)...)
	retiredGeometry := len(retired)
	retired = append(retired, shadow.commit(r)...)
	for i, p := range points.points {
		if s.terrain.native == nil {
			s.terrain.source.Points[i] = p
		}
	}
	s.terrain.source.GroundTiles = nextTerrain.source.GroundTiles
	s.terrain.ground = nextTerrain.ground
	s.terrain.state = surface.Next
	s.terrain.native = afterNative
	s.terrain.catalog = nextTerrain.catalog
	s.terrain.waterPreview = quote.AfterWaterCreated
	s.terrain.stamp = surface.Next.Info().GroundStamp
	s.terrainMaterials = materials
	s.terrainBoundary = boundary
	s.revision = delta.Revision
	s.publishObjectEvents(events)
	r.modelSnapshots.discard(events)
	s.modelTokens = tokens
	r.pendingRetire = append(r.pendingRetire, retired...)
	r.mu.Lock()
	r.status.AppliedRevision = s.revision
	if r.status.LastError != nil && !r.status.LastError.RecoverRequired {
		r.status.LastError = nil
	}
	r.status.TerrainScope = r.terrainScopeStatus()
	r.status.CliffUpdate = cp.stats
	r.status.ShadowUpdate = shadow.stats
	r.status.GroundImages = s.groundImages.statistics()
	r.status.Stats.Objects = uint64(len(s.objects))
	r.status.Stats.ChangedChunks = uint64(len(chunks))
	r.status.Stats.GeometryCreated += uint64(createdGeometry)
	r.status.Stats.GeometryRetired += uint64(retiredGeometry)
	r.status.Stats.TextureAssets = uint64(len(s.textures))
	if bp != nil {
		r.status.BlightUpdate = bp.stats
	}
	r.expireCapturesLocked()
	r.mu.Unlock()
	return nil
}
