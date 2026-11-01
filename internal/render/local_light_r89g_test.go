package render

import (
	"encoding/binary"
	"math"
	"testing"
)

// R89g（batch01 #4）：terrain_chunk_init_rec的A[+0x38/+0x3C]取chunk覆盖区域起始角点，选灯不按盒心。
// 9×9图chunk0覆盖格点[0,4]²：8盏同强度灯在盒心正上，另1盏（采样序8）在起始角点正上。
// 按起始角点取，角灯最近排第一并挤掉第8盏盒心灯；按盒心取则是0..7。崖坡／水面的chunk灯序行同此结果。
func TestR89gChunkLightSamplesStartCorner(t *testing.T) {
	r, _ := testRenderer(t, 9)
	box := r.scene.chunks[0].box
	start, err := r.scene.terrain.layout.PointXY(0)
	if err != nil {
		t.Fatal(err)
	}
	// XZY：盒的min X／min Z即起始角点(0,0)的War3 XY。
	if box.min[0] != start[0] || box.min[2] != start[1] || box.max[0]-box.min[0] != 512 || box.max[2]-box.min[2] != 512 {
		t.Fatal("chunk0盒与起始角点", box, start)
	}
	height := (box.min[1] + box.max[1]) / 2
	center := [3]float32{(box.min[0] + box.max[0]) / 2, height, (box.min[2] + box.max[2]) / 2}
	var lights []LocalLight
	for range 8 {
		lights = append(lights, LocalLight{Point: true, Vector: center, Diffuse: [3]float32{1, 1, 1}, Intensity: 10})
	}
	lights = append(lights, LocalLight{Point: true, Vector: [3]float32{box.min[0], height, box.min[2]}, Diffuse: [3]float32{1, 1, 1}, Intensity: 10})
	p := r80Run(t, r, ModelFrameInput{LocalLights: lights})
	defer p.Lease.Release()
	f := r.modelFrame.lights
	if f.terrain != localLightDeviceSlots {
		t.Fatal("夹具应无Terrain DNC方向灯，地表预算为8", f.terrain)
	}
	want := localLightSlots{packed: [4]uint32{8 | 0<<16, 1 | 2<<16, 3 | 4<<16, 5 | 6<<16}, count: 8}
	if got := r.chunkLightSlots(0); got != want {
		t.Fatal("chunk0未按起始角点选灯", got, want)
	}
	// 反证：按旧盒心取，角灯被截。
	if old := f.choose(center, f.terrain); old == want || old.packed[0]&0xffff != 0 {
		t.Fatal("夹具不能区分起始角点与盒心", old)
	}
	world := r.terrainLightWorld(0)
	for i, w := range want.packed {
		if math.Float32bits(world[i]) != w {
			t.Fatal("地表push灯序不是起始角点选择", i)
		}
	}
	word := r.chunkLightWord(0)
	at := int(word&0xffff)*16 - localLightRowOffset
	if word>>16 != 8 || at < 0 || at+16 > len(f.rows) {
		t.Fatal("chunk0灯序行", word)
	}
	for i, w := range want.packed {
		if binary.LittleEndian.Uint32(f.rows[at+i*4:]) != w {
			t.Fatal("崖坡／水面灯序行不是同一选择", i)
		}
	}
}
