package render

import (
	"encoding/binary"
	"math"
	"testing"
	"unsafe"

	"kaijuengine.com/engine"
	"kaijuengine.com/rendering"
)

func r83CliffRun(t *testing.T, r *Renderer, lights []LocalLight) rendering.SceneFramePacket {
	t.Helper()
	input := ModelFrameInput{DocID: r.scene.docID, SimulationRevision: r.modelState.SimulationRevision, SampleSerial: r.lastSampleSerial + 1, Times: classicTestTime{}, LocalLights: lights}
	if r.scene.water != nil {
		phase := WaterFrameInput{CatalogHash: r.scene.water.catalog, Types: append([]WaterPhaseState(nil), r.scene.water.lastPhase...)}
		input.Water = &phase
	}
	if err := r.PrepareModelFrame(input); err != nil {
		t.Fatal(err)
	}
	p, err := r.CaptureSceneFrame(engine.RenderFrame{Width: int32(r.view.Width), Height: int32(r.view.Height)})
	if err != nil || len(p) != 1 {
		t.Fatal("局部灯崖坡帧未冻结", err)
	}
	return p[0]
}

// R83真实GPU看图：火把立在ramp／崖格上时光池在崖格边硬切。崖坡改为随所在chunk取同组局部灯；
// R89d起上限同地表8盏，灯序移到灯表尾部的chunk行，push只带行号与灯数。
func TestR83CliffLocalLightChunkSlots(t *testing.T) {
	if unsafe.Sizeof(cliffDraw{}) != 96 {
		t.Fatal("chunk序应占cliffDraw原尾部填充，不改预算口径", unsafe.Sizeof(cliffDraw{}))
	}
	s := r6Scene(t, r6FixtureOptions{layers: 2, mixed: true, debug: true})
	s.Shade.ShadowEnabled = true
	r, f := r6Open(t, s)
	first := r83CliffRun(t, r, nil)
	first.Lease.Release()
	cf := r.modelFrame.cliff
	if len(cf.entities) == 0 || len(cf.receivers) == 0 {
		t.Fatal("夹具没有崖坡实体与receiver")
	}
	box := r.scene.chunks[cf.entities[0].chunk].box
	at := [3]float32{(box.min[0] + box.max[0]) / 2, box.max[1] + 50, (box.min[2] + box.max[2]) / 2}
	// 五盏同位同强度：同键保采样序0..4；地表8槽取5盏，崖坡同取5盏（R89d前只放前4盏）。
	var lights []LocalLight
	for range 5 {
		lights = append(lights, LocalLight{Point: true, Vector: at, Diffuse: [3]float32{1, 1, 1}, Intensity: 10})
	}
	p := r83CliffRun(t, r, lights)
	defer p.Lease.Release()
	cliffs := map[rendering.SceneResourceRef]bool{}
	for _, ref := range r.target.cliffPipelines {
		cliffs[ref] = true
	}
	word := func(push []byte, i int) uint32 { return binary.LittleEndian.Uint32(push[i*4:]) }
	cliffRuns, terrain := 0, 0
	for _, run := range p.Passes[0].Runs {
		push := p.Passes[0].Push[run.PushOffset:]
		switch {
		case cliffs[run.Pipeline]:
			cliffRuns++
			if run.PushBytes != 32 || word(push, 3)>>16 != 5 || word(push, 7) != 0 || r89dLightRow(t, r, p, word(push, 3)) != [8]uint16{0, 1, 2, 3, 4} {
				t.Fatal("崖坡push未指向同chunk的5盏灯序行", word(push, 3), word(push, 7))
			}
		case run.Pipeline == r.target.pipelines[pipelineKey{terrain: true, blend: BlendOpaque}]:
			terrain++
			if word(push, 4) != 5 {
				t.Fatal("地表chunk灯数不是5", word(push, 4))
			}
		}
	}
	if cliffRuns != len(cf.entities)+len(cf.receivers) || terrain == 0 {
		t.Fatal("实体／receiver崖坡run或地表run未全部到达断言", cliffRuns, len(cf.entities), len(cf.receivers), terrain)
	}
	layout, bound := false, false
	for _, pipeline := range f.pipelines {
		if pipeline.PushBytes != 32 {
			continue
		}
		for _, b := range pipeline.Bindings {
			layout = layout || b.Binding == 7 && b.Type == rendering.SceneDescriptorStorageBuffer && b.Stages == rendering.SceneStageVertex
		}
	}
	for _, desc := range f.bindings {
		if cliffs[desc.Pipeline] {
			for _, b := range desc.Buffers {
				bound = bound || b.Binding == 7 && b.Range == r.localLightBinding()
			}
		}
	}
	if !layout || !bound {
		t.Fatal("崖坡管线或绑定缺binding7局部灯表", layout, bound)
	}
}

// R83真实GPU看图：火把立在建筑旁时ubersplat在光池中成暗洞。贴地图取中心cell所在chunk的同组局部灯。
func TestR83GroundImageLocalLightChunkSlots(t *testing.T) {
	input, _ := r78GroundScene(t)
	r, _ := r78Renderer(t, input)
	t.Cleanup(func() { _ = r.Close() })
	torch := LocalLight{Point: true, Vector: [3]float32{0, 50, 0}, Diffuse: [3]float32{1, 1, 1}, Intensity: 10}
	word := func(p rendering.SceneFramePacket, run rendering.SceneDrawRun, i int) uint32 {
		return binary.LittleEndian.Uint32(p.Passes[0].Push[int(run.PushOffset)+i*4:])
	}
	for _, lights := range [][]LocalLight{nil, {torch}} {
		p := r80Run(t, r, ModelFrameInput{LocalLights: lights})
		images := 0
		for _, run := range p.Passes[0].Runs {
			if run.Pipeline != r.target.groundImagePipelines[0] && run.Pipeline != r.target.groundImagePipelines[1] {
				continue
			}
			images++
			// 无灯保原单位阵；有灯[0]为灯序、[4]为数量，与同chunk地表push同口径。
			want := [2]uint32{math.Float32bits(1), 0}
			if lights != nil {
				want = [2]uint32{0, 1}
			}
			if word(p, run, 0) != want[0] || word(p, run, 4) != want[1] {
				t.Fatal("贴地图push未带所在chunk局部灯", lights != nil, word(p, run, 0), word(p, run, 4))
			}
		}
		p.Lease.Release()
		if images != 2 {
			t.Fatal("影子与splat未全部到达断言", images)
		}
	}
}
