package mdx

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type r76NoBoneProfile struct {
	ID                 string          `json:"id"`
	SourcePath         string          `json:"sourcePath"`
	BoneCount          uint32          `json:"boneCount"`
	NodeCount          uint32          `json:"nodeCount"`
	HasAnimationHandle bool            `json:"hasAnimationHandle"`
	SkinMode           ClassicSkinMode `json:"skinMode"`
	GeosetCount        uint32          `json:"geosetCount"`
	Placement          struct {
		Position [3]float32 `json:"position"`
	} `json:"placement"`
}

type r76NoBoneTime struct {
	ID                 string     `json:"id"`
	Sequence           int32      `json:"sequence"`
	FrameMS            int32      `json:"frameMS"`
	GlobalElapsedMS    uint32     `json:"globalElapsedMS"`
	GeosetAlpha        [2]float32 `json:"geosetAlpha"`
	LayerAlpha         [2]float32 `json:"layerAlpha"`
	GeosetAlphaByte    [2]byte    `json:"geosetAlphaByte"`
	LayerVisibility    [2]byte    `json:"layerVisibility"`
	TextureTranslation [3]float32 `json:"textureTranslation"`
	HelperTranslation  [3]float32 `json:"helperTranslation"`
}

type r76NoBoneExpected struct {
	SchemaVersion int    `json:"schemaVersion"`
	Policy        string `json:"policy"`
	Preview       struct {
		Profiles    []r76NoBoneProfile `json:"profiles"`
		TimeSamples []r76NoBoneTime    `json:"timeSamples"`
		TexturePath string             `json:"texturePath"`
		Sequence    struct {
			Name     string `json:"name"`
			Index    int32  `json:"index"`
			Start    int32  `json:"start"`
			End      int32  `json:"end"`
			Flags    uint32 `json:"flags"`
			Compiled bool   `json:"compiled"`
		} `json:"sequence"`
	} `json:"noBonePreview"`
}

// 三域共用事前冻结的原MDL／TGA与数学期望，缺输入直接失败，不从产品采样回填。
func r76ReadNoBoneInput(t *testing.T) (r76NoBoneExpected, [][]byte) {
	t.Helper()
	root := filepath.Clean(os.Getenv("TERRAIN_V3_R76_INPUT_DIRECTORY"))
	if !filepath.IsAbs(root) {
		t.Fatal("需TERRAIN_V3_R76_INPUT_DIRECTORY指向已冻结独立输入目录")
	}
	read := func(path, directory, extension string) []byte {
		t.Helper()
		if !filepath.IsAbs(path) || !strings.EqualFold(filepath.Dir(filepath.Clean(path)), directory) || !strings.EqualFold(filepath.Ext(path), extension) || strings.EqualFold(filepath.Base(path), "config.json") {
			t.Fatal("冻结输入路径与具名目录／格式不符", path)
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return raw
	}
	var fixture struct {
		SchemaVersion int    `json:"schemaVersion"`
		Policy        string `json:"policy"`
		ExpectedPath  string `json:"expectedPath"`
	}
	if err := json.Unmarshal(read(filepath.Join(root, "fixture.json"), root, ".json"), &fixture); err != nil {
		t.Fatal(err)
	}
	const policy = "r76-game-nobone-world-input-and-save-r0"
	if fixture.SchemaVersion != 1 || fixture.Policy != policy {
		t.Fatal("独立fixture版本／policy不符")
	}
	var expected r76NoBoneExpected
	if err := json.Unmarshal(read(fixture.ExpectedPath, root, ".json"), &expected); err != nil {
		t.Fatal(err)
	}
	if expected.SchemaVersion != 1 || expected.Policy != policy || len(expected.Preview.Profiles) != 2 || len(expected.Preview.TimeSamples) != 2 || expected.Preview.Profiles[0].ID != "nobone" || expected.Preview.Profiles[1].ID != "bone" {
		t.Fatal("独立源与两时点分母不符")
	}
	sources := make([][]byte, len(expected.Preview.Profiles))
	for i, profile := range expected.Preview.Profiles {
		sources[i] = read(profile.SourcePath, filepath.Join(root, "sources"), ".mdl")
	}
	texture := read(expected.Preview.TexturePath, filepath.Join(root, "sources"), ".tga")
	if len(texture) != 82 || texture[2] != 2 || texture[12] != 4 || texture[14] != 4 || texture[16] != 32 || !bytes.Equal(texture[18:22], []byte{0, 128, 255, 255}) || !bytes.Equal(texture[26:30], []byte{255, 255, 0, 255}) {
		t.Fatal("独立橙／青TGA与事前手工源不同")
	}
	return expected, sources
}

func TestR76GameNoBoneWorldGeometryPolicy(t *testing.T) {
	expected, sources := r76ReadNoBoneInput(t)
	options := ClassicCompileOptions{Format: ClassicTextMDL, Target: ClassicKKWEEditorD3D8}
	for index, profile := range expected.Preview.Profiles {
		t.Run(profile.ID+"-世界几何与材质动画", func(t *testing.T) {
			definition, err := CompileClassicGameNodeArithmeticNativeKRTX8(sources[index], options)
			if err != nil {
				t.Fatal(err)
			}
			info, geometry := definition.Info(), definition.ExportGeometry()
			if info.BoneCount != profile.BoneCount || info.VisualNodeCount != profile.NodeCount || info.HasAnimationHandle != profile.HasAnimationHandle || info.GeosetCount != profile.GeosetCount || !info.Dependencies.PRE2 || !info.Dependencies.RIBB || info.NodeDomain != ClassicNodeGameArithmetic {
				t.Fatal("几何政策误改源BONE／HANIM／FX身份", info)
			}
			sequence := expected.Preview.Sequence
			sequences := definition.Sequences()
			if len(sequences) != 1 || sequences[0].Index != uint32(sequence.Index) || sequences[0].Name != sequence.Name || sequences[0].Start != sequence.Start || sequences[0].End != sequence.End || sequences[0].Flags != sequence.Flags || sequences[0].Compiled != sequence.Compiled {
				t.Fatal("源序列被政策改写", sequences)
			}
			for _, geo := range geometry.Geosets {
				if geo.SkinMode != profile.SkinMode || len(geo.GNDX) != 4 || len(geo.Vertices) != 12 {
					t.Fatal("原网格或几何消费模式不同", geo)
				}
				if profile.BoneCount == 0 && (len(geometry.BoneSlotToVisualNode) != 0 || len(geo.MTGC) != 0 || len(geo.MATS) != 0) {
					t.Fatal("无骨源被伪造骨槽／组", geometry)
				}
				if profile.BoneCount != 0 && (len(geometry.BoneSlotToVisualNode) != 1 || geometry.BoneSlotToVisualNode[0] != 3 || len(geo.MATS) != 1 || geo.MATS[0] != 0) {
					t.Fatal("骨正对照槽0被当成HELP视觉ID", geometry)
				}
			}
			position := profile.Placement.Position
			world := [16]float32{1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1, 0, position[0], position[1], position[2], 1}
			world48 := ClassicMatrix48{1, 0, 0, 0, 1, 0, 0, 0, 1, position[0], position[1], position[2]}
			scalarState, err := definition.NewScalarState()
			if err != nil {
				t.Fatal(err)
			}
			nodes := definition.NodePoseDefinition()
			nodeState, err := nodes.NewState()
			if err != nil || nodes.Info().SampleNodeCount != profile.NodeCount {
				t.Fatal("HELP／FX共同节点被无骨政策省略", err, nodes.Info())
			}
			sampler := definition.NewSampler()
			for ordinal, point := range expected.Preview.TimeSamples {
				time := ClassicTime{Sequence: point.Sequence, FrameMS: point.FrameMS, GlobalElapsedMS: point.GlobalElapsedMS}
				stamp := RibbonFrameStamp{DocID: "r76", Revision: 1, TerrainOrder: 1, SimulationRevision: 1, SampleSerial: uint64(ordinal + 1), PosePublishSerial: uint64(ordinal + 1), CameraRevision: 1}
				var pose *NodePoseResult
				nodeState, pose, err = nodes.Prepare(nodeState, NodePosePrepareInput{Stamp: stamp, Key: RibbonModelKey{DocID: "r76", ModelInstanceID: 1, Generation: 1}, Ordinary: true, NodeDomain: ClassicNodeGameArithmetic, Time: time, InstanceWorld: world, PreF: true})
				if err != nil {
					t.Fatal(point.ID, err)
				}
				for _, node := range []uint32{1, 2} {
					matrix, e := pose.NodeWorld(node)
					if e != nil || matrix[9] != position[0]+point.HelperTranslation[0] || matrix[10] != position[1]+point.HelperTranslation[1] || matrix[11] != position[2]+point.HelperTranslation[2] {
						t.Fatal("HELP没有实际驱动PRE2／RIBB共同节点", point.ID, node, matrix, e)
					}
				}
				var scalar *ClassicScalarResult
				scalarState, scalar, err = definition.PrepareScalar(scalarState, ClassicScalarPrepareInput{Time: time, Opacity: 255, PreF: true})
				if err != nil {
					t.Fatal(err)
				}
				sample, e := sampler.Sample(ClassicSampleInput{Time: time, InstanceWorld: world, Opacity: 255, Scalar: scalar, NodePose: pose})
				if e != nil || len(sample.Geosets) != 2 || len(sample.Layers) != 2 || len(sample.TextureMatrices) != 1 {
					t.Fatal("无骨几何未保完整采样", point.ID, sample, e)
				}
				for i, geo := range sample.Geosets {
					if geo.SkinMode != profile.SkinMode || geo.GroupCount != 1 || sample.Groups[geo.FirstGroup] != world48 || geo.RawAlpha != point.GeosetAlpha[i] || byte(geo.PackedBGRA>>24) != point.GeosetAlphaByte[i] || !geo.Visible {
						t.Fatal("主网格误跟HELP或GEOA丢失", point.ID, geo, sample.Groups)
					}
				}
				for i, layer := range sample.Layers {
					if layer.LayerID != uint32(i) || layer.RawAlpha != point.LayerAlpha[i] || layer.Visibility != point.LayerVisibility[i] {
						t.Fatal("保WORLD时丢失KMTA", point.ID, layer)
					}
				}
				wantTexture := ClassicMatrix48{1, 0, 0, 0, 1, 0, 0, 0, 1, point.TextureTranslation[0], point.TextureTranslation[1], point.TextureTranslation[2]}
				if sample.TextureMatrices[0].Matrix != wantTexture {
					t.Fatal("无骨网格丢失TXAN", point.ID, sample.TextureMatrices)
				}
			}
		})
	}
	t.Run("Game非空MATS不猜HELP骨槽", func(t *testing.T) {
		if bytes.Count(sources[0], []byte("Groups 0 0 { }")) != 2 {
			t.Fatal("独立无骨原源的零MTGC结构不同")
		}
		// 只给具名政策变体保源MATS2；HTTP原源不改，不把visual2当成Bone槽。
		source := bytes.ReplaceAll(sources[0], []byte("Groups 0 0 { }"), []byte("Groups 1 1 { Matrices {2}, }"))
		definition, err := CompileClassicGameNodeArithmeticNativeKRTX8(source, options)
		if err != nil {
			t.Fatal(err)
		}
		for _, geo := range definition.ExportGeometry().Geosets {
			if geo.SkinMode != ClassicNoAnimationTree || len(geo.MATS) != 1 || geo.MATS[0] != 2 || len(geo.MTGC) != 1 || geo.MTGC[0] != 1 {
				t.Fatal("源MATS被清零／重写或猜成HELP palette", geo)
			}
		}
	})
	t.Run("有Bone坏MATS仍拒绝", func(t *testing.T) {
		if bytes.Count(sources[1], []byte("Matrices {0}")) != 2 {
			t.Fatal("独立骨正对照原源不同")
		}
		source := bytes.ReplaceAll(sources[1], []byte("Matrices {0}"), []byte("Matrices {99}"))
		if _, err := CompileClassicGameNodeArithmeticNativeKRTX8(source, options); err == nil || errors.Is(err, ErrClassicUnsupported) {
			t.Fatal("无骨政策吞掉有骨实际坏绑定", err)
		}
	})
	t.Run("Legacy无骨原门保持", func(t *testing.T) {
		for _, compile := range []func() (*ClassicDefinition, error){
			func() (*ClassicDefinition, error) { return CompileClassic(sources[0], options) },
			func() (*ClassicDefinition, error) {
				return CompileClassicGame(sources[0], options, ClassicMaterialGameD3D9)
			},
			func() (*ClassicDefinition, error) { return CompileClassicGameScalar(sources[0], options) },
		} {
			if _, err := compile(); !errors.Is(err, ErrClassicUnsupported) {
				t.Fatal("仅材质／标量域不能授Game节点政策", err)
			}
		}
	})
}
