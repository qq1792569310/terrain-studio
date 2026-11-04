package render

import (
	"bytes"
	"encoding/binary"
	"math"
	"reflect"
	"testing"

	"kaijuengine.com/engine"
	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/war3/cliff"
)

func r84Splats(origin [2]float32, texture AssetKey) []GroundSplat {
	return []GroundSplat{
		// SPL：中心(512,512)、半边长100、朝向+Y（90°），图集16×16第5格。
		{Layer: GroundSplatSplat, Texture: texture, Center: [2]float32{origin[0] + 512, origin[1] + 512}, Axis: [2]float32{0, 1}, Half: 100, Atlas: [4]float32{5.0 / 16, 0, 1.0 / 16, 1.0 / 16}, Color: [4]float32{1, 1, 1, 0.5}},
		// UBR：中心(256,256)、轴对齐，整张贴图，加性。
		{Layer: GroundSplatUber, Texture: texture, Center: [2]float32{origin[0] + 256, origin[1] + 256}, Axis: [2]float32{1, 0}, Half: 100, Atlas: [4]float32{0, 0, 1, 1}, Color: [4]float32{1, 0.5, 0.25, 1}, Additive: true},
	}
}

func r84Capture(t *testing.T, r *Renderer, splats []GroundSplat) rendering.SceneFramePacket {
	t.Helper()
	if err := r.PrepareModelFrame(ModelFrameInput{DocID: r.scene.docID, SimulationRevision: r.modelState.SimulationRevision, SampleSerial: r.lastSampleSerial + 1, Times: classicTestTime{}, GroundSplats: splats}); err != nil {
		t.Fatal(err)
	}
	p, err := r.CaptureSceneFrame(engine.RenderFrame{Width: int32(r.view.Width), Height: int32(r.view.Height)})
	if err != nil || len(p) != 1 {
		t.Fatal("冻结失败", err, len(p))
	}
	return p[0]
}

func TestR84GroundSplatMeshAtlasDrawAndValidation(t *testing.T) {
	input, origin := r78GroundScene(t)
	r, f := r78Renderer(t, input)
	texture := input.GroundImages[1].Texture
	packet := r84Capture(t, r, r84Splats(origin, texture))
	frame := r.modelFrame.splats
	if frame == nil || len(frame.draws) != 2 || r.modelFrame.stats.GroundSplats != 2 || r.modelFrame.stats.GroundSplatMeshesBuilt != 2 {
		t.Fatal("动态splat未冻结或网格未建", r.modelFrame.stats)
	}
	// 旋转方框AABB=[412,612]⇒cell 3..4；UBR [156,356]⇒cell 1..2；每cell四角独立。
	spl, ubr := frame.draws[0].mesh, frame.draws[1].mesh
	if len(spl.vertices) != 4*4 || len(spl.indices) != 4*6 || len(ubr.vertices) != 4*4 {
		t.Fatal("贴地网格cell覆盖不符", len(spl.vertices), len(ubr.vertices))
	}
	near := func(a, b float32) bool { return math.Abs(float64(a-b)) < 1e-5 }
	for _, v := range spl.vertices {
		x, y := int(math.Round(float64(v.Position[0]-origin[0])/128)), int(math.Round(float64(v.Position[2]-origin[1])/128))
		p, err := r.scene.terrain.state.Point(cliff.PointID(y*9 + x))
		if err != nil {
			t.Fatal(err)
		}
		if v.Position[1] != p.Position[2]+groundSplatLiftSplat {
			t.Fatal("SPL未贴地或抬升不是+2", v.Position)
		}
		// 轴a=(0,1)、b=(-1,0)：u=0.5+dy/200，v=0.5+dx/200。
		dx, dy := v.Position[0]-(origin[0]+512), v.Position[2]-(origin[1]+512)
		if !near(v.UV0[0], 0.5+dy/200) || !near(v.UV0[1], 0.5+dx/200) {
			t.Fatal("旋转系UV不符", v.Position, v.UV0)
		}
	}
	for _, v := range ubr.vertices {
		x, y := int(math.Round(float64(v.Position[0]-origin[0])/128)), int(math.Round(float64(v.Position[2]-origin[1])/128))
		p, _ := r.scene.terrain.state.Point(cliff.PointID(y*9 + x))
		if v.Position[1] != p.Position[2]+groundImageLift {
			t.Fatal("UBR抬升应沿静态image的+1", v.Position)
		}
	}
	// 帧序：静态ubersplat→动态UBR→动态SPL→shade／影子；输入序先SPL也按层排。
	runs := packet.Passes[0].Runs
	// R86c：同页splat共用一份几何，run按Ref与页内首索引区分。
	type slot struct {
		ref   rendering.SceneResourceRef
		first uint32
	}
	at := map[slot]int{}
	for n, run := range runs {
		at[slot{run.Geometry, run.FirstIndex}] = n
	}
	page := r.modelPages[0]
	for _, p := range r.modelPages {
		if len(p.splatGeometry) != 0 {
			page = p
		}
	}
	gs, gu := page.splatGeometry[spl.hash], page.splatGeometry[ubr.hash]
	splAt, ubrAt, staticAt := at[slot{gs.ref, gs.first}], at[slot{gu.ref, gu.first}], at[slot{r.scene.groundImages.records[1].geometry, 0}]
	shadowAt := at[slot{r.scene.groundImages.records[0].geometry, 0}]
	if len(page.splatGeometry) != 2 || !(staticAt < ubrAt && ubrAt < splAt && splAt < shadowAt) {
		t.Fatal("动态splat帧序或页几何", staticAt, ubrAt, splAt, shadowAt, len(page.splatGeometry))
	}
	push := func(run rendering.SceneDrawRun, offset int) float32 {
		return math.Float32frombits(binary.LittleEndian.Uint32(packet.Passes[0].Push[int(run.PushOffset)+offset:]))
	}
	s, u := runs[splAt], runs[ubrAt]
	if s.Pipeline != r.target.groundImagePipelines[0] || u.Pipeline != r.target.groundImagePipelines[1] || push(s, 32) != 5.0/16 || push(s, 40) != 1.0/16 || push(s, 76) != 0.5 || push(s, 88) != 1 || push(u, 92) != 1 || push(u, 68) != 0.5 || push(s, 16) != 0 {
		t.Fatal("图集矩形、颜色、params.z或灯数槽未进push")
	}
	if g := f.geometry[s.Geometry]; !pagedDrawMatches(g.vertices, g.indices, s.FirstIndex, s.IndexCount, spl.vertices, spl.indices) {
		t.Fatal("页几何不是冻结网格")
	}
	// 同形状下一帧沿上帧网格复用；颜色变化只改摘要不重建。
	before := r.modelFrame.hash
	next := r84Splats(origin, texture)
	next[0].Color[3] = 0.25
	r84Capture(t, r, next)
	if r.modelFrame.stats.GroundSplatMeshesReused != 2 || r.modelFrame.stats.GroundSplatMeshesBuilt != 0 || r.modelFrame.hash == before {
		t.Fatal("同形状未复用网格或颜色未入帧摘要", r.modelFrame.stats)
	}
	stable := r.modelFrame
	for name, bad := range map[string]GroundSplat{
		"未登记纹理": {Layer: GroundSplatSplat, Texture: AssetKey{0x84}, Center: next[0].Center, Axis: [2]float32{1, 0}, Half: 10, Atlas: [4]float32{0, 0, 1, 1}},
		"非单位轴":  {Layer: GroundSplatSplat, Texture: texture, Center: next[0].Center, Axis: [2]float32{2, 0}, Half: 10, Atlas: [4]float32{0, 0, 1, 1}},
		"超大半边":  {Layer: GroundSplatSplat, Texture: texture, Center: next[0].Center, Axis: [2]float32{1, 0}, Half: groundSplatMaxHalf + 1, Atlas: [4]float32{0, 0, 1, 1}},
		"越界颜色":  {Layer: GroundSplatUber, Texture: texture, Center: next[0].Center, Axis: [2]float32{1, 0}, Half: 10, Atlas: [4]float32{0, 0, 1, 1}, Color: [4]float32{2, 0, 0, 1}},
		"未知层":   {Texture: texture, Center: next[0].Center, Axis: [2]float32{1, 0}, Half: 10, Atlas: [4]float32{0, 0, 1, 1}},
	} {
		in := ModelFrameInput{DocID: r.scene.docID, SimulationRevision: r.modelState.SimulationRevision, SampleSerial: r.lastSampleSerial + 1, Times: classicTestTime{}, GroundSplats: []GroundSplat{bad}}
		if err := r.PrepareModelFrame(in); err == nil || r.modelFrame != stable {
			t.Fatal("坏动态splat未整体拒绝", name, err)
		}
	}
	// 空列表：本页旧splat几何修剪退休，静态image不受影响。
	r84Capture(t, r, nil)
	pruned := false
	for _, p := range r.modelPages {
		pruned = pruned || len(p.splatGeometry) == 0
	}
	if r.modelFrame.splats != nil || !pruned || !r.scene.groundImages.records[1].geometry.Valid() {
		t.Fatal("空动态列表未清帧或未修剪页几何")
	}
}

func TestR99DynamicUberSplatLocalLightPolicy(t *testing.T) {
	t.Run("各自裁剪覆盖中心", func(t *testing.T) {
		input, origin := r78GroundScene(t)
		r, _ := r78Renderer(t, input)
		defer r.Close()
		for _, c := range []struct {
			name         string
			center, axis [2]float32
			half         float32
			cells        [4]int
			chunk        int
		}{
			{"跨边界", [2]float32{384, 384}, [2]float32{1, 0}, 128, [4]int{2, 2, 5, 5}, 0},
			{"旋转跨块", [2]float32{640, 384}, [2]float32{.6, .8}, 160, [4]int{3, 1, 7, 5}, 1},
			{"地图裁剪", [2]float32{-64, 512}, [2]float32{1, 0}, 256, [4]int{0, 2, 2, 7}, 2},
		} {
			shape := groundSplatShape{state: r.scene.terrain.state, center: [2]float32{origin[0] + c.center[0], origin[1] + c.center[1]}, axis: c.axis, half: c.half, layer: GroundSplatUber}
			mesh, err := groundSplatBuild(r.scene.terrain, shape.state, shape)
			count := (c.cells[2] - c.cells[0]) * (c.cells[3] - c.cells[1])
			if err != nil || mesh.lightChunk != c.chunk || len(mesh.vertices) != count*4 || len(mesh.indices) != count*6 {
				t.Fatal("实际裁剪网格或chunk不等独立预期", c.name, mesh, err)
			}
			if mesh.box.min[0] != origin[0]+float32(c.cells[0])*128 || mesh.box.min[2] != origin[1]+float32(c.cells[1])*128 || mesh.box.max[0] != origin[0]+float32(c.cells[2])*128 || mesh.box.max[2] != origin[1]+float32(c.cells[3])*128 {
				t.Fatal("灯chunk没有沿实际mesh覆盖", c.name, mesh.box)
			}
		}
		// 同名义矩形：静态多一层原外圈，不能为求同灯把动态区间扩成静态。
		image := GroundImage{Min: [2]float32{origin[0] + 256, origin[1] + 256}, Size: [2]float32{256, 256}}
		if got := groundImageCells(r.scene.terrain, image); got != ([4]int{2, 2, 6, 6}) {
			t.Fatal("静态原覆盖反例改变", got)
		}
		outside, err := groundSplatBuild(r.scene.terrain, r.scene.terrain.state, groundSplatShape{center: [2]float32{origin[0] - 2048, origin[1] - 2048}, axis: [2]float32{1, 0}, half: 32, layer: GroundSplatUber})
		if err != nil || len(outside.indices) != 0 {
			t.Fatal("地图外空网格被补画", err)
		}
	})

	t.Run("Terrain额度与原页负控", func(t *testing.T) {
		input, origin := r78GroundScene(t)
		input.Objects = nil
		wet := r5Scene(9, true)
		input.Terrain.Points, input.Water = wet.Terrain.Points, wet.Water
		for _, texture := range wet.Textures {
			if texture.Sampling == SamplingNativeWater {
				input.Textures = append(input.Textures, texture)
			}
		}
		directions := func(n int) []DirectionalLight {
			out := make([]DirectionalLight, n)
			for i := range out {
				out[i].Direction = [3]float32{0, -1, 0}
			}
			return out
		}
		input.Environment.Terrain.Directional, input.Environment.Unit.Directional = directions(2), directions(1)
		r, resources := r78Renderer(t, input)
		defer r.Close()
		texture := input.GroundImages[1].Texture
		splats := []GroundSplat{
			{Layer: GroundSplatSplat, Texture: texture, Center: [2]float32{origin[0] + 512, origin[1] + 512}, Axis: [2]float32{0, 1}, Half: 100, Atlas: [4]float32{5.0 / 16, 0, 1.0 / 16, 1.0 / 16}, Color: [4]float32{1, 1, 1, .5}},
			{Layer: GroundSplatUber, Texture: texture, Center: [2]float32{origin[0] + 384, origin[1] + 384}, Axis: [2]float32{1, 0}, Half: 128, Atlas: [4]float32{.125, .25, .5, .5}, Color: [4]float32{1, .5, .25, .75}},
			{Layer: GroundSplatUber, Texture: texture, Center: [2]float32{origin[0] - 64, origin[1] + 512}, Axis: [2]float32{1, 0}, Half: 256, Atlas: [4]float32{0, 0, 1, 1}, Color: [4]float32{.5, 1, .75, 1}, Additive: true},
			{Layer: GroundSplatSplat, Texture: texture, Center: [2]float32{origin[0] + 700, origin[1] + 300}, Axis: [2]float32{1, 0}, Half: 35, Atlas: [4]float32{0, .5, 1.0 / 16, 1.0 / 16}, Color: [4]float32{1, 1, 1, .25}, Water: true, Z: 32},
			{Layer: GroundSplatUber, Texture: texture, Center: [2]float32{origin[0] - 2048, origin[1] - 2048}, Axis: [2]float32{1, 0}, Half: 32, Atlas: [4]float32{0, 0, 1, 1}, Color: [4]float32{1, 1, 1, 1}},
		}
		capture := func(lights []LocalLight) rendering.SceneFramePacket {
			in := r4Input(r, r4Times{assets: input.Models})
			in.Water, in.GroundSplats, in.LocalLights = &input.Water.Phase, splats, lights
			if err := r.PrepareModelFrame(in); err != nil {
				t.Fatal(err)
			}
			return r5Packet(t, r)
		}
		find := func(packet rendering.SceneFramePacket, mesh *groundSplatMesh) (int, rendering.SceneDrawRun) {
			t.Helper()
			for _, page := range r.modelPages {
				geometry, ok := page.splatGeometry[mesh.hash]
				if !ok {
					continue
				}
				for i, run := range packet.Passes[0].Runs {
					if run.Geometry == geometry.ref && run.FirstIndex == geometry.first && run.IndexCount == geometry.count {
						return i, run
					}
				}
			}
			t.Fatal("实际packet缺独立splat run")
			return 0, rendering.SceneDrawRun{}
		}
		lights := make([]LocalLight, 8)
		for i := range lights {
			lights[i] = LocalLight{Vector: [3]float32{0, -1, 0}, Diffuse: [3]float32{0, .125, 0}, Intensity: 1}
		}
		packet := capture(lights)
		defer packet.Lease.Release()
		frame := r.modelFrame.splats
		positions := make([]int, 4)
		var sharedGeometry rendering.SceneResourceRef
		for i := range positions {
			at, run := find(packet, frame.draws[i].mesh)
			positions[i] = at
			word := func(offset int) uint32 {
				return binary.LittleEndian.Uint32(packet.Passes[0].Push[int(run.PushOffset)+offset:])
			}
			count := uint32(0)
			if splats[i].Layer == GroundSplatUber {
				count = 6
			}
			if word(16) != count || run.PushBytes != 96 || run.InstanceCount != 1 || word(88) != math.Float32bits(1) {
				t.Fatal("Terrain额度或SPL/FPT原零灯门不符", i, word(16), count)
			}
			if count != 0 {
				for k, want := range [4]uint32{0x00010000, 0x00030002, 0x00050004, 0} {
					if word(k*4) != want {
						t.Fatal("稳定前六灯未进入实际UBR push", i, k, word(k*4))
					}
				}
			}
			for k := range 4 {
				if word(32+k*4) != math.Float32bits(splats[i].Atlas[k]) || word(64+k*4) != math.Float32bits(splats[i].Color[k]) {
					t.Fatal("局部灯覆盖Atlas或颜色", i, k)
				}
			}
			additive := float32(0)
			if splats[i].Additive {
				additive = 1
			}
			if word(92) != math.Float32bits(additive) {
				t.Fatal("原混合参数改变", i)
			}
			if i == 0 {
				sharedGeometry = run.Geometry
			} else if run.Geometry != sharedGeometry {
				t.Fatal("同帧splat被拆成额外几何页")
			}
		}
		if !(positions[1] < positions[2] && positions[2] < positions[0] && positions[0] < positions[3]) || r.chunkLightCandidates(0).count != 7 {
			t.Fatal("层/出生/水上顺序或共享max排名前缀改变", positions)
		}
		oldPush := append([]byte(nil), packet.Passes[0].Push...)
		body := resources.geometry[sharedGeometry]
		oldVertices, oldIndices := append([]rendering.Vertex(nil), body.vertices...), append([]uint32(nil), body.indices...)
		next := capture(nil)
		defer next.Lease.Release()
		if r.modelFrame.stats.GroundSplatMeshesBuilt != 0 || r.modelFrame.stats.GroundSplatMeshesReused != uint64(len(splats)) {
			t.Fatal("仅灯表改变触发mesh重建", r.modelFrame.stats)
		}
		for i, draw := range r.modelFrame.splats.draws {
			if draw.mesh != frame.draws[i].mesh {
				t.Fatal("复用时改写了mesh或其chunk身份", i)
			}
			if len(draw.mesh.indices) == 0 {
				continue
			}
			_, run := find(next, draw.mesh)
			if binary.LittleEndian.Uint32(next.Passes[0].Push[int(run.PushOffset)+16:]) != 0 {
				t.Fatal("无灯帧残留UBR灯数")
			}
		}
		if !bytes.Equal(oldPush, packet.Passes[0].Push) || !reflect.DeepEqual(oldVertices, resources.geometry[sharedGeometry].vertices) || !reflect.DeepEqual(oldIndices, resources.geometry[sharedGeometry].indices) {
			t.Fatal("后帧覆盖旧packet或旧页几何")
		}
	})
}
