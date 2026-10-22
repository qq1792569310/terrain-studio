package render

import (
	"encoding/binary"
	"fmt"
	"math"
	"sort"

	"kaijuengine.com/engine"
	"kaijuengine.com/rendering"
	"kaijuengine.com/rendering/gpu_types"
)

const captureTag uint64 = 0x563343415054

func putFloat(out []byte, at int, n float32) {
	binary.LittleEndian.PutUint32(out[at:], math.Float32bits(n))
}
func encodeMatrix(m [16]float32) []byte {
	b := make([]byte, 64)
	for i, n := range m {
		putFloat(b, i*4, n)
	}
	return b
}

func appendPush(out []byte, world [16]float32, tint [4]float32, alpha, cutoff float32, unlit, twoSided bool) ([]byte, uint32) {
	offset := uint32(len(out))
	out = append(out, make([]byte, 96)...)
	b := out[offset:]
	for i, n := range world {
		putFloat(b, i*4, n)
	}
	for i, n := range tint {
		putFloat(b, 64+i*4, n)
	}
	putFloat(b, 80, alpha)
	putFloat(b, 84, cutoff)
	if unlit {
		putFloat(b, 88, 1)
	}
	if twoSided {
		putFloat(b, 92, 1)
	}
	return out, offset
}

type transparentDraw struct {
	object *objectGPU
	model  *modelGPU
	part   ModelPart
	depth  float32
}

func (r *Renderer) buildPass() (rendering.ScenePassPacket, ResourceStats, error) {
	s, v := r.scene, r.target
	pass := rendering.ScenePassPacket{Target: v.target, Profile: rendering.ScenePassProfile{Module: "v3", Stage: "main"}}
	pass.Barriers = []rendering.SceneBarrier{{Resource: r.camera, Bytes: 64, SourceStage: rendering.SceneStageTransfer, TargetStage: rendering.SceneStageVertex, SourceAccess: rendering.SceneAccessTransferWrite, TargetAccess: rendering.SceneAccessUniformRead}}
	var stats ResourceStats
	vp := multiply(r.view.Projection, r.view.View)
	for _, chunk := range s.chunks {
		if !visible(chunk.box, vp) {
			stats.CulledChunks++
			continue
		}
		stats.VisibleChunks++
		for _, g := range chunk.groups {
			pipeline := v.pipelines[pipelineKey{terrain: true}]
			binding, err := r.binding(v, pipeline, g.textures, s.textures)
			if err != nil {
				return pass, stats, err
			}
			var offset uint32
			pass.Push, offset = appendPush(pass.Push, identity(), [4]float32{1, 1, 1, 1}, 1, 0, false, false)
			pass.Runs = append(pass.Runs, rendering.SceneDrawRun{Pipeline: pipeline, Bindings: binding, Geometry: g.geometry, IndexCount: uint32(len(g.indices)), InstanceCount: 1, PushOffset: offset, PushBytes: 96})
		}
	}
	var transparent []transparentDraw
	for _, id := range s.order {
		o := s.objects[id]
		if o.object.Tint[3] == 0 || !visible(o.box, vp) {
			stats.CulledObjects++
			continue
		}
		stats.VisibleObjects++
		m := s.models[o.object.Asset]
		for _, part := range m.parts {
			if part.Alpha == 0 {
				continue
			}
			if part.Blend >= BlendAlpha || o.object.Tint[3] < 1 {
				center := [3]float32{(o.box.min[0] + o.box.max[0]) / 2, (o.box.min[1] + o.box.max[1]) / 2, (o.box.min[2] + o.box.max[2]) / 2}
				depth := transform(r.view.View, center)[2]
				transparent = append(transparent, transparentDraw{o, m, part, depth})
				continue
			}
			if err := r.appendModelDraw(&pass, o, m, part); err != nil {
				return pass, stats, err
			}
		}
	}
	// 透明子集按相机Z由远至近；相等时保稳定对象/part遍历序，不冒原生完整CRT等效。
	sort.SliceStable(transparent, func(i, j int) bool { return transparent[i].depth < transparent[j].depth })
	for _, d := range transparent {
		p := d.part
		if p.Blend < BlendAlpha {
			p.Blend = BlendAlpha
		}
		if err := r.appendModelDraw(&pass, d.object, d.model, p); err != nil {
			return pass, stats, err
		}
	}
	return pass, stats, nil
}

func (r *Renderer) appendModelDraw(pass *rendering.ScenePassPacket, o *objectGPU, m *modelGPU, p ModelPart) error {
	pipeline := r.target.pipelines[pipelineKey{blend: p.Blend, twoSided: p.TwoSided, mirrored: mirrored(o.object.World)}]
	keys := [4]AssetKey{p.Texture, p.Texture, p.Texture, p.Texture}
	binding, err := r.binding(r.target, pipeline, keys, r.scene.textures)
	if err != nil {
		return err
	}
	cutoff := float32(0)
	if p.Blend == BlendCutout {
		cutoff = p.AlphaCutoff
	}
	var offset uint32
	pass.Push, offset = appendPush(pass.Push, o.object.World, o.object.Tint, p.Alpha, cutoff, p.Unlit, p.TwoSided)
	pass.Runs = append(pass.Runs, rendering.SceneDrawRun{Pipeline: pipeline, Bindings: binding, Geometry: m.geometry, IndexCount: p.IndexCount, FirstIndex: p.FirstIndex, VertexOffset: p.VertexOffset, InstanceCount: 1, PushOffset: offset, PushBytes: 96})
	return nil
}

func (r *Renderer) CaptureSceneFrame(frame engine.RenderFrame) ([]rendering.SceneFramePacket, error) {
	if err := r.ownerReady(); err != nil {
		return nil, err
	}
	if r.scene == nil {
		return nil, nil
	}
	if r.target == nil || frame.Width != int32(r.view.Width) || frame.Height != int32(r.view.Height) {
		err := fmt.Errorf("%w：宿主drawable与视口不同", ErrConflict)
		r.setError("capture", FrameIdentity{DocID: r.scene.docID, Scene: r.sceneID, Revision: r.scene.revision}, 0, err, false)
		return nil, err
	}
	if len(r.pendingRetire) > 0 {
		if err := r.retire(r.pendingRetire); err != nil {
			r.setError("capture", FrameIdentity{Scene: r.sceneID}, 0, err, true)
			return nil, err
		}
		r.pendingRetire = nil
	}
	pass, stats, err := r.buildPass()
	if err != nil {
		r.setError("capture", FrameIdentity{DocID: r.scene.docID, Scene: r.sceneID, Revision: r.scene.revision}, 0, err, true)
		return nil, err
	}
	if r.token == math.MaxUint64 {
		return nil, fmt.Errorf("帧token耗尽")
	}
	r.token++
	id := FrameIdentity{DocID: r.scene.docID, Scene: r.sceneID, Token: r.token, Revision: r.scene.revision, View: 1, ViewEpoch: r.target.epoch, CameraRevision: r.view.Revision}
	p := rendering.SceneFramePacket{Profile: rendering.ScenePacketProfile{Domain: "v3"}, Identity: rendering.SceneFrameIdentity{Scene: id.Scene, Token: id.Token, Revision: id.Revision, View: 1, ViewEpoch: id.ViewEpoch}, Uploads: []rendering.SceneUpload{{Target: rendering.SceneBufferRange{Resource: r.camera, Bytes: 64}, Source: encodeMatrix(multiply(r.view.Projection, r.view.View)), Revision: id.Token}}, Passes: []rendering.ScenePassPacket{pass}, PresentTarget: r.target.target, Completion: r}
	if len(frame.Views) > 0 {
		p.View = frame.Views[0]
	}
	r.mu.Lock()
	if len(r.progress) >= 64 {
		r.mu.Unlock()
		err := fmt.Errorf("未完成冻结帧超过有界窗口")
		r.setError("capture", id, 0, err, true)
		return nil, err
	}
	f := &frameProgress{identity: id, width: r.view.Width, height: r.view.Height, image: r.target.color}
	for _, name := range r.requestOrder {
		c := r.captures[name]
		if c != nil && c.result.State == CapturePending && c.token == 0 && c.request.Revision == id.Revision && c.request.CameraRevision == id.CameraRevision {
			c.token = id.Token
			f.captures = append(f.captures, name)
		}
	}
	if len(f.captures) > 0 {
		p.ImageReadbacks = []rendering.SceneImageReadback{{Source: r.target.color, Tag: captureTag, OutputFormat: gpu_types.FormatR8g8b8a8Unorm}}
	}
	r.progress[id.Token] = f
	r.status.LastToken = id.Token
	r.status.Stats.VisibleChunks = stats.VisibleChunks
	r.status.Stats.CulledChunks = stats.CulledChunks
	r.status.Stats.VisibleObjects = stats.VisibleObjects
	r.status.Stats.CulledObjects = stats.CulledObjects
	r.mu.Unlock()
	// 捕获时先固定资源，局部编辑/resize才可退休旧Ref；无需借用可写作者正文。
	if r.device != nil {
		lease, e := r.device.RetainSceneFrame(&p)
		if e != nil {
			r.failFrame(id.Token, "capture", 0, e, true)
			return nil, e
		}
		p.Lease = lease
	}
	return []rendering.SceneFramePacket{p}, nil
}
