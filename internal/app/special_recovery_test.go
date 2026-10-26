package app

import (
	"bytes"
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/mpq"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/sceneimport"
	"terrainstudiokaijuv3/internal/war3/blight"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/doo"
	"terrainstudiokaijuv3/internal/war3/water"
)

// 只模拟B成功接纳之后的C镜像发布；不将此受信CPU合同冒GPU接纳或实际呈现。
func r9AcceptAuthor(t *testing.T, p *sceneimport.Prepared, surface *terrainSurface, d editdoc.ChangeSet) {
	t.Helper()
	delta, err := bridgeDelta(d, p, p.Scene.Revision)
	if err != nil {
		t.Fatal(err)
	}
	kinds, err := terrainChangeKinds(d.Points)
	if err != nil || kinds != render.TerrainChangeHeightLow14 || delta.TerrainChanges != kinds || len(delta.Terrain) != len(d.Points) {
		t.Fatal("两处完整7B桥分类/尾不一致", err)
	}
	plan, err := planTerrainDelta(surface, p, delta)
	if err != nil {
		t.Fatal(err)
	}
	changes := make([]cliff.PointChange, len(delta.Terrain))
	patch := map[uint32][7]byte{}
	for n, v := range delta.Terrain {
		changes[n] = cliff.PointChange{Index: cliff.PointID(v.Index), Before: v.Before, After: v.After}
		patch[v.Index] = v.After
	}
	oldSurface := surface.state.Info()
	stamp := oldSurface.GroundStamp
	if p.Scene.Blight == nil || p.Scene.Blight.State == nil || p.Scene.Terrain.Width < 2 || p.Scene.Terrain.Height < 2 {
		plan.abort()
		t.Fatal("受信夹具缺少同笔荒芜源或有效地形尺寸")
	}
	oldBlight := p.Scene.Blight.State
	oldBlightInfo := oldBlight.Info()
	if oldBlightInfo.SurfaceKey != oldSurface.Key || oldBlightInfo.LayoutKey != oldSurface.LayoutKey || oldBlightInfo.GroundStamp != stamp {
		plan.abort()
		t.Fatal("受信夹具两域旧base不同", oldBlightInfo, oldSurface)
	}
	before := cliff.GroundSnapshot{Stamp: stamp, Ground: p.Cliffs.Ground, View: water.GroundView{Width: p.Scene.Terrain.Width, Height: p.Scene.Terrain.Height, Points: p.Scene.Terrain.Points, Patch: patch, Deformation: water.GroundDeformationInactive}}
	if p.Scene.NativePoints != nil {
		if d.Native == nil {
			plan.abort()
			t.Fatal("真实作者缺Native后继")
		}
		if err = d.Native.Validate(p.Scene.NativePoints); err != nil {
			plan.abort()
			t.Fatal("作者Native不是已接纳根的后继", err)
		}
		before.View.Native, before.View.Patch = d.Native.After(), nil
	}
	next := stamp
	next.Revision = d.Revision
	u, err := cliff.HeightUpdate(surface.state, cliff.UpdateInput{Before: before, Next: next, Changes: changes, Limits: cliff.Limits{MaxOwnedBytes: cliff.InstanceBudgetBytes, MaxExportBytes: cliff.InstanceBudgetBytes}})
	if err != nil {
		plan.abort()
		t.Fatal(err)
	}
	// 与B真实Apply相同，荒芜消费同一Before/完整净证及刚完成的真实R6候选。
	bp, err := blight.Update(oldBlight, blight.UpdateInput{Before: before, Changes: changes, Surface: u, Limits: blight.Limits{MaxPoints: uint64(len(p.Scene.Terrain.Points)), MaxQuads: uint64(p.Scene.Terrain.Width-1) * uint64(p.Scene.Terrain.Height-1), MaxOwnedBytes: 16 << 20, MaxExportBytes: 16 << 20}})
	if err != nil || bp.Next == nil {
		plan.abort()
		t.Fatal("受信夹具荒芜候选失败", err)
	}
	newSurface, newBlight := u.Next.Info(), bp.Next.Info()
	if newBlight.SurfaceKey != newSurface.Key || newBlight.LayoutKey != newSurface.LayoutKey || newBlight.GroundStamp != newSurface.GroundStamp || newBlight.GroundStamp != next || newBlight.DefinitionKey != oldBlightInfo.DefinitionKey {
		plan.abort()
		t.Fatal("受信夹具两域下一base或资源身份不同", newBlight, newSurface)
	}
	// 所有候选齐备后才发布；只换夹具Scene自有副本，不把Prepared冷摘要改成暖态。
	sceneBlight := *p.Scene.Blight
	sceneBlight.State = bp.Next
	p.Scene.Blight = &sceneBlight
	publishTerrainMirror(p, plan, u.Next)
	updatePreparedMirror(p, d)
	p.Scene.Revision = d.Revision
	if p.Scene.NativePoints != u.Next.NativePoints() {
		t.Fatal("Surface与Scene未发布同一实际Native")
	}
}

func TestR9ControllerSpecialRecoveryKeepsCheckpointAndTail(t *testing.T) {
	p, doc := r9AppPrepared(t, 1, false)
	definition := p.Special.Definition
	coldBlight, coldBlightInfo := p.Blight.State, p.Blight.State.Info()
	_, surface, err := prepareColdCliffState(p)
	if err != nil {
		t.Fatal(err)
	}
	for n := 0; n < 2; n++ {
		d, e := doc.Apply(editdoc.Meta{CommandID: string(rune('a' + n)), ExpectedRevision: doc.State().Revision}, editdoc.Edit{Height: []editdoc.HeightEdit{{Rect: [4]int{10 + n, 10, 10 + n, 10}, DeltaRaw: 64}}})
		if e != nil {
			t.Fatal(e)
		}
		r9AcceptAuthor(t, p, surface, d)
	}
	if p.Blight.State != coldBlight || p.Blight.State.Info() != coldBlightInfo || coldBlightInfo.GroundStamp.Revision != 1 {
		t.Fatal("夹具暖发布污染了Prepared荒芜冷事实")
	}
	cp, err := render.NewCliffRecoveryState(p.Scene)
	if err != nil {
		t.Fatal(err)
	}
	clock, model, shadow, err := prepareColdModelState(p)
	if err != nil {
		t.Fatal(err)
	}
	if cp.Info().Revision != 3 || surface.state.SpecialRuntime() != definition {
		t.Fatal("未建立真实CP3特殊派生")
	}
	baseKey := surface.state.Info().Key
	fresh := r6ClonePrepared(p)
	var tail []renderTailEntry
	for n := 0; n < 4; n++ {
		meta := editdoc.Meta{CommandID: string(rune('k' + n)), ExpectedRevision: doc.State().Revision}
		var d editdoc.ChangeSet
		var e error
		switch n {
		case 0:
			d, e = doc.Apply(meta, editdoc.Edit{Height: []editdoc.HeightEdit{{Rect: [4]int{0, 0, 16, 16}, DeltaRaw: 1}}})
		case 1:
			d, e = doc.Undo(meta)
		case 2:
			d, e = doc.Redo(meta)
		case 3:
			d, e = doc.Apply(meta, editdoc.Edit{Height: []editdoc.HeightEdit{{Rect: [4]int{10, 10, 10, 10}, DeltaRaw: 1}}})
		}
		if e != nil {
			t.Fatal(e)
		}
		bridged, e := bridgeDelta(d, fresh, fresh.Scene.Revision)
		if e != nil || len(bridged.Terrain) != len(d.Points) {
			t.Fatal("尾经过C桥丢完整点", e)
		}
		updatePreparedMirror(fresh, d)
		fresh.Scene.Revision = d.Revision
		tail = append(tail, renderTailEntry{delta: &d})
	}
	native, err := doc.ReadNativePoints(doc.State().DocID, doc.State().Revision)
	if err != nil || native == nil || native != fresh.Scene.NativePoints {
		t.Fatal("完整四尾终点没有到达Document真实Native", err)
	}
	if err = prepareRenderRecovery(p, fresh, 3, shadow, tail); err != nil {
		t.Fatal(err)
	}
	if _, err = prepareModelRecovery(clock, model, fresh, 3); err != nil {
		t.Fatal(err)
	}
	plan, err := prepareCliffRecovery(p, fresh, 3, cp, surface, cp.Info().CatalogHash)
	if err != nil {
		t.Fatal(err)
	}
	defer plan.abort()
	if fresh.Scene.CliffRecovery != cp || len(fresh.Scene.PendingCliffChanges) != 4 || fresh.Scene.Revision != 7 || surface.state.Info().Key != baseKey || p.Special.Definition != definition || fresh.Cliffs.State.SpecialRuntime() != definition {
		t.Fatal("恢复替换热CP/Definition或截tail")
	}
	for n, d := range fresh.Scene.PendingCliffChanges {
		want := 1
		if n < 3 {
			want = 289
		}
		if len(d.Terrain) != want {
			t.Fatal("受Job小摘要截断", n, len(d.Terrain), want)
		}
	}
	if cp.Info().Revision != 3 || fresh.Scene.FixedShadowState.Revision != 3 || fresh.Scene.ModelRecovery.Info().Revision != 3 {
		t.Fatal("三CP不是同一基底")
	}
	if doc.State().Revision != 7 {
		t.Fatal("真实作者没有完整四尾")
	}
}

func TestR9ControllerSpecialFailureKeepsAuthorAndRetry(t *testing.T) {
	p, doc := r9AppPrepared(t, 1, false)
	cp, surface, err := prepareColdCliffState(p)
	if err != nil {
		t.Fatal(err)
	}
	clock, model, shadow, err := prepareColdModelState(p)
	if err != nil {
		t.Fatal(err)
	}
	candidate := event{doc: doc, prepared: p, modelClock: clock, modelRecovery: model, cliffRecovery: cp, surface: surface}
	c := &Controller{}
	if !c.preserveInitialRenderBase(candidate, shadow, Camera{Revision: 1}) || c.doc != doc || !c.renderBlocked || c.surface != nil || c.surfaceBase != surface {
		t.Fatal("初次GPU失败丢真实冷基底")
	}
	before := bytes.Clone(p.GroundBytes)
	d, err := doc.Apply(editdoc.Meta{CommandID: "author-retained", ExpectedRevision: 1}, editdoc.Edit{Height: []editdoc.HeightEdit{{Rect: [4]int{10, 10, 10, 10}, DeltaRaw: 256}}})
	if err != nil {
		t.Fatal(err)
	}
	if doc.State().Revision != 2 || bytes.Equal(before, append([]byte(nil), p.GroundBytes...)) == false {
		t.Fatal("作者提交提前污染冷镜像")
	}
	// 已完成队列首项核对之后才触发无renderer失败，不以先前blocked状态代替Apply门。
	c.renderBlocked = false
	c.renderTail = []renderTailEntry{{delta: &d}}
	if err = c.apply(event{delta: &d}); err == nil || doc.State().Revision != 2 || !c.renderBlocked || !bytes.Equal(before, p.GroundBytes) {
		t.Fatal("渲染失败回滚作者或半发布镜像", err)
	}
	fresh, err := sceneimport.PrepareRecovery(context.Background(), doc, p)
	if err != nil {
		t.Fatal("真实重读源恢复", err)
	}
	if fresh.Special.Definition != p.Special.Definition || !sceneimport.SameResources(p, fresh) {
		t.Fatal("恢复重Bind/改变源规则")
	}
	if fresh.SpecialUniverse != p.SpecialUniverse || fresh.Special.Definition.ResourceUniverse() != p.SpecialUniverse.Universe || fresh.Cliffs.CatalogBytes != p.Cliffs.CatalogBytes || fresh.Cliffs.CatalogHash != p.Cliffs.CatalogHash || fresh.TopologyReady() {
		t.Fatal("预览恢复重造固定U/冷目录或升级作者资格")
	}
	for _, target := range []string{"war3map.doo", "model0.mdl"} {
		t.Run("真实单源篡改拒绝/"+target, func(t *testing.T) {
			original, e := mpq.Open(doc.State().SourcePath)
			if e != nil {
				t.Fatal(e)
			}
			t.Cleanup(func() { _ = original.Close() })
			names, e := original.Enumerate()
			if e != nil {
				t.Fatal(e)
			}
			newPath := filepath.Join(t.TempDir(), "single-source-change.w3x")
			archive, e := mpq.Create(newPath, 4096)
			if e != nil {
				t.Fatal(e)
			}
			changed := false
			for _, name := range names {
				if strings.EqualFold(name, "(listfile)") || strings.EqualFold(name, "(attributes)") {
					continue
				}
				body, e := original.Read(name)
				if e != nil {
					_ = archive.Close()
					t.Fatal(e)
				}
				if strings.EqualFold(name, target) {
					changed = true
					if target == "war3map.doo" {
						parsed, e := doo.Parse(body)
						if e != nil || len(parsed.Special) < 24 {
							_ = archive.Close()
							t.Fatal("原特殊尾夹具无完整首行", e)
						}
						parsed.Special[12] ^= 1
						body, e = parsed.Build()
						if e != nil {
							_ = archive.Close()
							t.Fatal(e)
						}
					} else {
						body = append(bytes.Clone(body), []byte("\n// 只改变实际模型来源正文，几何声明不变。\n")...)
					}
				}
				if e = archive.Upsert(name, body); e != nil {
					_ = archive.Close()
					t.Fatal(e)
				}
			}
			if e = archive.Close(); e != nil || !changed {
				t.Fatal("没有实际改中单一原资源", e)
			}
			other, e := editdoc.Open(newPath, editdoc.OpenOptions{DocumentID: p.Scene.DocID, WorkDir: t.TempDir(), BrushRules: &p.Rules, Random: r8AppProcess(t)})
			if e != nil {
				t.Fatal(e)
			}
			t.Cleanup(func() { _ = other.Close() })
			if e = bindPreparedNative(other, p); e != nil {
				t.Fatal(e)
			}
			beforeNative, e := other.ReadNativePoints(other.State().DocID, other.State().Revision)
			if e != nil {
				t.Fatal(e)
			}
			candidate, e := sceneimport.PrepareRecovery(context.Background(), other, p)
			afterNative, readErr := other.ReadNativePoints(other.State().DocID, other.State().Revision)
			originalNative, originalErr := doc.ReadNativePoints(doc.State().DocID, doc.State().Revision)
			if e == nil || candidate != nil || readErr != nil || originalErr != nil || beforeNative != afterNative || originalNative != d.Native.After() || p.Special.Definition != fresh.Special.Definition {
				t.Fatal("真实source/raw变化未拒绝或候选污染Doc Native/provenance", e, readErr, originalErr)
			}
		})
	}
	if d.Native == nil || fresh.Scene.NativePoints != d.Native.After() {
		t.Fatal("真实重读未接已提交作者Native")
	}
	updatePreparedMirror(fresh, d)
	fresh.Scene.Revision = d.Revision
	if err = prepareRenderRecovery(p, fresh, 1, shadow, []renderTailEntry{{delta: &d}}); err != nil {
		t.Fatal(err)
	}
	if _, err = prepareModelRecovery(clock, model, fresh, 1); err != nil {
		t.Fatal(err)
	}
	plan, err := prepareCliffRecovery(p, fresh, 1, cp, surface, cp.Info().CatalogHash)
	if err != nil {
		t.Fatal(err)
	}
	plan.abort()
	if surface.state.Info().GroundStamp.Revision != 1 || doc.State().Revision != 2 {
		t.Fatal("候选abort破坏恢复原子性")
	}
	wrong := r6ClonePrepared(fresh)
	wrong.Cliffs.CatalogHash[0]++
	if sceneimport.SameResources(p, wrong) {
		t.Fatal("真实目录漂移被放行")
	}
	if _, err = prepareCliffRecovery(p, wrong, 1, cp, surface, cp.Info().CatalogHash); err == nil {
		t.Fatal("漂移资源仍接纳checkpoint")
	}
	if eventStillCurrent(event{delta: &editdoc.ChangeSet{DocID: "other"}, generation: 2}, 1, "doc") {
		t.Fatal("错Doc/换代事件仍有效")
	}
	if err = doc.Close(); err != nil {
		t.Fatal("正常关闭失败", err)
	}
	if _, err = doc.ReadTerrain(2, [4]int{0, 0, 0, 0}); !errors.Is(err, editdoc.ErrClosed) {
		t.Fatal("关闭后仍可读作者", err)
	}
}
