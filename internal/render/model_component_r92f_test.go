package render

import (
	"errors"
	"testing"

	"terrainstudiokaijuv3/internal/war3/mdx"
)

const r92fRenderEventSource = `Version { FormatVersion 800, }
Sequences 1 { Anim "Stand" { Interval {0,10000}, NonLooping, } }
EventObject "UBRXR92F" { ObjectId 0, EventTrack 1 { 500, } }
PivotPoints 1 { {16,0,32}, }`

const r92fRenderLightSource = `Version { FormatVersion 800, }
Sequences 1 { Anim "Stand" { Interval {0,10000}, NonLooping, } }
Light "green" { ObjectId 0, Omnidirectional, static Color {0,1,0}, static Intensity 4, static AmbColor {0,0,0}, static AmbIntensity 0, }
PivotPoints 1 { {0,0,64}, }`

// 从合法混源取SND定义再单独包装，核renderer不把声音当可视资格。
const r92fRenderSoundSource = `Version { FormatVersion 800, }
Textures 1 { Bitmap { Image "R92f/Unused.tga", } }
Materials 1 { Material { Layer { FilterMode None, static TextureID 0, } } }
Geoset { Vertices 3 { {0,0,0},{4,0,0},{0,4,0}, } Normals 3 { {0,0,1},{0,0,1},{0,0,1}, }
 TVertices 3 { {0,0},{1,0},{0,1}, } VertexGroup { 255,255,255, }
 Faces 1 3 { Triangles { {0,1,2}, } } Groups 1 1 { Matrices {0}, } MaterialID 0, }
EventObject "SNDXsound" { ObjectId 0, EventTrack 1 { 0, } }
PivotPoints 1 { {0,0,0}, }`

func TestR92fRendererVisualProviderModels(t *testing.T) {
	definitions := []mdx.GameModelDefinitions{
		r77AttachmentDefinition(t, []byte(r92fRenderEventSource)),
		r77AttachmentDefinition(t, []byte(r92fRenderLightSource)),
	}
	_, cold, _ := R11TestFixture(t, 1, nil)
	for index, name := range []string{"纯视觉事件", "纯局部灯"} {
		t.Run(name, func(t *testing.T) {
			d := definitions[index]
			if d.Classic != nil || d.PRE2 != nil || d.Ribbon != nil || d.Attachments != nil || d.PREM != nil || d.NodePose == nil || index == 0 && (d.Events == nil || d.Events.Info().VisualCount != 1) || index == 1 && (d.Lights == nil || d.Lights.Info().LightCount != 1) {
				t.Fatal("独立纯提供者被伪造网格或其它消费者")
			}
			asset := ModelAsset{Key: AssetKey{0xf2, byte(index + 1)}, SourceKey: LogicalSourceKey{0xf2, byte(index + 1), 1}, NodeDomain: mdx.ClassicNodeGameArithmetic, NodePose: d.NodePose, Events: d.Events, Lights: d.Lights}
			if err := validateModelSamplers([]ModelAsset{asset}, nil); err != nil {
				t.Fatal("纯提供者共同节点目录未接纳", err)
			}
			foreign := asset
			foreign.NodePose = definitions[1-index].NodePose
			if err := validateModelSamplers([]ModelAsset{foreign}, nil); !errors.Is(err, ErrConflict) {
				t.Fatal("纯提供者接受外源共同节点根", err)
			}
			quoteInput := cold
			quoteInput.Models = []ModelAsset{asset}
			quoteInput.Objects = nil
			if _, err := QuoteColdTerrainRecovery(quoteInput); err != nil {
				t.Fatal("纯提供者真实冷恢复报价仍被原五类门拒绝", err)
			}
			legacy := asset
			legacy.NodeDomain = mdx.ClassicNodeLegacy
			if _, err := validateModel(legacy, nil); !errors.Is(err, ErrInvalidInput) {
				t.Fatal("纯提供者越过Game-only边界", err)
			}
			quoteInput.Models = []ModelAsset{legacy}
			if _, err := QuoteColdTerrainRecovery(quoteInput); !errors.Is(err, ErrInvalidInput) {
				t.Fatal("冷恢复报价接受Legacy包装的纯提供者", err)
			}

			scene := testScene(9)
			scene.Models = []ModelAsset{asset}
			scene.Objects[0].Asset, scene.Objects[0].ModelSourceKey = asset.Key, asset.SourceKey
			r, _ := r13Open(t, scene)
			gpu := r.scene.models[asset.Key]
			if gpu == nil || len(gpu.data.Geosets) != 0 || gpu.geometry.Valid() || !gpu.box.valid {
				t.Fatal("纯提供者没有合法零GEOS登记或被造出可绘几何")
			}
			// 真实安装在Open后立即读取暖报价，不能只用首冷报价代替此调用序。
			quote, err := r.QuoteTerrainRecovery()
			if err != nil || quote.Identity.DocID != scene.DocID || quote.Identity.Revision != scene.Revision || quote.Identity.Scene != r.sceneID || quote.TerrainOwnedBytes == 0 || quote.RecoveryPeakBytes < quote.RecoveryRetainedBytes {
				t.Fatal("纯提供者Open后的实际暖恢复报价失败", quote, err)
			}
			world := identity()
			world[12] = 128
			input := ModelFrameInput{DocID: scene.DocID, SimulationRevision: 1, SampleSerial: 1, Times: classicTestTime{error: true, fail: scene.Objects[0].ID}, DerivedModels: []DerivedModelFrame{{ModelInstanceID: 101, Generation: 2, Asset: asset.Key, SourceKey: asset.SourceKey, World: world, Appearance: classicFixtureAppearance()}}}
			if err := r.PrepareModelFrame(input); err != nil {
				t.Fatal("普通及动态纯提供者被迫取得GEOS时钟／scalar", err)
			}
			old := r.scene.derived[derivedModelKey{101, 2}]
			if old == nil || len(r.modelFrame.geos) != 0 || len(old.geoTokens) != 0 || len(old.descTokens) != 0 || old.sampler != nil {
				t.Fatal("零网格派生目录未保留或错误构造sampler")
			}
			input.SampleSerial++
			input.DerivedModels[0].World[12] = 256
			if err := r.PrepareModelFrame(input); err != nil || old.object.World[12] != 128 || r.scene.derived[derivedModelKey{101, 2}].object.World[12] != 256 {
				t.Fatal("纯提供者新派生帧改写旧对象或未更新", err)
			}
			quote, err = r.QuoteTerrainRecovery()
			if err != nil || quote.Identity.DocID != scene.DocID || quote.Identity.SampleSerial != input.SampleSerial || quote.TerrainOwnedBytes == 0 || quote.RecoveryPeakBytes < quote.RecoveryRetainedBytes {
				t.Fatal("同源普通及派生纯提供者的暖恢复报价失败", quote, err)
			}
			cp, err := r.ExportModelState()
			if err != nil {
				t.Fatal(err)
			}
			shadow, err := r.ExportFixedShadowState()
			if err != nil {
				t.Fatal(err)
			}
			scene.ModelRecovery, scene.FixedShadowState = cp, &shadow
			recovered, err := coldModelCPU(scene)
			if err != nil {
				t.Fatal("纯提供者恢复冷目录失败", err)
			}
			if _, err = recovered.restoreModels(scene); err != nil || len(recovered.derived) != 1 {
				t.Fatal("普通／派生纯提供者不能恢复", err)
			}
			changed := scene
			changed.Models = append([]ModelAsset(nil), scene.Models...)
			changed.Objects = append([]Object(nil), scene.Objects...)
			changed.Models[0].SourceKey = LogicalSourceKey{0xf2, byte(index + 1), 2}
			changed.Objects[0].ModelSourceKey = changed.Models[0].SourceKey
			next, err := coldModelCPU(changed)
			if err != nil {
				t.Fatal("替代来源应先是合法冷目录", err)
			}
			if _, err = next.restoreModels(changed); !errors.Is(err, ErrConflict) {
				t.Fatal("纯提供者恢复未拒绝来源漂移", err)
			}
		})
	}
	sound := r77AttachmentDefinition(t, []byte(r92fRenderSoundSource))
	if sound.Events == nil || sound.Events.Info().SoundCount != 1 || sound.Events.Info().VisualCount != 0 {
		t.Fatal("SND负控源不合法")
	}
	onlySound := ModelAsset{Key: AssetKey{0xf2, 3}, SourceKey: LogicalSourceKey{0xf2, 3}, NodeDomain: mdx.ClassicNodeGameArithmetic, NodePose: sound.NodePose, Events: sound.Events}
	if _, err := validateModel(onlySound, nil); !errors.Is(err, ErrInvalidInput) {
		t.Fatal("声音定义被当作可视提供者", err)
	}
	cold.Models, cold.Objects = []ModelAsset{onlySound}, nil
	if _, err := QuoteColdTerrainRecovery(cold); !errors.Is(err, ErrInvalidInput) {
		t.Fatal("冷恢复报价接受纯SND", err)
	}
}
