package mdx

import (
	"bytes"
	"encoding/binary"
	"math"
	"testing"
)

func TestGameStaticGeosetPivotRepair(t *testing.T) {
	words := func(values ...uint32) []byte {
		out := make([]byte, len(values)*4)
		for i, value := range values {
			binary.LittleEndian.PutUint32(out[i*4:], value)
		}
		return out
	}
	floats := func(values ...float32) []byte {
		out := make([]byte, len(values)*4)
		for i, value := range values {
			binary.LittleEndian.PutUint32(out[i*4:], math.Float32bits(value))
		}
		return out
	}
	chunk := func(tag string, body []byte) []byte {
		return append(append([]byte(tag), words(uint32(len(body)))...), body...)
	}
	section := func(tag string, count uint32, body []byte) []byte {
		return append(append([]byte(tag), words(count)...), body...)
	}
	track := func(tag string, values ...float32) []byte {
		out := append([]byte(tag), words(1, 0, math.MaxUint32, 0)...)
		return append(out, floats(values...)...)
	}
	node := func(id, parent, flags uint32, tracks []byte) []byte {
		out := make([]byte, 96)
		binary.LittleEndian.PutUint32(out, uint32(96+len(tracks)))
		binary.LittleEndian.PutUint32(out[84:], id)
		binary.LittleEndian.PutUint32(out[88:], parent)
		binary.LittleEndian.PutUint32(out[92:], flags)
		return append(out, tracks...)
	}
	// 直接写原二进制三角形与HELP→BONE层级；不读取产品编码器、tmp或历史产物。
	geo := make([]byte, 4)
	geo = append(geo, section("VRTX", 3, floats(0, 0, 0, 1, 0, 0, 0, 1, 0))...)
	geo = append(geo, section("NRMS", 3, floats(0, 0, 1, 0, 0, 1, 0, 0, 1))...)
	geo = append(geo, section("PTYP", 1, words(4))...)
	geo = append(geo, section("PCNT", 1, words(3))...)
	geo = append(geo, section("PVTX", 3, []byte{0, 0, 1, 0, 2, 0})...)
	geo = append(geo, section("GNDX", 3, []byte{0, 0, 0})...)
	geo = append(geo, section("MTGC", 1, words(1))...)
	geo = append(geo, section("MATS", 1, words(0))...)
	geo = append(geo, make([]byte, 44)...)
	geo = append(geo, section("UVAS", 1, section("UVBS", 3, floats(0, 0, 1, 0, 0, 1)))...)
	binary.LittleEndian.PutUint32(geo, uint32(len(geo)))
	makeSource := func(pivots []byte, flags uint32, tracks []byte, retainHandle bool, extra ...[]byte) []byte {
		tex := make([]byte, 268)
		copy(tex[4:], "static.blp")
		seq := make([]byte, 132)
		copy(seq, "Stand")
		binary.LittleEndian.PutUint32(seq[84:], 1000)
		layer := words(28, 0, 0, 0, math.MaxUint32, 0, math.Float32bits(1))
		if retainHandle {
			// 常量KMTA只保HANIM，使静态节点层级进入真实共同pose；视觉节点仍无TRS。
			layer = append(layer, track("KMTA", 1)...)
			binary.LittleEndian.PutUint32(layer, uint32(len(layer)))
		}
		mat := append(make([]byte, 12), section("LAYS", 1, layer)...)
		binary.LittleEndian.PutUint32(mat, uint32(len(mat)))
		out := append([]byte("MDLX"), chunk("VERS", words(800))...)
		out = append(out, chunk("SEQS", seq)...)
		out = append(out, chunk("TEXS", tex)...)
		out = append(out, chunk("MTLS", mat)...)
		out = append(out, chunk("GEOS", geo)...)
		out = append(out, chunk("HELP", node(71, math.MaxUint32, 0, nil))...)
		bone := append(node(99, 0, flags, tracks), words(0, math.MaxUint32)...)
		out = append(out, chunk("BONE", bone)...)
		out = append(out, chunk("PIVT", pivots)...)
		for _, body := range extra {
			out = append(out, body...)
		}
		return out
	}
	options := ClassicCompileOptions{Format: ClassicBinaryMDX, Target: ClassicKKWEEditorD3D8}
	compile := func(source []byte) (GameModelDefinitions, error) {
		return CompileGameModelNativeKRTX8(source, options, RibbonCompileBudget{MaxWorkspaceBytes: 1 << 26, MaxRetainedBytes: 1 << 26, MaxWorkSteps: 1 << 26})
	}
	negativeZero := math.Float32frombits(0x80000000)
	badPivots := floats(float32(math.NaN()), negativeZero, float32(math.Inf(1)), 4, float32(math.Inf(-1)), -6)
	finitePivots := floats(2, negativeZero, -3, 4, 5, -6)
	for _, tc := range []struct {
		name         string
		pivots       []byte
		retainHandle bool
		repaired     bool
		wantPivots   [2][3]float32
	}{
		{"静态无HANIM", badPivots, false, true, [2][3]float32{{0, negativeZero, 0}, {4, 0, -6}}},
		{"静态层级pose", badPivots, true, true, [2][3]float32{{0, negativeZero, 0}, {4, 0, -6}}},
		{"有限源保持", finitePivots, true, false, [2][3]float32{{2, negativeZero, -3}, {4, 5, -6}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := makeSource(tc.pivots, 0x80000000, nil, tc.retainHandle)
			before := bytes.Clone(source)
			d, err := compile(source)
			if err != nil || d.Classic == nil || d.NodePose == nil {
				t.Fatal("静态三角形未到定义断言", err)
			}
			info := d.Classic.Info()
			if info.SourcePivotsRepaired != tc.repaired || info.SourceNormalsRepaired || info.HasAnimationHandle != tc.retainHandle || info.VisualNodeCount != 2 || info.BoneCount != 1 || !bytes.Equal(source, before) {
				t.Fatal("修复标记、源身份或原字节不符", info)
			}
			// 私有pivot来自本次冷编译classicNode，只读核对保留分量的原float32位模式。
			for i, pivot := range tc.wantPivots {
				for axis, value := range pivot {
					if math.Float32bits(d.Classic.nodes[i].pivot[axis]) != math.Float32bits(value) {
						t.Fatal("有限轴心分量被改写", i, axis, d.Classic.nodes[i].pivot)
					}
				}
			}
			if !tc.repaired {
				legacy, err := CompileClassicGameNodeArithmetic(source, options)
				if err != nil || legacy.Info().Key != info.Key || legacy.Info().SharedKey != info.SharedKey || legacy.Info().SourceSHA != info.SourceSHA || legacy.Info().SourcePivotsRepaired {
					t.Fatal("有限源身份或旧入口行为变化", err)
				}
			}
			// 执行前手算冻结：R90z·S(2,3,4)，T(10,20,30)；三个顶点依次如下。
			world := [16]float32{0, 2, 0, 0, -3, 0, 0, 0, 0, 0, 4, 0, 10, 20, 30, 1}
			wantWorld := ClassicMatrix48{0, 2, 0, -3, 0, 0, 0, 0, 4, 10, 20, 30}
			wantVertices := [3][3]float32{{10, 20, 30}, {10, 22, 30}, {7, 20, 30}}
			time := ClassicTime{Sequence: 0, FrameMS: 250}
			state, err := d.NodePose.NewState()
			if err != nil {
				t.Fatal(err)
			}
			stamp := RibbonFrameStamp{DocID: "static-pivot", Revision: 1, TerrainOrder: 1, SimulationRevision: 1, SampleSerial: 1, PosePublishSerial: 1, CameraRevision: 1}
			_, pose, err := d.NodePose.Prepare(state, NodePosePrepareInput{Stamp: stamp, Key: RibbonModelKey{DocID: stamp.DocID, ModelInstanceID: 1, Generation: 1}, Ordinary: true, NodeDomain: ClassicNodeGameArithmetic, Time: time, InstanceWorld: world, PreF: true})
			if err != nil {
				t.Fatal("静态pose未到断言", err)
			}
			if tc.retainHandle {
				for _, node := range []uint32{0, 1} {
					matrix, err := pose.NodeWorld(node)
					if err != nil || matrix != wantWorld {
						t.Fatal("静态节点world不是冻结实例变换", node, matrix, err)
					}
				}
			}
			scalarState, err := d.Classic.NewScalarState()
			if err != nil {
				t.Fatal(err)
			}
			_, scalar, err := d.Classic.PrepareScalar(scalarState, ClassicScalarPrepareInput{Time: time, Opacity: 255, PreF: true})
			if err != nil {
				t.Fatal(err)
			}
			sample, err := d.Classic.NewSampler().Sample(ClassicSampleInput{Time: time, InstanceWorld: world, Opacity: 255, Scalar: scalar, NodePose: pose})
			if err != nil || len(sample.Groups) != 1 || sample.Groups[0] != wantWorld {
				t.Fatal("三角形未发布冻结实例变换", sample, err)
			}
			vertices := d.Classic.BorrowGeometry().Geosets[0].Vertices
			matrix := sample.Groups[0]
			for i, want := range wantVertices {
				for axis := 0; axis < 3; axis++ {
					got := matrix[axis]*vertices[i*3] + matrix[3+axis]*vertices[i*3+1] + matrix[6+axis]*vertices[i*3+2] + matrix[9+axis]
					if got != want[axis] {
						t.Fatal("顶点不等于手算冻结值", i, axis, got, want[axis])
					}
				}
			}
		})
	}
	t.Run("空FX段无消费者", func(t *testing.T) {
		source := makeSource(badPivots, 0x80000000, nil, false)
		for _, tag := range []string{"PRE2", "RIBB", "ATCH", "PREM", "LITE", "EVTS"} {
			source = append(source, chunk(tag, nil)...)
		}
		d, err := compile(source)
		if err != nil || d.Classic == nil || !d.Classic.Info().SourcePivotsRepaired {
			t.Fatal("空FX段误阻静态修复", err)
		}
	})
	t.Run("TRS与低位flags仍拒绝", func(t *testing.T) {
		for _, tc := range []struct {
			name   string
			flags  uint32
			tracks []byte
		}{
			{"KGTR", 0, track("KGTR", 1, 2, 3)},
			{"KGRT", 0, track("KGRT", 0, 0, 0, 1)},
			{"KGSC", 0, track("KGSC", 1, 1, 1)},
			{"零键TRS", 0, append([]byte("KGTR"), words(0, 0, math.MaxUint32)...)},
			{"DNI", 1, nil},
			{"CameraAnchored", 0x80, nil},
		} {
			t.Run(tc.name, func(t *testing.T) {
				if _, err := compile(makeSource(finitePivots, tc.flags, tc.tracks, false)); err != nil {
					t.Fatal("有限正对照未到轴心门", err)
				}
				if _, err := compile(makeSource(badPivots, tc.flags, tc.tracks, false)); err == nil {
					t.Fatal("非静态视觉节点被修复放行")
				}
			})
		}
	})
	t.Run("真实FX仍拒绝", func(t *testing.T) {
		tail := make([]byte, 264)
		copy(tail, "child.mdx")
		attachment := append(words(364), node(2, 0, 0, nil)...)
		attachment = append(attachment, tail...)
		extraPivot := chunk("PIVT", floats(0, 0, 0))
		fx := chunk("ATCH", attachment)
		control, err := compile(makeSource(finitePivots, 0, nil, false, extraPivot, fx))
		if err != nil || control.Attachments == nil {
			t.Fatal("真实附件正对照未到轴心门", err)
		}
		if _, err := compile(makeSource(badPivots, 0, nil, false, extraPivot, fx)); err == nil {
			t.Fatal("后置FX记录被降成静态源")
		}
	})
	t.Run("坏结构与无GEOS仍拒绝", func(t *testing.T) {
		for _, pivots := range [][]byte{words(0), nil, badPivots[:12]} {
			if _, err := compile(makeSource(pivots, 0, nil, false)); err == nil {
				t.Fatal("坏PIVT结构或缺轴心被修复放行")
			}
		}
		for _, tag := range []string{"PRE2", "RIBB", "ATCH", "PREM", "LITE", "EVTS"} {
			if _, err := compile(makeSource(badPivots, 0, nil, false, chunk(tag, []byte{1}))); err == nil {
				t.Fatal("坏FX段被降成静态源", tag)
			}
		}
		source := makeSource(badPivots, 0, nil, false)
		source = bytes.Replace(source, chunk("GEOS", geo), nil, 1)
		if _, err := compile(source); err == nil {
			t.Fatal("无GEOS源被轴心兼容放行")
		}
	})
	t.Run("Legacy与旧Game入口保持拒绝", func(t *testing.T) {
		source := makeSource(badPivots, 0x80000000, nil, false)
		for _, legacy := range []func([]byte, ClassicCompileOptions) (*ClassicDefinition, error){
			func(source []byte, options ClassicCompileOptions) (*ClassicDefinition, error) {
				return CompileClassic(source, options)
			},
			func(source []byte, options ClassicCompileOptions) (*ClassicDefinition, error) {
				return CompileClassicGame(source, options)
			},
			CompileClassicGameNodeArithmetic,
		} {
			if _, err := legacy(source, options); err == nil {
				t.Fatal("非nativeKRTX8入口被放宽")
			}
		}
	})
}
