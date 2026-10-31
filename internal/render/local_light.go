package render

import (
	"encoding/binary"
	"math"

	"kaijuengine.com/rendering"
)

// 原设备8灯槽；DNC方向灯先占位（docs/375 §3、docs/293）。
const localLightDeviceSlots = 8

// 帧级灯表定长容量；超出部分按采样序截断，不影响已选接收者的8槽规则。
const localLightCapacity = 4096
const localLightRecordBytes = 48
const localLightBufferBytes = localLightCapacity * localLightRecordBytes

// 原初始化0E3440(0,0x3a03126f)：linear=0、quadratic≈0.0005，全部局部灯共用（docs/377 B1）。
var localLightQuadratic = math.Float32frombits(0x3a03126f)

// 每个接收者最多8个16位灯表索引，四个word直接进push。
type localLightSlots struct {
	packed [4]uint32
	count  uint32
}

// 崖坡32B push只剩state.w与material.w两个空word，各放两个16位(灯序+1)，0表示空，最多4盏。
const localLightCliffSlots = 4

// 本帧冻结灯表；只在PrepareModelFrame生成，capture只读。
type localLightFrame struct {
	lights        []LocalLight
	bytes         []byte
	unit, terrain int
	objects       map[*objectGPU]localLightSlots
	// 按地表chunk序缓存选灯，地表组、荒芜、shade与同chunk崖坡共用同一结果。
	chunks map[int]localLightSlots
}

func newLocalLightFrame(e EnvironmentState, input []LocalLight) *localLightFrame {
	if !e.LightingEnabled || len(input) == 0 {
		return nil
	}
	lights := input[:min(len(input), localLightCapacity)]
	f := &localLightFrame{lights: lights, bytes: make([]byte, len(lights)*localLightRecordBytes), unit: max(0, localLightDeviceSlots-len(e.Unit.Directional)), terrain: max(0, localLightDeviceSlots-len(e.Terrain.Directional)), objects: map[*objectGPU]localLightSlots{}, chunks: map[int]localLightSlots{}}
	for i, l := range lights {
		at := i * localLightRecordBytes
		w := float32(0)
		if l.Point {
			w = 1
		}
		for j, v := range [12]float32{l.Vector[0], l.Vector[1], l.Vector[2], w, l.Diffuse[0], l.Diffuse[1], l.Diffuse[2], 0, l.Ambient[0], l.Ambient[1], l.Ambient[2], 0} {
			binary.LittleEndian.PutUint32(f.bytes[at+j*4:], math.Float32bits(v))
		}
	}
	return f
}

// 原0CC650：方向族优先；点光键=Intensity/(d²·q+d·l+1)+AmbientIntensity，方向光不衰减；
// 同键保采样序。V3按接收者自身点求选，不复制1024格/8191桶缓存（只影响>8灯时的边缘取舍）。
func (f *localLightFrame) choose(receiver [3]float32, budget int) localLightSlots {
	var out localLightSlots
	if f == nil || budget <= 0 {
		return out
	}
	type ranked struct {
		index int
		point bool
		score float32
	}
	var best [localLightDeviceSlots]ranked
	n := 0
	better := func(a, b ranked) bool {
		if a.point != b.point {
			return !a.point
		}
		if a.score != b.score {
			return a.score > b.score
		}
		return a.index < b.index
	}
	for i, l := range f.lights {
		score := l.Intensity
		if l.Point {
			dx, dy, dz := l.Vector[0]-receiver[0], l.Vector[1]-receiver[1], l.Vector[2]-receiver[2]
			d2 := dx*dx + dy*dy + dz*dz
			score = l.Intensity / (d2*localLightQuadratic + 1)
		}
		c := ranked{i, l.Point, score + l.AmbientIntensity}
		if n < budget {
			n++
		} else if !better(c, best[n-1]) {
			continue
		}
		at := n - 1
		for at > 0 && better(c, best[at-1]) {
			best[at] = best[at-1]
			at--
		}
		best[at] = c
	}
	for i := 0; i < n; i++ {
		out.packed[i>>1] |= uint32(best[i].index) << (16 * uint(i&1))
	}
	out.count = uint32(n)
	return out
}

// 模型接收点取实例世界包围盒中心；无盒时退回实例原点。
func (f *localLightFrame) object(o *objectGPU) localLightSlots {
	if f == nil {
		return localLightSlots{}
	}
	if s, ok := f.objects[o]; ok {
		return s
	}
	p := [3]float32{o.object.World[12], o.object.World[13], o.object.World[14]}
	if o.box.valid {
		for i := range p {
			p[i] = (o.box.min[i] + o.box.max[i]) / 2
		}
	}
	s := f.choose(p, f.unit)
	f.objects[o] = s
	return s
}

// KKWE 0x5E5590按chunk中心选8灯，这里同取4×4格chunk盒心；同chunk只选一次。
func (r *Renderer) chunkLightSlots(index int) localLightSlots {
	if r.modelFrame == nil || r.modelFrame.lights == nil || index < 0 || index >= len(r.scene.chunks) {
		return localLightSlots{}
	}
	f := r.modelFrame.lights
	if s, ok := f.chunks[index]; ok {
		return s
	}
	var s localLightSlots
	if box := r.scene.chunks[index].box; box.valid {
		var center [3]float32
		for i := range center {
			center[i] = (box.min[i] + box.max[i]) / 2
		}
		s = f.choose(center, f.terrain)
	}
	f.chunks[index] = s
	return s
}

// 地表push的world原为单位阵且terrain.vert不读；[0]存8个16位灯序、[1].x存数量。
func (r *Renderer) terrainLightWorld(index int) [16]float32 {
	world := identity()
	s := r.chunkLightSlots(index)
	if s.count == 0 {
		return world
	}
	for i, w := range s.packed {
		world[i] = math.Float32frombits(w)
	}
	world[4] = math.Float32frombits(s.count)
	return world
}

// V3政策（待原生证）：崖坡与ramp随所在地表chunk受同组局部灯，取同chunk选灯的前4盏，
// 避免火把光池在崖坡／ramp格边硬切。返回写入cliff push state.w、material.w的两个word。
func (r *Renderer) cliffLightWords(chunk uint16) (uint32, uint32) {
	s := r.chunkLightSlots(int(chunk))
	var words [2]uint32
	for i := uint32(0); i < min(s.count, localLightCliffSlots); i++ {
		index := (s.packed[i>>1] >> (16 * (i & 1))) & 0xffff
		words[i>>1] |= (index + 1) << (16 * (i & 1))
	}
	return words[0], words[1]
}

func (r *Renderer) ensureLocalLights() error {
	if r.localLights.Valid() {
		return nil
	}
	ref, err := r.resources.CreateBuffer(rendering.SceneBufferDesc{Bytes: localLightBufferBytes, Usage: rendering.SceneBufferStorage | rendering.SceneBufferTransferTarget, PerFlight: true})
	if err == nil {
		r.localLights = ref
	}
	return err
}

func (r *Renderer) localLightBinding() rendering.SceneBufferRange {
	return rendering.SceneBufferRange{Resource: r.localLights, Bytes: localLightBufferBytes}
}

// 本帧有灯才上传前缀；无灯时各push的count为0，shader不读灯表。
func (r *Renderer) appendLocalLightUpload(pass *rendering.ScenePassPacket, uploads []rendering.SceneUpload) []rendering.SceneUpload {
	f := r.modelFrame
	if f == nil || f.lights == nil || len(f.lights.bytes) == 0 {
		return uploads
	}
	pass.Barriers = append(pass.Barriers, rendering.SceneBarrier{Resource: r.localLights, Bytes: localLightBufferBytes, SourceStage: rendering.SceneStageTransfer, TargetStage: rendering.SceneStageVertex, SourceAccess: rendering.SceneAccessTransferWrite, TargetAccess: rendering.SceneAccessShaderRead})
	return append(uploads, rendering.SceneUpload{Target: rendering.SceneBufferRange{Resource: r.localLights, Bytes: uint64(len(f.lights.bytes))}, Source: f.lights.bytes, Revision: f.sample})
}
