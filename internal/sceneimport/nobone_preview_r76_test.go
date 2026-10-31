package sceneimport

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/doo"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

type r76SceneProfile struct {
	ID, ModelPath, SourcePath         string
	BoneCount, NodeCount, GeosetCount uint32
	HasAnimationHandle                bool
	SkinMode                          mdx.ClassicSkinMode
	Placement                         struct {
		Ordinal         int
		TypeID          string
		Variation       int32
		Position, Scale [3]float32
		Angle           float32
		Flags, Life     byte
		RecordBase64    string
		World           [16]float32
	}
}

// 只消费A冻结的真实派生地图和独立原源；不在测试内另造无骨或假骨样本。
func TestR76SceneImportNoBoneWorldPreview(t *testing.T) {
	root := filepath.Clean(os.Getenv("TERRAIN_V3_R76_INPUT_DIRECTORY"))
	if !filepath.IsAbs(root) {
		t.Fatal("缺少R76已冻结输入目录")
	}
	read := func(path string) []byte {
		t.Helper()
		if !filepath.IsAbs(path) || strings.EqualFold(filepath.Base(path), "config.json") {
			t.Fatal("R76具名输入路径无效", path)
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return raw
	}
	var fixture struct {
		SchemaVersion                          int
		Policy, MapPath, GameDir, ExpectedPath string
	}
	if err := json.Unmarshal(read(filepath.Join(root, "fixture.json")), &fixture); err != nil {
		t.Fatal(err)
	}
	var expected struct {
		SchemaVersion int
		Policy        string
		NoBonePreview struct {
			Profiles                   []r76SceneProfile
			TexturePath, TextureMember string
			OriginalDOOCount           int
			Sequence                   struct {
				Name              string
				Index, Start, End int32
				Flags             uint32
				Compiled          bool
			}
		}
	}
	if err := json.Unmarshal(read(fixture.ExpectedPath), &expected); err != nil {
		t.Fatal(err)
	}
	const policy = "r76-game-nobone-world-input-and-save-r0"
	if fixture.SchemaVersion != 1 || expected.SchemaVersion != 1 || fixture.Policy != policy || expected.Policy != policy || len(expected.NoBonePreview.Profiles) != 2 || expected.NoBonePreview.Profiles[0].ID != "nobone" || expected.NoBonePreview.Profiles[1].ID != "bone" {
		t.Fatal("R76共享输入schema／原源分母不同")
	}
	mapBytes := read(fixture.MapPath)
	doc, prepared, _ := r70SceneOpen(t, fixture.MapPath, fixture.GameDir)
	if !prepared.TopologyReady() || !prepared.RampReady() || len(prepared.Placements) != expected.NoBonePreview.OriginalDOOCount+2 {
		t.Fatal("真实地图准备前置不完整", len(prepared.Placements))
	}
	dooRaw, err := doc.ReadOriginalMember(doo.FileName)
	if err != nil {
		t.Fatal(err)
	}
	placements, err := doo.Parse(dooRaw)
	if err != nil {
		t.Fatal(err)
	}
	texture, err := doc.ReadOriginalMember(strings.ReplaceAll(expected.NoBonePreview.TextureMember, "/", `\`))
	if err != nil || !bytes.Equal(texture, read(expected.NoBonePreview.TexturePath)) {
		t.Fatal("真实地图纹理与独立TGA原源不同", err)
	}
	for _, want := range expected.NoBonePreview.Profiles {
		id := [4]byte([]byte(want.Placement.TypeID))
		profile, found := prepared.FindProfile(id, want.Placement.Variation)
		if !found || !profile.Ready || normalizedResource(profile.Path) != normalizedResource(want.ModelPath) {
			t.Fatal("真实类型没有取得模型消费者", want.ID, profile.Error)
		}
		raw, e := doc.ReadOriginalMember(strings.ReplaceAll(want.ModelPath, "/", `\`))
		if e != nil || !bytes.Equal(raw, read(want.SourcePath)) {
			t.Fatal("模型原成员与独立源不同", want.ID, e)
		}
		if want.Placement.Ordinal >= len(placements.Entries) {
			t.Fatal("原DOO ordinal越界", want.ID)
		}
		record, e := base64.StdEncoding.DecodeString(want.Placement.RecordBase64)
		if e != nil || !bytes.Equal(placements.Entries[want.Placement.Ordinal].OriginalBytes(), record) {
			t.Fatal("真实DOO原记录不同", want.ID, e)
		}
		var placement editdoc.Placement
		count := 0
		for _, p := range prepared.Placements {
			if p.TypeID == id {
				placement = p
				count++
			}
		}
		if count != 1 || placement.Position != want.Placement.Position || placement.Scale != want.Placement.Scale || placement.Angle != want.Placement.Angle || placement.Flags != want.Placement.Flags || placement.Life != want.Placement.Life {
			t.Fatal("公开作者目录不是冻结的真实DOO", want.ID, count)
		}
		objectID := render.ObjectID{Slot: placement.Handle.Slot, Generation: placement.Handle.Generation}
		var object render.Object
		count = 0
		for _, value := range prepared.Scene.Objects {
			if value.ID == objectID {
				object = value
				count++
			}
		}
		if count != 1 || object.World != want.Placement.World || object.Asset != profile.Asset || object.ModelSourceKey != profile.ModelSourceKey || object.ShadowOnly {
			t.Fatal("真实Scene对象的WORLD或来源不符", want.ID, count, object.World)
		}
		var asset render.ModelAsset
		for _, value := range prepared.Scene.Models {
			if value.Key == object.Asset && value.SourceKey == object.ModelSourceKey {
				asset = value
				break
			}
		}
		if asset.Definition == nil || asset.PRE2 == nil || asset.Ribbon == nil || asset.NodePose == nil || asset.NodeDomain != mdx.ClassicNodeGameArithmetic {
			t.Fatal("真实资源目录丢失GEOS或共同FX／节点正文", want.ID)
		}
		info, geometry := asset.Definition.Info(), asset.Definition.ExportGeometry()
		if info.BoneCount != want.BoneCount || info.VisualNodeCount != want.NodeCount || info.GeosetCount != want.GeosetCount || info.HasAnimationHandle != want.HasAnimationHandle || asset.PRE2.Info().EmitterCount != 1 || asset.Ribbon.Info().EmitterCount != 1 || len(asset.Textures) != 1 || len(asset.PRE2Textures) != 1 || len(asset.RibbonTextures) != 1 {
			t.Fatal("WORLD政策改写原BONE／HANIM或遗漏真实消费者", want.ID, info)
		}
		for _, pose := range []*mdx.NodePoseDefinition{asset.Definition.NodePoseDefinition(), asset.PRE2.NodePoseDefinition(), asset.Ribbon.NodePoseDefinition()} {
			if pose == nil || pose.Info().Key != asset.NodePose.Info().Key {
				t.Fatal("三消费者没有共同节点身份", want.ID)
			}
		}
		if asset.Textures[0].Texture != asset.PRE2Textures[0].Binding.Texture || asset.Textures[0].Texture != asset.RibbonTextures[0].Binding.Texture {
			t.Fatal("三实际消费者没有绑定同一真实纹理", want.ID)
		}
		for _, geo := range geometry.Geosets {
			if geo.SkinMode != want.SkinMode || len(geo.Vertices) != 12 || len(geo.GNDX) != 4 {
				t.Fatal("真实几何分支或原顶点改变", want.ID, geo.SkinMode)
			}
			if want.BoneCount == 0 && (len(geometry.BoneSlotToVisualNode) != 0 || len(geo.MTGC) != 0 || len(geo.MATS) != 0) {
				t.Fatal("无骨源被添加骨槽或蒙皮组")
			}
			if want.BoneCount != 0 && (len(geometry.BoneSlotToVisualNode) != 1 || geometry.BoneSlotToVisualNode[0] != 3 || len(geo.MATS) != 1 || geo.MATS[0] != 0) {
				t.Fatal("真实Bone对照的槽0被当成HELP视觉ID")
			}
		}
		sequence := expected.NoBonePreview.Sequence
		sequences := asset.Definition.Sequences()
		if len(sequences) != 1 || sequences[0].Name != sequence.Name || sequences[0].Index != uint32(sequence.Index) || sequences[0].Start != sequence.Start || sequences[0].End != sequence.End || sequences[0].Flags != sequence.Flags || sequences[0].Compiled != sequence.Compiled {
			t.Fatal("原SEQS被无骨政策改变", want.ID)
		}
		for _, member := range []string{want.ModelPath, expected.NoBonePreview.TextureMember} {
			seen := false
			for _, source := range prepared.Sources {
				if source.Path == normalizedResource(member) && source.Source == "map" && source.Bytes > 0 {
					seen = true
					break
				}
			}
			if !seen {
				t.Fatal("实际map资源缺来源登记", member)
			}
		}
	}
	var retained uint64
	if err = prepared.VisitModelColdAllocations(func(id any, n uint64) error {
		if id == nil || !reflect.TypeOf(id).Comparable() || n == 0 {
			t.Fatalf("真实冷收据包含无效叶：%T/%d", id, n)
		}
		retained += n
		return nil
	}); err != nil || retained == 0 || retained != prepared.ModelPreparationCost.RetainedBytes || prepared.ModelPreparationCost.EncodedBytes != 0 || prepared.ModelPreparationCost.WorkspaceBytes != 0 {
		t.Fatal("完整实际冷收据与兑现成本不同", retained, prepared.ModelPreparationCost, err)
	}
	if !bytes.Equal(read(fixture.MapPath), mapBytes) {
		t.Fatal("公开Prepare改写冻结输入图")
	}
}
