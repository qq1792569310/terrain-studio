package app

import (
	"context"
	"math"
	"strings"
	"testing"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/sceneimport"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/mdx"
	"terrainstudiokaijuv3/internal/war3/weather"
)

// R85f：开图机位照KKWE map2开图实测VIEW：目标为中心点地面，距离1650、俯角56°、朝北。
// 期望由work50 notes/n6 §2的VIEW矩阵（3×3＋平移(0,−65.9848,1747.82629)）给出，不从产品输出回填。
func TestR85fFitCameraKKWEPose(t *testing.T) {
	seed := editdoc.TerrainSeed{Width: 5, Height: 6, CenterX: -256, CenterY: -384, Points: make([]byte, 5*6*7)}
	// 中心点(2,2)：raw 8664，作者高度(8664−8192)/4＝118，即map2中心地面高。
	off := (2*5 + 2) * 7
	seed.Points[off], seed.Points[off+1] = byte(8664&0xff), byte(8664>>8)
	c := FitCamera(seed)
	if c.Target != [3]float64{0, -128, 118} || c.Validate() != nil || c.FOV != math.Pi/4 || c.Near != 1 || c.Far != DefaultCameraFar || c.Revision != 1 {
		t.Fatal("开图目标不是中心点地面或投影默认值不对", c)
	}
	// 按D3D观察矩阵的平移＝−(眼·右, 眼·上, 眼·前)，相对目标换到map2原点后与实测对照。
	pitch := 56 * math.Pi / 180
	up, forward := [3]float64{0, math.Sin(pitch), math.Cos(pitch)}, [3]float64{0, math.Cos(pitch), -math.Sin(pitch)}
	eye := sub(c.Eye, [3]float64{c.Target[0], c.Target[1], 0})
	if math.Abs(eye[0]) > 1e-9 || math.Abs(-dot(eye, up)-(-65.9848)) > 0.05 || math.Abs(-dot(eye, forward)-1747.82629) > 0.05 {
		t.Fatal("开图机位与KKWE map2实测VIEW不符", eye, -dot(eye, up), -dot(eye, forward))
	}
	if d := length(sub(c.Eye, c.Target)); math.Abs(d-DefaultCameraDistance) > 1e-9 {
		t.Fatal("开图距离不是1650", d)
	}
}

// R85f：带地形调度的图冷首帧还没有发布格，地表包围盒是零盒；开图目标仍取中心点实际地表高度，眼在地面上方。
func TestR85fColdScheduledFitTargetsGround(t *testing.T) {
	p, _ := r10AppFixtureKind(t, false, true)
	if !p.RampReady() || !p.Cliffs.State.Scheduled() {
		t.Fatal("夹具不是带地形调度的冷首帧")
	}
	s, err := newTerrainSurface(p)
	if err != nil {
		t.Fatal(err)
	}
	if s.nodes[s.root].padding[0] != 0 || s.nodes[s.root].bounds != (cliff.AABB{}) {
		t.Fatal("冷首帧前置不符：地表根已有发布格", s.nodes[s.root])
	}
	w := p.Terrain.Width
	center, err := p.Cliffs.State.Point(cliff.PointID((p.Terrain.Height-1)/2*w + (w-1)/2))
	if err != nil || center.Position[2] == 0 {
		t.Fatal("夹具中心点高度为0，区分不出零盒", center, err)
	}
	c := fitTerrainCamera(p)
	if c.Target != surfaceVec64(center.Position) || c.Validate() != nil {
		t.Fatal("冷首帧开图目标不是中心点实际地表", c, center.Position)
	}
	if c.Eye[2]-c.Target[2] < 1300 || math.Abs(length(sub(c.Eye, c.Target))-DefaultCameraDistance) > 1e-9 {
		t.Fatal("冷首帧眼不在地面上方", c)
	}
}

// R85f：地图天气预览若是打开时才建起天气系统，关闭时整体丢掉，区域、发射器、粒子计数归零；
// 打开前已有显式weather建的系统时，关闭照R85d恢复打开前宿主，显式区域保留。
func TestR85fMapWeatherCloseDropsPreviewSystem(t *testing.T) {
	toggle := func(t *testing.T, f *r71AppFixture, show bool) (bool, WeatherSnapshot, []weather.EmitterRef, []weather.EmitterRef) {
		t.Helper()
		var needs []weather.CreationNeed
		if show {
			for _, m := range f.p.MapWeather {
				needs = append(needs, weather.CreationNeed{Effect: weather.EffectID(m.Effect)})
			}
		}
		quality := uint32(0)
		if f.fx.weather != nil {
			quality = f.fx.weather.quality
		}
		addition, err := sceneimport.PrepareWeatherResources(context.Background(), f.doc, f.p, needs, quality)
		if err != nil {
			t.Fatal(err)
		}
		var created, retired []weather.EmitterRef
		changed, summary, err := f.owner.applyMapWeather(context.Background(), f.fx, &mapWeatherWork{show: show, prepared: f.p, addition: addition}, weatherStamp(f.fx, f.clock.revision+1, f.clock.lastSerial+1, 1, 0), func(c, r []weather.EmitterRef) {
			created, retired = append(created, c...), append(retired, r...)
		})
		if err != nil {
			t.Fatal(err)
		}
		if changed {
			f.clock.revision++
			f.clock.lastSerial++
			f.p.Weather = mapWeatherCatalog(f.fx)
		}
		return changed, summary, created, retired
	}
	t.Run("preview_built_system_dropped", func(t *testing.T) {
		f := r71AppOpen(t)
		f.p.MapWeather = []sceneimport.MapWeather{{Rect: [4]float32{-1000, -1000, -600, -600}, Effect: [4]byte{'R', 'A', '7', '1'}, Region: 0}}
		changed, s, created, _ := toggle(t, f, true)
		if !changed || !s.MapWeatherShown || s.RegionCount != 1 || s.EmitterCount == 0 || len(created) == 0 {
			t.Fatal("打开地图天气前置不符", s)
		}
		// 走owner自动步进出生粒子，关闭时才有存活粒子可冻结。
		f.owner.weatherDelta, f.owner.weatherDeltaPresent = .25, true
		if s, err := f.owner.weatherHostRound(context.Background(), f.fx, mdx.PRE2ClockStamp{SimulationRevision: f.clock.revision, SampleSerial: f.clock.lastSerial}, true); err != nil || s.AliveCount == 0 {
			t.Fatal("预览打开后owner步进未出生粒子", err, s)
		}
		changed, s, _, retired := toggle(t, f, false)
		if !changed || s != (WeatherSnapshot{}) || f.fx.weather != nil || f.p.Weather != nil {
			t.Fatal("关闭预览建的天气未整体丢掉、计数未归零", s)
		}
		left := map[weather.EmitterRef]bool{}
		for _, ref := range created {
			left[ref] = true
		}
		for _, ref := range retired {
			delete(left, ref)
		}
		if len(retired) != len(created) || len(left) != 0 {
			t.Fatal("渲染侧发射器未全部退役", len(created), len(retired))
		}
		if changed, _, _, _ = toggle(t, f, false); changed {
			t.Fatal("重复关闭不是no-op")
		}
		// 丢掉后可再打开、再丢掉；ProfileID从头分配。
		if changed, s, created, _ = toggle(t, f, true); !changed || s.RegionCount != 1 || len(created) == 0 || created[0].ProfileID != 1 {
			t.Fatal("丢掉后再打开不符", s, created)
		}
		if changed, s, _, _ = toggle(t, f, false); !changed || s != (WeatherSnapshot{}) || f.p.Weather != nil {
			t.Fatal("再次关闭未整体丢掉", s)
		}
		if _, _, err := f.owner.describeWeather(context.Background(), f.fx, f.p, r71AppAdd(false), 1); err == nil || !strings.Contains(err.Error(), "显式Initial") {
			t.Fatal("丢掉后显式weather没有回到首次需Initial", err)
		}
		// 预览用质量0；丢掉后显式Initial另取质量1也照首次规则可用，不被旧目录质量卡住。
		add := r71AppAdd(true)
		add.Initial.TextureRelativeQuality = 1
		if got, _ := f.call(t, add); got.Handle == 0 || f.fx.weather.system.Info().RegionCount != 1 || f.fx.weather.quality != 1 {
			t.Fatal("丢掉后显式weather带Initial不可用")
		}
	})
	t.Run("explicit_system_restored", func(t *testing.T) {
		f := r71AppOpen(t)
		f.call(t, r71AppAdd(true))
		before := f.fx.weather.system.Info()
		f.p.MapWeather = []sceneimport.MapWeather{{Rect: [4]float32{-1000, -1000, -600, -600}, Effect: [4]byte{'S', 'N', '7', '1'}, Region: 0}}
		if changed, s, _, _ := toggle(t, f, true); !changed || s.RegionCount != 2 {
			t.Fatal("显式天气上打开地图天气前置不符", s)
		}
		changed, s, _, _ := toggle(t, f, false)
		if !changed || f.fx.weather == nil || s.MapWeatherShown || s.RegionCount != 1 || s.EmitterCount != before.EmitterCount || s.ManagerGate != before.ManagerGate || s.UseOwnerStep {
			t.Fatal("显式weather建的系统关闭预览后未保留或未恢复宿主", s, before)
		}
	})
}
