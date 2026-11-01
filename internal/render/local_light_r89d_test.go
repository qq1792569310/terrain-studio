package render

import (
	"bytes"
	"encoding/binary"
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
// Water.slk lighting为真的水型push带所在chunk灯序行，与同chunk地表同一结果；为假时push与旧版逐字节相同。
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
			if word(push, 5) != 1 || word(push, 7) != r.modelFrame.lights.words[chunk] || word(push, 7)>>16 != 2 || r89dLightRow(t, r, p, word(push, 7)) != [8]uint16{0, 1} {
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
