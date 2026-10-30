package app

import (
	"errors"
	"math"
	"testing"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/sceneimport"
)

func TestR67TerrainViewFogControl(t *testing.T) {
	t.Run("optional_atomic_clone_bits_and_cas", func(t *testing.T) {
		show := false
		fog := render.EnvironmentFog{Mode: render.FogExp, Evaluation: render.FogEvaluationTable, Color: [3]float32{1, 0.25, 0}, End: 1000}
		want := fog
		cmd := Command{Action: "terrain.view", TerrainView: &TerrainViewControl{ExpectedEnvironmentRevision: 7, ShowBlight: &show, Fog: &fog}}
		if err := cloneTerrainViewCommand(&cmd); err != nil {
			t.Fatal(err)
		}
		show = true
		fog.Color[0], fog.Evaluation = 0, render.FogEvaluationVertex
		if *cmd.TerrainView.ShowBlight || *cmd.TerrainView.Fog != want {
			t.Fatal("排队正文借用了调用方可写显示参数", cmd.TerrainView)
		}
		old := render.EnvironmentState{Revision: 7, ShowBlight: true, Terrain: render.LightingState{Directional: []render.DirectionalLight{{Direction: [3]float32{0, 0, 1}}}}}
		next, changed, err := planTerrainView(old, *cmd.TerrainView)
		if err != nil || !changed || next.Revision != 8 || next.ShowBlight || next.Fog != want || old.Revision != 7 || !old.ShowBlight || old.Fog.Mode != render.FogNone {
			t.Fatal("组合显示未作为单个候选保原态／只耗一代", next, changed, err)
		}
		next.Terrain.Directional[0].Direction[2] = 2
		if old.Terrain.Directional[0].Direction[2] != 1 {
			t.Fatal("新显示候选共享原灯数组")
		}
		only := Command{Action: "terrain.view", TerrainView: &TerrainViewControl{ExpectedEnvironmentRevision: 8, Fog: &want}}
		if err := cloneTerrainViewCommand(&only); err != nil || only.TerrainView.ShowBlight != nil {
			t.Fatal("Fog-only被拒或改写为ShowBlight", err)
		}
		same, changed, err := planTerrainView(next, *only.TerrainView)
		if err != nil || changed || same.Revision != 8 || same.ShowBlight || same.Fog != want {
			t.Fatal("同位型Fog耗代或修改未提供字段", same, changed, err)
		}
		minus := want
		minus.Density = math.Float32frombits(0x80000000)
		signed, changed, err := planTerrainView(next, TerrainViewControl{ExpectedEnvironmentRevision: 8, Fog: &minus})
		if err != nil || !changed || signed.Revision != 9 || signed.ShowBlight || math.Float32bits(signed.Fog.Density) != 0x80000000 || math.Float32bits(next.Fog.Density) != 0 {
			t.Fatal("正负零上传位型被当同值或污染旧态", signed, changed, err)
		}
		back := true
		shown, changed, err := planTerrainView(signed, TerrainViewControl{ExpectedEnvironmentRevision: 9, ShowBlight: &back})
		if err != nil || !changed || !shown.ShowBlight || math.Float32bits(shown.Fog.Density) != 0x80000000 || shown.Fog.Evaluation != render.FogEvaluationTable {
			t.Fatal("ShowBlight-only丢失未提供Fog", shown, changed, err)
		}
		disabled := shown.Fog
		disabled.Mode = render.FogNone
		off, changed, err := planTerrainView(shown, TerrainViewControl{ExpectedEnvironmentRevision: shown.Revision, Fog: &disabled})
		if err != nil || !changed || off.Fog.Mode != render.FogNone || off.Fog.Evaluation != render.FogEvaluationTable || math.Float32bits(off.Fog.Density) != 0x80000000 {
			t.Fatal("None重置了显式求值或参数", off, changed, err)
		}
		zero := render.EnvironmentFog{}
		reset, changed, err := planTerrainView(off, TerrainViewControl{ExpectedEnvironmentRevision: off.Revision, Fog: &zero})
		if err != nil || !changed || reset.Fog != zero || !reset.ShowBlight || reset.Revision != off.Revision+1 {
			t.Fatal("完整零值Fog被误作局部patch或丢失未提供ShowBlight", reset, changed, err)
		}
		if _, _, err := planTerrainView(next, TerrainViewControl{ExpectedEnvironmentRevision: 7, Fog: &want}); !errors.Is(err, editdoc.ErrRevisionConflict) {
			t.Fatal("同值Fog绕过过期环境CAS", err)
		}
		full := next
		full.Revision = math.MaxUint64
		if got, changed, err := planTerrainView(full, TerrainViewControl{ExpectedEnvironmentRevision: full.Revision, Fog: &minus}); err == nil || changed || got.Revision != full.Revision || math.Float32bits(got.Fog.Density) != 0 {
			t.Fatal("环境代饱和仍部分接纳", got, changed, err)
		}
		if err := cloneTerrainViewCommand(&Command{Action: "terrain.view", TerrainView: &TerrainViewControl{ExpectedEnvironmentRevision: 1}}); err == nil {
			t.Fatal("空显示正文被接纳")
		}
	})
	t.Run("same_doc_warm_environment_copy", func(t *testing.T) {
		fog := render.EnvironmentFog{Mode: render.FogExp2, Evaluation: render.FogEvaluationTable, Color: [3]float32{0.25, 0.5, 1}, Start: math.Float32frombits(0x80000000), End: 1000, Density: 0.012}
		previous := &sceneimport.Prepared{Blight: &sceneimport.PreparedBlight{CatalogHash: render.AssetKey{1}}, Scene: render.InitialScene{DocID: "doc", Environment: render.EnvironmentState{Revision: 9, Fog: fog, ShowBlight: true, Terrain: render.LightingState{Directional: []render.DirectionalLight{{Direction: [3]float32{0, 0, 1}}}}}}}
		fresh := &sceneimport.Prepared{Blight: &sceneimport.PreparedBlight{CatalogHash: render.AssetKey{1}}, Scene: render.InitialScene{DocID: "doc", Environment: render.EnvironmentState{Revision: 1}}}
		if err := restoreTerrainView(previous, fresh); err != nil || fresh.Scene.Environment.Revision != 9 || fresh.Scene.Environment.Fog != fog || math.Float32bits(fresh.Scene.Environment.Fog.Start) != 0x80000000 || !fresh.Scene.Environment.ShowBlight {
			t.Fatal("同Doc暖恢复丢失Fog／原位型／共同环境代", fresh.Scene.Environment, err)
		}
		fresh.Scene.Environment.Fog.Color[0] = 1
		fresh.Scene.Environment.Terrain.Directional[0].Direction[2] = 3
		if previous.Scene.Environment.Fog.Color[0] != 0.25 || previous.Scene.Environment.Terrain.Directional[0].Direction[2] != 1 {
			t.Fatal("恢复结果借用了原环境可写正文")
		}
		// 本子只证现有暖复制；真实保存与新PID冷建由公开流程另验。
	})
}
