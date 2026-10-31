package render

import (
	"encoding/binary"
	"math"
	"testing"

	"kaijuengine.com/engine"
	"kaijuengine.com/rendering"
)

// expected事前固定：方向族优先；点光键=I/(d²·0.0005+1)+aI；同键保采样序。
func TestR80LocalLightSelectionRule(t *testing.T) {
	f := &localLightFrame{lights: []LocalLight{
		{Point: true, Vector: [3]float32{2000, 0, 0}, Intensity: 10},
		{Point: true, Vector: [3]float32{10, 0, 0}, Intensity: 4},
		{Vector: [3]float32{0, -1, 0}, Intensity: .5},
		{Point: true, Vector: [3]float32{-10, 0, 0}, Intensity: 4},
	}}
	s := f.choose([3]float32{}, 3)
	// 方向灯2先占；两盏近点光同键按序1、3；远点光被截。
	if s.count != 3 || s.packed[0] != 2|1<<16 || s.packed[1] != 3 {
		t.Fatal("8槽选择不按原方向优先／强度键／稳定序", s)
	}
	if one := f.choose([3]float32{1990, 0, 0}, 2); one.count != 2 || one.packed[0] != 2|0<<16 {
		t.Fatal("接收点靠近远灯时未按衰减键改选", one)
	}
	if none := f.choose([3]float32{}, 0); none.count != 0 {
		t.Fatal("DNC占满8槽后仍分配局部灯", none)
	}
}

func r80Run(t *testing.T, r *Renderer, input ModelFrameInput) rendering.SceneFramePacket {
	t.Helper()
	input.DocID, input.SimulationRevision, input.SampleSerial, input.Times = r.scene.docID, r.modelState.SimulationRevision, r.lastSampleSerial+1, classicTestTime{}
	if err := r.PrepareModelFrame(input); err != nil {
		t.Fatal("合法局部灯输入未到Prepare", err)
	}
	p, err := r.CaptureSceneFrame(engine.RenderFrame{Width: int32(r.view.Width), Height: int32(r.view.Height)})
	if err != nil || len(p) != 1 {
		t.Fatal("合法局部灯帧未冻结", err)
	}
	return p[0]
}

func TestR80LocalLightPacketModelAndTerrain(t *testing.T) {
	r, f := testRenderer(t, 9)
	torch := LocalLight{Point: true, Vector: [3]float32{0, 50, 0}, Diffuse: [3]float32{10, 5, 0}, Intensity: 10}
	p := r80Run(t, r, ModelFrameInput{LocalLights: []LocalLight{torch}})
	defer p.Lease.Release()
	if !r.localLights.Valid() {
		t.Fatal("局部灯表未登记")
	}
	var upload *rendering.SceneUpload
	for i := range p.Uploads {
		if p.Uploads[i].Target.Resource == r.localLights {
			upload = &p.Uploads[i]
		}
	}
	if upload == nil || len(upload.Source) != localLightRecordBytes || upload.Target.Bytes != localLightRecordBytes {
		t.Fatal("本帧灯表未按实际前缀上传")
	}
	word := func(b []byte, i int) uint32 { return binary.LittleEndian.Uint32(b[i*4:]) }
	for i, want := range []float32{0, 50, 0, 1, 10, 5, 0} {
		if math.Float32frombits(word(upload.Source, i)) != want {
			t.Fatal("灯表48B正文与XZY位置/点光标志/diffuse不符", i)
		}
	}
	barrier := false
	for _, b := range p.Passes[0].Barriers {
		barrier = barrier || b.Resource == r.localLights
	}
	if !barrier {
		t.Fatal("灯表上传后缺vertex读屏障")
	}
	native := map[rendering.SceneResourceRef]bool{}
	for _, ref := range r.target.nativePipelines {
		native[ref] = true
	}
	models, terrain := 0, 0
	for _, run := range p.Passes[0].Runs {
		push := p.Passes[0].Push[run.PushOffset:]
		if native[run.Pipeline] {
			models++
			if word(push, 19) != 1 || word(push, 20) != 0 {
				t.Fatal("模型draw未带本实例灯数/索引", word(push, 19), word(push, 20))
			}
		} else if run.Pipeline == r.target.pipelines[pipelineKey{terrain: true, blend: BlendOpaque}] {
			terrain++
			if word(push, 4) != 1 || word(push, 0) != 0 {
				t.Fatal("地表chunk未带chunk灯数/索引", word(push, 4), word(push, 0))
			}
		}
	}
	if models == 0 || terrain == 0 {
		t.Fatal("没有实际模型或地表draw到达断言", models, terrain)
	}
	found := false
	for _, desc := range f.bindings {
		for _, b := range desc.Buffers {
			if b.Binding == 7 && b.Range == r.localLightBinding() {
				found = true
			}
		}
	}
	if !found {
		t.Fatal("模型绑定缺binding7灯表")
	}

	// 关灯环境不发布局部灯：push保0、不上传灯表。
	e := r.scene.environment
	e.Revision++
	e.LightingEnabled = false
	if err := r.SetEnvironment(e); err != nil {
		t.Fatal(err)
	}
	off := r80Run(t, r, ModelFrameInput{LocalLights: []LocalLight{torch}})
	defer off.Lease.Release()
	for _, upload := range off.Uploads {
		if upload.Target.Resource == r.localLights {
			t.Fatal("关灯环境仍上传局部灯表")
		}
	}
	for _, run := range off.Passes[0].Runs {
		push := off.Passes[0].Push[run.PushOffset:]
		if native[run.Pipeline] && word(push, 19) != 0 {
			t.Fatal("关灯环境模型仍带局部灯")
		}
	}
}
