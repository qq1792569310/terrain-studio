package render

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math"
	"testing"

	"kaijuengine.com/rendering"
)

// 按崖坡／水面push的chunk灯序行word，从本帧上传的灯表尾部行读出8个16位灯序。
func r89dLightRow(t *testing.T, r *Renderer, p rendering.SceneFramePacket, word uint32) [8]uint16 {
	t.Helper()
	at := uint64(word&0xffff) * 16
	if at < localLightRowOffset || at+16 > localLightBufferBytes {
		t.Fatal("chunk灯序行越出灯表尾部行区", word)
	}
	for _, u := range p.Uploads {
		if u.Target.Resource == r.localLights && u.Target.Offset == localLightRowOffset && at-localLightRowOffset+16 <= u.Target.Bytes {
			var row [8]uint16
			for i := range row {
				row[i] = binary.LittleEndian.Uint16(u.Source[at-localLightRowOffset+uint64(i)*2:])
			}
			return row
		}
	}
	t.Fatal("本帧没有上传该chunk灯序行", word)
	return [8]uint16{}
}

// M24：原生崖坡与地表同按chunk设灯、最多8盏（work37 docs/496:34-41、527:270-279）。
// 九盏同键：地表与崖坡都取采样序前8盏；同chunk的实体与receiver共用一行。
func TestR89dCliffLocalLightRowsMatchTerrain(t *testing.T) {
	s := r6Scene(t, r6FixtureOptions{layers: 2, mixed: true, debug: true})
	s.Shade.ShadowEnabled = true
	r, _ := r6Open(t, s)
	first := r83CliffRun(t, r, nil)
	first.Lease.Release()
	box := r.scene.chunks[r.modelFrame.cliff.entities[0].chunk].box
	at := [3]float32{(box.min[0] + box.max[0]) / 2, box.max[1] + 50, (box.min[2] + box.max[2]) / 2}
	var lights []LocalLight
	for range 9 {
		lights = append(lights, LocalLight{Point: true, Vector: at, Diffuse: [3]float32{1, 1, 1}, Intensity: 10})
	}
	p := r83CliffRun(t, r, lights)
	defer p.Lease.Release()
	if r.modelFrame.lights.terrain != localLightDeviceSlots {
		t.Fatal("夹具应无Terrain DNC方向灯，地表预算为8", r.modelFrame.lights.terrain)
	}
	chunks := map[uint16]bool{}
	for _, d := range append(append([]cliffDraw(nil), r.modelFrame.cliff.entities...), r.modelFrame.cliff.receivers...) {
		chunks[d.chunk] = true
	}
	cliffs := map[rendering.SceneResourceRef]bool{}
	for _, ref := range r.target.cliffPipelines {
		cliffs[ref] = true
	}
	word := func(push []byte, i int) uint32 { return binary.LittleEndian.Uint32(push[i*4:]) }
	want := [8]uint16{0, 1, 2, 3, 4, 5, 6, 7}
	cliffRuns, terrain := 0, 0
	for _, run := range p.Passes[0].Runs {
		push := p.Passes[0].Push[run.PushOffset:]
		switch {
		case cliffs[run.Pipeline]:
			cliffRuns++
			if word(push, 3)>>16 != 8 || word(push, 7) != 0 || r89dLightRow(t, r, p, word(push, 3)) != want {
				t.Fatal("崖坡未取同chunk的8盏", word(push, 3), word(push, 7))
			}
		case run.Pipeline == r.target.pipelines[pipelineKey{terrain: true, blend: BlendOpaque}]:
			terrain++
			if word(push, 4) != 8 {
				t.Fatal("地表chunk灯数不是8", word(push, 4))
			}
		}
	}
	if cliffRuns == 0 || terrain == 0 {
		t.Fatal("崖坡或地表run未到达断言", cliffRuns, terrain)
	}
	for _, u := range p.Uploads {
		if u.Target.Resource == r.localLights && u.Target.Offset == localLightRowOffset {
			if u.Target.Bytes != uint64(len(chunks))*16 || u.Revision != r.modelFrame.sample {
				t.Fatal("chunk灯序行应每个用到的chunk一行、随本帧采样序", u.Target.Bytes, len(chunks), u.Revision)
			}
			return
		}
	}
	t.Fatal("本帧没有上传chunk灯序行")
}

// M19：原生水面绘制sub_6F737960前按chunk调GxLights_ApplyForTerrainChunk（docs/496:263-271、docs/521:23-37）。
// R97当前V3政策按Unit剩额取共享chunk前缀；本旧同额度控例保灯序，为假时push与旧版逐字节相同。
func TestR89dWaterLocalLightByLighting(t *testing.T) {
	// 两盏同位同强度：各chunk同键保采样序0、1，行内容不随chunk变。
	torch := LocalLight{Point: true, Vector: [3]float32{0, 50, 0}, Diffuse: [3]float32{1, 1, 1}, Intensity: 10}
	torches := []LocalLight{torch, torch}
	word := func(push []byte, i int) uint32 { return binary.LittleEndian.Uint32(push[i*4:]) }
	for _, lit := range []bool{true, false} {
		s := r5Scene(9, true)
		s.Water.Definitions[0].Lighting = lit
		r5RefreshSource(s.Water)
		r, f := r4Open(t, s)
		in := r4Input(r, r4Times{assets: s.Models})
		in.Water, in.LocalLights = &s.Water.Phase, torches
		if err := r.PrepareModelFrame(in); err != nil {
			t.Fatal(err)
		}
		p := r5Packet(t, r)
		waters := map[rendering.SceneResourceRef]bool{}
		for _, ref := range r.target.waterPipelines {
			waters[ref] = true
		}
		owner := map[rendering.SceneResourceRef]int{}
		for _, c := range r.scene.water.chunks {
			for _, g := range c.geometry {
				owner[g.ref] = c.index
			}
		}
		drawn := map[int]bool{}
		for _, run := range p.Passes[0].Runs {
			if !waters[run.Pipeline] {
				continue
			}
			push := p.Passes[0].Push[run.PushOffset:]
			chunk, ok := owner[run.Geometry]
			if !ok {
				t.Fatal("水面run不是已登记chunk的几何")
			}
			drawn[chunk] = true
			if !lit {
				if word(push, 5) != 0 || word(push, 7) != 0 {
					t.Fatal("Lighting为假的水型不应带灯", word(push, 5), word(push, 7))
				}
				continue
			}
			if word(push, 5) != 1 || word(push, 7)&0xffff != r.modelFrame.lights.words[chunk] || word(push, 7)>>16 != 2 || r89dLightRow(t, r, p, word(push, 7)) != [8]uint16{0, 1} {
				t.Fatal("Lighting为真的水型未带所在chunk的2盏灯序行", chunk, word(push, 7))
			}
		}
		if len(drawn) == 0 {
			t.Fatal("夹具没有水面run")
		}
		rows := uint64(0)
		for _, u := range p.Uploads {
			if u.Target.Resource == r.localLights && u.Target.Offset == localLightRowOffset {
				rows = u.Target.Bytes
			}
		}
		if lit && rows != uint64(len(drawn))*16 || !lit && rows != 0 {
			t.Fatal("chunk灯序行数应等于受光水面chunk数", lit, rows, len(drawn))
		}
		layout := false
		vs, _ := shader("water.vert")
		for _, d := range f.pipelines {
			if bytes.Equal(d.VertexSPV, vs) {
				for _, b := range d.Bindings {
					layout = layout || b.Binding == 7 && b.Type == rendering.SceneDescriptorStorageBuffer && b.Stages == rendering.SceneStageVertex
				}
			}
		}
		bound := false
		for _, d := range f.bindings {
			if waters[d.Pipeline] {
				for _, b := range d.Buffers {
					bound = bound || b.Binding == 7 && b.Range == r.localLightBinding()
				}
			}
		}
		if !layout || !bound {
			t.Fatal("水面管线或绑定缺binding7局部灯表", layout, bound)
		}
		p.Lease.Release()
		_ = r.Close()
	}
}

func TestR97WaterLocalLightBudgetsAndFrozenRows(t *testing.T) {
	// 独立固定序0..7：同方向、同评分；第七和第八盏用于区分接收者自己的额度。
	lights := make([]LocalLight, 8)
	for i := range lights {
		lights[i] = LocalLight{Vector: [3]float32{0, -1, 0}, Diffuse: [3]float32{1.0 / 32, 1.0 / 32, 1.0 / 32}, Intensity: 1}
	}
	lights[6].Diffuse, lights[7].Diffuse = [3]float32{0, .5, 0}, [3]float32{0, 0, .5}
	directions := func(count int) []DirectionalLight {
		out := make([]DirectionalLight, count)
		for i := range out {
			out[i].Direction = [3]float32{0, -1, 0}
		}
		return out
	}
	open := func(t *testing.T, size, terrainDNC, unitDNC int, enabled, withLights bool) *Renderer {
		t.Helper()
		s := r5Scene(size, true)
		s.Environment.LightingEnabled = enabled
		s.Environment.Terrain = LightingState{Directional: directions(terrainDNC)}
		s.Environment.Unit = LightingState{Directional: directions(unitDNC)}
		r, _ := r4Open(t, s)
		t.Cleanup(func() { _ = r.Close() })
		in := r4Input(r, r4Times{assets: s.Models})
		in.Water = &s.Water.Phase
		if withLights {
			in.LocalLights = lights
		}
		if err := r.PrepareModelFrame(in); err != nil {
			t.Fatal("合法水面局部灯样本未到准备尾", err)
		}
		return r
	}
	rowUpload := func(t *testing.T, r *Renderer, packet rendering.SceneFramePacket) rendering.SceneUpload {
		t.Helper()
		for _, upload := range packet.Uploads {
			if upload.Target.Resource == r.localLights && upload.Target.Offset == localLightRowOffset {
				return upload
			}
		}
		t.Fatal("实际冻结包缺灯序行上传")
		return rendering.SceneUpload{}
	}
	for _, quota := range []struct{ terrainDNC, unitDNC, terrain, water int }{
		{2, 1, 6, 7}, {1, 2, 7, 6}, {8, 1, 0, 7}, {1, 8, 7, 0},
	} {
		for _, waterFirst := range []bool{false, true} {
			t.Run(fmt.Sprintf("地%d水%d/先水%t", quota.terrain, quota.water, waterFirst), func(t *testing.T) {
				// 25点图的末chunk远离固定视口，留给首个实际capture之后追加一行。
				r := open(t, 25, quota.terrainDNC, quota.unitDNC, true, true)
				f := r.modelFrame.lights
				var terrainWord, waterWord uint32
				if waterFirst {
					waterWord, terrainWord = r.waterChunkLightWord(0), r.chunkLightWord(0)
				} else {
					terrainWord, waterWord = r.chunkLightWord(0), r.waterChunkLightWord(0)
				}
				if terrainWord>>16 != uint32(quota.terrain) || waterWord>>16 != uint32(quota.water) || len(f.rows) != 16 || len(f.words) != 1 || f.words[0]>>16 != 0 {
					t.Fatal("两域额度被首次接收者锁定或重复分行", terrainWord, waterWord, len(f.rows))
				}
				for count, word := range map[int]uint32{quota.terrain: terrainWord, quota.water: waterWord} {
					if count == 0 && word != 0 || count != 0 && word&0xffff != f.words[0] {
						t.Fatal("零额度或共享行地址错误", count, word)
					}
				}
				var packed [4]uint32
				for i := 0; i < quota.terrain; i++ {
					packed[i>>1] |= uint32(i) << (16 * uint(i&1))
				}
				cell := localLightCellKey([3]float32{r.scene.chunks[0].box.min[0], 0, r.scene.chunks[0].box.min[2]})
				if got := r.chunkLightSlots(0); got != (localLightSlots{packed: packed, count: uint32(quota.terrain)}) || f.cells[cell].count != uint32(max(quota.terrain, quota.water)) {
					t.Fatal("地表截断副本改了原packed或共享完整前缀", got, packed)
				}
				world := r.terrainLightWorld(0)
				if quota.terrain == 0 {
					if world != identity() {
						t.Fatal("零地表额度没有保旧单位阵push")
					}
				} else {
					for i, want := range packed {
						if math.Float32bits(world[i]) != want {
							t.Fatal("地表push超额位未清或改变旧索引", i)
						}
					}
					if math.Float32bits(world[4]) != uint32(quota.terrain) {
						t.Fatal("地表push没有独立count")
					}
				}
				first := r5Packet(t, r)
				t.Cleanup(first.Lease.Release)
				var wantRow [8]uint16
				for i := 0; i < max(quota.terrain, quota.water); i++ {
					wantRow[i] = uint16(i)
				}
				if r89dLightRow(t, r, first, f.words[0]) != wantRow {
					t.Fatal("首次行没有冻结较大额度的完整前缀")
				}
				waterRuns := 0
				for _, run := range first.Passes[0].Runs {
					if run.PushBytes != 32 {
						continue
					}
					waterRuns++
					push := first.Passes[0].Push[run.PushOffset:]
					if binary.LittleEndian.Uint32(push[20:]) != 1 || binary.LittleEndian.Uint32(push[28:])>>16 != uint32(quota.water) {
						t.Fatal("实际水面run未按Unit剩额提交")
					}
				}
				if waterRuns == 0 {
					t.Fatal("实际水面run未到达独立额度断言")
				}
				oldUpload := rowUpload(t, r, first)
				prefix := append([]byte(nil), oldUpload.Source...)
				last := len(r.scene.chunks) - 1
				if _, used := f.words[last]; used {
					t.Fatal("固定远chunk已被首capture使用，不能证明追加前缀")
				}
				if quota.water != 0 {
					r.waterChunkLightWord(last)
				} else {
					r.chunkLightWord(last)
				}
				second := r5Packet(t, r)
				t.Cleanup(second.Lease.Release)
				newUpload := rowUpload(t, r, second)
				if newUpload.Revision != oldUpload.Revision || newUpload.Target.Bytes != oldUpload.Target.Bytes+16 || !bytes.Equal(prefix, oldUpload.Source) || !bytes.Equal(prefix, newUpload.Source[:len(prefix)]) || r.chunkLightWord(0) != terrainWord || r.waterChunkLightWord(0) != waterWord {
					t.Fatal("追加chunk或重复capture追写了旧行／上传前缀")
				}
			})
		}
	}

	for _, disabled := range []struct {
		name                string
		enabled, withLights bool
	}{{"无局部灯", true, false}, {"全局灯关闭", false, true}} {
		t.Run(disabled.name, func(t *testing.T) {
			r := open(t, 9, 2, 1, disabled.enabled, disabled.withLights)
			p := r5Packet(t, r)
			t.Cleanup(p.Lease.Release)
			if r.modelFrame.lights != nil || r.chunkLightWord(0) != 0 || r.waterChunkLightWord(0) != 0 {
				t.Fatal("关闭局部灯后仍有选灯或行")
			}
			for _, upload := range p.Uploads {
				if upload.Target.Resource == r.localLights {
					t.Fatal("无局部灯时仍上传灯记录或行")
				}
			}
		})
	}
	t.Run("两域零额度保记录不造行", func(t *testing.T) {
		r := open(t, 9, 8, 8, true, true)
		p := r5Packet(t, r)
		t.Cleanup(p.Lease.Release)
		if r.chunkLightWord(0) != 0 || r.waterChunkLightWord(0) != 0 || len(r.modelFrame.lights.rows) != 0 {
			t.Fatal("两域DNC满槽后仍创建局部灯行")
		}
		records := false
		for _, upload := range p.Uploads {
			if upload.Target.Resource == r.localLights && upload.Target.Offset == 0 {
				records = upload.Target.Bytes == 8*localLightRecordBytes
			}
		}
		if !records {
			t.Fatal("零额度擅自改变原灯记录上传行为")
		}
	})
	t.Run("行满仍可复用旧行但不扩容", func(t *testing.T) {
		r := open(t, 9, 2, 1, true, true)
		word := r.chunkLightWord(0)
		f := r.modelFrame.lights
		prefix := append([]byte(nil), f.rows...)
		f.rows = append(f.rows, make([]byte, localLightRowCapacity*16-len(f.rows))...)
		if r.chunkLightWord(0) != word || r.waterChunkLightWord(0) != word&0xffff|7<<16 || r.chunkLightWord(1) != 0 || r.waterChunkLightWord(1) != 0 || len(f.rows) != localLightRowCapacity*16 || len(f.words) != 1 || !bytes.Equal(prefix, f.rows[:len(prefix)]) {
			t.Fatal("行满后改写旧行或扩展原容量")
		}
	})
}
