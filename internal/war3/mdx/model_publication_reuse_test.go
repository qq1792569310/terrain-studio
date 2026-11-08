package mdx

import "testing"

func TestRibbonFreezeReusesVisualBody(t *testing.T) {
	def, _ := r77CompileAttachments(t, r16MixedSource(true), ClassicTextMDL)
	if def.Ribbon == nil || def.PRE2 == nil || !def.Ribbon.Info().FullControllerMode {
		t.Fatal("复合源缺实际RIBB/PRE2或完整控制器")
	}
	initial := r16New(t, def.Ribbon)
	// 以原完整rehash重算摘要；时间、矩阵和身份在下方用夹具的固定输入独立核对。
	checkDigests := func(state *RibbonModelState, pub *ModelPublication) {
		t.Helper()
		full := *pub
		full.info.VisualKey, full.info.Digest = [32]byte{}, [32]byte{}
		full.rehash()
		info := pub.Info()
		if info.VisualKey != full.info.VisualKey || info.Digest != full.info.Digest || info.ClockDigest != state.clockHash() || state.digest != state.hash() {
			t.Fatal("冻结摘要与完整重算不符", info)
		}
	}
	cold, coldPub, err := r16Candidate(t, initial, 1, 0).Freeze()
	if err != nil {
		t.Fatal(err)
	}
	coldInfo := coldPub.Info()
	if coldInfo.RibbonFrameStamp != r16Stamp(1) || coldInfo.LastPoseStamp != (RibbonFrameStamp{}) || coldInfo.PosePublished || coldInfo.VisualKey == ([32]byte{}) || coldPub.NodePose() != nil || coldPub.ClassicInput(255).InstanceWorld != r16Pose(0).InstanceWorld {
		t.Fatal("首次无姿态冻结的帧头或视觉默认值不符", coldInfo)
	}
	checkDigests(cold, coldPub)

	particles := r13System(t)
	key := PRE2ModelKey{"r16", 1, 1}
	r13Construct(t, particles, def.PRE2, key)
	publish := func(before *RibbonModelState, sample uint64, tick uint32, delta, x float32) (*RibbonModelState, *ModelPublication) {
		t.Helper()
		particles = r16PRE2Candidate(t, particles, r16Stamp(sample))
		if err := particles.Step(delta); err != nil {
			t.Fatal(err)
		}
		candidate := r16Candidate(t, before, sample, 1)
		if err := candidate.AdvanceAnimation(ModelAnimationInput{AnimationCurrentMS: &tick}); err != nil {
			t.Fatal(err)
		}
		pose := r16Pose(x)
		pose.NodeDomain, pose.VisibilityDomain = ClassicNodeGameArithmetic, PRE2VisibilityGame
		pose.RibbonVisibilityDomain, pose.RibbonScalarDomain, pose.RibbonTextureSlotDomain = RIBBVisibilityGame, RIBBScalarGame, RIBBTextureSlotGame
		if err := candidate.Publish(pose, ModelPublishHooks{
			ReadRibbonTick:  func() (uint32, error) { return tick, nil },
			PublishPRE2Node: func(node *ModelNodePublication) error { return particles.PublishModelNode(key, node) },
		}); err != nil {
			t.Fatal("复合姿态发布未到冻结", err)
		}
		state, pub, err := candidate.Freeze()
		if err != nil {
			t.Fatal(err)
		}
		checkDigests(state, pub)
		return state, pub
	}
	checkPose := func(pub *ModelPublication, sample, lastPose uint64, frame, visual int32, global uint32, x float32) {
		t.Helper()
		info := pub.Info()
		stamp, last := r16Stamp(sample), r16Stamp(lastPose)
		if info.RibbonFrameStamp != stamp || info.LastPoseStamp != last || info.Key != (RibbonModelKey{"r16", 1, 1}) ||
			info.SourceSHA != def.Ribbon.Info().SourceSHA || info.RibbonDefinitionKey != def.Ribbon.Info().Key ||
			!info.PosePublished || info.Sequence != 0 || info.VisualSequence != 0 || info.FrameMS != frame || info.VisualFrameMS != visual {
			t.Fatal("冻结帧身份、控制帧或实际视觉帧不符", info)
		}
		pose := pub.NodePose()
		poseInfo := pose.Info()
		wantTime := ClassicTime{Sequence: 0, FrameMS: visual}
		wantWorld := ClassicMatrix48{0: 1, 4: 1, 8: 1, 9: x}
		pubWorld, pubErr := pub.NodeWorld(0)
		poseWorld, poseErr := pose.NodeWorld(0)
		frameGlobal, globalErr := pub.GlobalFrame(0)
		if poseInfo.RibbonFrameStamp != stamp || poseInfo.LastPoseStamp != last || poseInfo.Time != wantTime || pub.ClassicInput(255).Time != wantTime ||
			pubErr != nil || poseErr != nil || pubWorld != wantWorld || poseWorld != wantWorld || globalErr != nil || frameGlobal != global {
			t.Fatal("实际视觉时间、矩阵、GLBS或共同节点帧头不符", poseInfo, pubWorld, poseWorld, frameGlobal)
		}
	}

	first, firstPub := publish(cold, 2, 125, .125, 8)
	checkPose(firstPub, 2, 2, 125, 125, 125, 8)
	firstInfo, firstDigest := firstPub.Info(), first.digest
	candidate := r16Candidate(t, first, 3, 0)
	seek, seekGlobal, speed := int32(400), uint32(500), float32(.5)
	if err := candidate.SetPlayback(ModelPlaybackInput{FrameMS: &seek, GlobalElapsedMS: &seekGlobal, Speed: &speed}); err != nil {
		t.Fatal(err)
	}
	now := uint32(325)
	if err := candidate.AdvanceAnimation(ModelAnimationInput{AnimationCurrentMS: &now}); err != nil {
		t.Fatal(err)
	}
	held, heldPub, err := candidate.Freeze()
	if err != nil {
		t.Fatal(err)
	}
	checkDigests(held, heldPub)
	checkPose(heldPub, 3, 2, 500, 125, 125, 8)
	heldInfo, heldDigest := heldPub.Info(), held.digest
	// 环取自RibbonModelState的冻结环根；NodePoseResult的正文由Reframe原样借用。
	if heldPub == firstPub || heldPub.NodePose() == firstPub.NodePose() || heldPub.NodePose().body != firstPub.NodePose().body ||
		held.rings[0] != first.rings[0] || heldInfo.VisualKey != firstInfo.VisualKey || heldInfo.Digest == firstInfo.Digest ||
		heldInfo.ClockDigest == firstInfo.ClockDigest || heldDigest == firstDigest || heldInfo.Speed != .5 || heldInfo.PreviewGlobalElapsedMS != 600 {
		t.Fatal("无姿态冻结未保原视觉正文或未更新当前帧和时钟", heldInfo)
	}

	_, nextPub := publish(held, 4, 525, .2, 12)
	checkPose(nextPub, 4, 4, 600, 600, 700, 12)
	if nextPub.Info().VisualKey == heldInfo.VisualKey || nextPub.Info().Digest == heldInfo.Digest {
		t.Fatal("实际发布未刷新视觉与帧摘要")
	}
	if firstPub.Info() != firstInfo || heldPub.Info() != heldInfo || first.digest != firstDigest || held.digest != heldDigest || coldPub.Info() != coldInfo {
		t.Fatal("后继冻结改写旧发布或状态")
	}
	checkPose(firstPub, 2, 2, 125, 125, 125, 8)
	checkPose(heldPub, 3, 2, 500, 125, 125, 8)
}
