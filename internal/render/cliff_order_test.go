package render

import (
	"encoding/binary"
	"errors"
	"reflect"
	"strings"
	"testing"

	"kaijuengine.com/rendering/gpu_enums"
)

func TestR6CliffNativeDrawOrderMaterialAndSampling(t *testing.T) {
	s := r6Scene(t, r6FixtureOptions{layers: 2, mixed: true, debug: true})
	s.Shade.ShadowEnabled = true
	// 两逻辑对象共享物理像素/采样Ref，仍保源layer和object身份。
	s.Cliffs.Textures[1].Texture = s.Cliffs.Textures[0].Texture
	r, f := r6Open(t, s)
	p := r6Packet(t, r)
	defer p.Lease.Release()
	cf := r.modelFrame.cliff
	if cf.stats.PrimitiveRuns == 0 || cf.stats.NormalRuns == 0 || cf.stats.ShadeRuns == 0 || cf.stats.TextureObjects != 3 {
		t.Fatal("实体/normal/独立receiver或逻辑对象统计缺失", cf.stats)
	}
	ground, entities, groundShade, receiver := 0, 0, 0, 0
	stage := 0
	for _, run := range p.Passes[0].Runs {
		if run.PushBytes == 96 {
			if stage == 0 {
				ground++
			} else {
				if stage > 2 {
					t.Fatal("ground shade插到node receiver之后")
				}
				stage = 2
				groundShade++
			}
			continue
		}
		if run.PushBytes != 32 {
			t.Fatal("崖坡没有独立32B push", run)
		}
		if stage < 2 {
			stage = 1
			entities++
		} else {
			stage = 3
			receiver++
		}
		var words [8]uint32
		for i := range words {
			words[i] = binary.LittleEndian.Uint32(p.Passes[0].Push[int(run.PushOffset)+i*4:])
		}
		if words[0] != 127 || words[1] != 0xffffffff || words[2] != 1 || words[3] != 0 || words[4] != 2 || words[5] != 4 || words[6] > 1 || words[7] != 0 {
			t.Fatal("原descriptor/alphaRef/flags精确word不符", words)
		}
	}
	if ground == 0 || groundShade == 0 || entities != len(cf.entities) || receiver != len(cf.receivers) {
		t.Fatal("ground→实体/线→ground shade→node shade序不完整", ground, entities, groundShade, receiver)
	}
	seen := map[gpu_enums.PrimitiveTopology]bool{}
	for _, pipeline := range f.pipelines {
		if pipeline.PushBytes != 32 {
			continue
		}
		state := pipeline.Pipeline
		seen[state.InputAssembly.Topology] = true
		b := state.ColorBlendAttachments[0]
		if !state.DepthStencil.DepthWriteEnable || state.DepthStencil.DepthCompareOp != gpu_enums.CompareOpLessOrEqual || state.Rasterization.FrontFace != gpu_enums.FrontFaceCounterClockwise || state.Rasterization.CullMode != gpu_enums.CullModeBackBit || b.SrcColorBlendFactor != gpu_enums.BlendFactorSrcAlpha || b.DstColorBlendFactor != gpu_enums.BlendFactorOneMinusSrcAlpha || b.SrcAlphaBlendFactor != b.SrcColorBlendFactor || b.DstAlphaBlendFactor != b.DstColorBlendFactor {
			t.Fatal("blend2错误套用Classic或关深度", state)
		}
	}
	// 原首tri旋转后约(-112,16),(-64,16),(-112,96)。输入VP与正viewport
	// 得D=-180；原S32残项给面积扰动小于.01。反面/反射各变号，不能关cull。
	front := [3][2]float64{{92, 51}, {80, 51}, {92, 66}}
	area := func(p [3][2]float64) float64 {
		return (p[1][0]-p[0][0])*(p[2][1]-p[0][1]) - (p[1][1]-p[0][1])*(p[2][0]-p[0][0])
	}
	back := [3][2]float64{front[0], front[2], front[1]}
	reflected := back
	for i := range reflected {
		reflected[i][0] = 128 - reflected[i][0]
	}
	if area(front) != -180 || area(back) != 180 || area(reflected) != -180 {
		t.Fatal("原索引/一次XZY/输入VP的正反面有向面积不符")
	}
	for _, typ := range []gpu_enums.PrimitiveTopology{gpu_enums.PrimitiveTopologyPointList, gpu_enums.PrimitiveTopologyLineList, gpu_enums.PrimitiveTopologyTriangleList, gpu_enums.PrimitiveTopologyTriangleStrip} {
		if !seen[typ] {
			t.Fatal("原native topology没有实际登记pipeline", typ)
		}
	}
	if cf.stats.ShadeRuns*4 != cf.stats.PrimitiveRuns*3 {
		t.Fatal("receiver应每3 node一次，实体仅2有材质node×2层，不能按材质叠影", cf.stats)
	}
}

func TestR6CliffAtomicFrameScopeAndCache(t *testing.T) {
	s := r6CompileFixture(t, r5Scene(9, true), r6FixtureOptions{size: 9, layers: 2})
	ordinary := testScene(9)
	s.Models, s.Objects = ordinary.Models, ordinary.Objects
	r, _ := r6Open(t, s)
	p := r6Packet(t, r)
	p.Lease.Release()
	old, oldState := r.modelFrame, r.scene.terrain.state
	phase := append([]WaterPhaseState(nil), r.scene.water.lastPhase...)
	models := r.Status().Models
	ready := r.Status().ReadySampleSerial
	nextPhase := WaterFrameInput{CatalogHash: r.scene.water.catalog, Types: append([]WaterPhaseState(nil), phase...)}
	nextPhase.Types[0].UpdateSerial++
	nextPhase.Types[0].Offset[1] = .015625
	input := ModelFrameInput{DocID: s.DocID, SimulationRevision: 1, SampleSerial: r.lastSampleSerial + 1, Times: classicTestTime{error: true, fail: s.Objects[0].ID}, Water: &nextPhase}
	if err := r.PrepareModelFrame(input); err == nil || !strings.Contains(err.Error(), "定向resolver失败") {
		t.Fatal("后段真实resolver失败未精确命中", err)
	}
	if r.modelFrame != old || r.scene.terrain.state != oldState || !reflect.DeepEqual(phase, r.scene.water.lastPhase) || r.Status().Models != models || r.Status().ReadySampleSerial != ready {
		t.Fatal("联合model/cliff/water准备失败发布半新状态")
	}
	view := r5ReferencePerspectiveView()
	if err := r.SetView(view); err != nil {
		t.Fatal(err)
	}
	input.Times = classicTestTime{}
	input.SampleSerial = r.lastSampleSerial + 1
	if err := r.PrepareModelFrame(input); err != nil {
		t.Fatal(err)
	}
	if r.modelFrame.cliff.scope != r5ReferencePerspectiveScope() {
		t.Fatal("离轴非方透视scope不是独立解析六面", r.modelFrame.cliff.scope)
	}
	accepted := r.modelFrame
	cache := r.Status().Models
	acceptedPhase := append([]WaterPhaseState(nil), r.scene.water.lastPhase...)
	acceptedView := r.view
	view.Revision++
	view.Projection = [16]float32{}
	// R109起零投影在SetView冻结普通DOO视锥时即拒，不再进入Prepare的scope门。
	if err := r.SetView(view); !errors.Is(err, ErrInvalidInput) || r.view != acceptedView {
		t.Fatal("坏视图未在SetView原子拒绝", err)
	}
	if r.modelFrame != accepted || r.Status().Models != cache || !reflect.DeepEqual(acceptedPhase, r.scene.water.lastPhase) {
		t.Fatal("坏scope污染旧joint frame/phase/cache")
	}
}
