package render

import (
	"bytes"
	"encoding/binary"
	"math"
	"testing"

	"kaijuengine.com/rendering"
	"kaijuengine.com/rendering/gpu_enums"
	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/war3/cliff"
)

// 9×9格点平地：一张type0影子、一张加性splat、一张完全在图外的影子。
func r78GroundScene(t *testing.T) (InitialScene, [2]float32) {
	t.Helper()
	input := testScene(9)
	layout, err := cliff.CompileLayout(cliff.GridInput{Width: 9, Height: 9, AuthorOrigin: cliff.Vec2(input.Terrain.Center)})
	if err != nil {
		t.Fatal(err)
	}
	origin := [2]float32(layout.NativeOrigin())
	shadow, splat := AssetKey{0x78, 1}, AssetKey{0x78, 2}
	input.Textures = append(input.Textures,
		TextureAsset{Key: shadow, Levels: []rendering.TextureMipRGBA{{Width: 1, Height: 1, Pixels: []byte{0, 0, 0, 191}}}},
		TextureAsset{Key: splat, Levels: []rendering.TextureMipRGBA{{Width: 1, Height: 1, Pixels: []byte{255, 200, 100, 255}}}})
	input.GroundImages = []GroundImage{
		{Kind: GroundImageShadow, Owner: ObjectID{1, 1}, Texture: shadow, Min: [2]float32{origin[0] + 192, origin[1] + 192}, Size: [2]float32{140, 140}, Color: [4]float32{0, 0, 0, 170.0 / 255}},
		{Kind: GroundImageSplat, Owner: ObjectID{1, 1}, Texture: splat, Min: origin, Size: [2]float32{300, 300}, Color: [4]float32{1, 1, 1, 1}, Additive: true},
		{Kind: GroundImageShadow, Texture: shadow, Min: [2]float32{origin[0] - 2000, origin[1]}, Size: [2]float32{100, 100}},
	}
	return input, origin
}

func r78Renderer(t *testing.T, input InitialScene) (*Renderer, *fakeResources) {
	t.Helper()
	f := newFakeResources()
	r := newRenderer(f, 78)
	r.camera = f.ref()
	if err := r.SetView(testView()); err != nil {
		t.Fatal(err)
	}
	if err := r.Open(input); err != nil {
		t.Fatal(err)
	}
	return r, f
}

func TestR78GroundImageMeshDrawOrderAndLocalRebuild(t *testing.T) {
	input, origin := r78GroundScene(t)
	t.Run("贴地图管线不写深度且双面", func(t *testing.T) {
		f := newFakeResources()
		r := newRenderer(f, 78)
		r.camera = f.ref()
		if err := r.SetView(testView()); err != nil {
			t.Fatal(err)
		}
		fs, err := shader("groundimage.frag")
		if err != nil || len(f.pipelines) < 2 {
			t.Fatal("贴地图fragment未嵌入或管线未登记", err)
		}
		for n, want := range [2]gpu_enums.BlendFactor{gpu_enums.BlendFactorOneMinusSrcAlpha, gpu_enums.BlendFactorOne} {
			d := f.pipelines[len(f.pipelines)-2+n]
			p := d.Pipeline
			if !bytes.Equal(d.FragmentSPV, fs) || p.DepthStencil.DepthWriteEnable || !p.DepthStencil.DepthTestEnable || p.DepthStencil.DepthCompareOp != gpu_enums.CompareOpLessOrEqual || p.Rasterization.CullMode != gpu_enums.CullModeNone || !p.ColorBlendAttachments[0].BlendEnable || p.ColorBlendAttachments[0].DstColorBlendFactor != want {
				t.Fatal("贴地图管线状态", n, p.DepthStencil, p.Rasterization.CullMode, p.ColorBlendAttachments[0])
			}
		}
	})
	r, f := r78Renderer(t, input)
	g := r.scene.groundImages
	if g == nil || len(g.records) != 3 {
		t.Fatal("贴地图目录未登记")
	}
	if got := r.Status().GroundImages; got != (GroundImageStats{Records: 3, Shadows: 2, Splats: 1, Meshes: 2, GeometryCreated: 2}) {
		t.Fatal("目录统计", got)
	}
	// 原拓扑NX=2+⌊W/128⌋、起始tile=⌊(Min−原点)/128⌋，再裁到8×8 cell。
	if g.records[0].cells != [4]int{1, 1, 4, 4} || g.records[1].cells != [4]int{0, 0, 4, 4} || g.records[2].geometry.Valid() || g.records[2].cells[0] < g.records[2].cells[2] {
		t.Fatal("tile覆盖或图外裁剪", g.records[0].cells, g.records[1].cells, g.records[2].cells)
	}
	height := func(state *cliff.State, x, y int) float32 {
		p, err := state.Point(cliff.PointID(y*9 + x))
		if err != nil {
			t.Fatal(err)
		}
		return p.Position[2]
	}
	// 影子外圈从128到512（世界相对原点），UV线性外推越出[0,1]；顶点高=角点高+1。
	shadow := f.geometry[g.records[0].geometry]
	if len(shadow.vertices) != 9*4 || len(shadow.indices) != 9*6 || g.records[0].count != 54 {
		t.Fatal("影子网格规模", len(shadow.vertices), len(shadow.indices))
	}
	minU, maxU, minV, maxV := float32(math.Inf(1)), float32(math.Inf(-1)), float32(math.Inf(1)), float32(math.Inf(-1))
	for _, v := range shadow.vertices {
		x, y := int(math.Round(float64(v.Position[0]-origin[0])/128)), int(math.Round(float64(v.Position[2]-origin[1])/128))
		if v.Position[1] != height(r.scene.terrain.state, x, y)+groundImageLift {
			t.Fatal("顶点未贴地或抬升不符", v.Position, x, y)
		}
		minU, maxU, minV, maxV = min(minU, v.UV0[0]), max(maxU, v.UV0[0]), min(minV, v.UV0[1]), max(maxV, v.UV0[1])
	}
	near := func(a, b float32) bool { return math.Abs(float64(a-b)) < 1e-5 }
	if !near(minU, (128-192)/140.0) || !near(maxU, (512-192)/140.0) || !near(minV, 1-(512-192)/140.0) || !near(maxV, 1-(128-192)/140.0) {
		t.Fatal("UV没有按图像矩形映射并外推", minU, maxU, minV, maxV)
	}
	// 帧序：地表→splat→shade→影子→模型／水队列。
	packet := testFrame(t, r)
	runs := packet.Passes[0].Runs
	at := map[rendering.SceneResourceRef]int{}
	for n, run := range runs {
		at[run.Geometry] = n
	}
	shadowAt, shadowOK := at[g.records[0].geometry]
	splatAt, splatOK := at[g.records[1].geometry]
	lastTerrain, firstModel := -1, len(runs)
	natives := map[rendering.SceneResourceRef]bool{}
	for _, ref := range r.target.nativePipelines {
		natives[ref] = true
	}
	for n, run := range runs {
		if run.Pipeline == r.target.pipelines[pipelineKey{terrain: true, blend: BlendOpaque}] {
			lastTerrain = n
		}
		if natives[run.Pipeline] && n < firstModel {
			firstModel = n
		}
	}
	if !shadowOK || !splatOK || !(lastTerrain < splatAt && splatAt < shadowAt && shadowAt < firstModel) || firstModel == len(runs) {
		t.Fatal("贴地图帧序", lastTerrain, splatAt, shadowAt, firstModel, len(runs))
	}
	push := func(run rendering.SceneDrawRun, at int) float32 {
		return math.Float32frombits(binary.LittleEndian.Uint32(packet.Passes[0].Push[int(run.PushOffset)+at:]))
	}
	if runs[splatAt].Pipeline != r.target.groundImagePipelines[1] || runs[shadowAt].Pipeline != r.target.groundImagePipelines[0] || push(runs[shadowAt], 76) != 170.0/255 || push(runs[splatAt], 92) != 1 || push(runs[shadowAt], 92) != 0 {
		t.Fatal("加性／alpha管线或tint、雾标志未进push")
	}
	// 角点(2,2)同属两张图：失败注入时私有候选全部退休且不发布。
	index := uint32(2*9 + 2)
	before := r.scene.terrain.source.Points[index]
	after := before
	binary.LittleEndian.PutUint16(after[:2], 8192+512)
	delta := ChangeSet{DocID: r.scene.docID, BaseRevision: 1, Revision: 2, Terrain: []TerrainPointChange{{Index: index, Before: before, After: after}}}
	probe, pf := r78Renderer(t, input)
	calls := pf.geometryCalls
	if err := probe.Apply(delta); err != nil {
		t.Fatal(err)
	}
	oldShadow, oldSplat := g.records[0].geometry, g.records[1].geometry
	existing := map[rendering.SceneResourceRef]bool{}
	for ref := range f.geometry {
		existing[ref] = true
	}
	f.failGeometry = f.geometryCalls + pf.geometryCalls - calls
	if err := r.Apply(delta); err == nil {
		t.Fatal("末个贴地图几何失败未拒绝")
	}
	for ref := range f.geometry {
		if _, retired := f.retired[ref]; !existing[ref] && !retired {
			t.Fatal("失败候选几何未退休", ref)
		}
	}
	if r.scene.revision != 1 || g.records[0].geometry != oldShadow || g.records[1].geometry != oldSplat {
		t.Fatal("失败Apply部分发布了贴地图")
	}
	f.failGeometry = 0
	oldHeight := height(r.scene.terrain.state, 2, 2)
	if err := r.Apply(delta); err != nil {
		t.Fatal(err)
	}
	newHeight := height(r.scene.terrain.state, 2, 2)
	if newHeight == oldHeight || g.records[0].geometry == oldShadow || g.records[1].geometry == oldSplat || g.records[2].geometry.Valid() {
		t.Fatal("相交记录未局部重建", oldHeight, newHeight)
	}
	retiring := map[rendering.SceneResourceRef]bool{}
	for _, ref := range r.pendingRetire {
		retiring[ref] = true
	}
	if !retiring[oldShadow] || !retiring[oldSplat] {
		t.Fatal("旧贴地图几何未进延迟退休")
	}
	found := false
	for _, v := range f.geometry[g.records[0].geometry].vertices {
		if near(v.Position[0], origin[0]+256) && near(v.Position[2], origin[1]+256) {
			found = true
			if v.Position[1] != newHeight+groundImageLift {
				t.Fatal("重建网格未取新角点高度", v.Position[1], newHeight)
			}
		}
	}
	if !found {
		t.Fatal("重建网格缺少被改角点")
	}
	if got := r.Status().GroundImages; got.LastRebuilt != 2 || got.GeometryRetired != 2 || got.GeometryCreated != 4 || got.Meshes != 2 {
		t.Fatal("重建统计", got)
	}
	// 远处角点(7,7)只影响cell(6..7)，与两张图都不相交。
	far := uint32(7*9 + 7)
	farBefore := r.scene.terrain.source.Points[far]
	farAfter := farBefore
	binary.LittleEndian.PutUint16(farAfter[:2], 8192+256)
	kept := g.records[0].geometry
	if err := r.Apply(ChangeSet{DocID: r.scene.docID, BaseRevision: 2, Revision: 3, Terrain: []TerrainPointChange{{Index: far, Before: farBefore, After: farAfter}}}); err != nil {
		t.Fatal(err)
	}
	if g.records[0].geometry != kept || r.Status().GroundImages.LastRebuilt != 0 {
		t.Fatal("不相交编辑重建了贴地图")
	}
}

// 真实调度路径：作者高度经维护发布后，相交影子取新角点高度，远处影子不动。
func TestR78GroundImageScheduledHeightRebuild(t *testing.T) {
	d, source, _ := R11TestFixture(t, 15, nil)
	origin := [2]float32(source.Cliffs.State.Layout().NativeOrigin())
	texture := AssetKey{0x78, 3}
	source.Textures = append(source.Textures, TextureAsset{Key: texture, Levels: []rendering.TextureMipRGBA{{Width: 1, Height: 1, Pixels: []byte{0, 0, 0, 191}}}})
	source.GroundImages = []GroundImage{
		{Kind: GroundImageShadow, Texture: texture, Min: [2]float32{origin[0] + 9*128 - 60, origin[1] + 13*128 - 60}, Size: [2]float32{120, 120}, Color: [4]float32{0, 0, 0, 1}},
		{Kind: GroundImageShadow, Texture: texture, Min: [2]float32{origin[0] + 128, origin[1] + 128}, Size: [2]float32{120, 120}, Color: [4]float32{0, 0, 0, 1}},
	}
	r, f := r11Open(t, source)
	R11TestMaintain(t, d, r)
	g := r.scene.groundImages
	near, far := g.records[0].geometry, g.records[1].geometry
	if !near.Valid() || !far.Valid() {
		t.Fatal("调度地形下贴地图未建网格")
	}
	height, err := d.Apply(r18HeightMeta(t, d, "R78高度"), editdoc.Edit{Height: []editdoc.HeightEdit{{Rect: [4]int{9, 13, 9, 13}, DeltaRaw: 64}}})
	if err != nil {
		t.Fatal(err)
	}
	if err = r.Apply(R11TestBridge(t, height)); err != nil {
		t.Fatal(err)
	}
	R11TestMaintain(t, d, r)
	point, err := r.scene.terrain.state.Point(cliff.PointID(13*17 + 9))
	if err != nil {
		t.Fatal(err)
	}
	if g.records[1].geometry != far || g.records[0].geometry == near {
		t.Fatal("调度路径没有只重建相交贴地图")
	}
	found := false
	for _, v := range f.geometry[g.records[0].geometry].vertices {
		if v.Position[0] == point.Position[0] && v.Position[2] == point.Position[1] {
			found = true
			if v.Position[1] != point.Position[2]+groundImageLift {
				t.Fatal("调度重建未取维护后角点高度", v.Position[1], point.Position[2])
			}
		}
	}
	if !found {
		t.Fatal("重建网格缺被编辑角点")
	}
}
