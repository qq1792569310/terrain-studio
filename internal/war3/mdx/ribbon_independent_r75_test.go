package mdx

import (
	"errors"
	"reflect"
	"testing"
)

func TestR75GameRibbonIndependentDependencies(t *testing.T) {
	// 沿已验复合源和独立 SNDS wire，不改定义元数据伪造附带功能资格。
	source := r27SNDSAppend(r27SNDSBinary(t, r16MixedSource(true)), r27SNDSPayload(1))
	options := ClassicCompileOptions{Format: ClassicBinaryMDX, Target: ClassicKKWEEditorD3D8}
	quote, err := QuoteGameShoreCompile(source, options, 1<<30)
	if err != nil {
		t.Fatal("合法复合源报价失败", err)
	}
	definition, err := CompileRibbonGameNativeKRTX8(source, options, RibbonCompileBudget{quote.WorkspacePeakUpper, quote.RetainedUpper, quote.WorkStepsUpper})
	if err != nil {
		t.Fatal("合法复合源未保完整 Ribbon 定义", err)
	}
	info := definition.Info()
	if !info.Dependencies.RIBB || !info.Dependencies.PRE2 || !info.Dependencies.Sounds || info.EmitterCount != 1 || !info.FullControllerMode {
		t.Fatal("复合源缺真实 RIBB／PRE2／声音或完整发布资格", info)
	}

	t.Run("game_mixed_publication", func(t *testing.T) {
		classic, err := CompileClassicGameNodeArithmeticNativeKRTX8(source, options)
		if err != nil {
			t.Fatal("合法复合源主网格编译失败", err)
		}
		scalarState, err := classic.NewScalarState()
		if err != nil {
			t.Fatal("合法 Game 标量实例创建失败", err)
		}
		pre2, err := CompilePRE2GameNativeKRTX8(source, options)
		if err != nil {
			t.Fatal("合法复合源 PRE2 编译失败", err)
		}
		state := r16New(t, definition)
		particles := r13System(t)
		key := PRE2ModelKey{DocID: "r16", ModelInstanceID: 1, Generation: 1}
		r13Construct(t, particles, pre2, key)
		var publication *ModelPublication
		var sampleInput ClassicSampleInput
		events := []string{}
		for i, tick := range []uint32{0, 250} {
			stamp := r16Stamp(uint64(i + 1))
			particles = r16PRE2Candidate(t, particles, stamp)
			if err = particles.Step(float32(i) * .25); err != nil {
				t.Fatal("真实 PRE2 候选推进失败", err)
			}
			candidate := r16Candidate(t, state, uint64(i+1), 1)
			if err = candidate.AdvanceAnimation(ModelAnimationInput{AnimationCurrentMS: &tick}); err != nil {
				t.Fatal(err)
			}
			pose := r16Pose(float32(i * 4))
			pose.NodeDomain = ClassicNodeGameArithmetic
			pose.VisibilityDomain = PRE2VisibilityGame
			pose.RibbonVisibilityDomain = RIBBVisibilityGame
			pose.RibbonScalarDomain = RIBBScalarGame
			pose.RibbonTextureSlotDomain = RIBBTextureSlotGame
			err = candidate.Publish(pose, ModelPublishHooks{
				ReadRibbonTick: func() (uint32, error) {
					events = append(events, "r")
					return tick, nil
				},
				PublishPRE2Node: func(node *ModelNodePublication) error {
					events = append(events, "p")
					nodeInfo := node.Info()
					if nodeInfo.RibbonFrameStamp != stamp || nodeInfo.SourceSHA != info.SourceSHA || nodeInfo.SourceNode != 2 || nodeInfo.SourceOrdinal != 0 || nodeInfo.CallOrdinal != 1 || nodeInfo.NodeDomain != ClassicNodeGameArithmetic || nodeInfo.VisibilityDomain != PRE2VisibilityGame {
						t.Fatal("真实 PRE2 token 身份／后序／执行域不符", nodeInfo)
					}
					return particles.PublishModelNode(key, node)
				},
			})
			if err != nil {
				t.Fatal("Game 独立消费者被附带声音挡住", err)
			}
			state, publication, err = candidate.Freeze()
			if err != nil {
				t.Fatal("真实复合发布不能接纳", err)
			}
			pubInfo := publication.Info()
			if pubInfo.RibbonFrameStamp != stamp || pubInfo.LastPoseStamp != stamp || pubInfo.SourceSHA != info.SourceSHA || pubInfo.RibbonDefinitionKey != info.Key || pubInfo.Key != (RibbonModelKey{DocID: "r16", ModelInstanceID: 1, Generation: 1}) || pubInfo.NodeDomain != ClassicNodeGameArithmetic || pubInfo.VisibilityDomain != PRE2VisibilityGame || pubInfo.RibbonVisibilityDomain != RIBBVisibilityGame || pubInfo.RibbonScalarDomain != RIBBScalarGame || pubInfo.RibbonTextureSlotDomain != RIBBTextureSlotGame || !pubInfo.PosePublished {
				t.Fatal("接纳 publication 丢同源／同事件／同实例／执行域", pubInfo)
			}
			sampleInput = publication.ClassicInput(255)
			scalarState, sampleInput.Scalar, err = classic.PrepareScalar(scalarState, ClassicScalarPrepareInput{Time: sampleInput.Time, Opacity: sampleInput.Opacity, Publication: publication})
			if err != nil {
				t.Fatal("Game 两事件标量状态未消费同 publication", err)
			}
		}
		if !reflect.DeepEqual(events, []string{"r", "p", "r", "p"}) {
			t.Fatal("真实混合后序被删减或分组", events)
		}
		snapshot := r16Snapshot(t, state)
		model, err := snapshot.Model(0)
		if err != nil || snapshot.ModelCount() != 1 || snapshot.EmitterCount() != 1 || model.PublicationDigest != publication.Info().Digest || model.Key != publication.Info().Key || model.NodeDomain != ClassicNodeGameArithmetic {
			t.Fatal("Ribbon 快照未保真实共同发布", model, err)
		}
		emitter, err := snapshot.Emitter(0)
		if err != nil || emitter.IndexCount != 4 || emitter.ModelInstanceID != key.ModelInstanceID || emitter.Generation != key.Generation || emitter.DefinitionKey != info.Key {
			t.Fatal("Game 发布未到实际非空 Ribbon 环", emitter, err)
		}
		vertex, err := snapshot.Vertex(0, 0)
		if err != nil || vertex.Position != ([3]float32{4, -1, 0}) {
			t.Fatal("Ribbon 实际顶点未消费新 WORLD", vertex, err)
		}
		particleStamp := PRE2ClockStamp{DocID: "r16", Revision: 1, TerrainOrder: 2, SimulationRevision: 2, SampleSerial: 2, StepSerial: 2, PosePublishSerial: 2, CameraRevision: 1}
		particleSnapshot, err := particles.Snapshot(PRE2SnapshotInput{Stamp: particleStamp})
		if err != nil {
			t.Fatal("真实 PRE2 发布不能冻结同事件快照", err)
		}
		particle, err := particleSnapshot.Emitter(0)
		if err != nil || particleSnapshot.EmitterCount() != 1 || particle.DefinitionKey != pre2.Info().Key || particle.ModelInstanceID != key.ModelInstanceID || particle.Generation != key.Generation || particle.NodeDomain != ClassicNodeGameArithmetic || particle.VisibilityDomain != PRE2VisibilityGame || particle.NodeWorld[9] != 4 {
			t.Fatal("PRE2 未消费同实例 Game 姿态", particle, err)
		}
		sample, err := classic.NewSampler().Sample(sampleInput)
		if err != nil || sample.Time.FrameMS != 250 || len(sample.Geosets) != 1 || !sample.Geosets[0].Visible || len(sample.Groups) != 1 || sample.Groups[0][9] != 4 {
			t.Fatal("主网格未消费同 publication 的帧和 WORLD", sample, err)
		}
		if definition.Info() != info {
			t.Fatal("发布改写了附带功能元数据")
		}
	})

	t.Run("legacy_presence_rejected", func(t *testing.T) {
		state := r16New(t, definition)
		beforeDigest := state.digest
		beforePublication := state.publication
		candidate := r16Candidate(t, state, 1, 1)
		calls := 0
		err := candidate.Publish(r16Pose(4), ModelPublishHooks{
			ReadRibbonTick:  func() (uint32, error) { calls++; return 250, nil },
			PublishPRE2Node: func(*ModelNodePublication) error { calls++; return nil },
		})
		if !errors.Is(err, ErrRibbonUnsupported) || calls != 0 {
			t.Fatal("Legacy 原父描述拒绝门被松动或过早回调", err, calls)
		}
		// 私有只读项来自 Publish 前置区及 BeginUpdate 的候选拷贝；不修改被测状态。
		if candidate.calls != 0 || candidate.busy || candidate.ringsOwned || candidate.next.nodeDomainBound || candidate.next.visibilityDomainBound || candidate.next.ribbonVisibilityDomainBound || candidate.next.ribbonScalarDomainBound || candidate.next.ribbonTextureSlotDomainBound || candidate.next.publication != beforePublication || candidate.next.rings[0] != state.rings[0] || state.digest != beforeDigest || state.publication != beforePublication {
			t.Fatal("Legacy 早拒写回旧根或提前绑定／复制／发布")
		}
		if _, _, err = candidate.Freeze(); !errors.Is(err, ErrRibbonUnsupported) {
			t.Fatal("失败 Legacy 候选仍可接纳", err)
		}
		candidate.Abort()
	})
}
