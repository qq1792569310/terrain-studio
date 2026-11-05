package app

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/mpq"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/sceneimport"
	"terrainstudiokaijuv3/internal/war3/doo"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

type r42HostConsumer struct {
	HasGeometry, HasPRE2 bool
}

// R46调度用例借用R42独立CPU表的geos_mixed_single源（GEOS＋PRE2＋RIBB，1752B），冻结为testdata样本；预期仍由调用方直接断言。
func r42HostSource(t *testing.T) ([]byte, r42HostConsumer) {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("testdata", "r42-geos-mixed-single.mdx"))
	if err != nil {
		t.Fatal(err)
	}
	return body, r42HostConsumer{HasGeometry: true, HasPRE2: true}
}

// 沿完整R36母本；反斜纹理名经MPQ及Document公开层回读，不以Upsert成功代替接纳。
func r42HostPrepared(t *testing.T, owner *ProcessRuntime, id string, derived bool) (*sceneimport.Prepared, *editdoc.Document) {
	t.Helper()
	body, spec := r42HostSource(t)
	base, previous := r36HostPrepared(t, true, !derived)
	original, err := os.ReadFile(previous.State().SourcePath)
	if err != nil {
		t.Fatal(err)
	}
	pixel, err := previous.ReadOriginalMember("native.tga")
	if err != nil {
		t.Fatal(err)
	}
	model, err := mdx.ParseSource(body)
	if err != nil || len(model.RibbonEmitters) != 1 || (len(model.ParticleEmitters2) != 0) != spec.HasPRE2 || (len(model.Geosets) != 0) != spec.HasGeometry {
		t.Fatal("R42输入不是冻结实际四消费者形态", id, err)
	}
	filename := filepath.Join(t.TempDir(), "r42-ribb-host.w3x")
	if err = os.WriteFile(filename, original, 0600); err != nil {
		t.Fatal(err)
	}
	member := "ordinary0.mdx"
	if derived {
		member = "shore\\good\\good0.mdl"
	}
	members := r41HostMemberExpectations(t, member, body, pixel, model)
	if derived {
		// 沿R15真实Prepare的完整CLIF行补齐调度资源，不手造Topology或材质Universe。
		members[`terrainart\clifftypes.slk`] = []byte("ID;PWXL;N;E\nC;X1;Y1;K\"ID\"\nC;X2;K\"cliffModelDir\"\nC;X3;K\"rampModelDir\"\nC;X4;K\"groundTile\"\nC;X5;K\"upperTile\"\nC;X6;K\"texDir\"\nC;X7;K\"texFile\"\nC;X1;Y2;K\"CLIF\"\nC;X2;K\"Cliffs\"\nC;X3;K\"CliffTrans\"\nC;X4;K\"Ldrt\"\nC;X5;K\"Ldrt\"\nC;X6;K\"replacement\"\nC;X7;K\"cliff\"\n")
	}
	archive, err := mpq.OpenRW(filename)
	if err != nil {
		t.Fatal(err)
	}
	for name, expected := range members {
		if err = archive.Upsert(name, expected); err != nil {
			_ = archive.Close()
			t.Fatal(err)
		}
	}
	if err = archive.Close(); err != nil {
		t.Fatal(err)
	}
	r41HostArchiveMembers(t, filename, id, members)
	if err = previous.Close(); err != nil {
		t.Fatal(err)
	}
	prepared, document := r40HostOpen(t, filename, base, "r42-ribb-host", owner.random)
	r41HostDocumentMembers(t, document, id, members)
	if derived {
		var fact sceneimport.TopologyPreparationFact
		if prepared.Cliffs != nil {
			fact = prepared.Cliffs.TopologyPreparation
		}
		if !prepared.TopologyReady() || !prepared.RampReady() || prepared.Scene.NativePoints == nil {
			t.Fatalf("R42派生调度缺完整Topology/Ramp/Native前提：id=%s fact=%+v", id, fact)
		}
		runtime, err := document.TerrainRuntime(prepared.Scene.DocID, prepared.Scene.Revision)
		if err != nil || runtime.Surface == nil || !runtime.Surface.Scheduled() || runtime.Surface != prepared.Cliffs.State || runtime.Catalog != prepared.Cliffs.Topology.Catalog || runtime.NativePoints != prepared.Scene.NativePoints || runtime.Materials != prepared.Ramp.Universe || runtime.Blight != prepared.Scene.Blight.State {
			t.Fatalf("R42派生调度未接纳同根完整Terrain/Schedule/Materials：id=%s fact=%+v runtime=%+v err=%v", id, fact, runtime, err)
		}
		if prepared.Shore == nil || !prepared.Shore.Complete() || !prepared.Shore.UsesGameStand() {
			t.Fatal("R42缺真实完整Game岸浪目录")
		}
		for _, family := range prepared.Shore.Families {
			if family.DeclaredCount != 1 || len(family.Slots) != 1 || family.Slots[0].State != sceneimport.ShoreSlotReady || family.Slots[0].Asset.Ribbon == nil || family.Slots[0].Asset.RibbonVisibilityDomain != mdx.RIBBVisibilityGame {
				t.Fatal("R42三族完整槽或独立域未接纳")
			}
		}
	} else {
		r42HostOrdinary(t, prepared, document, id, body, spec)
	}
	return prepared, document
}

func r42HostOrdinary(t *testing.T, p *sceneimport.Prepared, d *editdoc.Document, id string, body []byte, spec r42HostConsumer) render.Object {
	t.Helper()
	raw, err := d.ReadOriginalMember("war3map.doo")
	if err != nil {
		t.Fatal(err)
	}
	disk, err := doo.Parse(raw)
	if err != nil || disk == nil || len(disk.Entries) != 1 || disk.Entries[0].TypeID != ([4]byte{'R', '0', '3', '6'}) || disk.Entries[0].Life != 255 {
		t.Fatal("R42普通DOO真实前提不同", id, err)
	}
	authors := d.QueryPlacements([4]float32{-4096, -4096, 4096, 4096})
	profile, found := p.FindProfile([4]byte{'R', '0', '3', '6'}, 0)
	if !found || !profile.Ready || !profile.Editable || profile.Error != "" || profile.ConsumerReason != "" || len(authors) != 1 || len(p.Placements) != 1 || len(p.Scene.Objects) != 1 {
		t.Fatalf("R42普通资源未接纳 id=%s Profile=%+v authors=%+v Objects=%+v", id, profile, authors, p.Scene.Objects)
	}
	selected, err := d.ReadOriginalMember(profile.Path)
	if err != nil || !bytes.Equal(selected, body) {
		t.Fatal("R42普通选源不等独立body", id, profile.Path, err)
	}
	object := p.Scene.Objects[0]
	if object.ID.Slot != authors[0].Handle.Slot || object.ID.Generation != authors[0].Handle.Generation || object.Asset != profile.Asset || object.ModelSourceKey != profile.ModelSourceKey {
		t.Fatal("R42权威作者/Scene/profile完整绑定不同", id)
	}
	matched := 0
	for _, asset := range p.Scene.Models {
		if asset.Key != object.Asset || asset.SourceKey != object.ModelSourceKey {
			continue
		}
		matched++
		wantPRE2 := mdx.PRE2VisibilityLegacy
		if spec.HasPRE2 {
			wantPRE2 = mdx.PRE2VisibilityGame
		}
		if asset.Ribbon == nil || (asset.Definition != nil) != spec.HasGeometry || (asset.PRE2 != nil) != spec.HasPRE2 || asset.NodeDomain != mdx.ClassicNodeGameArithmetic || asset.VisibilityDomain != wantPRE2 || asset.RibbonVisibilityDomain != mdx.RIBBVisibilityGame || asset.RuntimeSourceKey == (render.LogicalSourceKey{}) {
			t.Fatal("R42普通实际消费者/独立域/来源不同", id)
		}
	}
	if matched != 1 {
		t.Fatal("R42普通Asset/Source未唯一匹配", id, matched)
	}
	return object
}

func r42HostMaintain(t *testing.T, p *sceneimport.Prepared, d *editdoc.Document, owner *ProcessRuntime, fx *effectDocument, clock *playbackClock, cycle uint64, visible bool) {
	t.Helper()
	runtime, err := d.TerrainRuntime(d.State().DocID, d.State().Revision)
	if err != nil {
		t.Fatal(err)
	}
	request := r11Request(runtime.Surface, cycle, 1)
	if !visible {
		request.Camera.Planes[0][3] = 16384
	}
	input, err := scheduleWorkerInput(runtime, request)
	if err != nil {
		t.Fatal("R42合法scheduled前提未接纳", err)
	}
	change, err := d.PlanMaintenance(editdoc.Meta{CommandID: "r42-schedule-" + time.Duration(cycle).String(), ExpectedRevision: runtime.Revision, TerrainOrder: input.AfterOrder}, input)
	if err != nil {
		t.Fatal("R42真实调度维护失败", err)
	}
	// 沿R21完整CPU接纳顺序：桥与候选仍读旧根，成功后再发布Plan.NativeAfter。
	surface, err := newTerrainSurface(p)
	if err != nil {
		t.Fatal(err)
	}
	delta, err := bridgeDelta(change, p, p.Scene.Revision)
	if err != nil {
		t.Fatal(err)
	}
	plan, err := planTerrainDelta(surface, p, delta)
	if err != nil {
		t.Fatal(err)
	}
	if fx != nil {
		if err = owner.maintainEffects(context.Background(), fx, delta); err != nil {
			t.Fatal(err)
		}
		if err = clock.apply(delta); err != nil {
			t.Fatal(err)
		}
	}
	if err = publishWaterMirror(p, clock, change.Terrain); err != nil {
		t.Fatal(err)
	}
	publishTerrainMirror(p, plan, change.Terrain.AfterSurface())
	p.Scene.Blight.State = change.Terrain.AfterBlight()
	p.Blight.State = p.Scene.Blight.State
	updatePreparedMirror(p, change)
	p.Scene.Revision = change.Revision
	accepted, err := d.TerrainRuntime(p.Scene.DocID, p.Scene.Revision)
	if err != nil || accepted.NativePoints == nil || accepted.NativePoints != p.Scene.NativePoints || accepted.NativePoints != change.Terrain.NativeAfter() || accepted.Surface == nil || accepted.Surface != p.Cliffs.State || accepted.Surface != p.Scene.Cliffs.State || accepted.Blight == nil || accepted.Blight != p.Scene.Blight.State || accepted.Blight != p.Blight.State || accepted.Schedule.Order != input.AfterOrder || accepted.Surface.ScheduleInfo().Order != input.AfterOrder {
		t.Fatal("R42完整CPU接纳未发布同Doc的Native/Surface/Blight/Order", accepted, err)
	}
}
