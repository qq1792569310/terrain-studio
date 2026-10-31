package sceneimport

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"terrainstudiokaijuv3/internal/render"
)

func TestR77SceneImportAttachmentClosureAndLogicalColors(t *testing.T) {
	root := filepath.Clean(os.Getenv("TERRAIN_V3_R77_INPUT_DIRECTORY"))
	if !filepath.IsAbs(root) {
		t.Fatal("缺少R77冻结输入目录")
	}
	read := func(path string) []byte {
		t.Helper()
		if !filepath.IsAbs(path) || strings.EqualFold(filepath.Base(path), "config.json") {
			t.Fatal("R77具名输入路径无效")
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
		Policy            string
		AttachmentPreview struct {
			SourcePaths   []string
			UnitPlacement struct{ Ordinal int }
			Shore         struct {
				Family, Slot               int
				OverrideMember, SourcePath string
			}
			Design struct {
				Models struct{ Parent, Child, Grandchild, Grid struct{ Member string } }
			}
		}
	}
	if err := json.Unmarshal(read(fixture.ExpectedPath), &expected); err != nil {
		t.Fatal(err)
	}
	if fixture.SchemaVersion != 1 || fixture.Policy != "r77-attachment-input-and-save-r0" || expected.Policy != fixture.Policy || len(expected.AttachmentPreview.SourcePaths) != 4 {
		t.Fatal("R77共享输入合同不符")
	}
	doc, p, _ := r70SceneOpen(t, fixture.MapPath, fixture.GameDir)
	if !p.RampReady() || !p.TopologyReady() {
		t.Fatal("真实完整Prepare地形前置不齐")
	}
	shoreExpected := expected.AttachmentPreview.Shore
	if p.Shore == nil || shoreExpected.Family < 0 || shoreExpected.Family >= len(p.Shore.Families) || shoreExpected.Slot < 0 || shoreExpected.Slot >= len(p.Shore.Families[shoreExpected.Family].Slots) {
		t.Fatal("冻结真实shore槽未进入冷目录")
	}
	shoreSlot := p.Shore.Families[shoreExpected.Family].Slots[shoreExpected.Slot]
	if shoreSlot.State != ShoreSlotReady || normalizedResource(shoreSlot.Selected) != normalizedResource(shoreExpected.OverrideMember) || shoreSlot.Asset.Attachments == nil || shoreSlot.Asset.Definition != nil || len(shoreSlot.Asset.AttachmentModels) != 1 {
		t.Fatal("真实GameShore选源未接纯ATCH闭包")
	}
	shoreRaw, err := doc.ReadOriginalMember(strings.ReplaceAll(shoreExpected.OverrideMember, "/", `\`))
	if err != nil || !bytes.Equal(shoreRaw, read(shoreExpected.SourcePath)) {
		t.Fatal("shore二进制不等于独立桥源", err)
	}
	profile, ok := p.FindProfile([4]byte{'R', '7', '7', 'P'}, 0)
	if !ok || !profile.Ready || !profile.Editable {
		t.Fatal("纯附件普通父未取得真实可编辑资格", profile.Error, profile.ConsumerReason)
	}
	byID := map[modelIdentity]render.ModelAsset{}
	for _, asset := range p.Scene.Models {
		byID[modelIdentity{asset.Key, asset.SourceKey}] = asset
	}
	ordinary := byID[modelIdentity{profile.Asset, profile.ModelSourceKey}]
	n := expected.AttachmentPreview.UnitPlacement.Ordinal
	if p.UnitItems == nil || n >= len(p.UnitItems.Entries) {
		t.Fatal("真实单位目录缺受控ordinal")
	}
	unit := p.UnitItems.Entries[n]
	if !unit.Ready || unit.TeamColor != 2 || p.UnitItems.File.Placements[n].Owner != 5 {
		t.Fatal("R75有效队色未沿原摆放进入父模型", unit.Reason)
	}
	colored := byID[modelIdentity{unit.Asset, unit.ModelSourceKey}]
	if ordinary.Definition != nil || ordinary.PRE2 != nil || ordinary.Ribbon != nil || ordinary.Attachments == nil || ordinary.NodePose == nil || ordinary.Attachments.Info().SlotCount != 2 || len(ordinary.AttachmentModels) != 1 {
		t.Fatal("纯ATCH父伪造网格/效果或空Path生成实例")
	}
	if ordinary.Attachments != colored.Attachments || ordinary.NodePose != colored.NodePose || ordinary.Key == colored.Key || ordinary.SourceKey == colored.SourceKey {
		t.Fatal("颜色逻辑view与不可变父body未分离")
	}
	children := []render.ModelAsset{}
	for _, parent := range []render.ModelAsset{ordinary, colored} {
		binding := parent.AttachmentModels[0]
		if binding.SourceOrdinal != 0 {
			t.Fatal("空挂点改变原源ordinal")
		}
		child, ok := byID[modelIdentity{binding.Asset, binding.SourceKey}]
		if !ok || child.Definition == nil || child.PRE2 == nil || child.Ribbon == nil || child.Attachments == nil || len(child.AttachmentModels) != 1 {
			t.Fatal("真实child闭包缺GEOS/PRE2/RIBB或嵌套")
		}
		pose := child.NodePose
		if pose == nil || child.Definition.NodePoseDefinition() != pose || child.PRE2.NodePoseDefinition() != pose || child.Ribbon.NodePoseDefinition() != pose || child.Attachments.NodePoseDefinition() != pose {
			t.Fatal("四消费者未借同一真实NodePose正文")
		}
		grand := child.AttachmentModels[0]
		leaf, ok := byID[modelIdentity{grand.Asset, grand.SourceKey}]
		if !ok || leaf.Definition == nil || leaf.Attachments != nil {
			t.Fatal("正常三级源未完整准备")
		}
		children = append(children, child)
	}
	if children[0].Definition != children[1].Definition || children[0].PRE2 != children[1].PRE2 || children[0].Ribbon != children[1].Ribbon || children[0].Attachments != children[1].Attachments || children[0].NodePose != children[1].NodePose || children[0].RuntimeSourceKey != children[1].RuntimeSourceKey || children[0].Key == children[1].Key {
		t.Fatal("child颜色绑定污染共享编译正文或物理FX源")
	}
	// 冻结child只有GEOS材质0与RIBB材质0引用ReplaceableId 1；PRE2 TextureID 0是grid.tga，两色必须相同。
	if reflect.DeepEqual(children[0].Textures, children[1].Textures) || reflect.DeepEqual(children[0].RibbonTextures, children[1].RibbonTextures) || !reflect.DeepEqual(children[0].PRE2Textures, children[1].PRE2Textures) {
		t.Fatal("队伍色未按child实际替换槽贯通三路绑定")
	}
	members := []string{expected.AttachmentPreview.Design.Models.Parent.Member, expected.AttachmentPreview.Design.Models.Child.Member, expected.AttachmentPreview.Design.Models.Grandchild.Member, expected.AttachmentPreview.Design.Models.Grid.Member}
	for index, member := range members {
		raw, err := doc.ReadOriginalMember(strings.ReplaceAll(member, "/", `\`))
		if err != nil || !bytes.Equal(raw, read(expected.AttachmentPreview.SourcePaths[index])) {
			t.Fatal("附件真实成员不等于独立冻结源", member, err)
		}
		found := false
		for _, source := range p.Sources {
			if normalizedResource(source.Path) == normalizedResource(member) && source.Source == "map" && source.Bytes == len(raw) {
				found = true
			}
		}
		if !found {
			t.Fatal("递归附件实际源未进入ledger", member)
		}
	}
	var retained uint64
	if err := p.VisitModelColdAllocations(func(identity any, n uint64) error {
		if identity == nil || !reflect.TypeOf(identity).Comparable() || n == 0 {
			t.Fatal("实际冷收据有空身份/空叶")
		}
		retained += n
		return nil
	}); err != nil || retained == 0 || retained != p.ModelPreparationCost.RetainedBytes {
		t.Fatal("完整递归冷收据不闭合", retained, p.ModelPreparationCost, err)
	}
	copyP := *p
	copyP.Scene.Models = append([]render.ModelAsset(nil), p.Scene.Models...)
	for index, asset := range copyP.Scene.Models {
		if asset.Key == ordinary.Key && asset.SourceKey == ordinary.SourceKey {
			asset.AttachmentModels = append([]render.AttachmentModelBinding(nil), asset.AttachmentModels...)
			asset.AttachmentModels[0].SourceKey[0] ^= 1
			copyP.Scene.Models[index] = asset
		}
	}
	if err := retainModelSourceOrder(p, &copyP); err == nil {
		t.Fatal("同Doc冷目录接受了被替换的child来源")
	}
}
