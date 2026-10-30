package render

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

type R70DNCExpectedDomain struct {
	AmbientWords, DiffuseWords [3]string
	Direction                  [3]float32
}
type R70DNCSourceWords struct {
	TerrainKLAC, TerrainKLBC, UnitKLAC, UnitKLBC [3]string
}
type R70DNCControl struct {
	Case             string
	RGBA, LegacyRGBA [4]byte
	Pixels           [][2]int
}
type R70DNCOracle struct {
	SchemaVersion                                                     int
	Policy, Version, TerrainSource, UnitSource, TerrainFile, UnitFile string
	Hour, Scaled, Day                                                 float32
	FrameMS                                                           int64
	Elapsed                                                           uint32
	InputWord                                                         string
	NativeByte, LegacyByte                                            int
	SourceColorWords                                                  R70DNCSourceWords
	Terrain, Unit, LegacyTerrain, LegacyUnit                          R70DNCExpectedDomain
	Width, Height                                                     int
	View, Projection                                                  [16]float32
	Eye, Target, Direction                                            [3]float32
	Clear                                                             [4]float32
	ModelVertices, ModelNormals                                       [3][3]float32
	SourceIndices                                                     [3]uint16
	RegisteredIndices                                                 [3]uint32
	ModelWorldX                                                       [2]float32
	ScreenTriangles                                                   [2][3][2]float64
	TextureRGBA                                                       [4]byte
	Tolerance                                                         [4]byte
	Controls                                                          []R70DNCControl
	SceneCount, ImageCopyCount, CheckedPixels                         int
	NativePixelGold                                                   bool
}

func r70Words(t testing.TB, words [3]string) (out [3]uint32) {
	t.Helper()
	for i, word := range words {
		value, err := strconv.ParseUint(word, 16, 32)
		if err != nil || len(word) != 8 {
			t.Fatal("R70独立f32字无效", i, word, err)
		}
		out[i] = uint32(value)
	}
	return
}

// 新源及数值在首个相关函数前独立冻结，不从产品或截图回填。
func R70TestReadOracle(t testing.TB) (R70DNCOracle, string) {
	t.Helper()
	path := os.Getenv("TERRAIN_V3_R70_EXPECTED_PATH")
	expected, err := filepath.Abs(filepath.Join("..", "..", "tmp", "r70-native-dnc-color-20261030", "b", "gpu-expected-r0.json"))
	if err != nil || !filepath.IsAbs(path) || !strings.EqualFold(filepath.Clean(path), expected) {
		t.Fatal("R70缺唯一独立预期路径", path, err)
	}
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal("R70独立预期不可读", err)
	}
	var o R70DNCOracle
	if err = json.Unmarshal(body, &o); err != nil {
		t.Fatal("R70独立预期解析失败", err)
	}
	if o.SchemaVersion != 1 || o.Policy != "r70-dnc-color-independent-r0" || o.Version != "0.17.44" ||
		o.TerrainSource == "" || o.UnitSource == "" || o.TerrainSource == o.UnitSource ||
		o.TerrainFile != "r70-terrain.mdl" || o.UnitFile != "r70-unit.mdl" ||
		o.Hour != 12 || o.Scaled != 2 || o.Day != 24 || o.FrameMS != 1000 || o.Elapsed != 0 ||
		o.InputWord != "3e82827e" || o.NativeByte != 65 || o.LegacyByte != 64 ||
		o.Width != 512 || o.Height != 512 || o.SceneCount != 1 || o.ImageCopyCount != 1 || o.CheckedPixels != 3 || o.NativePixelGold {
		t.Fatal("R70独立源、时基或规模不符", o.Policy, o.Version)
	}
	if o.View != ([16]float32{0: -1, 6: 1, 9: -1, 14: -1000, 15: 1}) || o.Projection != ([16]float32{0: 1.0 / 512, 5: -1.0 / 512, 10: -1.0 / 2000, 15: 1}) ||
		o.Eye != ([3]float32{0, 0, 1000}) || o.Target != ([3]float32{}) || o.Direction != ([3]float32{0, 0, -1}) ||
		o.Clear != ([4]float32{.1, .1, .1, 1}) || o.TextureRGBA != ([4]byte{255, 255, 255, 255}) || o.Tolerance != ([4]byte{1, 1, 1, 0}) {
		t.Fatal("R70独立相机、纹理或容差不符")
	}
	names := [3]string{"terrain", "unit_lit", "unit_unshaded"}
	points := [3][2]int{{130, 143}, {256, 240}, {128, 240}}
	colors := [3][4]byte{{195, 65, 0, 255}, {0, 195, 130, 255}, {255, 255, 255, 255}}
	oldColors := [3][4]byte{{192, 64, 0, 255}, {0, 192, 128, 255}, {255, 255, 255, 255}}
	if len(o.Controls) != 3 {
		t.Fatal("R70独立控点数不符")
	}
	for i, c := range o.Controls {
		if c.Case != names[i] || c.RGBA != colors[i] || c.LegacyRGBA != oldColors[i] || len(c.Pixels) != 1 || c.Pixels[0] != points[i] {
			t.Fatal("R70独立新旧控点不符", c)
		}
	}
	return o, path
}

func r70CheckTrack(t testing.TB, track *mdx.Track, pose mdx.PreviewPose, words [3]string) {
	t.Helper()
	if track == nil || track.Integer || track.Dimensions != 3 || track.Interpolation != 0 || track.GlobalSequence != -1 ||
		len(track.Keys) != 1 || track.Keys[0].Frame != 0 || track.WindowKeyCount(pose) != 1 {
		t.Fatal("R70实际LIGHT轨道不是合法单键", track)
	}
	want := r70Words(t, words)
	for i := range want {
		if math.Float32bits(track.Keys[0].Value[i]) != want[i] {
			t.Fatal("R70实际LIGHT键不等独立原字", i, track.Keys[0].Value)
		}
	}
}

func r70ColorBits(v [3]float32) (out [3]uint32) {
	for i := range v {
		out[i] = math.Float32bits(v[i])
	}
	return
}

// 仅对所选的一个真实LIGHT做测试内适配；多灯资源准备由sceneimport公开Prepare验证。
func r70SampleSource(t testing.TB, source string, o R70DNCOracle, colorKeys, ambientKeys [3]string, native, legacy R70DNCExpectedDomain) LightingState {
	t.Helper()
	model, err := mdx.ParseMDLSource([]byte(source))
	if err != nil {
		t.Fatal("R70真实DNC文本未解析", err)
	}
	rig, err := model.BuildSceneLightRig()
	if err != nil || rig == nil || rig.CameraDependent || len(model.Lights) != 1 {
		t.Fatal("R70真实DNC光源资格不同", err, rig)
	}
	pose, err := model.FixedDNCPose(o.Hour, o.Scaled, o.Day)
	if err != nil || pose.Sequence != 0 || pose.Start != 0 || pose.End != 60000 || pose.Frame != o.FrameMS || pose.Elapsed != o.Elapsed {
		t.Fatal("R70真实固定DNC姿态不同", pose, err)
	}
	light := model.Lights[0]
	if light.Type != 1 || light.Intensity != 1 || light.AmbientIntensity != 2 ||
		light.VisibilityTrack.Sample(pose, model.GlobalSequences, [3]float32{1})[0] <= 0 {
		t.Fatal("R70方向灯、强度或可见性不同", light)
	}
	r70CheckTrack(t, light.ColorTrack, pose, colorKeys)
	r70CheckTrack(t, light.AmbientColorTrack, pose, ambientKeys)
	identity := [16]float64{1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1}
	palette, err := mdx.SampleSkinPalette(model.AnimationNodes(), [][]uint32{{uint32(light.NodeIndex)}}, pose, model.GlobalSequences,
		mdx.SkinContext{InstanceWorld: identity, CameraDirection: [3]float64{0, 1, 0}})
	if err != nil || len(palette) != 1 {
		t.Fatal("R70真实LIGHT节点palette失败", err)
	}
	w := palette[0]
	length := float32(math.Sqrt(float64(w[8]*w[8] + w[9]*w[9] + w[10]*w[10])))
	if length != 1 {
		t.Fatal("R70实际方向基长度不同", w)
	}
	direction := [3]float32{-w[8] / length, -w[10] / length, -w[9] / length}
	if direction != native.Direction || direction != legacy.Direction {
		t.Fatal("R70真实方向和独立值不同", direction)
	}
	intensity := light.IntensityTrack.Sample(pose, model.GlobalSequences, [3]float32{light.Intensity})[0]
	ambientIntensity := light.AmbientIntensityTrack.Sample(pose, model.GlobalSequences, [3]float32{light.AmbientIntensity})[0]
	if intensity != 1 || ambientIntensity != 2 {
		t.Fatal("R70实际强度不同", intensity, ambientIntensity)
	}
	diffuse := mdx.SampleLightColorGame(light.ColorTrack, pose, model.GlobalSequences, light.Color, intensity)
	ambient := mdx.SampleLightColorGame(light.AmbientColorTrack, pose, model.GlobalSequences, light.AmbientColor, ambientIntensity)
	oldDiffuse := mdx.SampleLightColor(light.ColorTrack, pose, model.GlobalSequences, light.Color, intensity)
	oldAmbient := mdx.SampleLightColor(light.AmbientColorTrack, pose, model.GlobalSequences, light.AmbientColor, ambientIntensity)
	if r70ColorBits(diffuse) != r70Words(t, native.DiffuseWords) || r70ColorBits(ambient) != r70Words(t, native.AmbientWords) ||
		r70ColorBits(oldDiffuse) != r70Words(t, legacy.DiffuseWords) || r70ColorBits(oldAmbient) != r70Words(t, legacy.AmbientWords) {
		t.Fatal("R70真实Game/Legacy颜色不等独立字", diffuse, ambient, oldDiffuse, oldAmbient)
	}
	return LightingState{Ambient: ambient, Directional: []DirectionalLight{{Direction: direction, Diffuse: diffuse}}}
}

// 环境值来自两份已解析的LIGHT实际采样，而不是expected字面。
func R70TestSampleEnvironment(t testing.TB, o R70DNCOracle) EnvironmentState {
	t.Helper()
	terrain := r70SampleSource(t, o.TerrainSource, o, o.SourceColorWords.TerrainKLAC, o.SourceColorWords.TerrainKLBC, o.Terrain, o.LegacyTerrain)
	unit := r70SampleSource(t, o.UnitSource, o, o.SourceColorWords.UnitKLAC, o.SourceColorWords.UnitKLBC, o.Unit, o.LegacyUnit)
	return EnvironmentState{Revision: 1, TimeOfDayHours: o.Hour, LightingEnabled: true, Terrain: terrain, Unit: unit}
}

func R70TestView(o R70DNCOracle, revision uint64) ViewState {
	return ViewState{Revision: revision, Width: uint32(o.Width), Height: uint32(o.Height), View: o.View, Projection: o.Projection, Clear: o.Clear,
		NativeCamera: mdx.ClassicCamera{Present: true, Eye: o.Eye, Target: o.Target, Direction: o.Direction}}
}

func r70CheckUniform(t testing.TB, body []byte, o R70DNCOracle) {
	t.Helper()
	if len(body) != 672 {
		t.Fatal("R70实际冻结环境页不是672B", len(body))
	}
	for _, test := range []struct {
		offset int
		words  [3]string
	}{
		{80, o.Terrain.AmbientWords}, {240, o.Terrain.DiffuseWords}, {96, o.Unit.AmbientWords}, {496, o.Unit.DiffuseWords},
	} {
		want := r70Words(t, test.words)
		for i, word := range want {
			if got := binary.LittleEndian.Uint32(body[test.offset+4*i:]); got != word {
				t.Fatalf("R70环境页offset%d为%08x，独立期望%08x", test.offset+4*i, got, word)
			}
		}
	}
	for _, test := range []struct {
		offset    int
		direction [3]float32
	}{{112, o.Terrain.Direction}, {368, o.Unit.Direction}} {
		for i, want := range test.direction {
			if got := math.Float32frombits(binary.LittleEndian.Uint32(body[test.offset+4*i:])); got != want {
				t.Fatal("R70实际方向与独立轴向不同", test.offset, i, got, want)
			}
		}
	}
	for _, at := range []int{624, 628, 632} {
		if got := math.Float32frombits(binary.LittleEndian.Uint32(body[at:])); got != 1 {
			t.Fatal("R70灯数或启灯位不同", at, got)
		}
	}
}

type R70DNCFlightFact struct {
	ModelUniform rendering.SceneResourceRef
	ModelRuns    int
	Identity     FrameIdentity
}

// 读取同一真实packet的camera正文、模型页绑定和可选择的两条模型run。
func R70TestInspectPacket(t testing.TB, r *Renderer, p rendering.SceneFramePacket, o R70DNCOracle, twoModels bool) R70DNCFlightFact {
	t.Helper()
	if len(p.Passes) != 1 || p.Identity.Scene != r.sceneID || len(p.Uploads) == 0 {
		t.Fatal("R70实际packet形状不同")
	}
	r.mu.Lock()
	progress := r.progress[p.Identity.Token]
	var identity FrameIdentity
	if progress != nil {
		identity = progress.identity
	}
	r.mu.Unlock()
	if progress == nil || !sameIdentity(identity, p.Identity) || identity.EnvironmentRevision != r.scene.environment.Revision ||
		r.modelFrame == nil || identity.SampleSerial != r.modelFrame.sample {
		t.Fatal("R70环境、样本与冻结token不一致", identity)
	}
	var fact R70DNCFlightFact
	fact.Identity = identity
	cameraCount, modelCount := 0, 0
	for _, upload := range p.Uploads {
		if upload.Target.Resource == r.camera {
			cameraCount++
			r70CheckUniform(t, upload.Source, o)
		}
		for _, page := range r.modelPages {
			if upload.Target.Resource == page.uniform {
				modelCount++
				fact.ModelUniform = page.uniform
				r70CheckUniform(t, upload.Source, o)
			}
		}
	}
	if cameraCount != 1 || modelCount != 1 || !fact.ModelUniform.Valid() {
		t.Fatal("R70相机或模型uniform页不唯一", cameraCount, modelCount)
	}
	if !twoModels {
		return fact
	}
	if len(r.modelFrame.geos) != 2 {
		t.Fatal("R70未形成两个实际模型GEOS", len(r.modelFrame.geos))
	}
	seen := map[uint32]bool{}
	for _, geo := range r.modelFrame.geos {
		slot := geo.object.object.ID.Slot
		if slot != 1 && slot != 2 || seen[slot] || geo.object.object.ID.Generation != 1 {
			t.Fatal("R70模型实例身份不同", slot)
		}
		seen[slot] = true
		var run *rendering.SceneDrawRun
		for i := range p.Passes[0].Runs {
			candidate := &p.Passes[0].Runs[i]
			if candidate.Geometry == geo.source.gpu.geosets[geo.index].geometry {
				if run != nil {
					t.Fatal("R70同GEOS重复run", slot)
				}
				run = candidate
			}
		}
		if run == nil || run.IndexCount != 3 || run.InstanceCount != 1 || run.PushBytes != 96 || uint64(run.PushOffset)+96 > uint64(len(p.Passes[0].Push)) {
			t.Fatal("R70真实模型缺三角run", slot, run)
		}
		push := p.Passes[0].Push[run.PushOffset : run.PushOffset+96]
		lighting, unshaded := binary.LittleEndian.Uint32(push[44:])&1, binary.LittleEndian.Uint32(push[64:])
		if lighting != 1 || unshaded != slot-1 {
			t.Fatal("R70受光/Unshaded门未到真实run", slot, lighting, unshaded)
		}
		fact.ModelRuns++
	}
	if fact.ModelRuns != 2 || !reflect.DeepEqual(seen, map[uint32]bool{1: true, 2: true}) {
		t.Fatal("R70两模型run未闭", seen)
	}
	return fact
}

func TestR70DNCColorConsumers(t *testing.T) {
	o, _ := R70TestReadOracle(t)
	env := R70TestSampleEnvironment(t, o)
	r, _ := testRenderer(t, 9)
	defer func() {
		if err := r.Close(); err != nil {
			t.Error(err)
		}
	}()
	old := testFrame(t, r)
	oldUploads := make([][]byte, len(old.Uploads))
	for i, upload := range old.Uploads {
		oldUploads[i] = append([]byte(nil), upload.Source...)
	}
	oldPush := append([]byte(nil), old.Passes[0].Push...)
	oldRuns := append(old.Passes[0].Runs[:0:0], old.Passes[0].Runs...)
	oldIdentity := old.Identity
	env.Revision = 2
	if err := r.SetEnvironment(env); err != nil {
		t.Fatal("R70真实采样的环境未接纳", err)
	}
	current := testFrame(t, r)
	fact := R70TestInspectPacket(t, r, current, o, false)
	if fact.Identity.EnvironmentRevision != 2 || old.Identity != oldIdentity || len(old.Uploads) != len(oldUploads) ||
		!bytes.Equal(old.Passes[0].Push, oldPush) || !reflect.DeepEqual(old.Passes[0].Runs, oldRuns) {
		t.Fatal("R70新采样改变了旧flight或新环境代", fact.Identity)
	}
	for i, upload := range old.Uploads {
		if !bytes.Equal(upload.Source, oldUploads[i]) {
			t.Fatal("R70旧flight上传正文改变", i)
		}
	}
	completeTestFrame(r, old)
	presentTestFrame(r, old)
	if receipt := r.Status().LastPresented; receipt == nil || receipt.Identity.EnvironmentRevision != 1 || r.Status().EnvironmentRevision != 2 {
		t.Fatal("R70旧flight被重标为新环境", receipt)
	}
	completeTestFrame(r, current)
	if receipt := r.Status().LastPresented; receipt == nil || receipt.Identity.EnvironmentRevision != 1 {
		t.Fatal("R70单完成门提前发布", receipt)
	}
	presentTestFrame(r, current)
	if receipt := r.Status().LastPresented; receipt == nil || receipt.Identity.EnvironmentRevision != 2 {
		t.Fatal("R70新环境缺完成与呈现双门", receipt)
	}
	current.Lease.Release()
	old.Lease.Release()
}
