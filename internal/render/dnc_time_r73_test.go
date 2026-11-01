package render

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"kaijuengine.com/engine"
	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

type R73DNCDomain struct {
	Ambient, Diffuse [3]float32
	DirectionalCount int
}

type R73DNCSample struct {
	Hour                                                           float32
	GlobalElapsedMS                                                uint32
	FrameMS                                                        int32
	NativePoint, RawRendererDirection, NormalizedRendererDirection [3]float32
	Terrain, Unit                                                  R73DNCDomain
}

type R73DNCControl struct {
	Case                   string
	Pixel                  [2]int
	RGBA                   [4]byte
	WithoutTranslationRGBA *[4]byte
}

type R73DNCOracle struct {
	SchemaVersion                                                     int
	Policy, Version, TerrainFile, UnitFile, TerrainSource, UnitSource string
	Scaled, Day                                                       float32
	GlobalDurationMS                                                  uint32
	Samples                                                           struct{ NoonCold, Noon, MidnightHidden, Midnight R73DNCSample }
	Width, Height                                                     int
	View, Projection                                                  [16]float32
	Eye, Target, Direction                                            [3]float32
	Clear                                                             [4]float32
	ModelVertices, ModelNormals                                       [3][3]float32
	SourceIndices                                                     [3]uint16
	ModelWorldX                                                       [2]float32
	TextureRGBA, Tolerance                                            [4]byte
	Controls                                                          []R73DNCControl
	SceneCount, ImageCopyCount, CheckedPixels                         int
	NativePixelGold                                                   bool
}

// 两份源及其数值在执行函数前由独立表固定。
func R73TestReadOracle(t testing.TB) (R73DNCOracle, string) {
	t.Helper()
	path := os.Getenv("TERRAIN_V3_R73_EXPECTED_PATH")
	want, err := filepath.Abs(filepath.Join("..", "..", "tmp", "native-render-resume-20261031-r73-r74", "b", "gpu-expected-r0.json"))
	if err != nil || !filepath.IsAbs(path) || !strings.EqualFold(filepath.Clean(path), want) {
		t.Fatal("R73缺唯一独立预期路径", path, err)
	}
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var o R73DNCOracle
	if err = json.Unmarshal(body, &o); err != nil {
		t.Fatal(err)
	}
	if o.SchemaVersion != 1 || o.Policy != "r73-native-dnc-time-independent-r0" || o.Version != "0.17.47" ||
		o.TerrainFile != "r73-terrain.mdl" || o.UnitFile != "r73-unit.mdl" || o.TerrainSource == "" || o.UnitSource == "" || o.TerrainSource == o.UnitSource ||
		o.Scaled != 2 || o.Day != 24 || o.GlobalDurationMS != 2000 || o.Width != 512 || o.Height != 512 ||
		o.SceneCount != 1 || o.ImageCopyCount != 1 || o.CheckedPixels != 3 || o.NativePixelGold || len(o.Controls) != 3 {
		t.Fatal("R73独立源或规模不符")
	}
	// R89b：DNC方向只取节点线性部分（KKWE实测，见mdx/dnc_direction_r89b_test.go）。夹具灯只有平移轨，
	// 午夜方向与正午同为-Z；GPU控点改取表内withoutTranslationRGBA。
	for _, s := range []*R73DNCSample{&o.Samples.MidnightHidden, &o.Samples.Midnight} {
		s.NativePoint, s.RawRendererDirection, s.NormalizedRendererDirection = o.Samples.Noon.NativePoint, o.Samples.Noon.RawRendererDirection, o.Samples.Noon.NormalizedRendererDirection
	}
	for i := range o.Controls {
		if c := &o.Controls[i]; c.WithoutTranslationRGBA != nil {
			c.RGBA = *c.WithoutTranslationRGBA
		}
	}
	return o, path
}

// 仅把真实正文交给公开parser和Game DNC编译入口。
func R73TestDefinitions(t testing.TB, o R73DNCOracle) ([2]*mdx.DNCDefinition, [2]*mdx.DNCState, [2]DNCBinding) {
	t.Helper()
	var definitions [2]*mdx.DNCDefinition
	var states [2]*mdx.DNCState
	var bindings [2]DNCBinding
	for i, source := range [2]string{o.TerrainSource, o.UnitSource} {
		parsed, err := mdx.ParseMDLSource([]byte(source))
		if err != nil {
			t.Fatal("R73真实LIGHT文本解析失败", i, err)
		}
		key := mdx.ClassicDefinitionKey(sha256.Sum256([]byte(source)))
		definitions[i], err = mdx.CompileDNCGame(parsed, key, mdx.ClassicCompileOptions{Format: mdx.ClassicTextMDL, Target: mdx.ClassicKKWEEditorD3D8}, mdx.DNCCompileConfig{ScaledAnimTime: o.Scaled, DayHours: o.Day})
		if err != nil {
			t.Fatal("R73真实DNC编译失败", i, err)
		}
		info := definitions[i].Info()
		if info.SourceSHA != key || info.Key == (mdx.ClassicDefinitionKey{}) || info.LightCount != 1 {
			t.Fatal("R73源身份或LIGHT数量不同", i, info)
		}
		bindings[i] = DNCBinding{DefinitionKey: info.Key, SourceSHA: info.SourceSHA}
		states[i], err = definitions[i].NewState()
		if err != nil {
			t.Fatal("R73真实DNC状态创建失败", i, err)
		}
	}
	return definitions, states, bindings
}

// 固定hour和独立global，检查公开快照的原方向与两域颜色。
func R73TestPrepare(t testing.TB, defs [2]*mdx.DNCDefinition, before [2]*mdx.DNCState, stamp mdx.RibbonFrameStamp, envRevision uint64, sample R73DNCSample) ([2]*mdx.DNCState, [2]*mdx.DNCSnapshot) {
	t.Helper()
	var next [2]*mdx.DNCState
	var snapshots [2]*mdx.DNCSnapshot
	for i := range defs {
		var err error
		next[i], snapshots[i], err = defs[i].Prepare(before[i], mdx.DNCPrepareInput{Stamp: stamp, EnvironmentRevision: envRevision, Hour: sample.Hour, GlobalElapsedMS: sample.GlobalElapsedMS})
		if err != nil {
			t.Fatal("R73真实DNC准备失败", i, err)
		}
		info := snapshots[i].Info()
		definition := defs[i].Info()
		if info.Stamp != stamp || info.DefinitionKey != definition.Key || info.SourceSHA != definition.SourceSHA || info.EnvironmentRevision != envRevision ||
			info.Hour != sample.Hour || info.Time.Sequence != 0 || info.Time.FrameMS != sample.FrameMS || info.Time.GlobalElapsedMS != sample.GlobalElapsedMS {
			t.Fatal("R73真实快照时间或来源不符", i, info)
		}
		want := [2]R73DNCDomain{sample.Terrain, sample.Unit}[i]
		light := snapshots[i].Lighting()
		if light.Ambient != want.Ambient || len(light.Directional) != want.DirectionalCount {
			t.Fatal("R73真实灯数或环境光不同", i, light, want)
		}
		if want.DirectionalCount == 1 && (light.Directional[0].Direction != sample.NativePoint || light.Directional[0].Diffuse != want.Diffuse) {
			t.Fatal("R73原生点变换或漫反射不同", i, light.Directional[0], sample)
		}
	}
	environment, err := DNCEnvironment(EnvironmentState{}, snapshots)
	if err != nil {
		t.Fatal("R73轴映射失败", err)
	}
	for i, domain := range [2]LightingState{environment.Terrain, environment.Unit} {
		if len(domain.Directional) != 0 && domain.Directional[0].Direction != sample.RawRendererDirection {
			t.Fatal("R73原方向轴映射不同", i, domain.Directional[0].Direction, sample.RawRendererDirection)
		}
	}
	return next, snapshots
}

func R73TestView(o R73DNCOracle, revision uint64) ViewState {
	return ViewState{Revision: revision, Width: uint32(o.Width), Height: uint32(o.Height), View: o.View, Projection: o.Projection, Clear: o.Clear,
		NativeCamera: mdx.ClassicCamera{Present: true, Eye: o.Eye, Target: o.Target, Direction: o.Direction}}
}

func r73Words(v [3]float32) (result [3]string) {
	for i := range v {
		result[i] = fmt.Sprintf("%08x", math.Float32bits(v[i]))
	}
	return
}

// 复用既有R70包和模型几何检查，期望仅取独立R73表。
func R73TestR70Oracle(o R73DNCOracle) R70DNCOracle {
	s := o.Samples.Midnight
	return R70DNCOracle{
		Terrain:       R70DNCExpectedDomain{AmbientWords: r73Words(s.Terrain.Ambient), DiffuseWords: r73Words(s.Terrain.Diffuse), Direction: s.NormalizedRendererDirection},
		Unit:          R70DNCExpectedDomain{AmbientWords: r73Words(s.Unit.Ambient), DiffuseWords: r73Words(s.Unit.Diffuse), Direction: s.NormalizedRendererDirection},
		ModelVertices: o.ModelVertices, ModelNormals: o.ModelNormals, SourceIndices: o.SourceIndices,
	}
}

func R73TestInspectPacket(t testing.TB, r *Renderer, p rendering.SceneFramePacket, o R73DNCOracle, twoModels bool) R70DNCFlightFact {
	return R70TestInspectPacket(t, r, p, R73TestR70Oracle(o), twoModels)
}

func r73CheckUniform(t testing.TB, b []byte, sample R73DNCSample) {
	t.Helper()
	if len(b) != frameUniformBytes {
		t.Fatal("R73实际环境页长度不同", len(b))
	}
	for i, domain := range [2]R73DNCDomain{sample.Terrain, sample.Unit} {
		for j := 0; j < 3; j++ {
			for _, item := range []struct {
				offset int
				want   float32
			}{{80 + i*16 + j*4, domain.Ambient[j]}, {240 + i*256 + j*4, domain.Diffuse[j]}} {
				if got := math.Float32frombits(binary.LittleEndian.Uint32(b[item.offset:])); got != item.want {
					t.Fatal("R73环境颜色不同", item.offset, got, item.want)
				}
			}
			if domain.DirectionalCount == 1 {
				got := math.Float32frombits(binary.LittleEndian.Uint32(b[112+i*256+j*4:]))
				if got != sample.NormalizedRendererDirection[j] {
					t.Fatal("R73归一化方向不同", i, j, got, sample.NormalizedRendererDirection[j])
				}
			}
		}
		if got := math.Float32frombits(binary.LittleEndian.Uint32(b[624+i*4:])); got != float32(domain.DirectionalCount) {
			t.Fatal("R73灯数不同", i, got)
		}
	}
	if math.Float32frombits(binary.LittleEndian.Uint32(b[632:])) != 1 {
		t.Fatal("R73启灯门未冻结")
	}
}

func r73CPUPacket(t *testing.T, r *Renderer, defs [2]*mdx.DNCDefinition, states [2]*mdx.DNCState, sample R73DNCSample) ([2]*mdx.DNCState, rendering.SceneFramePacket) {
	t.Helper()
	serial := r.lastSampleSerial + 1
	stamp := mdx.RibbonFrameStamp{DocID: r.scene.docID, Revision: r.scene.revision, TerrainOrder: r.scene.terrainBoundary.order, SimulationRevision: r.modelState.SimulationRevision, SampleSerial: serial, CameraRevision: r.view.Revision}
	next, snapshots := R73TestPrepare(t, defs, states, stamp, r.scene.environment.Revision, sample)
	input := ModelFrameInput{DocID: stamp.DocID, SimulationRevision: stamp.SimulationRevision, SampleSerial: serial, GlobalElapsedMS: sample.GlobalElapsedMS, Times: classicTestTime{global: sample.GlobalElapsedMS}, DNC: snapshots}
	if err := r.PrepareModelFrame(input); err != nil {
		t.Fatal("R73帧采样失败", err)
	}
	packets, err := r.CaptureSceneFrame(engine.RenderFrame{Width: int32(r.view.Width), Height: int32(r.view.Height)})
	if err != nil || len(packets) != 1 {
		t.Fatal("R73帧冻结失败", err, len(packets))
	}
	packet := packets[0]
	cameraCount, modelCount := 0, 0
	for _, upload := range packet.Uploads {
		if upload.Target.Resource == r.camera {
			cameraCount++
			r73CheckUniform(t, upload.Source, sample)
		}
		for _, page := range r.modelPages {
			if upload.Target.Resource == page.uniform {
				modelCount++
				r73CheckUniform(t, upload.Source, sample)
			}
		}
	}
	if cameraCount != 1 || modelCount != 1 {
		t.Fatal("R73相机和模型页上传数不同", cameraCount, modelCount)
	}
	return next, packet
}

func TestR73DNCTimeRenderConsumers(t *testing.T) {
	o, _ := R73TestReadOracle(t)
	defs, states, bindings := R73TestDefinitions(t, o)
	scene := testScene(9)
	coldStamp := mdx.RibbonFrameStamp{DocID: scene.DocID, Revision: scene.Revision, SimulationRevision: scene.ModelState.SimulationRevision}
	_, cold := R73TestPrepare(t, defs, states, coldStamp, 1, o.Samples.NoonCold)
	var err error
	scene.Environment, err = DNCEnvironment(scene.Environment, cold)
	if err != nil {
		t.Fatal(err)
	}
	scene.DNCBindings = bindings
	resources := newFakeResources()
	r := newRenderer(resources, 11)
	r.camera = resources.ref()
	if err = r.SetView(testView()); err != nil {
		t.Fatal(err)
	}
	if err = r.Open(scene); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if e := r.Close(); e != nil {
			t.Error(e)
		}
	}()
	states, old := r73CPUPacket(t, r, defs, states, o.Samples.Noon)
	oldBody := append([]byte(nil), r.modelFrame.uniform...)
	oldUploads := make([][]byte, len(old.Uploads))
	for i, upload := range old.Uploads {
		oldUploads[i] = append([]byte(nil), upload.Source...)
	}
	_, control := R73TestPrepare(t, defs, states, coldStamp, 2, o.Samples.MidnightHidden)
	environment, err := DNCEnvironment(r.scene.environment, control)
	if err != nil {
		t.Fatal(err)
	}
	environment.Revision, environment.TimeOfDayHours = 2, 0
	if err = r.SetEnvironment(environment); err != nil {
		t.Fatal(err)
	}
	states, hidden := r73CPUPacket(t, r, defs, states, o.Samples.MidnightHidden)
	hiddenHash := r.modelFrame.hash
	states, current := r73CPUPacket(t, r, defs, states, o.Samples.Midnight)
	if hiddenHash == r.modelFrame.hash {
		t.Fatal("R73同环境代的独立global未改变帧正文")
	}
	R73TestInspectPacket(t, r, current, o, false)
	currentSample := r.modelFrame.sample
	for i, upload := range old.Uploads {
		if !bytes.Equal(upload.Source, oldUploads[i]) {
			t.Fatal("R73新帧改写旧flight", i)
		}
	}
	if !bytes.Equal(oldBody, oldUploads[0]) {
		t.Fatal("R73旧相机页未保持最初正文")
	}
	for _, mismatch := range []string{"source", "global", "hour", "stamp"} {
		serial := r.lastSampleSerial + 1
		stamp := mdx.RibbonFrameStamp{DocID: r.scene.docID, Revision: r.scene.revision, TerrainOrder: r.scene.terrainBoundary.order, SimulationRevision: r.modelState.SimulationRevision, SampleSerial: serial, CameraRevision: r.view.Revision}
		prepareStamp, sample := stamp, o.Samples.Midnight
		switch mismatch {
		case "global":
			sample = o.Samples.MidnightHidden
		case "hour":
			sample = o.Samples.Noon
		case "stamp":
			prepareStamp.CameraRevision++
		}
		_, pair := R73TestPrepare(t, defs, states, prepareStamp, 2, sample)
		if mismatch == "source" {
			pair[0], pair[1] = pair[1], pair[0]
		}
		bad := ModelFrameInput{DocID: stamp.DocID, SimulationRevision: stamp.SimulationRevision, SampleSerial: serial, GlobalElapsedMS: 1500, Times: classicTestTime{global: 1500}, DNC: pair}
		if err = r.PrepareModelFrame(bad); !errors.Is(err, ErrConflict) {
			t.Fatal("R73错槽或跨事件未拒绝", mismatch, err)
		}
		if r.modelFrame.sample != currentSample {
			t.Fatal("R73错误来源替换了已接纳正文", mismatch)
		}
	}
	completeTestFrame(r, old)
	presentTestFrame(r, old)
	if got := r.Status().LastPresented; got == nil || got.Identity.EnvironmentRevision != 1 || got.GlobalElapsedMS != 1500 {
		t.Fatal("R73旧flight票据不符", got)
	}
	completeTestFrame(r, hidden)
	presentTestFrame(r, hidden)
	if got := r.Status().LastPresented; got == nil || got.Identity.EnvironmentRevision != 2 || got.GlobalElapsedMS != 0 {
		t.Fatal("R73隐藏采样票据不符", got)
	}
	completeTestFrame(r, current)
	presentTestFrame(r, current)
	if got := r.Status().LastPresented; got == nil || got.Identity.EnvironmentRevision != 2 || got.GlobalElapsedMS != 1500 {
		t.Fatal("R73当前采样票据不符", got)
	}
	current.Lease.Release()
	hidden.Lease.Release()
	old.Lease.Release()
}
