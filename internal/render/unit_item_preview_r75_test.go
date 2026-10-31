package render

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

type R75Placement struct {
	Ordinal        uint32
	TypeID         string `json:"typeId"`
	Kind           string
	Owner          int32
	EffectiveColor uint8
	Position       [3]float32
}

type R75Texture struct {
	Member     string
	RGBA       [4]byte
	BodyBase64 []byte
}

type R75Table struct {
	Member string
	Body   string
}

type R75Control struct {
	Case  string
	Pixel [2]int
	RGBA  [4]byte
}

type R75Oracle struct {
	SchemaVersion                int
	Policy, Version              string
	FixtureMap, GameDirectoryEnv string
	UnitsFile                    string
	UnitsBase64                  []byte
	UnitWireBytes                int
	Placements                   []R75Placement
	UnitFile, UnitSource         string
	ItemFile, ItemSource         string
	Textures                     []R75Texture
	Tables                       []R75Table
	Terrain                      struct {
		Width, Height, RawHeight, Layer, DOOCount int
		Center                                    [2]float32
	}
	Camera struct {
		Width, Height    uint32
		View, Projection [16]float32
		Clear            [4]float32
		Eye, Target      [3]float32
		Direction        [3]float32
	}
	Controls  []R75Control
	Tolerance [4]byte
}

// 同一冻结输入用于公开来源、CPU消费和GPU控点，不从运行结果回填。
func R75TestReadOracle(t testing.TB) (R75Oracle, string) {
	t.Helper()
	path := os.Getenv("TERRAIN_V3_R75_EXPECTED_PATH")
	want, err := filepath.Abs(filepath.Join("..", "..", "tmp", "r75-unit-item-preview-20261031", "b", "gpu-expected-r2.json"))
	if err != nil || !filepath.IsAbs(path) || !strings.EqualFold(filepath.Clean(path), want) {
		t.Fatal("R75缺少根冻结的唯一预期路径", path, err)
	}
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal("R75独立预期不可读", err)
	}
	var o R75Oracle
	if err = json.Unmarshal(body, &o); err != nil {
		t.Fatal("R75独立预期解析失败", err)
	}
	if o.SchemaVersion != 1 || o.Policy != "r75-unit-item-preview-independent-r0" || o.Version != "0.17.49" || o.UnitWireBytes != 337 || len(o.UnitsBase64) != 337 || len(o.Placements) != 3 || len(o.Textures) != 3 || len(o.Tables) != 3 || len(o.Controls) != 4 || o.UnitSource == "" || o.ItemSource == "" || o.Camera.Width != 512 || o.Camera.Height != 512 || o.Tolerance != ([4]byte{1, 1, 1, 0}) {
		t.Fatal("R75独立源或直接验证规模不同")
	}
	return o, path
}

func R75TestView(o R75Oracle, revision uint64) ViewState {
	return ViewState{Revision: revision, Width: o.Camera.Width, Height: o.Camera.Height, View: o.Camera.View, Projection: o.Camera.Projection, Clear: o.Camera.Clear,
		NativeCamera: mdx.ClassicCamera{Present: true, Eye: o.Camera.Eye, Target: o.Camera.Target, Direction: o.Camera.Direction}}
}

// 颜色来自真实Prepare；本函数只为该同一事件准备已有姿态和DNC快照。
func R75TestFrameInput(t testing.TB, r *Renderer, assets map[ObjectID]ModelAsset, times map[ObjectID]mdx.ClassicTime, initial [2]*mdx.DNCSnapshot) ModelFrameInput {
	t.Helper()
	in := R37TestFrozenInput(t, r, assets, times, nil)
	if r.scene.dncBindings == ([2]DNCBinding{}) {
		if initial != ([2]*mdx.DNCSnapshot{}) {
			t.Fatal("R75静态环境意外带DNC快照")
		}
		return in
	}
	stamp := mdx.RibbonFrameStamp{DocID: in.DocID, Revision: r.scene.revision, TerrainOrder: r.scene.terrainBoundary.order, SimulationRevision: in.SimulationRevision, SampleSerial: in.SampleSerial, PosePublishSerial: in.PosePublishSerial, CameraRevision: r.view.Revision}
	for i, snapshot := range initial {
		if snapshot == nil || snapshot.Info().Time.GlobalElapsedMS != in.GlobalElapsedMS {
			t.Fatal("R75缺少同冷时基的实际DNC快照", i)
		}
		in.DNC[i] = snapshot.Reframe(stamp)
		if in.DNC[i] == nil {
			t.Fatal("R75同文档DNC重封失败", i)
		}
	}
	return in
}

// 只检查同token真实run及其已有上传和纹理绑定，不构造绘制记录。
func R75TestCheckPacket(t testing.TB, r *Renderer, packet rendering.SceneFramePacket, assets map[ObjectID]ModelAsset) R39GEOSPacketFact {
	t.Helper()
	fact, err := R39TestInspectPacket(r, packet)
	if err != nil || len(fact.Runs) != 3 || fact.Stats.Queue20Collected != 3 || fact.Stats.Queue20Truncated != 0 || fact.ModelStorageBytes == 0 || fact.ModelSampleHash == (AssetKey{}) {
		t.Fatal("R75实际模型run、上传或队列不同", err, fact.Stats, len(fact.Runs))
	}
	seen := make(map[ObjectID]bool, len(assets))
	for _, run := range fact.Runs {
		asset, ok := assets[run.Object]
		if !ok || seen[run.Object] || len(asset.Textures) != 1 || run.Geo != 0 || run.Layer != 0 || run.TextureID != asset.Textures[0].TextureID || run.Texture != asset.Textures[0].Texture || run.Packed != 0xffffffff || !run.Geometry.Valid() || !run.Bindings.Valid() || !run.Image.Valid() {
			t.Fatal("R75实际实例、纹理或run身份不同", run)
		}
		seen[run.Object] = true
	}
	if len(seen) != len(assets) {
		t.Fatal("R75实际run未覆盖全部显示对象", seen)
	}
	return fact
}

// 使用真实Prepare所得场景，在CPU资源观察中只冻结一次当前帧。
func R75TestCPUConsumers(t *testing.T, doc *editdoc.Document, scene InitialScene, initial [2]*mdx.DNCSnapshot, assets map[ObjectID]ModelAsset, times map[ObjectID]mdx.ClassicTime, o R75Oracle) {
	t.Helper()
	r, _ := r13Open(t, scene)
	R29TestObserveUVBindings(r)
	if err := r.SetView(R75TestView(o, r.view.Revision+1)); err != nil {
		t.Fatal("R75实际视图未接纳", err)
	}
	if !r.TerrainScopeReady() {
		R11TestMaintain(t, doc, r)
	}
	in := R75TestFrameInput(t, r, assets, times, initial)
	if err := r.PrepareModelFrame(in); err != nil {
		t.Fatal("R75真实场景模型帧未准备", err)
	}
	packet := r13Freeze(t, r)
	R75TestCheckPacket(t, r, packet, assets)
	r30FinishFrame(r, packet)
}
