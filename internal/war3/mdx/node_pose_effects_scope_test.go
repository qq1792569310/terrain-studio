package mdx

import (
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func TestNodePoseEffectsOnlyScopeAndConsumers(t *testing.T) {
	t.Run("动态闭包与真实读者", func(t *testing.T) {
		// 0和3只供网格，1是五类效果的共同祖先，8是声音事件。
		pre2, _, _ := strings.Cut(string(r13PRE2Source(1, "", "Translation 1 { DontInterp, 0:{4,0,0}, }", []int{1})), "PivotPoints")
		source := strings.Replace(pre2, "ObjectId 0,", "ObjectId 4,", 1) + `
Materials 1 { Material { Layer { FilterMode None, static TextureID 0, static Alpha 1, } } }
Bone "mesh" { ObjectId 0, Parent 3, GeosetId Multiple, GeosetAnimId None,
 Translation 3 { Linear, 0:{0,0,0}, 500:{0,0,10}, 1000:{0,0,20}, } }
Helper "shared" { ObjectId 1, Translation 3 { Linear, GlobalSeqId 0, 0:{0,0,0}, 500:{10,0,0}, 1000:{20,0,0}, } }
EventObject "SPLTBLD1" { ObjectId 2, Parent 1, EventTrack 1 { 750, } }
Helper "mesh-parent" { ObjectId 3, Parent 1, Translation 3 { Linear, 0:{0,0,0}, 500:{0,10,0}, 1000:{0,20,0}, } }
Attachment "hook" { ObjectId 5, Parent 1, Path "", AttachmentID 0, }
ParticleEmitter "legacy" { ObjectId 6, Parent 1, EmitterUsesMDL,
 EmissionRate 2 { Linear, GlobalSeqId 0, 0:10, 1000:30, }
 static Gravity 360, static Longitude 2, static Latitude 0.5,
 Particle { static LifeSpan 1.5, static InitVelocity 120, Path "SharedModels/Feather1.MDL", } }
Light "torch" { ObjectId 7, Parent 1, Omnidirectional, static AttenuationStart 80, static AttenuationEnd 200,
 static Color {1,1,1}, static Intensity 1, static AmbColor {1,1,1}, static AmbIntensity 0, }
EventObject "SNDXFOOT" { ObjectId 8, Parent 1, EventTrack 1 { 750, } }
PivotPoints 9 { {0,0,0},{0,0,0},{2,0,0},{0,0,0},{0,4,0},{0,0,5},{0,0,6},{0,0,7},{0,0,0}, }
` + r80Geoset
		def := r80Compile(t, source)
		d := def.NodePose
		if d.StaticBody() || def.Classic == nil || def.PRE2 == nil || def.Attachments == nil || def.PREM == nil || def.Lights == nil || def.Events == nil {
			t.Fatal("联合夹具缺动态姿态或实际消费者")
		}
		cold, err := d.NewState()
		if err != nil {
			t.Fatal(err)
		}
		fullIn := r46Input(750, true, 1)
		fullIn.Time.GlobalElapsedMS = 1750
		fullIn.InstanceWorld[12] = 100
		fullIn.Camera = r49Camera()
		fullState, full := r86axPrepareNode(t, d, cold, fullIn)
		scopedIn := fullIn
		scopedIn.EffectsOnly = true
		var batch NodePoseSampleBatch
		partialState, partial, err := batch.Prepare(d, cold, scopedIn)
		if err != nil {
			t.Fatal(err)
		}
		batchedState, batchedFull, err := batch.Prepare(d, cold, fullIn)
		if err != nil || batchedFull.Info() != full.Info() || !slices.Equal(batchedState.type0, fullState.type0) || !slices.Equal(batchedState.type3, fullState.type3) {
			t.Fatal("同批两种范围的样本或历史混用", err)
		}
		info, fullInfo := partial.Info(), full.Info()
		gotHead, wantHead := info, fullInfo
		gotHead.BodyKey, wantHead.BodyKey = [32]byte{}, [32]byte{}
		wantHead.EffectsOnly = true
		if !partial.EffectsOnly() || full.EffectsOnly() || gotHead != wantHead || info.BodyKey == fullInfo.BodyKey || fullInfo.BodyKey != r115NodePoseOldWordKey(full) {
			t.Fatal("紧凑范围或实际姿态头不符", info)
		}
		// 矩阵容量和hint取自node_pose.go的正文与node_hint.go的三left银行。
		covered := []uint32{1, 2, 4, 5, 6, 7}
		if len(partial.body.stacks) != len(covered) || cap(partial.body.stacks) != len(covered) || len(partial.body.worlds) != len(covered) || cap(partial.body.worlds) != len(covered) {
			t.Fatal("效果正文未按实际集合分配")
		}
		for _, node := range covered {
			world, worldErr := partial.NodeWorld(node)
			stack, stackErr := partial.NodeStack(node)
			wantWorld, wantWorldErr := full.NodeWorld(node)
			wantStack, wantStackErr := full.NodeStack(node)
			if err := errors.Join(worldErr, stackErr, wantWorldErr, wantStackErr); err != nil || world != wantWorld || stack != wantStack {
				t.Fatal("紧凑世界矩阵或栈不等于完整参照", node, err)
			}
		}
		for _, node := range []uint32{0, 3, 8, 9} {
			_, worldErr := partial.NodeWorld(node)
			_, stackErr := partial.NodeStack(node)
			if worldErr == nil || stackErr == nil {
				t.Fatal("未覆盖节点通过矩阵读面", node)
			}
		}
		shared, mesh := d.bindings[1].ordinal, d.bindings[3].ordinal
		if partialState.type0[shared].left[0] != 1 || partialState.type0[mesh] != cold.type0[mesh] ||
			!slices.Equal(partialState.type3, cold.type3) || fullState.type0[mesh].left[0] != 1 || fullState.type3[0].left[0] != 1 {
			t.Fatal("实际效果hint未推进，或未覆盖网格hint发生变化")
		}
		if frame, err := partial.GlobalFrame(0); err != nil || frame != 750 {
			t.Fatal("紧凑姿态GLBS实际帧不符", frame, err)
		}

		type effectSamples struct {
			pre2 PRE2EmitterSnapshot
			atch []AttachmentSample
			prem []PREMSample
			lite []LocalLightSample
			evts [3]float32
		}
		readEffects := func(pose *NodePoseResult) effectSamples {
			t.Helper()
			system := r13System(t)
			key := PRE2ModelKey{"doc", 1, 1}
			r13Construct(t, system, def.PRE2, key)
			input := PRE2PublishInput{NodeDomain: fullIn.NodeDomain, VisibilityDomain: PRE2VisibilityGame, Time: fullIn.Time, ModelWorld: fullIn.InstanceWorld, Camera: fullIn.Camera, NodePose: pose}
			if err := system.PublishParamsUniformDelta(key, input, 0); err != nil {
				t.Fatal("真实PRE2发布失败", err)
			}
			_, pre2 := r55MotionSnapshot(t, system)
			atch, atchErr := def.Attachments.Sample(pose)
			prem, premErr := def.PREM.Sample(pose)
			lite, liteErr := def.Lights.Sample(pose)
			evts, evtsErr := def.Events.Position(pose, 0)
			if err := errors.Join(atchErr, premErr, liteErr, evtsErr); err != nil || len(atch) != 1 || len(prem) != 1 || len(lite) != 1 {
				t.Fatal("真实效果采样缺项", err)
			}
			return effectSamples{pre2: pre2, atch: atch, prem: prem, lite: lite, evts: evts}
		}
		if got, want := readEffects(partial), readEffects(full); !reflect.DeepEqual(got, want) {
			t.Fatal("实际效果采样与完整姿态参照不同", got, want)
		}
		if _, err := def.Classic.NewSampler().Sample(r46ClassicInput(t, def.Classic, partial)); err == nil {
			t.Fatal("Classic接纳了部分姿态")
		}
		if _, _, err := d.Prepare(cold, NodePosePrepareInput{EffectsOnly: true, NodeDomain: ClassicNodeGameArithmetic}); !errors.Is(err, ErrClassicUnsupported) {
			t.Fatal("非普通输入接纳了效果范围", err)
		}

		reframed, err := partial.Reframe(r16Stamp(2))
		if err != nil || !reframed.EffectsOnly() || reframed.body != partial.body || reframed.Info().RibbonFrameStamp != r16Stamp(2) || reframed.Info().Time != info.Time || reframed.Info().LastPoseStamp != info.LastPoseStamp {
			t.Fatal("重封丢失效果范围、正文或实际采样时间", err)
		}
		oldWorlds, oldHints := slices.Clone(partial.body.worlds), slices.Clone(partialState.type0)
		nextIn := fullIn
		nextIn.Stamp, nextIn.Time.FrameMS, nextIn.Time.GlobalElapsedMS = r16Stamp(2), 900, 1950
		nextIn.GlobalFrames, nextIn.Previous = []uint32{250}, partial
		_, expanded := r86axPrepareNode(t, d, partialState, nextIn)
		nextIn.Previous = nil
		_, fresh := r86axPrepareNode(t, d, cold, nextIn)
		expandedWorld, err := expanded.NodeWorld(0)
		oldMesh, oldMeshErr := full.NodeWorld(0)
		if err != nil || oldMeshErr != nil || expandedWorld == oldMesh || expanded.Info() != fresh.Info() || expanded.EffectsOnly() {
			t.Fatal("扩大范围未按当前真实输入补全网格", err, oldMeshErr)
		}
		if frame, err := expanded.GlobalFrame(0); err != nil || frame != 250 {
			t.Fatal("扩大范围没有保留显式GLBS帧", frame, err)
		}
		if partial.Info() != info || !slices.Equal(partial.body.worlds, oldWorlds) || !slices.Equal(partialState.type0, oldHints) || cold.type0[shared] != (nodeHint{}) || cold.type3[0] != (nodeHint{}) {
			t.Fatal("扩大范围写穿旧结果或历史")
		}
	})

	t.Run("等长静态范围", func(t *testing.T) {
		head, _, _ := strings.Cut(r80Head, "Helper")
		source := head + `
Attachment "hook" { ObjectId 1, Parent 0, Path "", AttachmentID 0, }
PivotPoints 2 { {0,0,0},{0,0,1}, }
` + r80Geoset
		def := r80Compile(t, source)
		d := def.NodePose
		cold, err := d.NewState()
		if err != nil || !d.StaticBody() {
			t.Fatal("合法静态定义不可用", err)
		}
		in := r46Input(0, false, 1)
		in.EffectsOnly = true
		_, partial := r86axPrepareNode(t, d, cold, in)
		in.Stamp, in.Time.FrameMS, in.Previous = r16Stamp(2), 50, partial
		_, continued := r86axPrepareNode(t, d, cold, in)
		reused, err := partial.ReuseStatic(in.Stamp, in.Time, in.Camera)
		if err != nil || reused.body != partial.body || continued.body != partial.body || !reused.EffectsOnly() || reused.Info().Time != in.Time {
			t.Fatal("同范围静态结果未沿原正文复用", err)
		}
		in.EffectsOnly = false
		_, full := r86axPrepareNode(t, d, cold, in)
		if full.body == partial.body || !slices.Equal(full.body.stacks, partial.body.stacks) || !slices.Equal(full.body.worlds, partial.body.worlds) || full.Info().BodyKey == partial.Info().BodyKey {
			t.Fatal("等长的两种范围混用了正文或摘要")
		}
		if _, err := def.Classic.NewSampler().Sample(r46ClassicInput(t, def.Classic, full)); err != nil {
			t.Fatal("完整静态参照未通过Classic", err)
		}
		if _, err := def.Classic.PrepareSampleKey(r46ClassicInput(t, def.Classic, continued)); err == nil {
			t.Fatal("Classic凭矩阵等长接纳了效果范围")
		}
	})

	t.Run("空效果范围", func(t *testing.T) {
		d := r80Compile(t, r80Head+"PivotPoints 2 { {0,0,0}, {0,0,0}, }"+r80Geoset).NodePose
		cold, err := d.NewState()
		if err != nil {
			t.Fatal(err)
		}
		in := r46Input(50, false, 1)
		in.EffectsOnly = true
		next, pose := r86axPrepareNode(t, d, cold, in)
		if !pose.Info().EffectsOnly || cap(pose.body.stacks) != 0 || cap(pose.body.worlds) != 0 || next != cold {
			t.Fatal("空集合未发布零矩阵范围或推进了历史")
		}
		if _, err := pose.NodeWorld(0); err == nil {
			t.Fatal("空效果范围泄露网格节点")
		}
	})
}
