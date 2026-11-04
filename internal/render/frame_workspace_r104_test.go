package render

import (
	"bytes"
	"errors"
	"math"
	"reflect"
	"strings"
	"testing"
	"unsafe"

	"kaijuengine.com/engine"
	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

func TestR104RendererCaptureWorkspaceReuse(t *testing.T) {
	t.Run("原枚举字面与同容量目标", func(t *testing.T) {
		g := orderFixture(mdx.ClassicVertexGroups, 0, 4)
		g.source.gpu.geosets[0].draws = append(g.source.gpu.geosets[0].draws, classicPrimitiveGPU{first: 3, count: 3, topology: mdx.PrimitiveTriangles})
		g.layers[0].draw.matrix[0] = mdx.ClassicMatrix48{0: 2}
		g.layers[1].draw.matrix[0] = mdx.ClassicMatrix48{0: 7}
		g.layers[1].draw.packed = 0xaa123456
		frame := &classicFrame{q20: []modelRecord20{{words: [5]uint32{0, 3}, geo: g}}}
		out := nativeExecutablesInto(make([]modelExecutable, 0, 4), frame)
		if len(out) != 4 {
			t.Fatal("共享分支未出四draw")
		}
		for i, first := range [4]uint32{0, 0, 3, 3} {
			if out[i].primitive.first != first || out[i].layer.matrix != g.layers[0].draw.matrix {
				t.Fatal("共享分支primitive到layer顺序或首层矩阵不同", i)
			}
		}
		if out[1].layer.packed != 0xaaffffff || out[3].layer.packed != 0xaaffffff || g.layers[1].draw.packed != 0xaa123456 {
			t.Fatal("共享Modulate颜色或冻结源层被改")
		}
		base := &out[0]
		g.layers[1].visibility = 128
		out = nativeExecutablesInto(out[:0], frame)
		if len(out) != 4 || &out[0] != base {
			t.Fatal("同容量native目标未复用")
		}
		for i, first := range [4]uint32{0, 3, 0, 3} {
			if out[i].primitive.first != first {
				t.Fatal("非共享layer到primitive顺序不同", i)
			}
		}
		if out[2].layer.matrix != g.layers[1].draw.matrix || out[2].layer.packed != 0xaa123456 {
			t.Fatal("非共享次层矩阵或颜色不同")
		}
		if !reflect.DeepEqual(out, nativeExecutables(frame)) {
			t.Fatal("实际目标枚举与原wrapper不同")
		}
	})

	t.Run("合页字面与完整增长峰值", func(t *testing.T) {
		r, resources := testRenderer(t, 5)
		defer r.Close()
		av, ai := r86cQuad(1)
		bv, bi := r86cQuad(2)
		moreV, moreI := r86cQuad(3)
		bv = append(bv, moreV...)
		for _, i := range moreI {
			bi = append(bi, i+4)
		}
		// testScene已登记模型纹理Key2；合页阶段也解析真实绑定，不能沿零值Key绕过目录。
		binding := ModelTextureBinding{Texture: AssetKey{2}}
		a, b := &pre2Draw{hash: AssetKey{1}, binding: binding, vertices: av, indices: ai}, &pre2Draw{hash: AssetKey{2}, binding: binding, vertices: bv, indices: bi}
		frame := &classicFrame{q24: []modelRecord24{{pre2: b}, {}, {pre2: &pre2Draw{hash: AssetKey{3}, binding: binding, vertices: av}}, {pre2: a}, {pre2: b}}}
		page := &modelPacketPage{}
		r.pre2VertexScratch = make([]rendering.Vertex, 0, 2)
		r.pre2IndexScratch = make([]uint32, 0, 2)
		oldVertex, oldIndex := &r.pre2VertexScratch[:2][0], &r.pre2IndexScratch[:2][0]
		scratchBytes := uint64(2)*uint64(unsafe.Sizeof(rendering.Vertex{})) + 8
		geometryBytes := uint64(12)*uint64(unsafe.Sizeof(rendering.Vertex{})) + 18*4
		// 仅新增容量差恰能容纳；完整新数组与旧cap同时在场则必须前置拒绝，沿R86f虚拟字节夹具。
		r.modelPages = []*modelPacketPage{{pre2Bytes: math.MaxUint64 - 2*geometryBytes}}
		if r.pre2HeldBytes() != math.MaxUint64-2*geometryBytes+scratchBytes {
			t.Fatal("held漏记工作区实际cap")
		}
		calls := resources.geometryCalls
		if err := r.preparePRE2Page(page, frame); !errors.Is(err, ErrUnsupported) || resources.geometryCalls != calls || page.pre2Geometry != nil || &r.pre2VertexScratch[:2][0] != oldVertex || &r.pre2IndexScratch[:2][0] != oldIndex {
			t.Fatal("增长峰值只计容量差、未前置拒绝或改变原工作区", err)
		}
		r.modelPages = nil
		if err := r.preparePRE2Page(page, frame); err != nil {
			t.Fatal(err)
		}
		ga, gb := page.pre2Geometry[a.hash], page.pre2Geometry[b.hash]
		if resources.geometryCalls != calls+1 || ga.ref != gb.ref || gb.first != 0 || gb.count != 12 || ga.first != 12 || ga.count != 6 || page.pre2Bytes != geometryBytes {
			t.Fatal("去重次序/一次登记/页内范围或字节账不同", ga, gb, page.pre2Bytes)
		}
		body := resources.geometry[ga.ref]
		if !reflect.DeepEqual(body.indices, []uint32{0, 1, 2, 3, 2, 1, 4, 5, 6, 7, 6, 5, 8, 9, 10, 11, 10, 9}) || len(body.vertices) != 12 {
			t.Fatal("合页索引或顶点数不等独立字面")
		}
		for i, p := range [12][3]float32{{2, 0, 4}, {2, 1, 4}, {2, 2, 4}, {2, 3, 4}, {3, 0, 6}, {3, 1, 6}, {3, 2, 6}, {3, 3, 6}, {1, 0, 2}, {1, 1, 2}, {1, 2, 2}, {1, 3, 2}} {
			if body.vertices[i].Position != p || body.vertices[i].UV0 != ([2]float32{float32(i % 4), p[0]}) {
				t.Fatal("合页位置或UV不等独立字面", i)
			}
		}
		if r.pre2HeldBytes() != uint64(cap(r.pre2VertexScratch))*uint64(unsafe.Sizeof(rendering.Vertex{}))+uint64(cap(r.pre2IndexScratch))*4 {
			t.Fatal("空页目录外held不等真实工作区容量")
		}
		if &body.vertices[0] == &r.pre2VertexScratch[:12][0] || &body.indices[0] == &r.pre2IndexScratch[:18][0] {
			t.Fatal("资源owner借了可写工作区")
		}
		if err := r.preparePRE2Page(page, frame); err != nil || resources.geometryCalls != calls+1 {
			t.Fatal("相同集合未复用Ref", err)
		}
	})

	t.Run("真实Capture复用清引用失败与旧lease", func(t *testing.T) {
		s := testScene(9)
		a := r13Asset(t, false)
		// 沿R86b合法两发射器源；第一受光，保证后续Lighting切换真实产生新管线键。
		source := `Version {FormatVersion 800,} Textures 1 {Bitmap {Image "r13.blp",}}` + r13EmitterMDL(0, "ModelSpace,", "Blend", 48, 0) + r13EmitterMDL(1, "Unshaded, ModelSpace,", "Additive", 32, 0) + `PivotPoints 2 {{0,0,0},{0,0,0},}`
		definition, err := mdx.CompilePRE2([]byte(source), mdx.ClassicCompileOptions{Format: mdx.ClassicTextMDL, Target: mdx.ClassicKKWEEditorD3D8})
		if err != nil {
			t.Fatal("合法R104两发射器源未到断言", err)
		}
		a.PRE2 = definition
		a.PRE2Textures = append(a.PRE2Textures, PRE2TextureBinding{SourceOrdinal: 1, Binding: a.PRE2Textures[0].Binding})
		mesh := s.Objects[0]
		mesh.ID.Slot, mesh.World[12] = 2, 1<<20
		s.Models = append(s.Models, a)
		s.Objects = []Object{{ID: ObjectID{1, 1}, Asset: a.Key, ModelSourceKey: a.SourceKey, World: identity(), Appearance: classicFixtureAppearance()}, mesh}
		rt := R13TestRuntimeFor(t, s.DocID, []ModelAsset{a}, []uint64{101})
		rt.Publish(t, 101, identity(), .25, 0)
		r, resources := r13Open(t, s)
		r13Prepare(t, r, rt)
		all := nativeExecutables(r.modelFrame)
		if len(all) != 3 || all[0].geo == nil {
			t.Fatal("合法场景未含cull前的普通mesh与两PRE2")
		}
		calls := resources.geometryCalls
		first := r13Freeze(t, r)
		defer first.Lease.Release()
		oldRef := r86bCheckPackedRuns(t, r, resources, first)
		if resources.geometryCalls != calls+1 {
			t.Fatal("两发射器页未保持一次登记")
		}
		oldGeometry := resources.geometry[oldRef]
		oldBody := fakeGeometry{append([]rendering.Vertex(nil), oldGeometry.vertices...), append([]uint32(nil), oldGeometry.indices...)}
		oldPush := append([]byte(nil), first.Passes[0].Push...)
		oldUploads := make([][]byte, len(first.Uploads))
		for i, u := range first.Uploads {
			oldUploads[i] = append([]byte(nil), u.Source...)
		}
		assertClear := func() {
			t.Helper()
			if len(r.nativeExecutionScratch) != 0 || cap(r.nativeExecutionScratch) < len(all) {
				t.Fatal("native工作区没有保空len及完整容量")
			}
			for _, draw := range r.nativeExecutionScratch[:cap(r.nativeExecutionScratch)] {
				if !reflect.DeepEqual(draw, modelExecutable{}) {
					t.Fatal("退场仅清了可见前缀，仍持有对象/FX引用")
				}
			}
		}
		assertClear()
		nativeBase := &r.nativeExecutionScratch[:cap(r.nativeExecutionScratch)][0]
		vertexBase := &r.pre2VertexScratch[:cap(r.pre2VertexScratch)][0]
		indexBase := &r.pre2IndexScratch[:cap(r.pre2IndexScratch)][0]
		world := identity()
		world[12] = 64
		rt.Publish(t, 101, world, 0, 0)
		r13Prepare(t, r, rt)
		second := r13Freeze(t, r)
		defer second.Lease.Release()
		nextRef := r86bCheckPackedRuns(t, r, resources, second)
		if oldRef == nextRef || nativeBase != &r.nativeExecutionScratch[:cap(r.nativeExecutionScratch)][0] || vertexBase != &r.pre2VertexScratch[:cap(r.pre2VertexScratch)][0] || indexBase != &r.pre2IndexScratch[:cap(r.pre2IndexScratch)][0] {
			t.Fatal("同容量后继Capture未复用唯一CPU工作区，或旧页资源被冒用")
		}
		assertClear()
		if !reflect.DeepEqual(resources.geometry[oldRef], oldBody) || !bytes.Equal(first.Passes[0].Push, oldPush) {
			t.Fatal("新Capture覆盖在途旧几何或push")
		}
		for i, u := range first.Uploads {
			if !bytes.Equal(u.Source, oldUploads[i]) {
				t.Fatal("新Capture覆盖旧上传")
			}
		}
		if _, retired := resources.retired[oldRef]; retired {
			t.Fatal("在途旧页提前退休")
		}
		environment := r.scene.environment
		environment.Revision++
		environment.LightingEnabled = false
		if err := r.SetEnvironment(environment); err != nil {
			t.Fatal(err)
		}
		r13Prepare(t, r, rt)
		pipelineCalls := len(resources.pipelines)
		resources.failPipeline = pipelineCalls + 1
		_, err = r.CaptureSceneFrame(engine.RenderFrame{Width: int32(r.view.Width), Height: int32(r.view.Height)})
		if err == nil || !strings.Contains(err.Error(), "定向管线失败") || len(resources.pipelines) != pipelineCalls || r.Status().LastError == nil || !r.Status().LastError.RecoverRequired {
			t.Fatal("新Lighting键没有真实命中资源失败与fatal门", err)
		}
		assertClear()
		if !reflect.DeepEqual(resources.geometry[oldRef], oldBody) || !bytes.Equal(first.Passes[0].Push, oldPush) {
			t.Fatal("失败Capture改写旧包")
		}
		if err := r.Close(); err != nil {
			t.Fatal(err)
		}
		if r.nativeExecutionScratch != nil || r.pre2VertexScratch != nil || r.pre2IndexScratch != nil {
			t.Fatal("Close没有释放三个私有工作区")
		}
	})
}
