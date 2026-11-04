package render

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math"

	"kaijuengine.com/matrix"
	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/war3/cliff"
)

// V3政策上限：原CSplatEmitter池容量1000（V2注记）；UBR与SPL/FPT合计，逻辑owner先截断。
const (
	groundSplatCapacity = 1024
	// 半边长上限只防单记录贴地网格失控；真实SplatData/UberSplatData最大Scale远小于此。
	groundSplatMaxHalf = 1024
)

// 原7646D0四角=pos±Scale·row0±Scale·row1+2·row2；V3贴地网格沿同一抬升，UBR沿静态image的+1。
const groundSplatLiftSplat = 2

// 网格只由地形版本、中心、半边长、朝向和层决定；颜色与图集格逐帧经push改，不重建。
// R89水上方块不读地形：state置nil，改由水皮高z定位。
type groundSplatShape struct {
	state  *cliff.State
	center [2]float32
	axis   [2]float32
	half   float32
	layer  GroundSplatLayer
	water  bool
	z      float32
}

type groundSplatMesh struct {
	vertices   []rendering.Vertex
	indices    []uint32
	box        bounds
	hash       AssetKey
	lightChunk int // 仅UBR使用本次实际裁剪覆盖中心；随不可变mesh冻结。
}

type groundSplatDraw struct {
	splat GroundSplat
	mesh  *groundSplatMesh
}

type groundSplatFrame struct {
	draws  []groundSplatDraw
	meshes map[groundSplatShape]*groundSplatMesh
}

// R89水上分支：原7646D0四角=pos±Scale·row0±Scale·row1+2·row2，pos.z取水皮；即水平方块，
// 与地形无关，角点序同贴地cell（BL/BR/TL/TR）。
func groundSplatWaterQuad(shape groundSplatShape) *groundSplatMesh {
	m := &groundSplatMesh{}
	a, b := shape.axis, [2]float32{-shape.axis[1], shape.axis[0]}
	for _, c := range corners {
		// 角点=中心＋su·half·a＋sv·half·b；UV同贴地式u=0.5+(d·a)/2h、v=0.5−(d·b)/2h。
		su, sv := float32(2*c[0]-1), float32(2*c[1]-1)
		x := shape.center[0] + shape.half*(su*a[0]+sv*b[0])
		y := shape.center[1] + shape.half*(su*a[1]+sv*b[1])
		position := [3]float32{x, shape.z + groundSplatLiftSplat, y}
		m.vertices = append(m.vertices, rendering.Vertex{Position: matrix.Vec3(position), Normal: matrix.Vec3{0, 1, 0}, UV0: matrix.Vec2{0.5 + su/2, 0.5 - sv/2}, Color: matrix.Color{1, 1, 1, 1}})
		m.box.add(position)
	}
	m.indices = []uint32{0, 2, 1, 2, 3, 1}
	return m
}

// 覆盖cell取旋转方框AABB；UV在旋转系内线性映射，方框外由groundimage.frag丢弃。
func groundSplatBuild(t *terrainData, state *cliff.State, shape groundSplatShape) (*groundSplatMesh, error) {
	if shape.water {
		m := groundSplatWaterQuad(shape)
		groundSplatHash(m)
		return m, nil
	}
	extent := shape.half * (float32(math.Abs(float64(shape.axis[0]))) + float32(math.Abs(float64(shape.axis[1]))))
	origin := t.layout.NativeOrigin()
	width, height := int(t.source.Width)-1, int(t.source.Height)-1
	x0 := max(0, int(math.Floor((float64(shape.center[0]-extent)-float64(origin[0]))/128)))
	y0 := max(0, int(math.Floor((float64(shape.center[1]-extent)-float64(origin[1]))/128)))
	x1 := min(width, int(math.Floor((float64(shape.center[0]+extent)-float64(origin[0]))/128))+1)
	y1 := min(height, int(math.Floor((float64(shape.center[1]+extent)-float64(origin[1]))/128))+1)
	lift := float32(groundImageLift)
	if shape.layer == GroundSplatSplat {
		lift = groundSplatLiftSplat
	}
	m := &groundSplatMesh{}
	if shape.layer == GroundSplatUber && x0 < x1 && y0 < y1 {
		// V3一致性政策：和静态image使用同一归chunk公式，保各自原覆盖区间与几何。
		m.lightChunk = ((y0+y1)/2/chunkTiles)*t.columns + (x0+x1)/2/chunkTiles
	}
	a, b := shape.axis, [2]float32{-shape.axis[1], shape.axis[0]}
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			base := uint32(len(m.vertices))
			for _, c := range corners {
				p, err := state.Point(cliff.PointID((y+c[1])*int(t.source.Width) + x + c[0]))
				if err != nil {
					return nil, err
				}
				dx, dy := p.Position[0]-shape.center[0], p.Position[1]-shape.center[1]
				u := 0.5 + (dx*a[0]+dy*a[1])/(2*shape.half)
				v := 0.5 - (dx*b[0]+dy*b[1])/(2*shape.half)
				position := [3]float32{p.Position[0], p.Position[2] + lift, p.Position[1]}
				m.vertices = append(m.vertices, rendering.Vertex{Position: matrix.Vec3(position), Normal: matrix.Vec3{p.Normal[0], p.Normal[2], p.Normal[1]}, UV0: matrix.Vec2{u, v}, Color: matrix.Color{1, 1, 1, 1}})
				m.box.add(position)
			}
			for _, at := range [6]uint32{0, 2, 1, 2, 3, 1} {
				m.indices = append(m.indices, base+at)
			}
		}
	}
	groundSplatHash(m)
	return m, nil
}

// 网格hash只由顶点位置、法线、UV与索引决定；水上方块与贴地网格同一编码。
func groundSplatHash(m *groundSplatMesh) {
	h := sha256.New()
	h.Write([]byte("v3/ground-splat/mesh/1\x00"))
	var word [4]byte
	for _, v := range m.vertices {
		for _, f := range [8]float32{v.Position[0], v.Position[1], v.Position[2], v.Normal[0], v.Normal[1], v.Normal[2], v.UV0[0], v.UV0[1]} {
			binary.LittleEndian.PutUint32(word[:], math.Float32bits(f))
			h.Write(word[:])
		}
	}
	for _, i := range m.indices {
		binary.LittleEndian.PutUint32(word[:], i)
		h.Write(word[:])
	}
	copy(m.hash[:], h.Sum(nil))
}

// 冻结本事件动态splat；同形状网格沿上一成功帧复用，颜色、图集格和绘制序进入帧摘要。
func (r *Renderer) prepareGroundSplats(input []GroundSplat, f *classicFrame, digest *modelFrameDigest) error {
	if len(input) == 0 {
		return nil
	}
	s := r.scene
	if len(input) > groundSplatCapacity {
		return fmt.Errorf("%w：动态贴地splat超过上限", ErrInvalidInput)
	}
	if s.terrain == nil || s.terrain.state == nil || s.terrain.layout == nil {
		return fmt.Errorf("%w：动态贴地splat缺地形状态", ErrConflict)
	}
	var previous map[groundSplatShape]*groundSplatMesh
	if r.modelFrame != nil && r.modelFrame.splats != nil {
		previous = r.modelFrame.splats.meshes
	}
	frame := &groundSplatFrame{draws: make([]groundSplatDraw, 0, len(input)), meshes: make(map[groundSplatShape]*groundSplatMesh, len(input))}
	digest.bytes([]byte("ground-splats/1"))
	for n, g := range input {
		length := float64(g.Axis[0]*g.Axis[0] + g.Axis[1]*g.Axis[1])
		if g.Layer != GroundSplatUber && g.Layer != GroundSplatSplat || !finite(g.Center[0]) || !finite(g.Center[1]) || !finite(g.Half) || g.Half <= 0 || g.Half > groundSplatMaxHalf || math.IsNaN(length) || math.Abs(length-1) > 1e-3 {
			return fmt.Errorf("%w：动态贴地splat%d形状", ErrInvalidInput, n)
		}
		for k := range 4 {
			if !finite(g.Color[k]) || g.Color[k] < 0 || g.Color[k] > 1 || !finite(g.Atlas[k]) || g.Atlas[k] < 0 || g.Atlas[k] > 1 {
				return fmt.Errorf("%w：动态贴地splat%d颜色或图集", ErrInvalidInput, n)
			}
		}
		if _, ok := s.textures[g.Texture]; !ok {
			return fmt.Errorf("%w：动态贴地splat%d纹理未登记", ErrInvalidInput, n)
		}
		// 水上分支只属SPL/FPT（原UBR记录无水判定）；Z为水皮世界高，须有限且在地形高度域内。
		if g.Water && (g.Layer != GroundSplatSplat || !finite(g.Z) || math.Abs(float64(g.Z)) > 1<<16) {
			return fmt.Errorf("%w：动态水上splat%d", ErrInvalidInput, n)
		}
		shape := groundSplatShape{state: s.terrain.state, center: g.Center, axis: g.Axis, half: g.Half, layer: g.Layer}
		if g.Water {
			shape.state, shape.water, shape.z = nil, true, g.Z
		}
		mesh := frame.meshes[shape]
		if mesh == nil {
			if mesh = previous[shape]; mesh != nil {
				f.stats.GroundSplatMeshesReused++
			} else {
				var err error
				if mesh, err = groundSplatBuild(s.terrain, s.terrain.state, shape); err != nil {
					return err
				}
				f.stats.GroundSplatMeshesBuilt++
			}
			frame.meshes[shape] = mesh
		}
		frame.draws = append(frame.draws, groundSplatDraw{g, mesh})
		digest.u32(uint32(g.Layer))
		digest.hash.Write(g.Texture[:])
		digest.hash.Write(mesh.hash[:])
		for k := range 4 {
			digest.f32(g.Atlas[k])
			digest.f32(g.Color[k])
		}
		digest.flag(g.Additive)
		// 水位改变绘制pass；水皮高已在网格hash内。
		digest.flag(g.Water)
	}
	f.stats.GroundSplats = uint64(len(input))
	f.splats = frame
	return nil
}

// 页只在GPU完成后复用：本页合并几何按网格hash集合复用或整页换新；UBR层先于SPL/FPT层，层内沿逻辑出生序。
func (r *Renderer) appendGroundSplats(pass *rendering.ScenePassPacket, page *modelPacketPage, vp [16]float32) error {
	var draws []groundSplatDraw
	if r.modelFrame != nil && r.modelFrame.splats != nil {
		draws = r.modelFrame.splats.draws
	}
	if page == nil {
		if len(draws) != 0 {
			return fmt.Errorf("%w：动态贴地splat缺冻结页", ErrInvalidInput)
		}
		return nil
	}
	if err := r.packGroundSplatPage(page, draws); err != nil {
		return err
	}
	// 页几何已按全部draw（含水上）建好；水上draw留给模型之后的appendWaterGroundSplats。
	for _, layer := range [2]GroundSplatLayer{GroundSplatUber, GroundSplatSplat} {
		for _, d := range draws {
			if d.splat.Layer != layer || d.splat.Water {
				continue
			}
			if err := r.appendGroundSplatRun(pass, page, d, vp); err != nil {
				return err
			}
		}
	}
	return nil
}

// R86c：原按可见draw逐网格登记几何；改为本页收本帧全部splat网格（含视锥外，使相机移动不触发重建）
// 合成一份几何（groundimage.vert不读gl_VertexIndex），网格集合相同即复用，否则整页换新；可见性仍逐draw剔除。
func (r *Renderer) packGroundSplatPage(page *modelPacketPage, draws []groundSplatDraw) error {
	needed := make(map[AssetKey]bool, len(draws))
	for _, d := range draws {
		if len(d.mesh.indices) != 0 {
			needed[d.mesh.hash] = true
		}
	}
	reuse := len(needed) == len(page.splatGeometry)
	for key := range needed {
		if _, ok := page.splatGeometry[key]; !ok {
			reuse = false
			break
		}
	}
	if reuse {
		return nil
	}
	// 整页几何共用一个Ref，任取一项退休即退休整页。
	for _, g := range page.splatGeometry {
		if err := r.retire([]rendering.SceneResourceRef{g.ref}); err != nil {
			return err
		}
		break
	}
	if page.splatGeometry == nil {
		page.splatGeometry = make(map[AssetKey]pre2GeometryRef, len(needed))
	}
	clear(page.splatGeometry)
	if len(needed) == 0 {
		return nil
	}
	var vertices []rendering.Vertex
	var indices []uint32
	placed := make(map[AssetKey]pre2GeometryRef, len(needed))
	var first AssetKey
	for _, d := range draws {
		m := d.mesh
		if len(m.indices) == 0 {
			continue
		}
		if _, ok := placed[m.hash]; ok {
			continue
		}
		if len(placed) == 0 {
			first = m.hash
		}
		base := uint32(len(vertices))
		placed[m.hash] = pre2GeometryRef{first: uint32(len(indices)), count: uint32(len(m.indices))}
		vertices = append(vertices, m.vertices...)
		for _, at := range m.indices {
			indices = append(indices, base+at)
		}
	}
	ref, err := r.resources.CreateGeometry(fmt.Sprintf("v3/ground-splat-page/%x", first), vertices, indices)
	if err != nil {
		return err
	}
	for key, g := range placed {
		g.ref = ref
		page.splatGeometry[key] = g
	}
	return nil
}

// R89：水上SPL/FPT画在模型之后、与水面第二张影子同pass，沿逻辑出生序（V3政策，待原生证）。
// 页几何已由本帧appendGroundSplats修剪并建好映射。
func (r *Renderer) appendWaterGroundSplats(pass *rendering.ScenePassPacket, page *modelPacketPage) error {
	if r.modelFrame == nil || r.modelFrame.splats == nil || page == nil {
		return nil
	}
	vp := multiply(r.view.Projection, r.view.View)
	for _, d := range r.modelFrame.splats.draws {
		if !d.splat.Water {
			continue
		}
		if err := r.appendGroundSplatRun(pass, page, d, vp); err != nil {
			return err
		}
	}
	return nil
}

func (r *Renderer) appendGroundSplatRun(pass *rendering.ScenePassPacket, page *modelPacketPage, d groundSplatDraw, vp [16]float32) error {
	if len(d.mesh.indices) == 0 || !visible(d.mesh.box, vp) {
		return nil
	}
	geometry, ok := page.splatGeometry[d.mesh.hash]
	if !ok {
		return ErrConflict
	}
	pipeline := r.target.groundImagePipelines[0]
	if d.splat.Additive {
		pipeline = r.target.groundImagePipelines[1]
	}
	key := d.splat.Texture
	binding, err := r.binding(r.target, pipeline, [4]AssetKey{key, key, key, key}, r.scene.textures)
	if err != nil {
		return err
	}
	world := identity()
	if d.splat.Layer == GroundSplatUber {
		world = r.terrainLightWorld(d.mesh.lightChunk)
	}
	copy(world[8:12], d.splat.Atlas[:])
	var offset uint32
	// params.z=1令groundimage.frag按world[2]图集子矩形重映射；params.w=1加性雾向黑。
	pass.Push, offset = appendPush(pass.Push, world, d.splat.Color, 1, 4.0/255, true, d.splat.Additive)
	pass.Runs = append(pass.Runs, rendering.SceneDrawRun{Pipeline: pipeline, Bindings: binding, Geometry: geometry.ref, FirstIndex: geometry.first, IndexCount: geometry.count, InstanceCount: 1, PushOffset: offset, PushBytes: 96})
	return nil
}
