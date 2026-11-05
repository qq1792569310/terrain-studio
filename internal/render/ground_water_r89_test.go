package render

import (
	"bytes"
	"encoding/binary"
	"math"
	"testing"

	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/war3/cliff"
)

// 9×9平地（地面Z=0）：x=0..3为水，水深沿x递减（水皮64/48/32/16），x=4只有水位无水标志，x≥5无水位。
func r89WaterScene(t *testing.T) (InitialScene, [2]float32, AssetKey) {
	t.Helper()
	s := r5Scene(9, false)
	for i := range s.Terrain.Points {
		x := i % 9
		raw := uint16(0)
		if x <= 4 {
			raw = uint16(8192 + (64-16*x)*4)
		}
		binary.LittleEndian.PutUint16(s.Terrain.Points[i][2:4], raw)
		if x <= 3 {
			s.Terrain.Points[i][4] |= 0x40
		}
	}
	d := &s.Water.Definitions[0]
	d.MinDepth, d.MaxDepth, d.DeepLevel = 10, 72, 64
	d.DepthRGBA = [4][4]byte{{255, 255, 255, 10}, {255, 255, 255, 219}, {255, 255, 255, 219}, {255, 255, 255, 250}}
	r5RefreshSource(s.Water)
	origin := [2]float32{s.Terrain.Center[0], s.Terrain.Center[1]}
	shadow := AssetKey{0x89, 1}
	s.Textures = append(s.Textures, TextureAsset{Key: shadow, Levels: []rendering.TextureMipRGBA{{Width: 1, Height: 1, Pixels: []byte{0, 0, 0, 191}}}})
	color := [4]float32{0, 0, 0, 170.0 / 255}
	land := GroundImage{Kind: GroundImageShadow, Owner: ObjectID{1, 1}, Texture: shadow, Min: [2]float32{origin[0] + 150, origin[1] + 150}, Size: [2]float32{300, 300}, Color: color}
	water := land
	water.AboveWater, water.WaterAlpha = true, true
	// 第三张：整张落在x≥5的干地，水面影子不建网格。
	dry := water
	dry.Min = [2]float32{origin[0] + 5*128 + 10, origin[1] + 150}
	dry.Size = [2]float32{100, 100}
	s.GroundImages = []GroundImage{land, water, dry}
	return s, origin, shadow
}

func r89Corner(origin [2]float32, v rendering.Vertex) int {
	x := int(math.Round(float64(v.Position[0]-origin[0]) / 128))
	y := int(math.Round(float64(v.Position[2]-origin[1]) / 128))
	return y*9 + x
}

func TestR89WaterShadowMeshAlphaAndPass(t *testing.T) {
	s, origin, _ := r89WaterScene(t)
	r, f := r4Open(t, s)
	defer r.Close()
	g := r.scene.groundImages
	if got := r.Status().GroundImages; got != (GroundImageStats{Records: 3, Shadows: 3, Meshes: 2, GeometryCreated: 2, WaterShadows: 2}) {
		t.Fatal("水面影子目录统计", got)
	}
	if g.records[2].geometry.Valid() {
		t.Fatal("干地上的水面影子不应建网格")
	}
	// 深度48／32／16的湿角独立取LUT字节156／94／32；x4虽有水位但无水标志，顶点alpha保1。
	waterAlpha := map[int]float32{1: 156.0 / 255, 2: 94.0 / 255, 3: 32.0 / 255, 4: 1}
	land, water := f.geometry[g.records[0].geometry], f.geometry[g.records[1].geometry]
	// 图像cell[1,4)…裁后x∈[1,5)、y∈[1,5)：陆地4×4；水面只留任一角湿的x=1..3共12格。
	if len(land.vertices) != 16*4 || len(water.vertices) != 12*4 {
		t.Fatal("陆地／水面影子cell数", len(land.vertices)/4, len(water.vertices)/4)
	}
	for _, v := range land.vertices {
		if v.Position[1] != groundImageLift || v.Color[3] != 1 {
			t.Fatal("陆地影子应贴地且不带水alpha", v.Position, v.Color)
		}
	}
	alphas := map[float32]bool{}
	for _, v := range water.vertices {
		at := r89Corner(origin, v)
		x := at % 9
		surface := float32(64 - 16*x)
		// 原0x6F740F10：max(地面0, 水皮+2)；x=4无水标志仍取其水位（原式不判标志）。
		if want := max(0, surface+2) + groundImageLift; v.Position[1] != want {
			t.Fatal("水面影子顶点高", at, v.Position[1], want)
		}
		a, ok := waterAlpha[x]
		if !ok || v.Color[3] != a || v.Color[0] != 1 {
			t.Fatal("水面影子湿角LUT／干角1的独立预期", at, v.Color, a, ok)
		}
		alphas[a] = true
	}
	if len(alphas) != 4 {
		t.Fatal("测试场应有三档湿角alpha与一档干角1", alphas)
	}
	// 帧序：陆地影子在模型／水之前（原pass3），水面影子在模型／水之后（原pass4）。
	r5Prepare(t, r, s, s.Water.Phase)
	packet := r5Packet(t, r)
	runs := packet.Passes[0].Runs
	special := map[rendering.SceneResourceRef]bool{}
	for _, ref := range r.target.nativePipelines {
		special[ref] = true
	}
	for _, ref := range r.target.waterPipelines {
		special[ref] = true
	}
	landAt, waterAt, firstQueue, lastQueue := -1, -1, len(runs), -1
	for n, run := range runs {
		switch {
		case run.Geometry == g.records[0].geometry:
			landAt = n
		case run.Geometry == g.records[1].geometry:
			waterAt = n
		case special[run.Pipeline]:
			firstQueue, lastQueue = min(firstQueue, n), max(lastQueue, n)
		}
	}
	if landAt < 0 || waterAt < 0 || lastQueue < 0 || !(landAt < firstQueue && lastQueue < waterAt) {
		t.Fatal("水面影子pass次序", landAt, firstQueue, lastQueue, waterAt)
	}
	if runs[waterAt].Pipeline != r.target.groundImagePipelines[0] {
		t.Fatal("水面影子应走alpha贴地图管线")
	}
	push := func(run rendering.SceneDrawRun, at int) float32 {
		return math.Float32frombits(binary.LittleEndian.Uint32(packet.Passes[0].Push[int(run.PushOffset)+at:]))
	}
	if push(runs[waterAt], 76) != 170.0/255 || push(runs[landAt], 76) != 170.0/255 {
		t.Fatal("两张影子同一影子色")
	}
	vs, err := shader("groundimage.vert")
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range f.pipelines {
		if d.Pipeline.DepthStencil.DepthWriteEnable {
			continue
		}
		if fs, _ := shader("groundimage.frag"); bytes.Equal(d.FragmentSPV, fs) && !bytes.Equal(d.VertexSPV, vs) {
			t.Fatal("贴地图管线未改用透传alpha的vertex")
		}
	}
	// 湖内角(2,2)地面抬到40（高于水皮32）：两张影子都按候选地形与候选水面视图重建，干地记录不动。
	// 普通Apply只接高度／地表位；水标志编辑走调度路径（planGroundImages同参，另见调度测试）。
	index := uint32(2*9 + 2)
	before := r.scene.terrain.source.Points[index]
	after := before
	binary.LittleEndian.PutUint16(after[:2], 8192+40*4)
	oldLand, oldWater := g.records[0].geometry, g.records[1].geometry
	if err := r.Apply(ChangeSet{DocID: r.scene.docID, BaseRevision: 1, Revision: 2, Terrain: []TerrainPointChange{{Index: index, Before: before, After: after}}}); err != nil {
		t.Fatal(err)
	}
	if g.records[0].geometry == oldLand || g.records[1].geometry == oldWater || g.records[2].geometry.Valid() {
		t.Fatal("湖内抬地未重建两张影子，或干地记录被建")
	}
	newAlpha := map[int]float32{}
	for _, c := range r.scene.water.chunks {
		for _, geo := range c.geometry {
			if geo.ref.Valid() {
				for _, v := range f.geometry[geo.ref].vertices {
					newAlpha[r89Corner(origin, v)] = v.Color[3]
				}
			}
		}
	}
	found := false
	for _, v := range f.geometry[g.records[1].geometry].vertices {
		if r89Corner(origin, v) == int(index) {
			found = true
			// 地面40高于水皮32，已是干角，影子alpha保1；水面网格仍沿原深度表首格10/255。
			if v.Position[1] != 40+groundImageLift || v.Color[3] != 1 || newAlpha[int(index)] != 10.0/255 {
				t.Fatal("抬地后水面影子高或alpha", v.Position, v.Color, newAlpha[int(index)])
			}
		}
	}
	if got := r.Status().GroundImages; !found || got.Meshes != 2 || got.LastRebuilt != 2 {
		t.Fatal("湖内抬地重建", found, got)
	}
}

// 调度路径：开图时水未建（无水系统，水面影子无网格）；首浅水笔经作者Apply激活水、维护发布后，
// 水面影子按候选水面视图建出；高度沿水皮，只有湿角取深度alpha，干角保1。
func TestR89WaterShadowScheduledFirstWater(t *testing.T) {
	d, s, _ := R14TestFixture(t)
	shadow := AssetKey{0x89, 2}
	s.Textures = append(s.Textures, TextureAsset{Key: shadow, Levels: []rendering.TextureMipRGBA{{Width: 1, Height: 1, Pixels: []byte{0, 0, 0, 191}}}})
	land := GroundImage{Kind: GroundImageShadow, Texture: shadow, Min: [2]float32{-612, -100}, Size: [2]float32{200, 200}, Color: [4]float32{0, 0, 0, 170.0 / 255}}
	water := land
	water.AboveWater, water.WaterAlpha = true, true
	s.GroundImages = []GroundImage{land, water}
	r, f := r14Open(t, s)
	R11TestMaintain(t, d, r)
	g := r.scene.groundImages
	if r.scene.water != nil || !g.records[0].geometry.Valid() || g.records[1].geometry.Valid() {
		t.Fatal("首水前水面影子不应有网格")
	}
	if err := r.Apply(R14TestBridge(t, R14TestWater(t, d, "R89首浅水", editdoc.BrushShallow, [2]float64{-512, 0}, nil, [4]byte{'C', 'L', 'd', 'i'}))); err != nil {
		t.Fatal(err)
	}
	R11TestMaintain(t, d, r)
	if r.scene.water == nil || !g.records[1].geometry.Valid() {
		t.Fatal("首浅水后水面影子未建")
	}
	origin := [2]float32(r.scene.terrain.layout.NativeOrigin())
	corner := func(v rendering.Vertex) int {
		return int(math.Round(float64(v.Position[2]-origin[1])/128))*17 + int(math.Round(float64(v.Position[0]-origin[0])/128))
	}
	surface := map[int][2]float32{}
	for _, c := range r.scene.water.chunks {
		for _, geo := range c.geometry {
			if geo.ref.Valid() {
				for _, v := range f.geometry[geo.ref].vertices {
					surface[corner(v)] = [2]float32{v.Position[1], v.Color[3]}
				}
			}
		}
	}
	checked, raised, wetCount, dryCount := 0, 0, 0, 0
	for _, v := range f.geometry[g.records[1].geometry].vertices {
		at := corner(v)
		p, err := r.scene.terrain.state.Point(cliff.PointID(at))
		if err != nil {
			t.Fatal(err)
		}
		w, ok := surface[at]
		// 由已接纳作者水标志和地面／水皮高低判湿，不从影子自身颜色生成预期。
		// terrain_native.go:32的pointValue在Native暖态读AuthorPoint，不能借开图旧盘水标志。
		point, err := r.scene.terrain.pointValue(uint32(at), nil)
		if err != nil {
			t.Fatal(err)
		}
		wantAlpha := float32(1)
		if point[4]&0x40 != 0 && w[0] > p.Position[2] {
			wantAlpha = w[1]
			wetCount++
		} else {
			dryCount++
		}
		if !ok || v.Position[1] != max(p.Position[2], w[0]+2)+groundImageLift || v.Color[3] != wantAlpha {
			t.Fatal("调度水面影子顶点", at, v.Position, v.Color, w, ok, p.Position[2])
		}
		checked++
		if w[0]+2 > p.Position[2] {
			raised++
		}
	}
	// 浅水笔把层降一级：湖底低于水皮，至少部分角点由水皮抬起。
	if checked == 0 || raised == 0 || wetCount == 0 || dryCount == 0 {
		t.Fatal("调度水面影子缺顶点／抬升／湿角／干角", checked, raised, wetCount, dryCount)
	}
	t.Logf("调度水面影子顶点%d，水皮抬起%d，湿角%d，干角%d", checked, raised, wetCount, dryCount)
}

// 无水系统：水面影子不建网格、不报错；陆地影子照常。
func TestR89WaterShadowWithoutWaterSystem(t *testing.T) {
	s, _, _ := r89WaterScene(t)
	s.Water = nil
	for i := range s.Terrain.Points {
		s.Terrain.Points[i][4] &^= 0x40
	}
	r, _ := r4Open(t, s)
	defer r.Close()
	g := r.scene.groundImages
	if !g.records[0].geometry.Valid() || g.records[1].geometry.Valid() || g.records[2].geometry.Valid() {
		t.Fatal("无水系统时水面影子应不建网格")
	}
}

// 水上动态splat：水平方块在水皮+2，画在模型与水之后；陆上splat仍贴地且在shade之前。
func TestR89WaterGroundSplatQuadAndPass(t *testing.T) {
	s, origin, texture := r89WaterScene(t)
	s.GroundImages = nil
	r, f := r4Open(t, s)
	defer r.Close()
	center := [2]float32{origin[0] + 200, origin[1] + 300}
	splats := []GroundSplat{
		{Layer: GroundSplatSplat, Texture: texture, Center: center, Axis: [2]float32{1, 0}, Half: 35, Atlas: [4]float32{0, 8.0 / 16, 1.0 / 16, 1.0 / 16}, Color: [4]float32{1, 1, 1, 1}, Water: true, Z: 40},
		{Layer: GroundSplatSplat, Texture: texture, Center: [2]float32{origin[0] + 800, origin[1] + 300}, Axis: [2]float32{0, 1}, Half: 20, Atlas: [4]float32{0, 0, 1, 1}, Color: [4]float32{1, 1, 1, 1}},
	}
	in := r4Input(r, r4Times{assets: s.Models})
	in.Water, in.GroundSplats = &s.Water.Phase, splats
	if err := r.PrepareModelFrame(in); err != nil {
		t.Fatal(err)
	}
	packet := r5Packet(t, r)
	water, land := r.modelFrame.splats.draws[0].mesh, r.modelFrame.splats.draws[1].mesh
	if len(water.vertices) != 4 || len(water.indices) != 6 {
		t.Fatal("水上splat应为单个水平方块", len(water.vertices))
	}
	near := func(a, b float32) bool { return math.Abs(float64(a-b)) < 1e-4 }
	for n, v := range water.vertices {
		su, sv := float32(2*corners[n][0]-1), float32(2*corners[n][1]-1)
		if v.Position[1] != 40+groundSplatLiftSplat || !near(v.Position[0], center[0]+35*su) || !near(v.Position[2], center[1]+35*sv) || !near(v.UV0[0], 0.5+su/2) || !near(v.UV0[1], 0.5-sv/2) {
			t.Fatal("水上方块角点／UV", n, v.Position, v.UV0)
		}
	}
	for _, v := range land.vertices {
		if v.Position[1] != groundSplatLiftSplat {
			t.Fatal("陆上splat应贴地+2", v.Position)
		}
	}
	runs := packet.Passes[0].Runs
	page := r.modelPages[0]
	for _, p := range r.modelPages {
		if len(p.splatGeometry) != 0 {
			page = p
		}
	}
	special := map[rendering.SceneResourceRef]bool{}
	for _, ref := range r.target.nativePipelines {
		special[ref] = true
	}
	for _, ref := range r.target.waterPipelines {
		special[ref] = true
	}
	waterAt, landAt, firstQueue, lastQueue := -1, -1, len(runs), -1
	// R86c：同页splat共用一份几何，run按Ref与页内首索引区分。
	gw, gl := page.splatGeometry[water.hash], page.splatGeometry[land.hash]
	for n, run := range runs {
		switch {
		case run.Geometry == gw.ref && run.FirstIndex == gw.first:
			waterAt = n
		case run.Geometry == gl.ref && run.FirstIndex == gl.first:
			landAt = n
		case special[run.Pipeline]:
			firstQueue, lastQueue = min(firstQueue, n), max(lastQueue, n)
		}
	}
	if waterAt < 0 || landAt < 0 || lastQueue < 0 || !(landAt < firstQueue && lastQueue < waterAt) {
		t.Fatal("水上／陆上splat pass次序", landAt, firstQueue, lastQueue, waterAt)
	}
	if g := f.geometry[runs[waterAt].Geometry]; !pagedDrawMatches(g.vertices, g.indices, runs[waterAt].FirstIndex, runs[waterAt].IndexCount, water.vertices, water.indices) {
		t.Fatal("水上splat页几何不是冻结方块")
	}
	stable := r.modelFrame
	for name, bad := range map[string]GroundSplat{
		"UBR不走水上": {Layer: GroundSplatUber, Texture: texture, Center: center, Axis: [2]float32{1, 0}, Half: 10, Atlas: [4]float32{0, 0, 1, 1}, Water: true},
		"水皮非有限":   {Layer: GroundSplatSplat, Texture: texture, Center: center, Axis: [2]float32{1, 0}, Half: 10, Atlas: [4]float32{0, 0, 1, 1}, Water: true, Z: float32(math.NaN())},
	} {
		in := r4Input(r, r4Times{assets: s.Models})
		in.Water, in.GroundSplats = &s.Water.Phase, []GroundSplat{bad}
		if err := r.PrepareModelFrame(in); err == nil || r.modelFrame != stable {
			t.Fatal("坏水上splat未整体拒绝", name, err)
		}
	}
}
