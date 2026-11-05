package w3i

import (
	"bytes"
	"encoding/binary"
	"math"
)

// MapBounds 按HiveWE update_map_bounds_info由地形尺寸、原点与四边不可玩格数
// （左、右、下、上，即W3I补边盘序）算出镜头四点（左下、右上、左上、右下）与可玩宽高。
func MapBounds(width, height int32, centerX, centerY float32, complements [4]int32) (bounds [4][2]float32, playable [2]int32) {
	left := float32(complements[0]+4)*128 + centerX
	right := float32(width-1-complements[1]-4)*128 + centerX
	bottom := float32(complements[2]+2)*128 + centerY
	top := float32(height-1-complements[3]-2)*128 + centerY
	bounds = [4][2]float32{{left, bottom}, {right, top}, {left, top}, {right, bottom}}
	playable = [2]int32{width - 1 - complements[0] - complements[1], height - 1 - complements[2] - complements[3]}
	return bounds, playable
}

// PatchBounds 只替换镜头四点、补边与可玩尺寸三段定长字段，其余字节原样保留。
func PatchBounds(data []byte, bounds [4][2]float32, complements [4]int32, playable [2]int32) ([]byte, error) {
	env, err := ParseEnvironment(data)
	if err != nil {
		return nil, err
	}
	out := bytes.Clone(data)
	at := env.boundsOffset
	for _, corner := range bounds {
		for _, v := range corner {
			binary.LittleEndian.PutUint32(out[at:], math.Float32bits(v))
			at += 4
		}
	}
	for _, v := range complements {
		binary.LittleEndian.PutUint32(out[at:], uint32(v))
		at += 4
	}
	for _, v := range playable {
		binary.LittleEndian.PutUint32(out[at:], uint32(v))
		at += 4
	}
	return out, nil
}
