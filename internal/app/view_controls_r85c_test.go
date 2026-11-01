package app

import (
	"math"
	"testing"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/sceneimport"
)

var r85cMapFog = render.EnvironmentFog{Mode: render.FogLinear, Evaluation: render.FogEvaluationTable, Start: 3000, End: 5000, Density: .5, Color: [3]float32{.1, .2, .3}}

// R85c：雾开关none／map／custom。map直接取地图雾，客户端不必凑参数；读面由当前Fog推出开关。
func TestR85cFogSource(t *testing.T) {
	source := func(s FogSource) *FogSource { return &s }
	for _, bad := range []TerrainViewControl{
		{ExpectedEnvironmentRevision: 1, FogSource: source(FogSourceMap), Fog: &r85cMapFog},
		{ExpectedEnvironmentRevision: 1, FogSource: source(FogSourceNone), Fog: &r85cMapFog},
		{ExpectedEnvironmentRevision: 1, FogSource: source(FogSourceCustom)},
		{ExpectedEnvironmentRevision: 1, FogSource: source("fog")},
	} {
		if err := cloneTerrainViewCommand(&Command{Action: "terrain.view", TerrainView: &bad}); err == nil {
			t.Fatal("非法雾开关组合被接受", *bad.FogSource)
		}
	}
	in := TerrainViewControl{ExpectedEnvironmentRevision: 3, FogSource: source(FogSourceMap)}
	cmd := Command{Action: "terrain.view", TerrainView: &in}
	if err := cloneTerrainViewCommand(&cmd); err != nil || cmd.TerrainView.FogSource == in.FogSource || *cmd.TerrainView.FogSource != FogSourceMap {
		t.Fatal("只带FogSource的正文未被接受或未冻结复制", err)
	}
	e := render.EnvironmentState{Revision: 3, TimeOfDayHours: 12}
	control, err := resolveFogSource(*cmd.TerrainView, r85cMapFog, true)
	if err != nil || control.FogSource != nil || control.Fog == nil || *control.Fog != r85cMapFog {
		t.Fatal("map未换成地图雾", err)
	}
	on, changed, err := planTerrainView(e, control)
	if err != nil || !changed || on.Fog != r85cMapFog || on.Revision != 4 || fogSourceOf(on.Fog, r85cMapFog) != FogSourceMap {
		t.Fatal("开地图雾未生效", err, changed, on.Fog)
	}
	control.ExpectedEnvironmentRevision = 4
	if _, changed, err = planTerrainView(on, control); err != nil || changed {
		t.Fatal("重复开地图雾不是no-op", err)
	}
	control, _ = resolveFogSource(TerrainViewControl{ExpectedEnvironmentRevision: 4, FogSource: source(FogSourceNone)}, r85cMapFog, true)
	off, changed, err := planTerrainView(on, control)
	if err != nil || !changed || off.Fog != (render.EnvironmentFog{}) || fogSourceOf(off.Fog, r85cMapFog) != FogSourceNone {
		t.Fatal("关雾未回零值", err, off.Fog)
	}
	custom := r85cMapFog
	custom.End = 6000
	control, _ = resolveFogSource(TerrainViewControl{ExpectedEnvironmentRevision: 5, FogSource: source(FogSourceCustom), Fog: &custom}, r85cMapFog, true)
	if mine, _, err := planTerrainView(off, control); err != nil || mine.Fog != custom || fogSourceOf(mine.Fog, r85cMapFog) != FogSourceCustom {
		t.Fatal("自定义雾未按正文生效", err)
	}
	p := &sceneimport.Prepared{MapFog: r85cMapFog, Scene: render.InitialScene{Environment: e, Sky: &render.SkySource{Path: "Environment/Sky/BlizzardSky/BlizzardSky.mdx"}}}
	if s := terrainViewSnapshot(p); s.MapFog != r85cMapFog || s.FogSource != FogSourceNone || !s.ShowSky || s.SkyModel != p.Scene.Sky.Path || s.EnvironmentRevision != 3 {
		t.Fatal("读面未暴露地图雾／天空或默认开关不对", s)
	}
}

// R85c：天空开关走同一环境CAS；默认显示，同值为no-op。
func TestR85cShowSky(t *testing.T) {
	hide, show := false, true
	e := render.EnvironmentState{Revision: 7, TimeOfDayHours: 12}
	off, changed, err := planTerrainView(e, TerrainViewControl{ExpectedEnvironmentRevision: 7, ShowSky: &hide})
	if err != nil || !changed || !off.HideSky || off.Revision != 8 || e.HideSky {
		t.Fatal("关天空未生效或改了旧环境", err)
	}
	if _, changed, err = planTerrainView(off, TerrainViewControl{ExpectedEnvironmentRevision: 8, ShowSky: &hide}); err != nil || changed {
		t.Fatal("重复关天空不是no-op", err)
	}
	if on, changed, err := planTerrainView(off, TerrainViewControl{ExpectedEnvironmentRevision: 8, ShowSky: &show}); err != nil || !changed || on.HideSky {
		t.Fatal("开天空未生效", err)
	}
}

// R85c：默认Far 30000；256×256图默认取景收进Far一半，整屏地形不被远裁剪切掉，滚轮两向都能动。
func TestR85cFitCameraFar(t *testing.T) {
	big := FitCamera(editdoc.TerrainSeed{Width: 257, Height: 257})
	off := sub(big.Eye, big.Target)
	distance := length(off)
	pitch := math.Asin(off[2] / distance)
	// 屏幕上沿射线比视轴高FOV/2；着地点的视深＝眼高×cos(FOV/2)/sin(俯角−FOV/2)。
	depth := off[2] * math.Cos(big.FOV/2) / math.Sin(pitch-big.FOV/2)
	if big.Far != DefaultCameraFar || big.Validate() != nil || depth >= big.Far || distance >= big.Far*.9 || big.Eye[2] != 12000 {
		t.Fatal("大图默认相机被远裁剪切掉或无法外推", big, depth, distance)
	}
	small := FitCamera(editdoc.TerrainSeed{Width: 65, Height: 65})
	if small.Far != DefaultCameraFar || math.Abs(small.Eye[2]-0.8*64*128*1.05) > 1e-9 {
		t.Fatal("小图默认取景距离被改动", small)
	}
	for _, c := range []struct {
		before, after, far float64
		want               bool
	}{
		{15945, 15000, 30000, true},
		{26000, 27500, 30000, false},
		{20000, 18000, 5000, true},
		{20000, 22000, 5000, false},
		{20, 14, 30000, false},
		{14, 15, 30000, true},
	} {
		if zoomAllowed(c.before, c.after, c.far) != c.want {
			t.Fatal("滚轮越界判断不对", c)
		}
	}
}
