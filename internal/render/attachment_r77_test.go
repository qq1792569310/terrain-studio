package render

import (
	"bytes"
	"errors"
	"testing"

	"terrainstudiokaijuv3/internal/war3/mdx"
)

func r77AttachmentDefinition(t testing.TB, source []byte) mdx.GameModelDefinitions {
	t.Helper()
	options := mdx.ClassicCompileOptions{Format: mdx.ClassicTextMDL, Target: mdx.ClassicKKWEEditorD3D8}
	quote, err := mdx.QuoteGameNativeKRTX8Compile(source, options, 1<<26)
	if err != nil {
		t.Fatal("附件来源报价失败", err)
	}
	definitions, err := mdx.CompileGameModelNativeKRTX8(source, options, mdx.RibbonCompileBudget{MaxWorkspaceBytes: quote.WorkspacePeakUpper, MaxRetainedBytes: quote.RetainedUpper, MaxWorkSteps: quote.WorkStepsUpper})
	if err != nil {
		t.Fatal("附件来源编译失败", err)
	}
	return definitions
}

// R77手工父源：一个带KATV可见性轨的子附件挂点和一个空挂点。
const r77RenderParent = `Version { FormatVersion 800, }
Model "R77AttachmentParent" {
 BlendTime 0,
 MinimumExtent {-128,-128,-64}, MaximumExtent {256,256,256}, BoundsRadius 400,
}
Sequences 1 {
 Anim "Stand" { Interval {0,1000}, MinimumExtent {-128,-128,-64}, MaximumExtent {256,256,256}, BoundsRadius 400, }
}
Attachment "R77ChildHook" {
 ObjectId 0,
 Path "R77/Child.mdl",
 AttachmentID 7,
 Translation 1 { DontInterp, 0:{32,0,24}, }
 Visibility 4 { DontInterp, 0:1, 250:0, 500:0.5, 750:1, }
}
Attachment "R77EmptyHook" {
 ObjectId 1,
 Path "",
 AttachmentID 9,
}
PivotPoints 2 { {0,0,0}, {0,0,0}, }
`

// CPU假资源核真实renderer目录与packet，不冒GPU呈现。
func TestR77RendererAttachmentSourceRecoveryAndDraw(t *testing.T) {
	body := []byte(r77RenderParent)
	var err error
	d := r77AttachmentDefinition(t, body)
	if d.Attachments == nil || d.Classic != nil || d.PRE2 != nil || d.Ribbon != nil || d.NodePose == nil || d.Attachments.NodePoseDefinition() != d.NodePose {
		t.Fatal("纯附件父没有共同节点根或伪造了其它消费者")
	}
	slots := d.Attachments.Slots()
	if len(slots) != 2 || slots[0].Ordinal != 0 || slots[0].Path != "R77/Child.mdl" || slots[1].Ordinal != 1 || slots[1].Path != "" {
		t.Fatal("非空及空附件源槽不同", slots)
	}
	s, rt := r16Fixture(t, true, true)
	child := s.Models[0]
	alias := child
	alias.SourceKey = LogicalSourceKey{161, 1}
	parent := ModelAsset{Key: AssetKey{199}, SourceKey: LogicalSourceKey{199, 1}, NodeDomain: mdx.ClassicNodeGameArithmetic, NodePose: d.NodePose, Attachments: d.Attachments,
		AttachmentModels: []AttachmentModelBinding{{SourceOrdinal: 0, Asset: child.Key, SourceKey: child.SourceKey}}}
	s.Models = append(s.Models, alias, parent)
	s.Objects = []Object{{ID: ObjectID{2, 1}, Asset: parent.Key, ModelSourceKey: parent.SourceKey, World: identity(), Appearance: classicFixtureAppearance()}}
	if err = validateModelSamplers(s.Models, s.Textures); err != nil {
		t.Fatal("完整附件目录未接纳", err)
	}
	for _, binding := range []AttachmentModelBinding{
		{SourceOrdinal: 1, Asset: child.Key, SourceKey: child.SourceKey},
		{SourceOrdinal: 0, Asset: AssetKey{254}, SourceKey: child.SourceKey},
	} {
		bad := append([]ModelAsset(nil), s.Models...)
		bad[2].AttachmentModels = []AttachmentModelBinding{binding}
		if err := validateModelSamplers(bad, s.Textures); err == nil {
			t.Fatal("空槽或未登记子来源未拒绝", binding)
		}
	}
	duplicate := append([]ModelAsset(nil), s.Models...)
	duplicate[2].AttachmentModels = append(append([]AttachmentModelBinding(nil), parent.AttachmentModels...), parent.AttachmentModels[0])
	if err := validateModelSamplers(duplicate, s.Textures); err == nil {
		t.Fatal("重复附件槽未拒绝")
	}
	foreign := bytes.Replace(body, []byte("250:0,"), []byte("250:0.25,"), 1)
	if bytes.Equal(foreign, body) {
		t.Fatal("附件源缺可区分的独立KATV字段")
	}
	other := r77AttachmentDefinition(t, foreign)
	if sameModelDefinitions(&modelGPU{attachments: d.Attachments}, ModelAsset{Attachments: other.Attachments}) {
		t.Fatal("同内容身份接受不同附件正文")
	}
	wrongPose := parent
	wrongPose.NodePose = other.NodePose
	if err := validateAttachmentAsset(wrongPose); !errors.Is(err, ErrConflict) {
		t.Fatal("外源节点姿态未拒绝", err)
	}

	r, _ := r13Open(t, s)
	defer r.Close()
	gpu := r.scene.models[parent.Key]
	if gpu == nil || gpu.attachments != parent.Attachments || len(gpu.data.Geosets) != 0 || gpu.geometry.Valid() || !gpu.box.valid {
		t.Fatal("纯附件父没有空几何或未登记真实定义", gpu)
	}
	owned := r.scene.modelSources[modelSourceID{parent.Key, parent.SourceKey}]
	if owned == nil || len(owned.asset.AttachmentModels) != 1 {
		t.Fatal("附件源没有拥有绑定")
	}
	s.Models[2].AttachmentModels[0].SourceKey = alias.SourceKey
	if owned.asset.AttachmentModels[0].SourceKey != child.SourceKey {
		t.Fatal("调用者修改了renderer已接纳绑定")
	}
	s.Models[2].AttachmentModels[0].SourceKey = child.SourceKey
	if _, err := r.terrainRecoveryOpenWorkspace(); err != nil {
		t.Fatal("纯附件父未进入暖恢复报价", err)
	}

	// 同一已发布混合child由宿主以派生模型提交，三类消费者共用原帧。
	in := rt.Input(t, r)
	world := identity()
	world[12] = 32
	in.DerivedModels = []DerivedModelFrame{{ModelInstanceID: 101, Generation: 1, Asset: child.Key, SourceKey: child.SourceKey, World: world, Appearance: classicFixtureAppearance(), DrawOrdinal: 0, Publication: rt.Publications[101]}}
	in.PRE2DrawModels = []PRE2ModelIdentity{{101, 1}}
	in.RibbonDrawModels = []RibbonModelIdentity{{101, 1}}
	if err = r.PrepareModelFrame(in); err != nil {
		t.Fatal("可见派生child未接纳", err)
	}
	if len(r.modelFrame.geos) == 0 || r.Status().PRE2.Collected != 1 || r.Status().Ribbon.Collected != 1 {
		t.Fatal("可见child未到GEOS/PRE2/RIBB消费", r.Status())
	}
	packet := r13Freeze(t, r)
	oldFrame := r.modelFrame
	cost := rt.PRE2.Cost()
	in = rt.Input(t, r)
	if err = r.PrepareModelFrame(in); err != nil {
		t.Fatal("隐藏child的非nil空提交目录未接纳", err)
	}
	if len(r.modelFrame.geos) != 0 || r.Status().PRE2.Collected != 0 || r.Status().Ribbon.Collected != 0 || rt.PRE2.Cost() != cost || len(oldFrame.geos) == 0 {
		t.Fatal("隐藏child仍提交、重置FX或改写旧帧")
	}
	stable := r.modelFrame
	badInput := rt.Input(t, r)
	badInput.DerivedModels = []DerivedModelFrame{{ModelInstanceID: 101, Generation: 1, Asset: child.Key, SourceKey: child.SourceKey, World: world, Appearance: classicFixtureAppearance(), Publication: rt.Publications[101]}}
	if err = r.PrepareModelFrame(badInput); err == nil || r.modelFrame != stable {
		t.Fatal("不闭合的混合draw名单没有原子拒绝", err)
	}
	completeTestFrame(r, packet)
	packet.Lease.Release()

	cp, err := r.ExportModelState()
	if err != nil {
		t.Fatal(err)
	}
	shadow, err := r.ExportFixedShadowState()
	if err != nil {
		t.Fatal(err)
	}
	s.ModelRecovery, s.FixedShadowState = cp, &shadow
	recovered, err := coldModelCPU(s)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = recovered.restoreModels(s); err != nil {
		t.Fatal("原附件目录不能暖恢复", err)
	}
	changed := s
	changed.Models = append([]ModelAsset(nil), s.Models...)
	changed.Models[2].AttachmentModels = []AttachmentModelBinding{{SourceOrdinal: 0, Asset: child.Key, SourceKey: alias.SourceKey}}
	otherScene, err := coldModelCPU(changed)
	if err != nil {
		t.Fatal("改变为另一个已登记来源应先是合法冷目录", err)
	}
	if _, err = otherScene.restoreModels(changed); !errors.Is(err, ErrConflict) {
		t.Fatal("暖恢复未拒绝有序附件绑定漂移", err)
	}
}
