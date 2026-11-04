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

// 灯记录区之后是chunk灯序行：每行16B＝8个16位灯序，与地表push的world[0]同格式。
// 崖坡与水面push放不下8盏，只带行号与灯数（R89d）。容量按480×480图的14400个chunk取整；
// 本帧用到的chunk超过容量时，多出的chunk不受局部灯。
const localLightRowCapacity = 16384
const localLightRowOffset = localLightCapacity * localLightRecordBytes
const localLightBufferBytes = localLightRowOffset + localLightRowCapacity*16

// 原初始化0E3440(0,0x3a03126f)：linear=0、quadratic≈0.0005，全部局部灯共用（docs/377 B1）。
var localLightQuadratic = math.Float32frombits(0x3a03126f)

// 每个接收者最多8个16位灯表索引，四个word直接进push。
type localLightSlots struct {
	packed [4]uint32
	count  uint32
}

// 本帧冻结灯表；灯记录只在PrepareModelFrame生成，capture只读。
type localLightFrame struct {
	lights        []LocalLight
	bytes         []byte
	unit, terrain int
	objects       map[*objectGPU]localLightSlots
	// chunk族按1024格缓存首查询的较大额度前缀，各接收者只取自己的额度。
	cells map[uint32]localLightSlots
	// capture按首次使用序追加chunk灯序行；同帧只增不改，多次capture的上传前缀一致。
	rows []byte
	// 只缓存行地址，灯数由各接收者按本域DNC剩额独立组合。
	words map[int]uint32
}

func newLocalLightFrame(e EnvironmentState, input []LocalLight) *localLightFrame {
	if !e.LightingEnabled || len(input) == 0 {
		return nil
	}
	lights := input[:min(len(input), localLightCapacity)]
	f := &localLightFrame{lights: lights, bytes: make([]byte, len(lights)*localLightRecordBytes), unit: max(0, localLightDeviceSlots-len(e.Unit.Directional)), terrain: max(0, localLightDeviceSlots-len(e.Terrain.Directional)), objects: map[*objectGPU]localLightSlots{}, cells: map[uint32]localLightSlots{}, words: map[int]uint32{}}
	for i, l := range lights {
		at := i * localLightRecordBytes
		w := float32(0)
		vector := l.Vector
		if l.Point {
			w = 1
		} else {
			// D3D9设备将方向变换后归一；现正交相机桥允许在WORLD表先归一，raw源与选灯输入保原长。
			x, y, z := float64(vector[0]), float64(vector[1]), float64(vector[2])
			length := math.Sqrt(x*x + y*y + z*z)
			// 现V3可省方向只发ambient；零方向保0，不能归一为NaN或新增拒绝门。
			if length != 0 {
				vector = [3]float32{float32(x / length), float32(y / length), float32(z / length)}
			}
		}
		for j, v := range [12]float32{vector[0], vector[1], vector[2], w, l.Diffuse[0], l.Diffuse[1], l.Diffuse[2], 0, l.Ambient[0], l.Ambient[1], l.Ambient[2], 0} {
			binary.LittleEndian.PutUint32(f.bytes[at+j*4:], math.Float32bits(v))
		}
	}
	return f
}

// 原0CC650：方向族优先；点光键=Intensity/(d²·q+d·l+1)+AmbientIntensity，方向光不衰减；
// 同键保采样序。chunk族在调用侧复用1024格首查询；模型仍按自身锚，不复制8191桶链。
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

// 复用所属实例已经冻结的Unit槽；纯FX也按其现有box/原点选一次，不按粒子或条带重新排名。
func (r *Renderer) freezeFXLightSlots(input ModelFrameInput, f *classicFrame, derived map[derivedModelKey]*objectGPU, digest *modelFrameDigest, denied map[ObjectID]bool) {
	if f.pre2 == nil && f.ribbon == nil {
		return
	}
	assign := func(key derivedModelKey, object *objectGPU) {
		hasPRE2 := false
		if f.pre2 != nil {
			for _, draw := range f.pre2.byModel[key.id] {
				if draw.emitter.Generation == key.generation && len(draw.indices) != 0 {
					hasPRE2 = true
					break
				}
			}
		}
		hasRibbon := f.ribbon != nil && f.ribbon.models[key] != nil
		if !hasPRE2 && !hasRibbon {
			return
		}
		slots := f.lights.object(object)
		if f.pre2 != nil {
			for _, draw := range f.pre2.byModel[key.id] {
				if draw.emitter.Generation == key.generation {
					draw.lightSlots = slots
				}
			}
		}
		if f.ribbon != nil {
			if model := f.ribbon.models[key]; model != nil {
				for _, draw := range model.draws {
					draw.lightSlots = slots
				}
			}
		}
		// 世界旧粒子几何可不变而owner移动换灯；接收槽必须进入主帧摘要，不能冒geomhash变化。
		digest.u64(key.id)
		digest.u64(key.generation)
		digest.u32(slots.count)
		for _, word := range slots.packed {
			digest.u32(word)
		}
	}
	digest.bytes([]byte("fx-owner-local-lights/1"))
	for _, id := range r.scene.order {
		object := r.scene.objects[id]
		if object.object.ShadowOnly || object.object.DoodadVisibility && denied[id] {
			continue
		}
		particle, ribbon := input.PRE2ObjectInstances[id], input.RibbonObjectInstances[id]
		if particle != 0 {
			assign(derivedModelKey{particle, uint64(id.Generation)}, object)
		}
		if ribbon != 0 && ribbon != particle {
			assign(derivedModelKey{ribbon, uint64(id.Generation)}, object)
		}
	}
	// 沿既有实际派生提交序，不借同source指针共享实例槽。
	for _, model := range input.DerivedModels {
		key := derivedModelKey{model.ModelInstanceID, model.Generation}
		assign(key, derived[key])
	}
}

// NativeCamera的现有正交View门允许此转置桥；平移只取View，不能用未与其强绑定的Eye。
func fxInverseView(view [16]float32) (inverse [16]float32) {
	for c := 0; c < 3; c++ {
		for row := 0; row < 3; row++ {
			inverse[c*4+row] = view[row*4+c]
		}
	}
	for row := 0; row < 3; row++ {
		inverse[12+row] = float32(-(float64(inverse[row])*float64(view[12]) + float64(inverse[4+row])*float64(view[13]) + float64(inverse[8+row])*float64(view[14])))
	}
	inverse[15] = 1
	return
}

// Game GxLights_ApplyForTerrainChunk经terrain_chunk_world_pos取chunk+0x38/+0x3C为XY、两高度平均为Z；
// +0x38/+0x3C由terrain_chunk_init_rec取chunk覆盖区域起始角点corner[v19+a3·(W+1)]（batch01 #4），
// 不是盒心（KKWE 0x5E5590取中心）。这里取4×4格chunk起始角点XY（XZY下盒的min X／min Z）、盒高中值；
// 同1024格只按首查询点和两域较大额度选一次，完整前缀也供水面取自己的Unit额度。
func (r *Renderer) chunkLightCandidates(index int) localLightSlots {
	if r.modelFrame == nil || r.modelFrame.lights == nil || index < 0 || index >= len(r.scene.chunks) {
		return localLightSlots{}
	}
	f := r.modelFrame.lights
	box := r.scene.chunks[index].box
	if !box.valid {
		return localLightSlots{}
	}
	receiver := [3]float32{box.min[0], (box.min[1] + box.max[1]) / 2, box.min[2]}
	cell := localLightCellKey(receiver)
	if s, ok := f.cells[cell]; ok {
		return s
	}
	s := f.choose(receiver, max(f.unit, f.terrain))
	f.cells[cell] = s
	return s
}

// 原0CC650先两次f32再floor；完整packed格键参与查找，8191只属于原桶实现。
func localLightCellKey(receiver [3]float32) uint32 {
	x := int32(math.Floor(float64(float32(float32(512+receiver[0]) * 0.0009765625))))
	z := int32(math.Floor(float64(float32(float32(512+receiver[2]) * 0.0009765625))))
	return uint32(uint16(x)) | uint32(uint16(z))<<16
}

// 地表仍返回原Terrain前缀；清除值副本的超额位，不改共享候选或旧push正文。
func (r *Renderer) chunkLightSlots(index int) localLightSlots {
	s := r.chunkLightCandidates(index)
	if s.count == 0 {
		return s
	}
	count := min(s.count, uint32(r.modelFrame.lights.terrain))
	for i := count; i < s.count; i++ {
		s.packed[i>>1] &^= uint32(0xffff) << (16 * (i & 1))
	}
	s.count = count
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

// 原生崖坡与水面绘制前按所在chunk设灯；DNC组选组的M39仍未证。
// V3崖坡按Terrain、水面按Unit各留八槽余量，共用同一次排名和完整行。
// 返回push用的一个word：低16位为该chunk灯序行在binding7中的vec4序，高16位为灯数；无灯为0。
func (r *Renderer) chunkLightWord(chunk int) uint32 {
	if r.modelFrame == nil || r.modelFrame.lights == nil {
		return 0
	}
	return r.chunkLightWordFor(chunk, r.modelFrame.lights.terrain)
}

func (r *Renderer) waterChunkLightWord(chunk int) uint32 {
	if r.modelFrame == nil || r.modelFrame.lights == nil {
		return 0
	}
	return r.chunkLightWordFor(chunk, r.modelFrame.lights.unit)
}

func (r *Renderer) chunkLightWordFor(chunk, budget int) uint32 {
	s := r.chunkLightCandidates(chunk)
	count := min(s.count, uint32(budget))
	if count == 0 {
		return 0
	}
	f := r.modelFrame.lights
	address, ok := f.words[chunk]
	if !ok {
		row := len(f.rows) / 16
		if row == localLightRowCapacity {
			return 0
		}
		// 首次即冻结较大额度的完整行，后来接收者只能换count，不能追写旧行。
		for _, w := range s.packed {
			f.rows = binary.LittleEndian.AppendUint32(f.rows, w)
		}
		address = uint32(localLightRowOffset/16 + row)
		f.words[chunk] = address
	}
	return address | count<<16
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
// chunk灯序行另传到定长偏移；须在本pass的崖坡、水面run都追加之后调用。
func (r *Renderer) appendLocalLightUpload(pass *rendering.ScenePassPacket, uploads []rendering.SceneUpload) []rendering.SceneUpload {
	f := r.modelFrame
	if f == nil || f.lights == nil || len(f.lights.bytes) == 0 {
		return uploads
	}
	pass.Barriers = append(pass.Barriers, rendering.SceneBarrier{Resource: r.localLights, Bytes: localLightBufferBytes, SourceStage: rendering.SceneStageTransfer, TargetStage: rendering.SceneStageVertex, SourceAccess: rendering.SceneAccessTransferWrite, TargetAccess: rendering.SceneAccessShaderRead})
	uploads = append(uploads, rendering.SceneUpload{Target: rendering.SceneBufferRange{Resource: r.localLights, Bytes: uint64(len(f.lights.bytes))}, Source: f.lights.bytes, Revision: f.sample})
	if rows := f.lights.rows; len(rows) != 0 {
		uploads = append(uploads, rendering.SceneUpload{Target: rendering.SceneBufferRange{Resource: r.localLights, Offset: localLightRowOffset, Bytes: uint64(len(rows))}, Source: rows, Revision: f.sample})
	}
	return uploads
}
