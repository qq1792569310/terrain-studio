package mdx

import (
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"reflect"
	"strings"
	"testing"
	"unsafe"
)

// 源值与expected在首次执行前固定：父T(128,256,0)·S(2,1,1)，祖先T4，槽T(32,0,24)。
const r77Sequences = `Sequences 2 { Anim "Stand" { Interval {0,1000}, } Anim "Attack" { Interval {2000,3000}, } }`

func r77PureAttachmentSource() []byte {
	return []byte(`Version { FormatVersion 800, } ` + r77Sequences + `
GlobalSequences 1 { Duration 1000, }
Helper "ancestor" { ObjectId 0, Translation 1 { DontInterp, 0:{4,0,0}, } }
Attachment "child" { ObjectId 1, Parent 0, Path "Attachments\\Child.mdx", AttachmentID 7,
 Translation 1 { DontInterp, 0:{32,0,24}, }
 Visibility 2 { Linear, 0:1, 1000:0, }
}
Attachment "hook" { ObjectId 2, Parent 0, Path "", AttachmentID 7, }
Attachment "global" { ObjectId 3, Parent 0, Path "Attachments\\Global.mdx", AttachmentID 9,
 Visibility 2 { Linear, GlobalSeqId 0, 0:0, 1000:1, }
}
Attachment "single" { ObjectId 4, Parent 0, Path "", AttachmentID 10,
 Visibility 1 { DontInterp, 0:0.5, }
}
Attachment "empty-track" { ObjectId 5, Parent 0, Path "", AttachmentID 11,
 Visibility 0 { DontInterp, }
}
PivotPoints 6 { {0,0,0},{0,0,0},{0,0,0},{0,0,0},{0,0,0},{0,0,0}, }
`)
}

func r77MixedAttachmentSource() []byte {
	source := string(r37Source(`Translation 1 { DontInterp, 0:{4,0,0}, }`, 1000, true))
	source = strings.Replace(source, "PivotPoints 3 {", "PivotPoints 4 { {0,0,0},", 1)
	return []byte(source + ` Attachment "child" { ObjectId 3, Parent 0, Path "Attachments\\Child.mdx", AttachmentID 7,
 Translation 1 { DontInterp, 0:{32,0,24}, } Visibility 1 { DontInterp, 0:0.5, } }`)
}

func r77CompileAttachments(t testing.TB, source []byte, format ClassicFormat) (GameModelDefinitions, RibbonCompileQuote) {
	t.Helper()
	options := ClassicCompileOptions{Format: format, Target: ClassicKKWEEditorD3D8}
	q, err := QuoteGameNativeKRTX8Compile(source, options, 1<<30)
	if err != nil {
		t.Fatal("合法聚合预扫未到断言", err)
	}
	d, err := CompileGameModelNativeKRTX8(source, options, RibbonCompileBudget{MaxWorkspaceBytes: q.WorkspacePeakUpper, MaxRetainedBytes: q.RetainedUpper, MaxWorkSteps: q.WorkStepsUpper})
	if err != nil {
		t.Fatal("合法聚合源未到断言", err)
	}
	return d, q
}

func r77PrepareAttachments(t testing.TB, d *NodePoseDefinition, sequence, frame int32, sample uint64) *NodePoseResult {
	t.Helper()
	state, err := d.NewState()
	if err != nil {
		t.Fatal(err)
	}
	in := r46Input(frame, false, sample)
	in.Time.Sequence, in.Time.GlobalElapsedMS = sequence, 900
	in.GlobalFrames = []uint32{250}
	in.InstanceWorld = [16]float32{0: 2, 5: 1, 10: 1, 15: 1, 12: 128, 13: 256}
	_, pose, err := d.Prepare(state, in)
	if err != nil {
		t.Fatal("合法纯附件pose未到断言", err)
	}
	return pose
}

func TestR77GameModelCompileAttachmentRoots(t *testing.T) {
	t.Run("pure_parent_and_empty_hooks", func(t *testing.T) {
		d, _ := r77CompileAttachments(t, r77PureAttachmentSource(), ClassicTextMDL)
		if d.Classic != nil || d.PRE2 != nil || d.Ribbon != nil || d.Attachments == nil || d.NodePose != d.Attachments.NodePoseDefinition() {
			t.Fatal("纯父伪造了消费者或丢共同根")
		}
		info := d.Attachments.Info()
		if info.CompilerABI != AttachmentCompilerABI || info.SlotCount != 5 || info.SequenceCount != 2 || info.CompiledSequenceCount != 2 || info.DefaultSequence != 0 || info.GlobalSequenceCount != 1 || info.CompiledGlobalSequenceCount != 1 || !info.Dependencies.Attachments || d.NodePose.Info().SampleNodeCount != 6 {
			t.Fatal("纯父metadata或祖先需求缺失", info, d.NodePose.Info())
		}
		slots := d.Attachments.Slots()
		if slots[0].Ordinal != 0 || slots[0].NodeIndex != 1 || slots[1].Path != "" || slots[1].NodeIndex != 2 || slots[0].AttachmentID != slots[1].AttachmentID {
			t.Fatal("槽序／挂点被ID或Path折叠", slots)
		}
		hook := []byte(`Version { FormatVersion 800, } Attachment "hook" { ObjectId 0, Path "", AttachmentID 0, } PivotPoints 1 { {0,0,0}, }`)
		only, _ := r77CompileAttachments(t, hook, ClassicTextMDL)
		if only.Attachments.Info().SlotCount != 1 || only.Attachments.Info().DefaultSequence != -1 || only.NodePose.Info().SampleNodeCount != 1 {
			t.Fatal("纯空挂点被当作无模型")
		}
	})
	t.Run("four_consumers_share_actual_root", func(t *testing.T) {
		source := r77MixedAttachmentSource()
		d, q := r77CompileAttachments(t, source, ClassicTextMDL)
		if d.Classic == nil || d.PRE2 == nil || d.Ribbon == nil || d.Attachments == nil {
			t.Fatal("混合消费者未完整编译")
		}
		for _, root := range []*NodePoseDefinition{d.Classic.NodePoseDefinition(), d.PRE2.NodePoseDefinition(), d.Ribbon.NodePoseDefinition(), d.Attachments.NodePoseDefinition()} {
			if root != d.NodePose || root.Info().SampleNodeCount != 4 || !root.needed[d.Attachments.Slots()[0].NodeIndex] {
				t.Fatal("只同key而未借同一实际根")
			}
		}
		options := ClassicCompileOptions{ClassicTextMDL, ClassicKKWEEditorD3D8}
		standalone, err := CompilePRE2GameNativeKRTX8(source, options)
		if err != nil || standalone.NodePoseDefinition().Info().Key != d.NodePose.Info().Key || !reflect.DeepEqual(standalone.nodePose.needed, d.NodePose.needed) {
			t.Fatal("原Game单消费者根缺ATCH", err)
		}
		retained := d.Classic.Info().RetainedBytes + d.PRE2.Info().RetainedBytes + d.Ribbon.Info().RetainedBytes + d.Attachments.Info().RetainedBytes
		if retained > q.RetainedUpper {
			t.Fatal("四inclusive定义超过事前编译报价", retained, q.RetainedUpper)
		}
	})
	t.Run("ordinary_without_slots_and_dnc_keep_keys", func(t *testing.T) {
		source := r16MixedSource(true)
		d, _ := r77CompileAttachments(t, source, ClassicTextMDL)
		h := sha256.New()
		h.Write([]byte("classic-game-node-hint-bone-help-three-left-v3"))
		sha := sha256.Sum256(source)
		h.Write(sha[:])
		var bits [8]byte
		binary.LittleEndian.PutUint32(bits[:4], uint32(ClassicTextMDL))
		binary.LittleEndian.PutUint32(bits[4:], uint32(ClassicKKWEEditorD3D8))
		h.Write(bits[:])
		var expected ClassicDefinitionKey
		copy(expected[:], h.Sum(nil))
		if d.Attachments != nil || d.NodePose.Info().Key != expected {
			t.Fatal("无ATCH普通源改变原key")
		}
		model, err := ParseMDLSource([]byte(r73DNCSource))
		if err != nil {
			t.Fatal(err)
		}
		dncSource := ClassicDefinitionKey(sha256.Sum256([]byte(r73DNCSource)))
		dnc, err := CompileDNCGame(model, dncSource, ClassicCompileOptions{ClassicTextMDL, ClassicKKWEEditorD3D8}, DNCCompileConfig{ScaledAnimTime: 2, DayHours: 24})
		if err != nil {
			t.Fatal(err)
		}
		h.Reset()
		h.Write([]byte("classic-game-node-hint-bone-help-three-left-v3dnc-game-lite-roots-v1"))
		var root [4]byte
		binary.LittleEndian.PutUint32(root[:], 1)
		h.Write(root[:])
		h.Write(dncSource[:])
		h.Write(bits[:])
		copy(expected[:], h.Sum(nil))
		if dnc.nodes.Info().Key != expected || dnc.nodes.Info().SampleNodeCount != 2 {
			t.Fatal("DNC根或身份被附件策略改变")
		}
	})
}

func TestR77AttachmentSampleFromAcceptedPose(t *testing.T) {
	t.Run("pure_parent_world_local_global_and_defaults", func(t *testing.T) {
		d, _ := r77CompileAttachments(t, r77PureAttachmentSource(), ClassicTextMDL)
		pose := r77PrepareAttachments(t, d.NodePose, 0, 250, 1)
		old, err := d.Attachments.Sample(pose)
		if err != nil || len(old) != 5 {
			t.Fatal("真实纯父采样未到断言", err)
		}
		for i, expected := range []float32{.75, 1, .25, .5, 1} {
			if old[i].Ordinal != uint32(i) || old[i].Visibility != expected {
				t.Fatal("local／实际GLBS／缺轨默认不符", i, old[i])
			}
		}
		if old[0].World[0] != 2 || old[0].World[9] != 200 || old[0].World[10] != 256 || old[0].World[11] != 24 {
			t.Fatal("父world／祖先未只应用一次", old[0].World)
		}
		later, err := d.Attachments.Sample(r77PrepareAttachments(t, d.NodePose, 0, 500, 2))
		if err != nil || later[0].Visibility != .5 || old[0].Visibility != .75 || &old[0] == &later[0] {
			t.Fatal("新采样覆盖旧flight正文", err)
		}
		empty, err := d.Attachments.Sample(r77PrepareAttachments(t, d.NodePose, 1, 2500, 3))
		if err != nil || empty[0].Visibility != 1 || empty[3].Visibility != 1 || empty[2].Visibility != .25 {
			t.Fatal("空local窗口或独立global错误", err, empty)
		}
		noSeqSource := []byte(strings.Replace(string(r77PureAttachmentSource()), r77Sequences, "", 1))
		noSeq, _ := r77CompileAttachments(t, noSeqSource, ClassicTextMDL)
		values, err := noSeq.Attachments.Sample(r77PrepareAttachments(t, noSeq.NodePose, -1, 0, 1))
		if err != nil {
			t.Fatal(err)
		}
		for _, v := range values {
			if v.Visibility != 1 {
				t.Fatal("compiled0未返回V3默认1", v)
			}
		}
		foreignSource := []byte(strings.Replace(string(r77PureAttachmentSource()), "Child.mdx", "Other.mdx", 1))
		foreign, _ := r77CompileAttachments(t, foreignSource, ClassicTextMDL)
		if _, err = d.Attachments.Sample(r77PrepareAttachments(t, foreign.NodePose, 0, 250, 1)); err == nil {
			t.Fatal("外源已发布pose被接纳")
		}
		legacy := r46Input(250, false, 1)
		legacy.NodeDomain = ClassicNodeLegacy
		state, _ := d.NodePose.NewState()
		if _, _, err = d.NodePose.Prepare(state, legacy); err == nil {
			t.Fatal("Legacy域伪成Game共同pose")
		}
		if _, err = d.Attachments.Sample(nil); err == nil {
			t.Fatal("未发布pose被接纳")
		}
	})
	t.Run("real_ribbon_publication_shared_with_pre2_geos_and_attachment", func(t *testing.T) {
		d, _ := r77CompileAttachments(t, r77MixedAttachmentSource(), ClassicTextMDL)
		controller := r16Candidate(t, r16New(t, d.Ribbon), 1, 1)
		frame := int32(250)
		if err := controller.SetPlayback(ModelPlaybackInput{FrameMS: &frame}); err != nil {
			t.Fatal(err)
		}
		particles := r13System(t)
		key := PRE2ModelKey{"r16", 1, 1}
		r13Construct(t, particles, d.PRE2, key)
		particles = r16PRE2Candidate(t, particles, r16Stamp(1))
		input := r16Pose(128)
		input.NodeDomain = ClassicNodeGameArithmetic
		input.InstanceWorld[0], input.InstanceWorld[13] = 2, 256
		publishedNodes := 0
		if err := controller.Publish(input, ModelPublishHooks{ReadRibbonTick: func() (uint32, error) { return 1, nil }, PublishPRE2Node: func(node *ModelNodePublication) error {
			publishedNodes++
			return particles.PublishModelNode(key, node)
		}}); err != nil {
			t.Fatal("真实混合出版未到断言", err)
		}
		state, publication, err := controller.Freeze()
		if err != nil {
			t.Fatal(err)
		}
		pose := publication.NodePose()
		before := ribbonCopy(state.nodeHints.type3)
		if pose == nil || publishedNodes != 1 || publication.ClassicInput(255).NodePose != pose {
			t.Fatal("混合下游没有共借唯一出版")
		}
		if _, err = d.PRE2.sampleNodes(PRE2PublishInput{NodeDomain: ClassicNodeGameArithmetic, Time: pose.info.Time, ModelWorld: pose.info.InstanceWorld, Camera: pose.info.Camera, NodePose: pose}); err != nil {
			t.Fatal("PRE2未消费共同pose", err)
		}
		geometry, err := d.Classic.NewSampler().Sample(r46ClassicInput(t, d.Classic, pose))
		if err != nil || geometry.Groups[0][9] != 136 {
			t.Fatal("GEOS未消费父world及实际Bone", err, geometry.Groups)
		}
		values, err := d.Attachments.Sample(pose)
		if err != nil || values[0].World[9] != 200 || values[0].World[10] != 256 || values[0].Visibility != .5 || !reflect.DeepEqual(before, state.nodeHints.type3) {
			t.Fatal("ATCH未借同矩阵或重复推进history", err, values)
		}
	})
}

func TestR77AttachmentOwnershipAndCompatibility(t *testing.T) {
	t.Run("owned_metadata_and_sample_quote", func(t *testing.T) {
		source := r77PureAttachmentSource()
		d, q := r77CompileAttachments(t, source, ClassicTextMDL)
		definition := d.Attachments
		key := definition.Info().Key
		slots, seqs, globals := definition.Slots(), definition.Sequences(), definition.GlobalSequences()
		slots[0].Path, slots[0].NodeIndex, seqs[0].Name, globals[0] = "changed", 99, "changed", 1
		clear(source)
		if definition.Info().Key != key || definition.Slots()[0].NodeIndex != 1 || definition.Slots()[0].Path == "changed" || definition.Sequences()[0].Name != "Stand" || definition.GlobalSequences()[0] != 1000 || definition.Info().RetainedBytes > q.RetainedUpper {
			t.Fatal("源或getter副本污染不可变定义")
		}
		pose := r77PrepareAttachments(t, d.NodePose, 0, 250, 1)
		resultBytes, workspaceBytes, workSteps, err := definition.SampleQuote()
		if err != nil || resultBytes == 0 || workspaceBytes == 0 || workSteps < uint64(definition.Info().SlotCount) {
			t.Fatal("Sample未给可预付报价", err)
		}
		var values []AttachmentSample
		var sampleErr error
		allocs := testing.AllocsPerRun(3, func() { values, sampleErr = definition.Sample(pose) })
		if sampleErr != nil || allocs != 1 || uint64(cap(values))*uint64(unsafe.Sizeof(AttachmentSample{})) > resultBytes {
			t.Fatal("采样增加未报价堆正文或临时分配", sampleErr, allocs, resultBytes)
		}
	})
	t.Run("native_wire_and_legacy_gate", func(t *testing.T) {
		wire := r45WireFind(t, r45WireInput(t), "gpu_mode2")
		d, _ := r77CompileAttachments(t, wire.SourceBase64, wire.Format)
		old, _ := r45Compile(t, wire, true)
		if d.Ribbon == nil || d.Ribbon.Info().Key != old.Info().Key || !reflect.DeepEqual(d.Ribbon.emitters[0].tracks[3], old.emitters[0].tracks[3]) {
			t.Fatal("聚合改变原生KRTX8消费者")
		}
		compiled, err := CompileMDL(r77MixedAttachmentSource())
		if err != nil {
			t.Fatal(err)
		}
		binarySource := append([]byte(nil), compiled.Binary...)
		binary.LittleEndian.PutUint32(binarySource[12:16], 700)
		game, _ := r77CompileAttachments(t, binarySource, ClassicBinaryMDX)
		if game.Attachments.Info().SourceVersion != 700 {
			t.Fatal("Game实际源版本丢失")
		}
		options := ClassicCompileOptions{ClassicBinaryMDX, ClassicKKWEEditorD3D8}
		if _, err = CompileClassic(binarySource, options); err == nil {
			t.Fatal("聚合拆核放宽了Legacy800门")
		}
		missingVersion := append([]byte("MDLX"), binarySource[16:]...)
		if _, err = CompileGameModelNativeKRTX8(missingVersion, options, RibbonCompileBudget{1 << 30, 1 << 30, 1 << 30}); err == nil {
			t.Fatal("聚合丢掉Game真实VERS门")
		}
	})
	t.Run("malformed_attachment_is_not_absence", func(t *testing.T) {
		bad := []byte(strings.Replace(string(r77PureAttachmentSource()), "GlobalSeqId 0", "GlobalSeqId 9", 1))
		options := ClassicCompileOptions{ClassicTextMDL, ClassicKKWEEditorD3D8}
		if _, err := CompileGameModelNativeKRTX8(bad, options, RibbonCompileBudget{1 << 30, 1 << 30, 1 << 30}); err == nil || errors.Is(err, ErrNoGeometry) {
			t.Fatal("坏ATCH被降格为无消费者", err)
		}
		bare := []byte(`Version { FormatVersion 800, }`)
		if _, err := CompileGameModelNativeKRTX8(bare, options, RibbonCompileBudget{1 << 30, 1 << 30, 1 << 30}); !errors.Is(err, ErrNoGeometry) {
			t.Fatal("真正无消费者未保ErrNoGeometry", err)
		}
	})
}
