package render

import (
	"bytes"
	"encoding/binary"
	"reflect"
	"testing"

	"kaijuengine.com/rendering"
)

// 独立冻结work16的SavedSHD boolean/halo和编辑器两轴seam规则。
// 逐像素查询所有作者cell，不调用产品的stamp、平滑或纹理生成函数构造期望。
func referenceSavedShade(points [][7]byte, pw, ph int, source ShadeSource) (raw, indices []byte) {
	w, h := (pw-1)*4, (ph-1)*4
	raw = make([]byte, w*h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			value := byte(0)
			for cy := 0; cy < ph-1; cy++ {
				for cx := 0; cx < pw-1; cx++ {
					p := points[cy*pw+cx]
					if (p[3]&0x40 != 0 || p[4]&0x80 != 0) && x >= cx*4-1 && x < cx*4+5 && y >= cy*4-1 && y < cy*4+5 {
						value = 16
					}
				}
			}
			if source.SavedPresent && source.SavedSHD[y*w+x] != 0 {
				value |= 97
			}
			raw[y*w+x] = value
		}
	}
	indices = append([]byte(nil), raw...)
	for row := 0; row < h; row++ {
		if row != 0 && row%16 == 0 {
			for x := 0; x < w; x++ {
				above, below := indices[(row-1)*w+x], indices[row*w+x]
				average := byte((int(above) + int(below)) >> 1)
				indices[(row-1)*w+x] = average
				indices[row*w+x] = average
			}
		}
	}
	for column := 0; column < w; column++ {
		if column != 0 && column%16 == 0 {
			for y := 0; y < h; y++ {
				left, right := indices[y*w+column-1], indices[y*w+column]
				average := byte((int(left) + int(right)) >> 1)
				indices[y*w+column-1] = average
				indices[y*w+column] = average
			}
		}
	}
	return
}

func shadeFixture(t *testing.T, size int) (*terrainData, ShadeSource) {
	t.Helper()
	s := testScene(size)
	td, err := newTerrain(s.Terrain, s.Ground, map[AssetKey]rendering.SceneResourceRef{{1}: {Slot: 1, Generation: 1, Epoch: 1}})
	if err != nil {
		t.Fatal(err)
	}
	source := ShadeSource{SavedPresent: true, SavedSHD: make([]byte, (size-1)*(size-1)*16), ShadowEnabled: true, BoundaryEnabled: true}
	for row := 0; row < 4; row++ {
		for i := 0; i < 256; i++ {
			source.LUT[row][i] = [4]byte{byte(i), byte(31 + row), byte(250 - i), 64}
		}
	}
	return td, source
}

func TestTerrainSavedSHDReferenceHaloLUTAndSeams(t *testing.T) {
	td, source := shadeFixture(t, 9)
	td.source.Points[0][3] = 0x40
	td.source.Points[1*9+1][4] = 0x80
	// 物理最后点行/列不是cell；不能把它的边界标记投到最后一行SHD像素。
	td.source.Points[8*9+8][4] = 0x80
	for i := range source.SavedSHD {
		if i%7 == 0 {
			source.SavedSHD[i] = 1
		}
		if i%13 == 0 {
			source.SavedSHD[i] = 255
		}
	}
	shade, err := newShade(td, source)
	if err != nil {
		t.Fatal(err)
	}
	raw, want := referenceSavedShade(td.source.Points, 9, 9, source)
	if !bytes.Equal(shade.runtime, raw) || !bytes.Equal(shade.combined, want) {
		t.Fatal("SavedSHD boolean、六乘六halo或完整INDEX平滑与旧参考不同")
	}
	if shade.runtime[8*32+8]&16 == 0 || shade.runtime[9*32+9]&16 != 0 || shade.runtime[31*32+31]&16 != 0 {
		t.Fatal("halo端点、裁剪或物理最后点的cell归属错误")
	}
	for chunk := 0; chunk < 4; chunk++ {
		pixels := shade.chunkPixels(chunk, 2)
		for y := 0; y < 16; y++ {
			for x := 0; x < 16; x++ {
				at := (chunk/2*16+y)*32 + chunk%2*16 + x
				row := 0
				if raw[at]&16 != 0 {
					row = 1
				}
				color := source.LUT[row][want[at]]
				if !bytes.Equal(pixels[(y*16+x)*4:(y*16+x+1)*4], color[:]) {
					t.Fatalf("chunk=%d pixel=%d,%d没有先取边界行再查完整平滑INDEX", chunk, x, y)
				}
			}
		}
		// alpha64保持原RGBA，不能把RGB提前乘alpha。
		if pixels[3] != 64 || pixels[1] < 31 || pixels[1] > 32 {
			t.Fatal("LUT被预乘、行域变化或格式转换")
		}
	}
	// 两轴整数截断不交换，独立冻结0/0/1/3交点明确区分先Y和先X。
	cross := make([]byte, 32*32)
	cross[16*32+15] = 1
	cross[16*32+16] = 3
	smoothShadeIndices(cross, 32, 32)
	for _, i := range []int{15*32 + 15, 15*32 + 16, 16*32 + 15, 16*32 + 16} {
		if cross[i] != 0 {
			t.Fatal("seam顺序不再是先Y后X或未向下取整", i, cross[i])
		}
	}
	chunk := td.buildChunk(0, nil)
	if chunk.shadeVertices[0].UV0[0] != .0390625 || chunk.shadeVertices[0].UV0[1] != .0390625 || chunk.shadeVertices[len(chunk.shadeVertices)-1].UV0[0] != .9765625 || chunk.shadeVertices[len(chunk.shadeVertices)-1].UV0[1] != .9765625 {
		t.Fatal("16像素chunk的原shade UV窗口不符")
	}
	partial := testScene(3)
	partial.Terrain.Height = 2
	partial.Terrain.Points = partial.Terrain.Points[:6]
	partial.Terrain.Center = [2]float32{-1000.25, -513.75}
	pt, err := newTerrain(partial.Terrain, partial.Ground, map[AssetKey]rendering.SceneResourceRef{{1}: {Slot: 1, Generation: 1, Epoch: 1}})
	if err != nil {
		t.Fatal(err)
	}
	pc := pt.buildChunk(0, nil)
	if pc.err != nil || len(pc.shadeVertices) != 8 || pc.shadeVertices[1].UV0[0] != .5078125 || pc.shadeVertices[2].UV0[1] != .9765625 || pc.shadeVertices[7].UV0[0] != .9765625 {
		t.Fatal("2×1尾块receiver必须用实际宽高分母", pc.err, pc.shadeVertices)
	}
}

func TestTerrainSavedSHDPresenceObjectDomainAndOwnership(t *testing.T) {
	td, source := shadeFixture(t, 9)
	for _, bad := range []ShadeSource{{SavedPresent: true}, {SavedSHD: []byte{1}}, {SavedPresent: true, SavedSHD: make([]byte, 1023)}} {
		if _, err := newShade(td, bad); err == nil {
			t.Fatal("存在标记或尺寸不符仍通过")
		}
	}
	if absent, err := newShade(td, ShadeSource{}); err != nil || len(absent.combined) != 1024 {
		t.Fatal("原图无SHD不能按空的合法贡献表示", err)
	}
	for i := range source.SavedSHD {
		source.SavedSHD[i] = 255
	}
	td.source.Points[40][4] |= 0x80
	shade, err := newShade(td, source)
	if err != nil {
		t.Fatal(err)
	}
	o := Object{World: identity()}
	want := source.LUT[3][0]
	if got := shade.objectRGB(td, o); got != ([3]byte{want[0], want[1], want[2]}) {
		t.Fatal("对象corner域误用SHD像素/平滑INDEX或不消费边界行", got)
	}
	// 对象采用低18位corner查询域和FoW0，不把地表SavedSHD97当对象INDEX。
	o.World[12] = td.source.Center[0] + 8*128
	want = source.LUT[2][255]
	if got := shade.objectRGB(td, o); got != ([3]byte{want[0], want[1], want[2]}) {
		t.Fatal("物理最后点列没有按原外域255查对象LUT", got)
	}
	if reflect.DeepEqual(shade.chunkPixels(0, 2), make([]byte, 1024)) {
		t.Fatal("非黑LUT未进入实际自有RGBA纹理")
	}
	// 水/边界word的非标记位不贡献halo。
	q := td.source.Points[0]
	binary.LittleEndian.PutUint16(q[2:4], 0x3fff)
	q[4] = 0
	td.source.Points[0] = q
	clean, err := newShade(td, source)
	if err != nil || clean.runtime[0]&16 != 0 {
		t.Fatal("水高度的普通低位被误当边界标记", err)
	}
}
