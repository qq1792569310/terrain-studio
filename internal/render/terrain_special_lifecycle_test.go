package render

import (
	"bytes"
	"encoding/base64"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

func r15Checkpoint(t *testing.T, r *Renderer) (FixedShadowState, *ModelRecoveryState, *CliffRecoveryState) {
	t.Helper()
	sh, e := r.ExportFixedShadowState()
	if e != nil {
		t.Fatal(e)
	}
	mo, e := r.ExportModelState()
	if e != nil {
		t.Fatal(e)
	}
	cp, e := r.ExportCliffRecoveryState()
	if e != nil {
		t.Fatal(e)
	}
	order, e := TerrainCheckpointOrder(&sh, mo, cp)
	if e != nil || order != r.Status().TerrainScope.Order {
		t.Fatal("三CP未在同一实际Order", e)
	}
	return sh, mo, cp
}
func r15ApplyMaintain(t *testing.T, d *editdoc.Document, r *Renderer, c editdoc.ChangeSet) []ChangeSet {
	t.Helper()
	out := []ChangeSet{R15TestApply(t, r, c)}
	r15Pending(t, r)
	out = append(out, R15TestApply(t, r, R11TestPlanMaintenance(t, d, r, nil)))
	if !r.TerrainScopeReady() {
		t.Fatal("一笔真实维护未覆盖fixture驻留域")
	}
	return out
}
func R15TestReset(t *testing.T, d *editdoc.Document, name string, handle editdoc.SpecialHandle, target [4]byte, world [2]float32) editdoc.ChangeSet {
	t.Helper()
	return R15TestSpecial(t, d, name, editdoc.SpecialStep{Reset: &editdoc.SpecialReset{Handle: handle, TargetTypeID: target, World: world}})
}
func R15TestUndo(t *testing.T, d *editdoc.Document, name string) editdoc.ChangeSet {
	t.Helper()
	meta := r9CPUMeta(d, name)
	rt, e := d.TerrainRuntime(d.State().DocID, d.State().Revision)
	if e != nil {
		t.Fatal(e)
	}
	meta.TerrainOrder = rt.Schedule.Order + 1
	c, e := d.Undo(meta)
	if e != nil {
		t.Fatal(e)
	}
	if c.Terrain == nil || c.Terrain.SpecialTransition() == nil {
		t.Fatal("真实特殊历史缺同体证明")
	}
	return c
}

func r15Prefix(t *testing.T, d *editdoc.Document, in R15TestInput, target cliff.FourCC) *cliff.CliffPrefixTransition {
	t.Helper()
	rt, e := d.TerrainRuntime(d.State().DocID, d.State().Revision)
	if e != nil {
		t.Fatal(e)
	}
	palette, e := d.ReadTerrainCliffPalette(d.State().Revision)
	if e != nil {
		t.Fatal(e)
	}
	before := make([]cliff.FourCC, len(palette.CliffIDs))
	for i, v := range palette.CliffIDs {
		before[i] = cliff.FourCC(v)
	}
	after := append(append([]cliff.FourCC(nil), before...), target)
	input, e := rt.Catalog.PrefixInput(after)
	if e != nil {
		t.Fatal(e)
	}
	plan, e := cliff.PlanTopologyCatalog(input)
	if e != nil {
		t.Fatal(e)
	}
	var rows []cliff.CliffTypeRow
	for _, req := range plan.RequiredCliffTypes() {
		tile := cliff.CliffTileField{Kind: cliff.CliffTileID, ID: input.Initial.GroundIDs[0]}
		rows = append(rows, cliff.CliffTypeRow{PaletteIndex: req.PaletteIndex, ID: req.ID, ModelStem: "R15\\Wall", RampStem: "R15\\Ramp", GroundTile: tile, UpperTile: tile, TexturePath: "R15-fixture.blp"})
	}
	step, e := cliff.BeginTopologyCatalog(plan, rows)
	if e != nil {
		t.Fatal(e)
	}
	for n := 0; step.Selection == nil; n++ {
		if n > 100000 || len(step.Probes) != 1 {
			t.Fatal("真实Cliff追加有限目录未闭")
		}
		p := step.Probes[0]
		step, e = cliff.AdvanceTopologyCatalog(step.Cursor, cliff.ModelPresence{ProbeID: p.ID, Path: p.Path, Present: strings.HasSuffix(p.Path, "0.mdx")})
		if e != nil {
			t.Fatal(e)
		}
	}
	p := &r15CatalogProvider{u: rt.Catalog.Info().UniverseKey, ground: input.Height.Ground(), sources: map[string]*mdx.TerrainSourceDefinition{}}
	for _, m := range in.Models {
		body, e := base64.StdEncoding.DecodeString(m.MDXBase64)
		if e != nil {
			t.Fatal(e)
		}
		source, e := mdx.CompileTerrainSource(body, mdx.TerrainSourceOptions{Format: mdx.ClassicBinaryMDX, Limits: mdx.TerrainSourceLimits{MaxSourceBytes: 1 << 20, MaxRetainedBytes: 16 << 20}})
		if e != nil {
			t.Fatal(e)
		}
		p.sources[strings.ToLower(m.RequestedPath)] = source
	}
	p.sources["ordinary"], e = mdx.CompileTerrainSource(r11Hex(t, r11ABBAHex), mdx.TerrainSourceOptions{Format: mdx.ClassicBinaryMDX, Limits: mdx.TerrainSourceLimits{MaxSourceBytes: 1 << 20, MaxRetainedBytes: 16 << 20}})
	if e != nil {
		t.Fatal(e)
	}
	var resources cliff.Resources
	for _, req := range step.Selection.ModelRequests() {
		model, bindings, e := p.resolve(req, after[req.CliffTypeIndex])
		if e != nil {
			t.Fatal(e)
		}
		resources.Models = append(resources.Models, model)
		resources.Textures = append(resources.Textures, bindings...)
	}
	catalog, e := cliff.CompileTopologyCatalog(step.Selection, cliff.TopologyCatalogResources{UniverseKey: input.UniverseKey, Resources: resources, GroundIDs: step.Selection.RequiredGroundIDs(), SourceKey: cliff.Key{15, 11}, OwnedBytes: 8 << 20})
	if e != nil {
		t.Fatal(e)
	}
	prefix, e := cliff.CompileCliffPrefix(cliff.CliffPrefixInput{UniverseKey: input.UniverseKey, Before: rt.Catalog, After: catalog, BeforeIDs: before, AfterIDs: after, MaxOwnedBytes: cliff.CatalogBudgetBytes, MaxExportBytes: cliff.CatalogBudgetBytes})
	if e != nil {
		t.Fatal(e)
	}
	return prefix
}

func TestR15SpecialCandidateFailureBudgetAndOldPackets(t *testing.T) {
	in := r15CPUInput()
	d, s, _ := R15TestFixture(t, in)
	r, f := r15Open(t, s, in)
	R11TestMaintain(t, d, r)
	old := r6Packet(t, r)
	defer old.Lease.Release()
	oldID := r14FrozenPacketIdentity(t, r, old)
	oldPush := append([]byte(nil), old.Passes[0].Push...)
	frozen := map[rendering.SceneResourceRef]fakeGeometry{}
	for _, pass := range old.Passes {
		for _, run := range pass.Runs {
			g := f.geometry[run.Geometry]
			g.vertices = append(g.vertices[:0:0], g.vertices...)
			g.indices = append(g.indices[:0:0], g.indices...)
			frozen[run.Geometry] = g
		}
	}
	before, e := r.terrainBudgetIdentity()
	if e != nil {
		t.Fatal(e)
	}
	change := R14TestBridge(t, R15TestSpecial(t, d, "候选Place", editdoc.SpecialStep{Place: &in.Place}))
	q, e := r.QuoteTerrainApply(change)
	if e != nil || q.AfterSpecialRuntimeKey == (AssetKey{}) || q.AfterSpecialAuthorKey == (AssetKey{}) || q.Identity != before || q.PeakBytes < q.RetainedBytes {
		t.Fatal("special实际候选联合报价缺身份", q, e)
	}
	bad := change
	bad.Terrain = append([]TerrainPointChange(nil), change.Terrain...)
	if len(bad.Terrain) == 0 {
		t.Fatal("热整地输入缺登记点")
	}
	bad.Terrain[0].After[3] ^= 0x80
	if e = r.Apply(bad); e == nil {
		t.Fatal("水字保留位误借特殊权限")
	}
	after, e := r.terrainBudgetIdentity()
	if e != nil || before != after {
		t.Fatal("拒绝候选发布了部分根", e)
	}
	if e = r.Apply(change); e != nil {
		t.Fatal(e)
	}
	maintenance := R14TestBridge(t, R11TestPlanMaintenance(t, d, r, nil))
	surface, native, boundary, catalog := r.scene.terrain.state, r.scene.terrain.native, r.scene.terrainBoundary, r.scene.terrain.catalog
	f.failGeometry = f.geometryCalls + 1
	if e = r.Apply(maintenance); e == nil {
		t.Fatal("整块Build未触真实GPU资源失败")
	}
	f.failGeometry = 0
	if r.scene.terrain.state != surface || r.scene.terrain.native != native || r.scene.terrainBoundary != boundary || r.scene.terrain.catalog != catalog {
		t.Fatal("失败的Build候选撕裂runtime/Native/目录")
	}
	if e = r.Apply(maintenance); e != nil {
		t.Fatal("同一已接纳维护重试失败", e)
	}
	// 跨ID11的新目录还须经过真实晚绑定失败；原特殊GPU候选已造好也不能先发布。
	handle := R15TestHandle(t, d, in.Place.TypeID)
	R15TestApply(t, r, R15TestReset(t, d, "晚绑定前真实位移", handle, in.Move.TargetTypeID, in.Move.World))
	late := R14TestBridge(t, R11TestPlanMaintenance(t, d, r, nil))
	lateState, lateNative, lateBoundary, lateCatalog := r.scene.terrain.state, r.scene.terrain.native, r.scene.terrainBoundary, r.scene.terrain.catalog
	r.target.bindings = make(map[bindingKey]rendering.SceneResourceRef)
	failure := &r6FailureResources{fakeResources: f, armed: true, failBinding: true}
	r.resources = failure
	if e = r.Apply(late); !errors.Is(e, r6AllocationFailure) || !failure.hitBinding || len(failure.cliffAllocated) == 0 {
		t.Fatal("新special候选未命中真实晚绑定失败", e)
	}
	if r.scene.terrain.state != lateState || r.scene.terrain.native != lateNative || r.scene.terrainBoundary != lateBoundary || r.scene.terrain.catalog != lateCatalog {
		t.Fatal("晚绑定失败发布了部分新目录")
	}
	failure.armed = false
	if e = r.Apply(late); e != nil {
		t.Fatal("晚绑定后同一维护无法重试", e)
	}
	for ref, want := range frozen {
		if !reflect.DeepEqual(f.geometry[ref], want) {
			t.Fatal("旧lease实际资源正文被原地改", ref)
		}
	}
	if !bytes.Equal(oldPush, old.Passes[0].Push) || r14FrozenPacketIdentity(t, r, old) != oldID {
		t.Fatal("旧包完整身份/字节被当前special替换")
	}
	now := r6Packet(t, r)
	defer now.Lease.Release()
	if r14FrozenPacketIdentity(t, r, now).Order <= oldID.Order {
		t.Fatal("新包维护Order未前进")
	}
	// 报价仍借实际当前根；旧候选不能由同Revision但不同Order再接纳。
	if _, e = r.QuoteTerrainApply(change); e == nil {
		t.Fatal("已消费转移可被重复报价接纳")
	}
}

func TestR15SpecialCheckpointFourTailAndCatalogComposition(t *testing.T) {
	for _, caseName := range []string{"move-reset", "delete-undo"} {
		t.Run(caseName, func(t *testing.T) {
			in := r15CPUInput()
			d, s, _ := R15TestFixture(t, in)
			r, _ := r15Open(t, s, in)
			R11TestMaintain(t, d, r)
			r15ApplyMaintain(t, d, r, R15TestSpecial(t, d, "先置放", editdoc.SpecialStep{Place: &in.Place}))
			handle := R15TestHandle(t, d, in.Place.TypeID)
			if caseName == "delete-undo" {
				r15ApplyMaintain(t, d, r, R15TestReset(t, d, "先移动", handle, in.Move.TargetTypeID, in.Move.World))
				r15ApplyMaintain(t, d, r, R15TestReset(t, d, "先转目标", handle, in.Reset.TargetTypeID, in.Reset.World))
			}
			sh, mo, cp := r15Checkpoint(t, r)
			base := cp.Info()
			runtime, author := specialStateKeys(cp.state)
			if base.SpecialRuntimeKey != runtime || base.SpecialAuthorKey != author || runtime == (AssetKey{}) || author == (AssetKey{}) {
				t.Fatal("CP未持真实动态Definition双键")
			}
			root := cp.state.SpecialRuntime()
			old := r6Packet(t, r)
			defer old.Lease.Release()
			push := append([]byte(nil), old.Passes[0].Push...)
			var tail []ChangeSet
			if caseName == "move-reset" {
				tail = append(tail, r15ApplyMaintain(t, d, r, R15TestReset(t, d, "四尾移动", handle, in.Move.TargetTypeID, in.Move.World))...)
				tail = append(tail, r15ApplyMaintain(t, d, r, R15TestReset(t, d, "四尾目标", handle, in.Reset.TargetTypeID, in.Reset.World))...)
			} else {
				tail = append(tail, r15ApplyMaintain(t, d, r, R15TestSpecial(t, d, "四尾删除", editdoc.SpecialStep{Remove: &editdoc.SpecialRemove{Handle: handle}}))...)
				tail = append(tail, r15ApplyMaintain(t, d, r, R15TestUndo(t, d, "四尾撤删除"))...)
			}
			if len(tail) != 4 {
				t.Fatal("恢复尾必须为真实四ChangeSet")
			}
			for i, delta := range tail {
				p := delta.TerrainPlan
				if p == nil || i > 0 && tail[i-1].TerrainPlan.Info().AfterOrder != p.Info().BeforeOrder {
					t.Fatal("四尾Order/前驱不连续", i)
				}
			}
			fresh := R14TestFresh(t, d, r, s, sh, mo, cp, tail)
			other, _ := r15Open(t, fresh, in)
			wantR, wantA := specialStateKeys(r.TerrainState())
			gotR, gotA := specialStateKeys(other.TerrainState())
			if gotR != wantR || gotA != wantA || other.scene.terrain.catalog != r.scene.terrain.catalog || other.scene.terrain.native.Info().Key != r.scene.terrain.native.Info().Key || cp.Info() != base || cp.state.SpecialRuntime() != root || !bytes.Equal(push, old.Passes[0].Push) {
				t.Fatal("旧CP/实际四尾/源目录/旧flight暖恢复断链")
			}
			packet := r6Packet(t, other)
			packet.Lease.Release()
			if got := R15TestHandle(t, d, in.Reset.TargetTypeID); got != handle {
				t.Fatal("原子Reset改变稳定Handle", got, handle)
			}
			broken := fresh
			broken.PendingCliffChanges = append([]ChangeSet(nil), tail...)
			broken.PendingShadowChanges = append([]ChangeSet(nil), tail...)
			broken.PendingCliffChanges[0].TerrainPlan = tail[2].TerrainPlan
			if _, _, _, e := prepareTerrainState(broken); e == nil {
				t.Fatal("同Doc错序special尾被接纳")
			}
			bad := *cp
			bad.info.SpecialAuthorKey[0] ^= 1
			bad.info.Integrity = cliffRecoveryIntegrity(&bad)
			broken = fresh
			broken.CliffRecovery = &bad
			if _, _, _, e := prepareTerrainState(broken); e == nil {
				t.Fatal("完整性重封不能伪造canonical强根")
			}
		})
	}
	t.Run("water-prefix-special-final", func(t *testing.T) {
		in := r15CPUInput()
		d, s, _ := R15TestFixture(t, in)
		r, _ := r15Open(t, s, in)
		R11TestMaintain(t, d, r)
		before := r.TerrainState()
		target := cliff.FourCC{'C', 'L', 'x', '2'}
		prefix := r15Prefix(t, d, in, target)
		// 原点3的含末端顶点域为3..5；仅改2..4，保留末端5旧层，产生真实不连续。
		c := R14TestWater(t, d, "水三段真实追加并清退", editdoc.BrushShallow, [2]float64{-640, -640}, prefix, [4]byte(target))
		p := c.Terrain
		if p == nil {
			t.Fatal("真实水作者缺Plan")
		}
		if p.StageCount() != 3 {
			t.Fatal("水作者缺原三段", p.StageCount())
		}
		if p.SpecialTransition() == nil {
			t.Fatal("部分层变化没有封原清退transition", before.SpecialRuntime().Info(), p.AfterSurface().SpecialRuntime().Info())
		}
		proof := p.SpecialTransition().Info()
		if proof.BeforeCatalogKey != before.TopologyCatalogKey() || proof.AfterCatalogKey != p.AfterSurface().TopologyCatalogKey() {
			t.Fatal("水三段真实prefix/special最终目录链不符", proof.BeforeCatalogKey, before.TopologyCatalogKey(), proof.AfterCatalogKey, p.AfterSurface().TopologyCatalogKey())
		}
		if p.AfterSurface().SpecialRuntime().Info().RuntimeCount >= before.SpecialRuntime().Info().RuntimeCount {
			t.Fatal("水层变化没有真实清退特殊实例")
		}
		if e := validateTerrainBatch(p, before, r.scene.blight.source.State, r.scene.terrain.native, r.scene.terrain.cliffResources); e != nil {
			t.Fatal(e)
		}
		R15TestApply(t, r, c)
		R11TestMaintain(t, d, r)
		if r.TerrainState().TopologyCatalogKey() != p.AfterSurface().TopologyCatalogKey() {
			t.Fatal("B没有接纳组合最终目录")
		}
	})
	// 同一个受信Plan内的实际目录组合由opaque trace验证，不能以presence跳过旧资源身份。
	in := r15CPUInput()
	d, s, _ := R15TestFixture(t, in)
	r, _ := r15Open(t, s, in)
	R11TestMaintain(t, d, r)
	c := R15TestSpecial(t, d, "组合证明前驱", editdoc.SpecialStep{Place: &in.Place})
	if e := c.Terrain.SpecialTransition().Validate(s.Cliffs.State, cliff.Key(s.Cliffs.ResourceUniverseKey)); e == nil {
		t.Fatal("未接纳实际维护的旧前驱误过组合证明")
	}
	if _, e := validateSpecialTerrainPlan(c.Terrain, r.TerrainState(), AssetKey{15, 255}); !errors.Is(e, ErrConflict) {
		t.Fatal(fmt.Sprintf("资源宇宙越权未typed拒绝：%v", e))
	}
}
