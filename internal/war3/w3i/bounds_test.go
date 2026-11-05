package w3i

import (
	"bytes"
	"testing"
)

func TestPatchBoundsRewritesOnlyBoundsBlock(t *testing.T) {
	for _, version := range []int32{18, 25} {
		data, _ := boundsFixture(version)
		before, err := ParseEnvironment(data)
		if err != nil {
			t.Fatal(err)
		}
		bounds, playable := MapBounds(129, 97, -8192, -6144, [4]int32{6, 4, 4, 8})
		if bounds[0] != [2]float32{-6912, -5376} || bounds[1] != [2]float32{7168, 4864} || playable != [2]int32{118, 84} {
			t.Fatalf("边界公式错误：%v %v", bounds, playable)
		}
		out, err := PatchBounds(data, bounds, [4]int32{6, 4, 4, 8}, playable)
		if err != nil {
			t.Fatal(err)
		}
		env, err := ParseEnvironment(out)
		if err != nil || env.CameraBounds != bounds || env.CameraBoundsComplements != [4]int32{6, 4, 4, 8} || env.PlayableSize != playable {
			t.Fatalf("补丁未读回：%v", err)
		}
		end := before.flagsOffset
		if len(out) != len(data) || !bytes.Equal(out[:before.boundsOffset], data[:before.boundsOffset]) || !bytes.Equal(out[end:], data[end:]) || end-before.boundsOffset != 56 {
			t.Fatal("边界块之外的字节被改写")
		}
	}
}
