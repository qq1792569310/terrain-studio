package render

import (
	"reflect"
	"strings"
	"testing"
	"unsafe"

	"kaijuengine.com/engine"
	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

func r86vMultiGeometry(t *testing.T) *mdx.ClassicDefinition {
	t.Helper()
	base := classicFixtureSource(48, 1, 0, false, false)
	at := strings.Index(base, "Geoset {")
	if at < 0 {
		t.Fatal("几何夹具缺少GEOS")
	}
	first := strings.Replace(base[at:], "Faces 1 3 { Triangles { {0,1,2}, } }", "Faces 1 9 { Triangles { {0,1,2,0,1,2,0,1,2}, } }", 1)
	second := base[at:]
	second = strings.Replace(second, "Vertices 3 { {-48,-48,128}, {48,-48,128}, {0,48,128}, }", "Vertices 6 { {-48,-48,128}, {48,-48,128}, {0,48,128}, {-24,-24,128}, {24,-24,128}, {0,24,128}, }", 1)
	second = strings.Replace(second, "Normals 3 { {0,0,1}, {0,0,1}, {0,0,1}, }", "Normals 6 { {0,0,1}, {0,0,1}, {0,0,1}, {0,0,1}, {0,0,1}, {0,0,1}, }", 1)
	second = strings.Replace(second, "TVertices 3 { {0,0}, {1,0}, {0,1}, }", "TVertices 6 { {0,0}, {1,0}, {0,1}, {0,0}, {1,0}, {0,1}, }", 1)
	second = strings.Replace(second, "VertexGroup { 0,0,0, }", "VertexGroup { 0,0,0,0,0,0, }", 1)
	d, err := mdx.CompileClassic([]byte(base[:at]+first+"\n"+second), mdx.ClassicCompileOptions{Format: mdx.ClassicTextMDL, Target: mdx.ClassicKKWEEditorD3D8})
	if err != nil {
		t.Fatal("多GEOS夹具无效", err)
	}
	return d
}

func TestR86vClassicGeometryFirstUse(t *testing.T) {
	t.Run("冷目录与视野首用", func(t *testing.T) {
		input := testScene(9)
		far := input.Models[0]
		far.Key, far.SourceKey = AssetKey{4}, LogicalSourceKey{4}
		shared := input.Models[0]
		shared.SourceKey = LogicalSourceKey{99}
		shared.Textures = append([]ModelTextureBinding(nil), shared.Textures...)
		shared.Textures[0].SourceKey = LogicalSourceKey{98}
		input.Models = append(input.Models, far, shared)
		farObject := input.Objects[0]
		farObject.ID.Slot, farObject.Asset, farObject.ModelSourceKey = 2, far.Key, far.SourceKey
		farObject.World[12] = 10000
		sharedObject := input.Objects[0]
		sharedObject.ID.Slot, sharedObject.ModelSourceKey = 3, shared.SourceKey
		input.Objects = append(input.Objects, farObject, sharedObject)
		r, owner := r4Open(t, input)
		defer r.Close()
		nearGPU, farGPU := r.scene.models[input.Models[0].Key], r.scene.models[far.Key]
		if nearGPU == nil || farGPU == nil || nearGPU != r.scene.modelSources[sourceID(sharedObject)].gpu || nearGPU.geosets[0].geometry.Valid() || farGPU.geosets[0].geometry.Valid() || !nearGPU.geosets[0].uv.Valid() || !farGPU.geosets[0].uv.Valid() {
			t.Fatal("冷目录丢失共享来源/UV或提前登记几何")
		}
		borrowed := input.Models[0].Definition.BorrowGeometry()
		if nearGPU == farGPU || nearGPU.definition != input.Models[0].Definition || farGPU.definition != input.Models[0].Definition ||
			&nearGPU.data.Geosets[0] != &borrowed.Geosets[0] || &farGPU.data.Geosets[0] != &borrowed.Geosets[0] ||
			&nearGPU.data.Geosets[0].Vertices[0] != &borrowed.Geosets[0].Vertices[0] || &farGPU.data.Geosets[0].Draws[0].Indices[0] != &borrowed.Geosets[0].Draws[0].Indices[0] {
			t.Fatal("不同内容Key未借用同一定义的冻结几何正文")
		}
		calls, logical := owner.geometryCalls, r.Status().Stats.GeometryCreated
		external := input.Models[0].Definition.ExportGeometry()
		external.Geosets[0].Vertices[0] = 999
		external.Geosets[0].Draws[0].Indices[0] = 2
		prepareTestModel(t, r)
		if owner.geometryCalls != calls || nearGPU.geosets[0].geometry.Valid() || farGPU.geosets[0].geometry.Valid() {
			t.Fatal("完整采样提前登记了几何")
		}
		old := testFrame(t, r)
		near := nearGPU.geosets[0].geometry
		body, ok := owner.geometry[near]
		if !near.Valid() || !ok || nearGPU.geometry != near || farGPU.geosets[0].geometry.Valid() || owner.geometryCalls != calls+1 || r.Status().Stats.GeometryCreated != logical {
			t.Fatal("可见共享GEOS未登记一次或改变逻辑目录统计")
		}
		if len(body.vertices) != 3 || [3]float32(body.vertices[0].Position) != ([3]float32{-48, -48, 128}) || [3]float32(body.vertices[0].Normal) != ([3]float32{0, 0, 1}) || !reflect.DeepEqual(body.indices, []uint32{0, 2, 1}) {
			t.Fatal("首用几何没有保留原顶点、法线及绕序", body)
		}
		oldRuns := append([]rendering.SceneDrawRun(nil), old.Passes[0].Runs...)
		view := r.view
		view.Revision++
		view.View[12] = 10000
		view.NativeCamera.Eye[0] += 10000
		view.NativeCamera.Target[0] += 10000
		if err := r.SetView(view); err != nil {
			t.Fatal(err)
		}
		fresh := testFrame(t, r)
		farRef := farGPU.geosets[0].geometry
		if !farRef.Valid() || farGPU.geometry != farRef || owner.geometryCalls != calls+2 || r.Status().Stats.GeometryCreated != logical || !reflect.DeepEqual(old.Passes[0].Runs, oldRuns) {
			t.Fatal("新视野未首次登记远端或改写旧packet")
		}
		if _, retired := owner.retired[near]; retired {
			t.Fatal("旧packet仍持有时几何被退休")
		}
		again := testFrame(t, r)
		if owner.geometryCalls != calls+2 || farGPU.geosets[0].geometry != farRef {
			t.Fatal("重复消费没有复用几何")
		}
		r86oFinish(r, old)
		r86oFinish(r, fresh)
		r86oFinish(r, again)
	})

	t.Run("原图元与冷索引校验", func(t *testing.T) {
		geo := mdx.ClassicGeoset{ID: 7, Vertices: []float32{0, 0, 0, 1, 0, 0, 0, 1, 0, 1, 1, 0}, Normals: []float32{0, 0, 1, 0, 0, 1, 0, 0, 1, 0, 0, 1}, GNDX: []byte{0, 1, 2, 3}, Draws: []mdx.PrimitiveDraw{{Topology: mdx.PrimitiveLines, Indices: []uint16{0, 3}}, {Topology: mdx.PrimitiveTriangles, Indices: []uint16{0, 1, 2, 1, 2, 3}}, {Topology: mdx.PrimitivePoints, Indices: []uint16{2}}}}
		draws, err := classicDrawMetadata(geo, 4)
		wantDraws := []classicPrimitiveGPU{{0, 2, mdx.PrimitiveLines}, {2, 6, mdx.PrimitiveTriangles}, {8, 1, mdx.PrimitivePoints}}
		if err != nil || !reflect.DeepEqual(draws, wantDraws) {
			t.Fatal("冷图元范围或原序不同", draws, err)
		}
		bad := geo
		bad.Draws = []mdx.PrimitiveDraw{{Indices: []uint16{4}}}
		if _, err = classicDrawMetadata(bad, 4); err == nil {
			t.Fatal("冷登记未拒绝越界索引")
		}
		bad.Draws = []mdx.PrimitiveDraw{{}}
		if _, err = classicDrawMetadata(bad, 4); err == nil {
			t.Fatal("冷登记未拒绝空索引正文")
		}
		owner := newFakeResources()
		r := newRenderer(owner, 86)
		gpu := &modelGPU{data: mdx.ClassicGeometry{Geosets: []mdx.ClassicGeoset{geo, geo}}, geosets: []classicGeometryGPU{{draws: draws}, {draws: draws}}}
		source := &modelSourceGPU{asset: ModelAsset{Key: AssetKey{7}}, gpu: gpu}
		second, err := r.ensureClassicGeometry(source, 1)
		if err != nil || !second.Valid() || gpu.geometry.Valid() {
			t.Fatal("先消费第二GEOS不应冒第零GEOS", err)
		}
		first, err := r.ensureClassicGeometry(source, 0)
		if err != nil || !first.Valid() || gpu.geometry != first || first == second || owner.geometryCalls != 2 {
			t.Fatal("第零GEOS真实登记不同", err)
		}
		body := owner.geometry[first]
		if !reflect.DeepEqual(body.indices, []uint32{0, 3, 0, 2, 1, 1, 3, 2, 2}) || len(body.vertices) != 4 || body.vertices[3].JointIds[0] != 3 {
			t.Fatal("各图元索引及GNDX转换不同", body)
		}
		if again, err := r.ensureClassicGeometry(source, 0); err != nil || again != first || owner.geometryCalls != 2 {
			t.Fatal("已登记GEOS未复用", err)
		}
	})

	t.Run("默认UV与天空", func(t *testing.T) {
		input := r29Scene(t, R29TestDefaultUVSource(2))
		r, owner := r4Open(t, input)
		defer r.Close()
		gpu := r.scene.models[input.Models[0].Key]
		if gpu.geosets[0].geometry.Valid() || !gpu.geosets[0].uv.Valid() || !gpu.geosets[0].defaultUV.Valid() || len(owner.initial[gpu.geosets[0].defaultUV]) != 24 {
			t.Fatal("Game默认UV没有冷登记或几何提前登记")
		}
		packet := testFrame(t, r)
		if !gpu.geosets[0].geometry.Valid() {
			t.Fatal("Game实际draw未登记几何")
		}
		r86oFinish(r, packet)

		sky, _ := r85bSkyRenderer(t, false, 12)
		defer sky.Close()
		skyGPU := sky.scene.sky.gpu.gpu
		env := sky.scene.environment
		env.Revision++
		env.HideSky = true
		if err := sky.SetEnvironment(env); err != nil {
			t.Fatal(err)
		}
		hidden := testFrame(t, sky)
		if skyGPU.geosets[0].geometry.Valid() {
			t.Fatal("隐藏天空提前登记几何")
		}
		env.Revision++
		env.HideSky = false
		if err := sky.SetEnvironment(env); err != nil {
			t.Fatal(err)
		}
		visible := testFrame(t, sky)
		if !skyGPU.geosets[0].geometry.Valid() || visible.Passes[0].Runs[0].Geometry != skyGPU.geosets[0].geometry {
			t.Fatal("天空首个实际draw没有登记原GEOS")
		}
		r86oFinish(sky, hidden)
		r86oFinish(sky, visible)
	})

	t.Run("报价取完整GEOS最大值", func(t *testing.T) {
		basic := testScene(9).Models[0]
		multi := r86vMultiGeometry(t)
		if v, i := multi.GeosetGeometryCounts(0); v != 3 || i != 9 {
			t.Fatal("首个报价夹具数量不同", v, i)
		}
		if v, i := multi.GeosetGeometryCounts(1); v != 6 || i != 3 {
			t.Fatal("第二报价夹具数量不同", v, i)
		}
		vertexBytes := uint64(unsafe.Sizeof(rendering.Vertex{}))
		scene := InitialScene{Models: []ModelAsset{basic, basic, {}}}
		got, err := QuoteClassicGeometryWorkspace(scene)
		if err != nil || got != 3*vertexBytes+12 {
			t.Fatal("重复来源或纯FX改变单GEOS报价", got, err)
		}
		scene.Sky = &SkySource{Model: ModelAsset{Definition: multi}}
		got, err = QuoteClassicGeometryWorkspace(scene)
		want := max(3*vertexBytes+36, 6*vertexBytes+12)
		if err != nil || got != want {
			t.Fatal("天空或逐GEOS完整最大值不同", got, want, err)
		}
	})

	t.Run("首用失败与同文档恢复", func(t *testing.T) {
		input := testScene(9)
		old, oldOwner := r4Open(t, input)
		defer old.Close()
		oldPacket := testFrame(t, old)
		oldRef := old.scene.models[input.Models[0].Key].geosets[0].geometry
		failed, owner := r4Open(t, input)
		defer failed.Close()
		prepareTestModel(t, failed)
		owner.failGeometry = owner.geometryCalls + 1
		_, err := failed.CaptureSceneFrame(engine.RenderFrame{Width: int32(failed.view.Width), Height: int32(failed.view.Height)})
		if err == nil || failed.Status().LastError == nil || !failed.Status().LastError.RecoverRequired || failed.scene.models[input.Models[0].Key].geosets[0].geometry.Valid() {
			t.Fatal("首用失败未保留零引用并进入恢复", err)
		}
		model, err := failed.ExportModelState()
		if err != nil {
			t.Fatal(err)
		}
		shadow, err := failed.ExportFixedShadowState()
		if err != nil {
			t.Fatal(err)
		}
		input.ModelRecovery, input.FixedShadowState = model, &shadow
		next, nextOwner := r4Open(t, input)
		defer next.Close()
		fresh := testFrame(t, next)
		if !next.scene.models[input.Models[0].Key].geosets[0].geometry.Valid() || len(nextOwner.geometry) == 0 || oldPacket.Passes[0].Runs[len(oldPacket.Passes[0].Runs)-1].Geometry != oldRef {
			t.Fatal("同文档恢复未登记或旧packet被改写")
		}
		if _, retired := oldOwner.retired[oldRef]; retired {
			t.Fatal("恢复新owner提前退休旧几何")
		}
		r86oFinish(old, oldPacket)
		r86oFinish(next, fresh)
	})
}
