package render

import (
	"bytes"
	"testing"
)

// 字面量先于运行冻结；原生1024格只在本批chunk族内复用，模型锚和逐chunk上传行保持。
func TestR106TerrainLocalLightCellCache(t *testing.T) {
	t.Run("负边界和高度无关的格键", func(t *testing.T) {
		for _, input := range []struct {
			world [3]float32
			key   uint32
		}{
			{[3]float32{-513, 0, 0}, 0x0000ffff},
			{[3]float32{-512, 0, 0}, 0x00000000},
			{[3]float32{511, 0, 0}, 0x00000000},
			{[3]float32{512, 0, 0}, 0x00000001},
			{[3]float32{-1537, 0, -513}, 0xfffffffe},
			{[3]float32{-1536, 0, -512}, 0x0000ffff},
			{[3]float32{-1024, 0, -1024}, 0xffffffff},
			{[3]float32{-512, -4096, 512}, 0x00010000},
			{[3]float32{-512, 8192, 512}, 0x00010000},
		} {
			if got := localLightCellKey(input.world); got != input.key {
				t.Fatal("格键没有按两次f32／floor／uint16打包", input.world, got, input.key)
			}
		}
	})

	wantA := localLightSlots{packed: [4]uint32{0x00010000, 0x00030002, 0x00050004, 0x00070006}, count: 8}
	wantB := localLightSlots{packed: [4]uint32{0x00000008, 0x00020001, 0x00040003, 0x00060005}, count: 8}
	lights := make([]LocalLight, 9)
	for i := range lights {
		lights[i] = LocalLight{Point: true, Vector: [3]float32{-512, 50, -512}, Diffuse: [3]float32{.125, .125, .125}, Intensity: 1}
	}
	lights[8].Vector = [3]float32{0, 50, -512}
	open := func(t *testing.T) (*Renderer, InitialScene) {
		t.Helper()
		s := r5Scene(17, true)
		r, _ := r4Open(t, s)
		t.Cleanup(func() { _ = r.Close() })
		for index, want := range map[int][3]float32{5: {-512, 0, -512}, 6: {0, 0, -512}, 7: {512, 0, -512}} {
			box := r.scene.chunks[index].box
			if got := [3]float32{box.min[0], (box.min[1] + box.max[1]) / 2, box.min[2]}; !box.valid || got != want {
				t.Fatal("公开17点冷源未形成冻结的chunk起点", index, got, want)
			}
		}
		return r, s
	}
	prepare := func(t *testing.T, r *Renderer, s InitialScene) {
		t.Helper()
		in := r4Input(r, r4Times{assets: s.Models})
		in.Water, in.LocalLights = &s.Water.Phase, lights
		if err := r.PrepareModelFrame(in); err != nil {
			t.Fatal("合法水面和局部灯未到Prepare成功尾", err)
		}
	}
	for _, input := range []struct {
		name          string
		first, second int
		want          localLightSlots
	}{{"先左chunk保原始XYZ", 5, 6, wantA}, {"先右chunk保原始XYZ", 6, 5, wantB}} {
		t.Run(input.name, func(t *testing.T) {
			r, s := open(t)
			prepare(t, r, s)
			f := r.modelFrame.lights
			if len(f.cells) != 0 {
				t.Fatal("Prepare提前用非chunk接收者占据格缓存")
			}
			if first, second := r.chunkLightCandidates(input.first), r.chunkLightCandidates(input.second); first != input.want || second != input.want || len(f.cells) != 1 || f.cells[0] != input.want {
				t.Fatal("同格没有冻结首个真实chunk的原XYZ选灯", first, second, input.want)
			}
			if neighbor := r.chunkLightCandidates(7); neighbor != wantB || len(f.cells) != 2 || f.cells[1] != wantB {
				t.Fatal("邻格被首格合并或未独立选灯", neighbor, wantB)
			}
		})
	}

	t.Run("新Prepare重选且旧packet和逐chunk行冻结", func(t *testing.T) {
		r, s := open(t)
		prepare(t, r, s)
		oldFrame := r.modelFrame
		if got := r.chunkLightCandidates(5); got != wantA {
			t.Fatal("首帧左chunk选择不符", got)
		}
		word5, word6 := r.waterChunkLightWord(5), r.chunkLightWord(6)
		if word5>>16 != 8 || word6>>16 != 8 || word5&0xffff == word6&0xffff || len(oldFrame.lights.rows) != 32 {
			t.Fatal("同格排名错误地合并了逐chunk上传行地址", word5, word6)
		}
		first := r5Packet(t, r)
		t.Cleanup(first.Lease.Release)
		wantRowA, wantRowB := [8]uint16{0, 1, 2, 3, 4, 5, 6, 7}, [8]uint16{8, 0, 1, 2, 3, 4, 5, 6}
		if r89dLightRow(t, r, first, word5) != wantRowA || r89dLightRow(t, r, first, word6) != wantRowA {
			t.Fatal("真实packet未上传同格的独立同序行")
		}
		oldPush := append([]byte(nil), first.Passes[0].Push...)
		var oldRows []byte
		for _, upload := range first.Uploads {
			if upload.Target.Resource == r.localLights && upload.Target.Offset == localLightRowOffset {
				oldRows = upload.Source
			}
		}
		if len(oldRows) == 0 {
			t.Fatal("旧packet没有可冻结的实际灯序上传")
		}
		prefix := append([]byte(nil), oldRows...)
		prepare(t, r, s)
		if r.modelFrame == oldFrame || r.modelFrame.sample <= oldFrame.sample || r.modelFrame.lights == oldFrame.lights || len(r.modelFrame.lights.cells) != 0 {
			t.Fatal("下一Prepare没有发布独立空格缓存")
		}
		if first, second := r.chunkLightCandidates(6), r.chunkLightCandidates(5); first != wantB || second != wantB {
			t.Fatal("下一Prepare仍沿旧格首查询", first, second)
		}
		newWord := r.chunkLightWord(5)
		second := r5Packet(t, r)
		t.Cleanup(second.Lease.Release)
		if r89dLightRow(t, r, second, newWord) != wantRowB || oldFrame.lights.cells[0] != wantA || !bytes.Equal(oldPush, first.Passes[0].Push) || !bytes.Equal(prefix, oldRows) {
			t.Fatal("新格结果未到真实packet，或追写了旧帧／旧包")
		}
	})
}
