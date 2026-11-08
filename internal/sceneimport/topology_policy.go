package sceneimport

import (
	"fmt"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/w3e"
	"terrainstudiokaijuv3/internal/war3/water"
)

// 纯政策只消费A同体Plan和调用期View；不在Document/Process锁内查资源或规划宿主BVH。
func (m *CapabilityManifest) checkTerrainPlan(in editdoc.TerrainIntent, legacy ...bool) error {
	if in.Terrain != nil && in.Terrain.Info().Kind == editdoc.TerrainPlanComposite {
		return m.checkCompositeTerrainPlan(in)
	}
	legacyHeight := len(legacy) == 1 && legacy[0]
	fail := func(text string) error { return fmt.Errorf("%w：%s", editdoc.ErrUnsupported, text) }
	p := in.Terrain
	if p == nil || m.topologyCatalog == nil || !m.blightReady {
		return fail("完整层级作者目录/荒芜真实准备未安装")
	}
	i := p.Info()
	v, e := in.View.Info()
	if e != nil {
		return e
	}
	catalogReady := i.CatalogKey == m.topologyCatalog.Info().Key
	if current := p.BeforeCatalog(); current != nil && current.Info().Key == i.CatalogKey && current.Info().UniverseKey != (cliff.Key{}) && current.Info().UniverseKey == m.topologyCatalog.Info().UniverseKey {
		catalogReady = true
	}
	if v.DocID != m.docID || v.Width != m.width || v.Height != m.height || v.BaseRevision != i.BaseRevision || i.DocID != m.docID || !catalogReady || p.AfterSurface() == nil || p.AfterBlight() == nil {
		return fail("同体Plan/View/目录身份不符")
	}
	if e = render.CheckTerrainPlanBudget(p); e != nil {
		return e
	}
	if m.specialRequired && !m.specialReady {
		return fail("完整special消费者未准备")
	}
	specialProof := false
	if transition := p.SpecialTransition(); transition != nil {
		t := transition.Info()
		a, b := p.BeforeCatalog(), p.AfterCatalog()
		if !m.specialReady || m.specialUniverseKey == (cliff.Key{}) || t.UniverseKey != m.specialUniverseKey || a == nil || b == nil || t.DocID != i.DocID || t.CommandID != i.CommandID || t.BaseRevision != i.BaseRevision || t.Revision != i.Revision || t.BeforeOrder != i.BeforeOrder || t.AfterOrder != i.AfterOrder || t.BeforeCatalogKey != a.Info().Key || t.AfterCatalogKey != b.Info().Key || p.NativeBefore() == nil || p.NativeAfter() == nil || t.BeforeNativeKey != p.NativeBefore().Info().Key || t.AfterNativeKey != p.NativeAfter().Info().Key {
			return fail("special唯一同体transition的目录/Native/事件身份不符")
		}
		specialProof = true
	}
	specialAuthor := i.Kind == editdoc.TerrainPlanSpecial || i.History && i.HistorySource == editdoc.TerrainHistorySpecial
	if specialAuthor && !specialProof {
		return fail("special作者没有不可伪造transition")
	}
	ramp := i.Kind == editdoc.TerrainPlanRamp || i.Ramp
	// 作者「修改地形设置」与纹理自动追加后，可寻址上界取本Plan的完整After表，而非开图冷表长度。
	groundCount := m.groundCount
	if ids := p.PaletteDelta().AfterGroundIDs; ids != nil {
		groundCount = min(16, len(ids))
	}
	wi, hasWater := p.WaterInfo()
	waterAuthor := hasWater && wi.CatalogKey != ([32]byte{}) && (wi.Origin == editdoc.TerrainWaterOriginDeepShallow || wi.Origin == editdoc.TerrainWaterOriginCliffTail)
	if waterAuthor && (!m.waterHeightReady || !m.waterReady || m.waterCatalog != wi.CatalogKey) {
		return fail("原水作者/完整cliff水尾的同源普通水、岸浪消费者未准备")
	}
	if i.Kind == editdoc.TerrainPlanWater && !waterAuthor {
		return fail("深浅水计划缺少真实水作者来源")
	}
	heightMaterialHistory := i.History && i.HistorySource == editdoc.TerrainHistoryHeightMaterial
	if heightMaterialHistory && ramp {
		return fail("高度/材质历史不能携带Ramp作者来源")
	}
	// scheduled历史用Topology计划维护派生；准入仍核文档封存的原作者来源及真实7B。
	cliffAuthor := i.Kind == editdoc.TerrainPlanTopology && !heightMaterialHistory && !specialAuthor
	if ramp && (m.materials == nil || !m.waterReady || i.MaterialUniverseKey != cliff.Key(m.materials.Info().Key)) {
		return fail("完整Ramp材质/普通水消费者未准备或不同源")
	}
	seen := map[[2]int]bool{}
	// 作者崖表整表改写（cliff包编出的不可伪造过渡）只重映射raw[6]高4位崖型，低4位层级仍按普通门。
	cliffRemap := p.CliffPaletteDelta().Transition.Rewrite()
	for _, point := range in.Points {
		xy := [2]int{point.X, point.Y}
		if point.X < 0 || point.Y < 0 || point.X >= m.width || point.Y >= m.height || seen[xy] {
			return fail("净证越界或重复")
		}
		seen[xy] = true
		a, b, e := in.View.Point(point.X, point.Y)
		if e != nil {
			return e
		}
		if a != point.Before || b != point.After {
			return fail("净证与真实View不符")
		}
		blocked := byte(0xd0)
		if ramp {
			blocked = 0x40
		}
		if waterAuthor {
			blocked = 0
		}
		changedBlocked := (a[4] ^ b[4]) & blocked
		if specialProof && p.SpecialTransition().AllowsRampChange(cliff.PointChange{Index: cliff.PointID(point.Y*m.width + point.X), Before: a, After: b}) {
			changedBlocked &^= 0x10
		}
		if (a[1]^b[1])&0xc0 != 0 || (a[3]^b[3])&0xc0 != 0 || !waterAuthor && (a[2] != b[2] || a[3] != b[3]) || changedBlocked != 0 {
			return fail("尚未支持的作者位")
		}
		if (i.Kind != editdoc.TerrainPlanTopology || heightMaterialHistory) && !specialAuthor && !ramp && !waterAuthor && ((a[5]^b[5])&0xe0 != 0 || a[6] != b[6] && !(cliffRemap && (a[6]^b[6])&15 == 0)) {
			return fail("普通计划不能伪装层级作者位")
		}
		if !ramp && !waterAuthor && (a[4]^b[4])&15 != 0 && int(b[4]&15) >= groundCount {
			return fail("作者纹理不在原表")
		}
	}
	var view terrainQualificationView = in.View
	// 同步政策返回前先等待全部工作段结束，借读的前后根只在此期间使用。
	if before, after := in.View.NativeBefore(), in.View.NativeAfter(); before != nil && after != nil {
		view = terrainPrefixRead{info: v, before: before, after: after, hasWater: hasWater,
			beforeCreated: wi.BeforeCreated, afterCreated: wi.AfterCreated}
	}
	cellWidth := m.width - 1
	checkCell := func(id cliff.CellID) error {
		index := int(id)
		if index >= len(m.heightAllowed) || index >= len(m.heightReasons) {
			return fail("完整静态消费者域未准备")
		}
		if ramp {
			if index >= len(m.rampAllowed) || !m.rampAllowed[index] {
				return fail("Ramp静态消费者未闭")
			}
		} else if !m.heightAllowed[index] {
			return fail("静态消费者未闭：" + m.heightReasons[index])
		}
		x, y := index%cellWidth, index/cellWidth
		var shoreWet [2]bool
		for _, xy := range [4][2]int{{x, y}, {x + 1, y}, {x, y + 1}, {x + 1, y + 1}} {
			a, b, e := view.Project(xy[0], xy[1], [7]byte{0, 0, 0, 0, 0x70, 0, 0})
			if e != nil {
				return e
			}
			shoreWet[0] = shoreWet[0] || a[4]&w3e.WaterFlag != 0
			shoreWet[1] = shoreWet[1] || b[4]&w3e.WaterFlag != 0
			if (a[4]|b[4])&w3e.WaterFlag != 0 && (legacyHeight || !m.waterHeightReady || !ramp && cliffAuthor && !waterAuthor) {
				return fail("水/岸浪消费者未准备或缺少完整cliff水尾来源")
			}
			if !ramp && cliffAuthor && !waterAuthor && (a[4]|b[4])&w3e.RampFlag != 0 {
				return fail("本批只开放无ramp干陆层级作者")
			}
			// 荒芜格高度：调度维护按高度dirty重建荒芜独立几何（ScheduleHeight→BlightChunks），材质与寻路不随高度变化，不再拒绝。
		}
		return m.checkShoreSelection(view, x, y, shoreWet, p)
	}
	// 只由调用线程去重和收集；三路资格各自保持原遍历顺序和范围门。
	cellCount := uint64(cellWidth) * uint64(m.height-1)
	checkedCells := make([]uint64, (cellCount+63)/64)
	batch := terrainCellBatch{check: checkCell}
	collectCell := func(id cliff.CellID) error {
		if uint64(id) >= cellCount {
			return fail("完整资格cell越界")
		}
		word, bit := id/64, uint64(1)<<uint(id%64)
		if checkedCells[word]&bit != 0 {
			return nil
		}
		checkedCells[word] |= bit
		return batch.add(id)
	}
	if e = batch.finish(p.QualificationCells(collectCell)); e != nil {
		return e
	}
	if e = batch.finish(p.QualificationPoints(func(id cliff.PointID) error {
		if uint64(id) >= uint64(m.width)*uint64(m.height) {
			return fail("完整资格point越界")
		}
		x, y := int(id)%m.width, int(id)/m.width
		for cy := max(0, y-1); cy <= min(m.height-2, y); cy++ {
			for cx := max(0, x-1); cx <= min(m.width-2, x); cx++ {
				if e := collectCell(cliff.CellID(cy*cellWidth + cx)); e != nil {
					return e
				}
			}
		}
		return nil
	})); e != nil {
		return e
	}
	cw, ch := (m.width-2)/4+1, (m.height-2)/4+1
	return batch.finish(p.QualificationChunks(func(id cliff.ChunkID) error {
		if uint64(id) >= uint64(cw)*uint64(ch) {
			return fail("完整资格chunk越界")
		}
		x, y := int(id)%cw, int(id)/cw
		for cy := y * 4; cy <= min(m.height-2, y*4+3); cy++ {
			for cx := x * 4; cx <= min(m.width-2, x*4+3); cx++ {
				if e := collectCell(cliff.CellID(cy*cellWidth + cx)); e != nil {
					return e
				}
			}
		}
		return nil
	}))
}

// 私有只读形状同时兼容原调用期View；新组合仅借真实sealed Native前缀。
type terrainQualificationView interface {
	Info() (editdoc.TerrainPolicyInfo, error)
	Point(x, y int) (before, after [7]byte, err error)
	Project(x, y int, mask [7]byte) (before, after [7]byte, err error)
	NativeBefore() *water.NativePointView
	NativeAfter() *water.NativePointView
}

type terrainPrefixRead struct {
	info                                  editdoc.TerrainPolicyInfo
	before, after                         *water.NativePointView
	hasWater, beforeCreated, afterCreated bool
}

func (r terrainPrefixRead) Info() (editdoc.TerrainPolicyInfo, error) {
	if r.before == nil || r.after == nil {
		return editdoc.TerrainPolicyInfo{}, editdoc.ErrPolicyView
	}
	return r.info, nil
}
func (r terrainPrefixRead) Point(x, y int) (before, after [7]byte, err error) {
	return r.Project(x, y, [7]byte{255, 255, 255, 255, 255, 255, 255})
}
func (r terrainPrefixRead) Project(x, y int, mask [7]byte) (before, after [7]byte, err error) {
	if r.before == nil || r.after == nil || x < 0 || y < 0 || x >= r.info.Width || y >= r.info.Height {
		return before, after, editdoc.ErrPolicyView
	}
	slot := uint32(y*r.info.Width + x)
	before, err = r.before.ProjectAuthor(slot, mask)
	if err != nil {
		return before, after, err
	}
	after, err = r.after.ProjectAuthor(slot, mask)
	return before, after, err
}
func (r terrainPrefixRead) NativeBefore() *water.NativePointView { return r.before }
func (r terrainPrefixRead) NativeAfter() *water.NativePointView  { return r.after }
func (r terrainPrefixRead) waterCreated() (bool, bool, bool) {
	return r.beforeCreated, r.afterCreated, r.hasWater
}

func compositeQualificationSource(source editdoc.TerrainCompositeSource) bool {
	switch source {
	case editdoc.TerrainCompositeCliff, editdoc.TerrainCompositeWaterWrite, editdoc.TerrainCompositeWaterPlateau,
		editdoc.TerrainCompositeWaterCliffFlatten, editdoc.TerrainCompositeRamp, editdoc.TerrainCompositeGround,
		editdoc.TerrainCompositeBlight, editdoc.TerrainCompositeNothing, editdoc.TerrainCompositeUnnothing,
		editdoc.TerrainCompositeHeight, editdoc.TerrainCompositeHistoryReplay:
		return true
	}
	return false
}

func compositeUsesHeightGuard(source editdoc.TerrainCompositeSource) bool {
	return source == editdoc.TerrainCompositeHeight || source == editdoc.TerrainCompositeGround ||
		source == editdoc.TerrainCompositeBlight || source == editdoc.TerrainCompositeNothing || source == editdoc.TerrainCompositeUnnothing
}

func (m *CapabilityManifest) checkCompositeTerrainPlan(in editdoc.TerrainIntent) error {
	root := in.Terrain
	fail := func(s string) error { return fmt.Errorf("%w：%s", editdoc.ErrUnsupported, s) }
	if root == nil || m.topologyCatalog == nil || !m.blightReady {
		return fail("组合完整冷目录/荒芜来源未准备")
	}
	if err := root.ValidateCompositeSeal(); err != nil {
		return err
	}
	if err := root.ValidateMarkerTraceSeal(); err != nil {
		return err
	}
	info, ok := root.CompositeInfo()
	if !ok || root.NativeBefore() == nil || root.NativeAfter() == nil || info.BeforeSurfaceKey == (cliff.Key{}) || root.AfterSurface() == nil || root.AfterBlight() == nil {
		return fail("组合私有来源/完整前缀缺失")
	}
	outerView, err := in.View.Info()
	if err != nil {
		return err
	}
	if outerView.DocID != m.docID || outerView.Width != m.width || outerView.Height != m.height || outerView.BaseRevision != info.BaseRevision ||
		info.DocID != m.docID || in.View.NativeBefore() == nil || in.View.NativeAfter() == nil ||
		in.View.NativeBefore().Info().Key != root.NativeBefore().Info().Key || in.View.NativeAfter().Info().Key != root.NativeAfter().Info().Key {
		return fail("组合真实View/Native/文档基线不同体")
	}
	if err = render.CheckTerrainPlanBudget(root); err != nil {
		return err
	}
	query := root.AfterSurface().NativeTileQueryInfo()
	if query.EditorTerrainMode != 1 || !query.RulesAbsent || query.Representation != cliff.NativeTileQueryKnownUniform00 ||
		query.TargetValue != 0 || query.QueryValue != 0 || query.Width != uint32(m.width-1) || query.Height != uint32(m.height-1) || query.RowStride != query.Width ||
		query.DocID != info.DocID || query.SourceSHA != root.NativeAfter().Info().SourceSHA || query.LayoutKey != root.AfterSurface().Layout().Info().Key ||
		query.StateKey == (cliff.Key{}) || query.Order != info.AfterOrder || query.SourceProfileKey == (cliff.Key{}) ||
		query.TargetRoleKey == (cliff.Key{}) || query.QueryRoleKey == (cliff.Key{}) || query.TargetRoleKey == query.QueryRoleKey || query.ValueBufferBytes != 0 {
		return fail("组合Mode1逻辑双角色缺少真实来源")
	}
	if info.HasWaterBinding && (!m.waterReady || !m.waterHeightReady || m.waterCatalog != info.WaterCatalogKey) {
		return fail("组合完整水/岸浪binding与冷目录不同源")
	}
	if root.StageCount() < 1 || root.StageCount() > 5 || uint32(root.StageCount()) != info.ActualStageCount {
		return editdoc.ErrInvalidEdit
	}
	for index := 0; index < root.StageCount(); index++ {
		stage, e := root.Stage(index)
		if e != nil {
			return e
		}
		s, e := root.CompositeStageInfo(index)
		if e != nil {
			return e
		}
		if stage == nil || !compositeQualificationSource(s.Source) || s.Index != uint32(index) || s.ParentStagesKey != info.StagesKey ||
			s.DocID != info.DocID || s.CommandID != info.CommandID || s.BaseRevision != info.BaseRevision || s.Revision != info.Revision ||
			stage.NativeBefore() == nil || stage.NativeAfter() == nil || s.BeforeNativeKey != stage.NativeBefore().Info().Key || s.AfterNativeKey != stage.NativeAfter().Info().Key {
			return fail("组合实际Stage/Source/parent/Native不同体")
		}
		view := terrainPrefixRead{info: editdoc.TerrainPolicyInfo{DocID: info.DocID, BaseRevision: info.BaseRevision, Width: m.width, Height: m.height},
			before: stage.NativeBefore(), after: stage.NativeAfter(), hasWater: info.HasWaterBinding, beforeCreated: s.BeforeCreated, afterCreated: s.AfterCreated}
		if e = m.checkCompositePrefix(stage, view, s.Source); e != nil {
			return e
		}
	}
	if info.Mode != editdoc.TerrainCompositeForward {
		view := terrainPrefixRead{info: outerView, before: root.NativeBefore(), after: root.NativeAfter(), hasWater: info.HasWaterBinding, beforeCreated: info.BeforeCreated, afterCreated: info.AfterCreated}
		for ordinal := uint32(0); ordinal < info.ReplayProofCount; ordinal++ {
			proof, e := root.CompositeReplayPoint(ordinal)
			if e != nil {
				return e
			}
			if !compositeQualificationSource(proof.SourceKind) || proof.SourceKind == editdoc.TerrainCompositeHistoryReplay ||
				proof.WriteRole < editdoc.TerrainCompositeDirect || proof.WriteRole > editdoc.TerrainCompositeDerivedDisplay || uint64(proof.TargetSlot) >= uint64(m.width)*uint64(m.height) {
				return fail("组合Replay真实来源/角色/目标越界")
			}
			if compositeUsesHeightGuard(proof.SourceKind) && proof.ActualAuthorBits[0]&0x3fff != 0 {
				x, y := int(proof.TargetSlot)%m.width, int(proof.TargetSlot)/m.width
				a, b, e := view.Project(x, y, [7]byte{255, 63})
				if e != nil {
					return e
				}
				if a[0] != b[0] || (a[1]^b[1])&63 != 0 {
					ids := [1]cliff.PointID{cliff.PointID(proof.TargetSlot)}
					read := terrainPolicyRead{m: m, view: view, points: map[[2]int][2][7]byte{}}
					if e = read.heightClosure(ids[:]); e != nil {
						return e
					}
				}
			}
		}
	}
	return nil
}

func (m *CapabilityManifest) checkCompositePrefix(plan *editdoc.TerrainPlan, view terrainPrefixRead, source editdoc.TerrainCompositeSource) error {
	fail := func(s string) error { return fmt.Errorf("%w：%s", editdoc.ErrUnsupported, s) }
	i := plan.Info()
	beforeCatalog, afterCatalog := plan.BeforeCatalog(), plan.AfterCatalog()
	if beforeCatalog == nil || afterCatalog == nil || beforeCatalog.Info().UniverseKey == (cliff.Key{}) || beforeCatalog.Info().UniverseKey != m.topologyCatalog.Info().UniverseKey ||
		afterCatalog.Info().UniverseKey != beforeCatalog.Info().UniverseKey || plan.AfterSurface() == nil || plan.AfterBlight() == nil {
		return fail("组合叶实际目录/消费者来源不同体")
	}
	if m.specialRequired && !m.specialReady {
		return fail("组合完整special消费者未准备")
	}
	if transition := plan.SpecialTransition(); transition != nil {
		t := transition.Info()
		if !m.specialReady || t.UniverseKey != m.specialUniverseKey || t.DocID != i.DocID || t.CommandID != i.CommandID ||
			t.BaseRevision != i.BaseRevision || t.Revision != i.Revision || t.BeforeOrder != i.BeforeOrder || t.AfterOrder != i.AfterOrder ||
			t.BeforeCatalogKey != beforeCatalog.Info().Key || t.AfterCatalogKey != afterCatalog.Info().Key ||
			t.BeforeNativeKey != view.before.Info().Key || t.AfterNativeKey != view.after.Info().Key {
			return fail("组合叶special/Native/Order不同体")
		}
	}
	if i.MaterialUniverseKey != (cliff.Key{}) && (m.materials == nil || i.MaterialUniverseKey != cliff.Key(m.materials.Info().Key)) {
		return fail("组合叶材质Master来源不同")
	}
	changes := plan.PointChanges()
	seen := make(map[cliff.PointID]bool, len(changes))
	for _, change := range changes {
		if uint64(change.Index) >= uint64(m.width)*uint64(m.height) || seen[change.Index] {
			return fail("组合叶真实净点越界或重复")
		}
		seen[change.Index] = true
		x, y := int(change.Index)%m.width, int(change.Index)/m.width
		a, b, err := view.Point(x, y)
		if err != nil {
			return err
		}
		if a != change.Before || b != change.After || (a[1]^b[1])&0xc0 != 0 || (a[3]^b[3])&0x80 != 0 {
			return fail("组合叶净证与真实Native前缀不符")
		}
		if (a[4]^b[4])&0x20 != 0 && !m.blightReady {
			return fail("组合叶荒芜资源未准备")
		}
		if compositeUsesHeightGuard(source) && (a[0] != b[0] || (a[1]^b[1])&63 != 0) {
			ids := [1]cliff.PointID{change.Index}
			read := terrainPolicyRead{m: m, view: view, points: map[[2]int][2][7]byte{}}
			if err = read.heightClosure(ids[:]); err != nil {
				return err
			}
		}
	}
	// 每个组合叶独占本次位图，不沿用其它Native前缀或历史计划的检查结果。
	checkedCells := make([]uint64, (uint64(m.width-1)*uint64(m.height-1)+63)/64)
	checkCell := func(id cliff.CellID) error {
		if uint64(id) >= uint64(m.width-1)*uint64(m.height-1) {
			return fail("组合完整资格cell越界")
		}
		index := int(id)
		word, bit := index/64, uint64(1)<<uint(index%64)
		if checkedCells[word]&bit != 0 {
			return nil
		}
		if index >= len(m.heightAllowed) || index >= len(m.heightReasons) {
			return fail("组合完整静态消费者域未准备")
		}
		x, y := index%(m.width-1), index/(m.width-1)
		ramp := source == editdoc.TerrainCompositeRamp
		var shoreWet [2]bool
		for _, xy := range [4][2]int{{x, y}, {x + 1, y}, {x, y + 1}, {x + 1, y + 1}} {
			a, b, err := view.Project(xy[0], xy[1], [7]byte{0, 0, 0, 0, 0x70})
			if err != nil {
				return err
			}
			ramp = ramp || (a[4]|b[4])&w3e.RampFlag != 0
			shoreWet[0] = shoreWet[0] || a[4]&w3e.WaterFlag != 0
			shoreWet[1] = shoreWet[1] || b[4]&w3e.WaterFlag != 0
		}
		if ramp {
			if index >= len(m.rampAllowed) || !m.rampAllowed[index] || m.materials == nil || !m.waterReady {
				return fail("组合真实Ramp消费者未闭")
			}
		} else if !m.heightAllowed[index] {
			return fail("组合静态消费者未闭：" + m.heightReasons[index])
		}
		if (shoreWet[0] || shoreWet[1]) && !m.waterHeightReady {
			return fail("组合真实水/岸浪消费者未准备")
		}
		if err := m.checkShoreSelection(view, x, y, shoreWet, plan); err != nil {
			return err
		}
		checkedCells[word] |= bit
		return nil
	}
	if err := plan.QualificationCells(checkCell); err != nil {
		return err
	}
	if err := plan.QualificationPoints(func(id cliff.PointID) error {
		if uint64(id) >= uint64(m.width)*uint64(m.height) {
			return fail("组合资格point越界")
		}
		x, y := int(id)%m.width, int(id)/m.width
		for cy := max(0, y-1); cy <= min(m.height-2, y); cy++ {
			for cx := max(0, x-1); cx <= min(m.width-2, x); cx++ {
				if err := checkCell(cliff.CellID(cy*(m.width-1) + cx)); err != nil {
					return err
				}
			}
		}
		return nil
	}); err != nil {
		return err
	}
	cw, ch := (m.width-2)/4+1, (m.height-2)/4+1
	return plan.QualificationChunks(func(id cliff.ChunkID) error {
		if uint64(id) >= uint64(cw)*uint64(ch) {
			return fail("组合资格chunk越界")
		}
		x, y := int(id)%cw, int(id)/cw
		for cy := y * 4; cy <= min(m.height-2, y*4+3); cy++ {
			for cx := x * 4; cx <= min(m.width-2, x*4+3); cx++ {
				if err := checkCell(cliff.CellID(cy*(m.width-1) + cx)); err != nil {
					return err
				}
			}
		}
		return nil
	})
}
