package render

import (
	"bytes"
	"errors"
	"reflect"
	"testing"

	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/war3/cliff"
)

// 仍用真实Doc/Native/运行绑定构造，不从测试包伪造私有seal。
func r25Composite(t *testing.T, d *editdoc.Document, name string, structure editdoc.CompositeStructureKind, material editdoc.RampMaterialKind, height editdoc.BrushTool, prefix *cliff.CliffPrefixTransition, id [4]byte) editdoc.ChangeSet {
	t.Helper()
	return r25CompositeAt(t, d, name, structure, material, height, prefix, id, [2]float64{-512, 0})
}

func r25CompositeAt(t *testing.T, d *editdoc.Document, name string, structure editdoc.CompositeStructureKind, material editdoc.RampMaterialKind, height editdoc.BrushTool, prefix *cliff.CliffPrefixTransition, id [4]byte, world [2]float64) editdoc.ChangeSet {
	t.Helper()
	rt, err := d.TerrainRuntime(d.State().DocID, d.State().Revision)
	if err != nil {
		t.Fatal(err)
	}
	program := &editdoc.CompositeBrush{Structure: editdoc.CompositeStructure{Kind: structure}, Material: editdoc.RampMaterial{Kind: material}}
	if structure == editdoc.CompositeDeep || structure == editdoc.CompositeShallow || structure == editdoc.CompositeCliff {
		program.Structure.CliffID = &id
	}
	if structure == editdoc.CompositeCliff {
		op := editdoc.CliffRaiseOne
		program.Structure.Operation = &op
	}
	if height != "" {
		program.Height = &editdoc.CompositeHeight{Tool: height}
	}
	begin := editdoc.BrushBegin{StrokeID: name, Tool: editdoc.BrushComposite, RulesID: d.State().DocID + "规则", Size: 2, Shape: editdoc.BrushSquare, Composite: program, CliffPrefix: prefix}
	if material == editdoc.RampGround {
		ground, variation := [4]byte{'L', 'd', 'r', 'o'}, int32(7)
		program.Material.GroundID, program.Material.Variation = &ground, &variation
		begin.MaterialGrant, err = rt.Materials.Grant(d.State().DocID, rt.Surface.PaletteKey(), ground)
		if err != nil {
			t.Fatal(err)
		}
	}
	if _, err = d.BeginBrush(r9CPUMeta(d, name+"开始"), begin); err != nil {
		t.Fatal(err)
	}
	meta := r9CPUMeta(d, name+"落笔")
	meta.TerrainOrder = rt.Surface.ScheduleInfo().Order + 1
	receipt, err := d.StampBrush(meta, editdoc.BrushStamp{StrokeID: name, Sequence: 1, World: world})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = d.EndBrush(r9CPUMeta(d, name+"结束"), editdoc.BrushEnd{StrokeID: name, LastSequence: 1}); err != nil {
		t.Fatal(err)
	}
	return receipt.Change
}

type r25FailResources struct {
	*fakeResources
	failTexture  bool
	textureCalls int
}

func (f *r25FailResources) CreateTexture(name string, levels []rendering.TextureMipRGBA, options rendering.TextureSamplerOptions) (rendering.SceneResourceRef, error) {
	f.textureCalls++
	if f.failTexture {
		return rendering.SceneResourceRef{}, errors.New("R25定向纹理失败")
	}
	return f.fakeResources.CreateTexture(name, levels, options)
}

func r25Open(t *testing.T, s InitialScene) (*Renderer, *r25FailResources) {
	t.Helper()
	f := &r25FailResources{fakeResources: newFakeResources()}
	r := newRenderer(f, 2501)
	r.camera = f.ref()
	if err := r.SetView(R14TestView(1)); err != nil {
		t.Fatal(err)
	}
	if err := r.Open(s); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = r.Close() })
	return r, f
}

func r25VisibleShade(s *InitialScene) {
	s.Shade.ShadowEnabled, s.Shade.BoundaryEnabled = true, true
	for row := range s.Shade.LUT {
		for index := range s.Shade.LUT[row] {
			s.Shade.LUT[row][index] = [4]byte{byte(index), byte(row * 43), 17, 255}
		}
	}
}

func r25Query(t *testing.T, s *cliff.State) cliff.NativeTileQueryInfo {
	t.Helper()
	q := s.NativeTileQueryInfo()
	if q.EditorTerrainMode != 1 || !q.RulesAbsent || q.Representation != cliff.NativeTileQueryKnownUniform00 || q.TargetValue != 0 || q.QueryValue != 0 || q.ValueBufferBytes != 0 || q.Width != 16 || q.Height != 16 || q.RowStride != 16 || q.DocID != s.Info().GroundStamp.DocumentID || q.SourceSHA != s.Info().GroundStamp.SourceSHA || q.LayoutKey != s.Info().LayoutKey || q.Order != s.ScheduleInfo().Order || q.TargetRoleKey == q.QueryRoleKey || q.TargetRoleKey == (cliff.Key{}) || q.SourceProfileKey == (cliff.Key{}) || q.StateKey == (cliff.Key{}) || q.DescriptorBytes == 0 {
		t.Fatal("Mode1常量query缺真实来源或虚计双grid", q)
	}
	return q
}

func TestR25CompositeStagesAuthorityAndPalettePrefixes(t *testing.T) {
	t.Run("真实五叶与私有逐叶材质", func(t *testing.T) {
		d, source, _ := R14TestFixture(t)
		r, _ := r14Open(t, source)
		R11TestMaintain(t, d, r)
		beforeNative, beforeSurface := r.scene.terrain.native, r.scene.terrain.state
		id := [4]byte{'C', 'L', 'g', 'r'}
		c := r25Composite(t, d, "R25首水五叶", editdoc.CompositeShallow, editdoc.RampGround, editdoc.BrushRaise, R14TestPrefix(t, d, id), id)
		p := c.Terrain
		info, ok := p.CompositeInfo()
		if !ok || p.ValidateCompositeSeal() != nil || p.ValidateMarkerTraceSeal() != nil || info.Mode != editdoc.TerrainCompositeForward || info.ActualStageCount != 5 || p.StageCount() != 5 || info.AfterOrder-info.BeforeOrder != 5 || c.Revision != c.BaseRevision+1 || !info.HasWaterBinding || info.BeforeCreated || !info.AfterCreated || len(p.PaletteDelta().Grants) != 0 {
			t.Fatal("真实程序未成为单外层五叶", info)
		}
		want := []editdoc.TerrainCompositeSource{editdoc.TerrainCompositeWaterWrite, editdoc.TerrainCompositeWaterPlateau, editdoc.TerrainCompositeWaterCliffFlatten, editdoc.TerrainCompositeGround, editdoc.TerrainCompositeHeight}
		stamp := p.AfterSurface().Info().GroundStamp
		var actualGrants int
		var leafGrant *editdoc.TerrainMaterialGrant
		for ordinal, sourceKind := range want {
			v, err := p.CompositeStageInfo(ordinal)
			if err != nil {
				t.Fatal(err)
			}
			leaf, err := p.Stage(ordinal)
			if err != nil {
				t.Fatal(err)
			}
			if v.Source != sourceKind || v.ParentStagesKey != info.StagesKey || v.BaseRevision != c.BaseRevision || v.Revision != c.Revision || v.AfterGroundStamp != stamp || v.BeforeOrder != info.BeforeOrder+uint64(ordinal) || v.AfterOrder != v.BeforeOrder+1 || ordinal > 0 && v.BeforeGroundStamp != stamp {
				t.Fatal("叶来源/共同Stamp/同parent断开", ordinal, v)
			}
			for _, grant := range leaf.PaletteDelta().Grants {
				if grant == nil || grant.Info().BeforePaletteKey != leaf.Info().BeforePaletteKey {
					t.Fatal("叶grant借用旧根")
				}
				actualGrants++
				leafGrant = grant
			}
			r25Query(t, leaf.AfterSurface())
		}
		if actualGrants == 0 {
			t.Fatal("真实ground叶没有私有grant")
		}
		if err := validateTerrainBatch(p, beforeSurface, r.scene.blight.source.State, beforeNative, AssetKey{14, 3}); err != nil {
			t.Fatal(err)
		}
		change := R14TestBridge(t, c)
		foreign := change
		foreign.TerrainMaterials = cloneTerrainPaletteDelta(*change.TerrainMaterials)
		foreign.TerrainMaterials.Grants = append(foreign.TerrainMaterials.Grants, leafGrant)
		if err := r.Apply(foreign); !errors.Is(err, ErrConflict) || r.scene.terrain.native != beforeNative {
			t.Fatal("叶grant被冒作根grant", err)
		}
		if err := r.Apply(change); err != nil {
			t.Fatal(err)
		}
		if r.scene.terrain.native == beforeNative || beforeSurface.ScheduleInfo().Order != info.BeforeOrder || nativePointsKey(r.scene.terrain.native) != AssetKey(info.AfterNativeKey) || r.scene.water == nil {
			t.Fatal("五叶发布未保旧根或丢首水")
		}
	})
	t.Run("同值真实调用不抬作者版本", func(t *testing.T) {
		d, source, _ := R14TestFixture(t)
		r, _ := r14Open(t, source)
		R11TestMaintain(t, d, r)
		revision := d.State().Revision
		c := r25Composite(t, d, "R25同值Unnothing", editdoc.CompositeNone, editdoc.RampUnnothing, "", nil, [4]byte{})
		p := c.Terrain
		if p == nil || !c.Noop || c.Revision != revision || p.Info().AuthorChanged || p.StageCount() != 1 || p.Info().AfterOrder != p.Info().BeforeOrder+1 {
			t.Fatal("同值调用被删除或伪抬作者版本")
		}
		if _, ok := p.MarkerTraceInfo(); !ok {
			t.Fatal("同值call丢真实refresh")
		}
		if err := r.Apply(R14TestBridge(t, c)); err != nil {
			t.Fatal(err)
		}
		R11TestMaintain(t, d, r)
		if d.State().Revision != revision || d.State().CanUndo {
			t.Fatal("同值调用伪造End历史")
		}
	})
}

func TestR25CompositeBudgetScopeAndFailedPublication(t *testing.T) {
	t.Run("首水候选计量与Scope", func(t *testing.T) {
		d, source, _ := R14TestFixture(t)
		r, f := r14Open(t, source)
		R11TestMaintain(t, d, r)
		before, err := r.terrainBudgetIdentity()
		if err != nil {
			t.Fatal(err)
		}
		c := R14TestBridge(t, r25Composite(t, d, "R25首水报价", editdoc.CompositeDeep, editdoc.RampGround, editdoc.BrushRaise, nil, [4]byte{'C', 'L', 'd', 'i'}))
		calls := f.geometryCalls
		q, err := r.QuoteTerrainApply(c)
		if err != nil || q.CandidateWaterTypeCount != 1 || !q.AfterWaterCreated || q.AfterWaterCatalog != before.WaterPreparedCatalog || q.PeakBytes < q.RetainedBytes || q.RetainedBytes == 0 || f.geometryCalls != calls {
			t.Fatal("纯报价漏首水/峰值或登记资源", q, err)
		}
		if _, err = TerrainPlanWorkspaceBytes(c.TerrainPlan, ^uint32(0)); !errors.Is(err, ErrUnsupported) {
			t.Fatal("异常类型数未在候选前拒绝", err)
		}
		var overflow terrainByteBudget
		overflow.add(^uint64(0), 2)
		if overflow.err == nil {
			t.Fatal("预算乘法溢出未拒绝")
		}
		if err = r.Apply(c); err != nil {
			t.Fatal(err)
		}
		if r.TerrainScopeReady() {
			t.Fatal("作者五叶冒已完成维护")
		}
		R11TestMaintain(t, d, r)
		if !r.TerrainScopeReady() || r.scene.water == nil || r14WaterCount(r.scene.water) == 0 {
			t.Fatal("真维护未发布完整水/Scope")
		}
	})
	t.Run("后段纹理失败保warm候选", func(t *testing.T) {
		d, source, _ := R14TestFixture(t)
		r25VisibleShade(&source)
		r, f := r25Open(t, source)
		R11TestMaintain(t, d, r)
		old := r6Packet(t, r)
		defer old.Lease.Release()
		push := append([]byte(nil), old.Passes[0].Push...)
		beforeNative, beforeState, beforeBasis := r.scene.terrain.native, r.scene.terrain.state, r.scene.shade.marker
		beforeRaw := append([]byte(nil), r.scene.shade.runtime...)
		c := R14TestBridge(t, r25Composite(t, d, "R25纹理失败", editdoc.CompositeNone, editdoc.RampNothing, editdoc.BrushRaise, nil, [4]byte{}))
		f.failTexture = true
		if err := r.Apply(c); err == nil {
			t.Fatal("实际marker未命中定向纹理失败")
		}
		f.failTexture = false
		if r.scene.terrain.native != beforeNative || r.scene.terrain.state != beforeState || r.scene.shade.marker != beforeBasis || !bytes.Equal(beforeRaw, r.scene.shade.runtime) || !bytes.Equal(push, old.Passes[0].Push) {
			t.Fatal("失败撕裂作者/marker/旧packet")
		}
		if err := r.Apply(c); err != nil {
			t.Fatal("真实提交不可完整重试", err)
		}
		if bytes.Equal(beforeRaw, r.scene.shade.runtime) || r.scene.shade.marker.chain == beforeBasis.chain {
			t.Fatal("重试未消费真正热marker")
		}
	})
}

func TestR25CompositeCheckpointTailAndFrozenOldFlight(t *testing.T) {
	d, source, _ := R14TestFixture(t)
	r25VisibleShade(&source)
	r, resources := r14Open(t, source)
	R11TestMaintain(t, d, r)
	held := r6Packet(t, r)
	defer held.Lease.Release()
	push := append([]byte(nil), held.Passes[0].Push...)
	runs := append([]rendering.SceneDrawRun(nil), held.Passes[0].Runs...)
	oldBodies := make(map[rendering.SceneResourceRef]fakeGeometry)
	for _, run := range runs {
		if body, ok := resources.geometry[run.Geometry]; ok {
			oldBodies[run.Geometry] = fakeGeometry{append([]rendering.Vertex(nil), body.vertices...), append([]uint32(nil), body.indices...)}
		}
	}
	sh, err := r.ExportFixedShadowState()
	if err != nil {
		t.Fatal(err)
	}
	mo, err := r.ExportModelState()
	if err != nil {
		t.Fatal(err)
	}
	cp, err := r.ExportCliffRecoveryState()
	if err != nil {
		t.Fatal(err)
	}
	cpInfo, cpBasis := cp.Info(), sh.markerBasis
	var tail []ChangeSet
	id := [4]byte{'C', 'L', 'g', 'r'}
	forward := R14TestBridge(t, r25Composite(t, d, "R25四尾五叶", editdoc.CompositeShallow, editdoc.RampGround, editdoc.BrushRaise, R14TestPrefix(t, d, id), id))
	if err = r.Apply(forward); err != nil {
		t.Fatal(err)
	}
	tail = append(tail, forward, R11TestMaintain(t, d, r))
	undo, err := d.Undo(r9CPUMeta(d, "R25单真实回放"))
	if err != nil {
		t.Fatal(err)
	}
	info, ok := undo.Terrain.CompositeInfo()
	v, err := undo.Terrain.CompositeStageInfo(0)
	if err != nil || !ok || info.Mode != editdoc.TerrainCompositeUndo || undo.Terrain.StageCount() != 1 || v.Source != editdoc.TerrainCompositeHistoryReplay || info.ReplayProofCount == 0 || undo.Terrain.Info().RandomDraws != 0 || len(undo.Terrain.PaletteDelta().Grants) != 0 {
		t.Fatal("历史复跑forward或借旧grant", info, v, err)
	}
	u := R14TestBridge(t, undo)
	if err = r.Apply(u); err != nil {
		t.Fatal(err)
	}
	tail = append(tail, u, R11TestMaintain(t, d, r))
	if len(tail) != 4 {
		t.Fatal("尾按叶数计算")
	}
	fresh := R14TestFresh(t, d, r, source, sh, mo, cp, tail)
	other, _ := r14Open(t, fresh)
	if !bytes.Equal(r.scene.shade.runtime, other.scene.shade.runtime) || r.scene.shade.marker != other.scene.shade.marker || nativePointsKey(r.scene.terrain.native) != nativePointsKey(other.scene.terrain.native) || r.scene.terrain.catalog != other.scene.terrain.catalog || r14WaterCount(r.scene.water) != r14WaterCount(other.scene.water) || cp.Info() != cpInfo || sh.markerBasis != cpBasis {
		t.Fatal("三CP/四外层tail或warm来源不一致")
	}
	if !bytes.Equal(push, held.Passes[0].Push) || !reflect.DeepEqual(runs, held.Passes[0].Runs) {
		t.Fatal("旧packet正文被新作者写穿")
	}
	for ref, body := range oldBodies {
		if got := resources.geometry[ref]; !reflect.DeepEqual(got, body) {
			t.Fatal("旧flight所持资源已改写", ref)
		}
		if _, retired := resources.retired[ref]; retired {
			t.Fatal("无新提交先退休旧flight资源", ref)
		}
	}
	// 新作者使redo分支断开后，已独立拥有的旧回放proof仍应可读。
	saved := undo.Terrain
	branch := r25Composite(t, d, "R25截redo后proof", editdoc.CompositeNone, editdoc.RampNothing, "", nil, [4]byte{})
	if err = other.Apply(R14TestBridge(t, branch)); err != nil {
		t.Fatal(err)
	}
	if d.State().CanRedo || saved.ValidateCompositeSeal() != nil || saved.ValidateMarkerTraceSeal() != nil {
		t.Fatal("丢redo使已保留的Replay proof失效")
	}
	q := r25Query(t, other.scene.terrain.state)
	if q.Pending8Count == 0 || q.LastProducedCount == 0 {
		t.Fatal("NOTH的独立0008生产元数据被吞")
	}
	// n4/r17：本笔真实改点还生产dirtyRebuild，低位Build先清0；取消8不能冒5B1760消费。
	pending := make(map[cliff.ChunkID]bool)
	for _, chunk := range other.scene.terrain.state.ScheduleChunks() {
		if chunk.Dirty&8 != 0 {
			pending[chunk.ID] = false
		}
	}
	if len(pending) != int(q.Pending8Count) {
		t.Fatal("P描述符与真实dirty8目录不同体")
	}
	maintenance := R11TestMaintain(t, d, other)
	for _, action := range maintenance.TerrainPlan.SchedulePatch().Actions {
		if action.Kind == cliff.ScheduleTileQueryProduce || action.Kind == cliff.ScheduleTileQueryConsume {
			t.Fatal("已被Build取消的8被冒生产或消费", action)
		}
		if action.Kind == cliff.ScheduleBuild && action.Dirty&8 != 0 {
			if _, exists := pending[action.Chunk]; exists {
				pending[action.Chunk] = true
			}
		}
	}
	for chunk, built := range pending {
		if !built {
			t.Fatal("pending8未由实际Build清零", chunk)
		}
	}
	afterQuery := r25Query(t, other.scene.terrain.state)
	if afterQuery.Pending8Count != 0 || afterQuery.Pending8Key != (cliff.Key{}) || afterQuery.LastConsumedCount != 0 || afterQuery.ConsumeTraceKey != q.ConsumeTraceKey || afterQuery.LastConsumeOrder != q.LastConsumeOrder || afterQuery.ProducerTraceKey != q.ProducerTraceKey || afterQuery.LastProducerOrder != q.LastProducerOrder || afterQuery.Order != maintenance.TerrainPlan.Info().AfterOrder {
		t.Fatal("Build取消伪造消费或丢真实P来源/顺序", q, afterQuery)
	}
}
