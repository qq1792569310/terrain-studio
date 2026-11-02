package mdx

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math"
	"testing"
)

func TestR86apPublicationProofMatrixBytes(t *testing.T) {
	// 字段来源为nodePoseBody／ModelPublication冻结worlds；只测编码核，不冒合法采样或GPU输入。
	// 独立冻结的LE字节含负零、subnormal与NaN payload，禁止批量写时归一或漏掉第16项。
	words := [2][16]uint32{
		{0, 0x80000000, 0x3f800000, 0xbf800000, 0x3f000000, 0x40000000, 0x00800000, 1, 0x7f7fffff, 0xff7fffff, 0x7f800000, 0xff800000, 0x7fc01234, 0xffc05678, 0x41200000, 0xc1200000},
		{0x3f800000, 0, 0, 0, 0, 0x3f800000, 0, 0, 0, 0, 0x3f800000, 0, 0x42f60000, 0xc0a00000, 0x3e800000, 0x3f800000},
	}
	frozen, err := hex.DecodeString(
		"00000000000000800000803f000080bf0000003f000000400000800001000000ffff7f7fffff7fff0000807f000080ff3412c07f7856c0ff00002041000020c1" +
			"0000803f000000000000000000000000000000000000803f000000000000000000000000000000000000803f000000000000f6420000a0c00000803e0000803f")
	if err != nil {
		t.Fatal(err)
	}
	d := &ClassicDefinition{info: ClassicDefinitionInfo{ScalarDomain: ClassicScalarLegacy}}
	for count := 0; count <= len(words); count++ {
		for _, source := range []string{"pose", "publication", "publication-pose", "explicit-pose-priority"} {
			t.Run(fmt.Sprintf("%d/%s", count, source), func(t *testing.T) {
				worlds := make([]nativeNodeMatrix, count)
				for i := range worlds {
					for j, bits := range words[i] {
						worlds[i][j] = math.Float32frombits(bits)
					}
				}
				pose := &NodePoseResult{body: &nodePoseBody{worlds: worlds}}
				var input ClassicSampleInput
				switch source {
				case "pose":
					input.NodePose = pose
				case "publication":
					input.Publication = &ModelPublication{worlds: worlds}
				case "publication-pose":
					input.Publication = &ModelPublication{nodePose: pose, worlds: []nativeNodeMatrix{{0: 7}}}
				case "explicit-pose-priority":
					input.NodePose = pose
					input.Publication = &ModelPublication{worlds: []nativeNodeMatrix{{0: 7}}}
				}
				want := sha256.Sum256(frozen[:count*64])
				if got := d.publicationProof(input); got != want {
					t.Fatalf("完整矩阵证明字节改变：got=%x want=%x", got, want)
				}
			})
		}
	}
}
