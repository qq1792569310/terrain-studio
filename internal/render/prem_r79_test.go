package render

import (
	"errors"
	"testing"

	"terrainstudiokaijuv3/internal/war3/mdx"
)

// 手工纯PREM父：一个模型路径槽；粒子子实例由逻辑owner经DerivedModels提交，renderer只核目录与恢复。
const r79RenderParent = `Version { FormatVersion 800, } Sequences 1 { Anim "Stand" { Interval {0,1000}, } }
ParticleEmitter "p" { ObjectId 0, EmitterUsesMDL, static EmissionRate 8, static Gravity 0, static Longitude 0, static Latitude 0,
 Particle { static LifeSpan 1, static InitVelocity 100, Path "R79/Child.mdl", } }
PivotPoints 1 { {0,0,0}, }`

func TestR79RendererPREMParentCatalogAndRecovery(t *testing.T) {
	d := r77AttachmentDefinition(t, []byte(r79RenderParent))
	if d.PREM == nil || d.Classic != nil || d.Attachments != nil || d.PREM.NodePoseDefinition() != d.NodePose {
		t.Fatal("纯PREM父没有共同节点根或伪造了其它消费者")
	}
	s, _ := r16Fixture(t, true, true)
	child := s.Models[0]
	alias := child
	alias.SourceKey = LogicalSourceKey{179, 1}
	parent := ModelAsset{Key: AssetKey{179}, SourceKey: LogicalSourceKey{179, 2}, NodeDomain: mdx.ClassicNodeGameArithmetic, NodePose: d.NodePose, PREM: d.PREM,
		PREMModels: []PREMModelBinding{{SourceOrdinal: 0, Asset: child.Key, SourceKey: child.SourceKey}}}
	s.Models = append(s.Models, alias, parent)
	s.Objects = []Object{{ID: ObjectID{2, 1}, Asset: parent.Key, ModelSourceKey: parent.SourceKey, World: identity(), Appearance: classicFixtureAppearance()}}
	if err := validateModelSamplers(s.Models, s.Textures); err != nil {
		t.Fatal("完整PREM目录未接纳", err)
	}
	for _, binding := range []PREMModelBinding{{SourceOrdinal: 1, Asset: child.Key, SourceKey: child.SourceKey}, {SourceOrdinal: 0, Asset: AssetKey{254}, SourceKey: child.SourceKey}} {
		bad := append([]ModelAsset(nil), s.Models...)
		bad[2].PREMModels = []PREMModelBinding{binding}
		if err := validateModelSamplers(bad, s.Textures); err == nil {
			t.Fatal("越界源槽或未登记粒子子来源未拒绝", binding)
		}
	}
	other := r77AttachmentDefinition(t, []byte(r77PureAttachmentSourceForRender))
	wrongPose := parent
	wrongPose.NodePose = other.NodePose
	if err := validatePREMAsset(wrongPose); !errors.Is(err, ErrConflict) {
		t.Fatal("外源节点姿态未拒绝", err)
	}
	if sameModelDefinitions(&modelGPU{prem: d.PREM}, ModelAsset{}) {
		t.Fatal("内容身份忽略PREM定义")
	}

	r, _ := r13Open(t, s)
	defer r.Close()
	gpu := r.scene.models[parent.Key]
	if gpu == nil || gpu.prem != parent.PREM || len(gpu.data.Geosets) != 0 || gpu.geometry.Valid() || !gpu.box.valid {
		t.Fatal("纯PREM父没有空几何或未登记真实定义", gpu)
	}
	owned := r.scene.modelSources[modelSourceID{parent.Key, parent.SourceKey}]
	if owned == nil || len(owned.asset.PREMModels) != 1 {
		t.Fatal("PREM源没有拥有绑定")
	}
	s.Models[2].PREMModels[0].SourceKey = alias.SourceKey
	if owned.asset.PREMModels[0].SourceKey != child.SourceKey {
		t.Fatal("调用者修改了renderer已接纳绑定")
	}
	s.Models[2].PREMModels[0].SourceKey = child.SourceKey
	if _, err := r.terrainRecoveryOpenWorkspace(); err != nil {
		t.Fatal("纯PREM父未进入暖恢复报价", err)
	}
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
		t.Fatal("原PREM目录不能暖恢复", err)
	}
	changed := s
	changed.Models = append([]ModelAsset(nil), s.Models...)
	changed.Models[2].PREMModels = []PREMModelBinding{{SourceOrdinal: 0, Asset: child.Key, SourceKey: alias.SourceKey}}
	otherScene, err := coldModelCPU(changed)
	if err != nil {
		t.Fatal("改为另一已登记来源应先是合法冷目录", err)
	}
	if _, err = otherScene.restoreModels(changed); !errors.Is(err, ErrConflict) {
		t.Fatal("暖恢复未拒绝有序PREM绑定漂移", err)
	}
}

const r77PureAttachmentSourceForRender = `Version { FormatVersion 800, } Attachment "hook" { ObjectId 0, Path "", AttachmentID 0, } PivotPoints 1 { {0,0,0}, }`
