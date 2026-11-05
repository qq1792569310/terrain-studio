package render

import (
	"fmt"
	"math"

	"kaijuengine.com/matrix"
	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/war3/cliff"
)

// GroundImageKind只选绘制层；几何、UV与贴地算法对所有种类同一套（work63 §5）。
type GroundImageKind uint8

const (
	// 原CTerrain image type0：单位／物品影子及V3建筑影子，画在shade之后、模型之前。
	GroundImageShadow GroundImageKind = 1
	// 建筑ubersplat：V3政策沿同一贴地网格，画在地表／崖坡之后、shade之前。
	GroundImageSplat GroundImageKind = 2
)

// GroundImage是冷准备给出的静态贴地图记录；Min为War3世界XY的图像左下角，Size为正尺寸。
// 网格按原image拓扑NX=2+⌊W/128⌋逐tile取地形角点，UV线性映射图像矩形且外圈外推。
type GroundImage struct {
	Kind     GroundImageKind
	Owner    ObjectID
	Texture  AssetKey
	Min      [2]float32
	Size     [2]float32
	Color    [4]float32
	Additive bool
	// R89：原image flags bit9(0x200)／bit10(0x400)，即SetImageAboveWater两参（work63 §4）。
	// AboveWater：角点高取max(地形, 水皮+2)（原0x6F740F10），并改到模型之后的pass4（mode2只画此位）。
	AboveWater bool
	// WaterAlpha：原0x6F741330（batch04 §2）只在bit9与bit10同置时写顶点alpha，只写第4字节，
	// 仅实际湿角按深度LUT的alpha调制，干角顶点alpha保1；单置bit10不起作用，图像色另乘。
	WaterAlpha bool
}

// 只记目录与上次成功Apply的实际局部重建，不是帧绘制数或显存。
type GroundImageStats struct {
	Records, Shadows, Splats, Meshes uint64
	GeometryCreated, GeometryRetired uint64
	LastRebuilt                      uint64
	// R89：AboveWater记录数（水面第二张影子）；无水cell不建网格，不计入Meshes。
	WaterShadows uint64
}

// work63 §5的type偏移表为type0 +1.0、type4（ubersplat）+0.78；batch09 §1所列0x6F740F10只见
// 顶点Z直接取格记录+0x18、无额外偏移，两者待研究员对齐（docs/R89g §8）。V3影子与ubersplat都抬+1：
// 贴地图与地表同顶点、分属两条管线，LEQUAL不保证逐位同深度，抬升用于避开深度冲突，保留。
// R89g：原角点(+12)bit3的Z＋20已去掉。Game.dll分配时清bit3，全镜像无置位、无按位测试（batch01 #6），
// 只有KKWE 5F2DF0置它；点记录里special覆盖位的维护属KKWE侧数据，留给编辑阶段。
const groundImageLift = 1

type groundImageGPU struct {
	image    GroundImage
	cells    [4]int // 已裁到地图的cell范围[x0,y0,x1,y1)，空则x0>=x1
	geometry rendering.SceneResourceRef
	count    uint32
	box      bounds
}

type groundImageData struct {
	records []groundImageGPU
	stats   GroundImageStats
}

type groundImagePatch struct {
	records map[int]groundImageGPU
	meshes  int64
	created uint64
	// 按owner整组替换：removed为旧记录下标，added为已建好几何的新记录。
	removed map[int]bool
	added   []groundImageGPU
}

func (g *groundImageData) statistics() GroundImageStats {
	if g == nil {
		return GroundImageStats{}
	}
	return g.stats
}

// 原0x6F7176C0／0x6F740F10：起始tile=⌊(Min−地图原点)/128⌋，覆盖NX×NY个tile，再裁到地图。
func groundImageCells(t *terrainData, image GroundImage) [4]int {
	origin := t.layout.NativeOrigin()
	width, height := int(t.source.Width)-1, int(t.source.Height)-1
	nx, ny := 2+int(image.Size[0]/128), 2+int(image.Size[1]/128)
	x0 := int(math.Floor((float64(image.Min[0]) - float64(origin[0])) / 128))
	y0 := int(math.Floor((float64(image.Min[1]) - float64(origin[1])) / 128))
	return [4]int{max(0, x0), max(0, y0), min(width, x0+nx), min(height, y0+ny)}
}

// 每cell四个独立角点，与普通地表同对角线与同高度，使LEQUAL在抬升后稳定通过。
// w只在AboveWater记录使用；无水系统时这类记录不建网格。
func groundImageMesh(t *terrainData, state *cliff.State, image GroundImage, cells [4]int, w *groundWater) ([]rendering.Vertex, []uint32, bounds, error) {
	var vertices []rendering.Vertex
	var indices []uint32
	var box bounds
	if image.AboveWater && w == nil {
		return nil, nil, box, nil
	}
	waterAlpha := image.AboveWater && image.WaterAlpha
	for y := cells[1]; y < cells[3]; y++ {
		for x := cells[0]; x < cells[2]; x++ {
			var water [4]groundWaterCorner
			if image.AboveWater {
				wet := false
				for ci, c := range corners {
					var err error
					if water[ci], err = w.corner(uint32((y+c[1])*int(t.source.Width) + x + c[0])); err != nil {
						return nil, nil, box, err
					}
					wet = wet || water[ci].wet
				}
				// V3政策：写水alpha的记录沿水面网格的cell集合（任一角湿才画），四角全干的cell不建。
				if waterAlpha && !wet {
					continue
				}
			}
			base := uint32(len(vertices))
			for ci, c := range corners {
				at := uint32((y+c[1])*int(t.source.Width) + x + c[0])
				p, err := state.Point(cliff.PointID(at))
				if err != nil {
					return nil, nil, box, err
				}
				z, alpha := p.Position[2], float32(1)
				if image.AboveWater {
					// 原0x6F740F10：Z=max(角点高, 水皮+2.0)，再加type偏移；不判该角水标志。
					z = max(z, water[ci].z+2)
				}
				if waterAlpha && water[ci].wet {
					// 湿角alpha＝LUT.a×原alpha/255；干角保1，记录色alpha由push tint另乘。
					alpha = water[ci].alpha
				}
				position := [3]float32{p.Position[0], z + groundImageLift, p.Position[1]}
				u := (p.Position[0] - image.Min[0]) / image.Size[0]
				v := 1 - (p.Position[1]-image.Min[1])/image.Size[1]
				vertices = append(vertices, rendering.Vertex{Position: matrix.Vec3(position), Normal: matrix.Vec3{p.Normal[0], p.Normal[2], p.Normal[1]}, UV0: matrix.Vec2{u, v}, Color: matrix.Color{1, 1, 1, alpha}})
				box.add(position)
			}
			for _, at := range [6]uint32{0, 2, 1, 2, 3, 1} {
				indices = append(indices, base+at)
			}
		}
	}
	return vertices, indices, box, nil
}

func (r *Renderer) buildGroundImage(t *terrainData, state *cliff.State, record *groundImageGPU, refs *[]rendering.SceneResourceRef, w *groundWater) error {
	record.geometry, record.count, record.box = rendering.SceneResourceRef{}, 0, bounds{}
	vertices, indices, box, err := groundImageMesh(t, state, record.image, record.cells, w)
	if err != nil || len(indices) == 0 {
		return err
	}
	ref, err := r.resources.CreateGeometry(fmt.Sprintf("v3/%d/ground-image/%d", r.sceneID, r.nextGeometry), vertices, indices)
	if err != nil {
		return err
	}
	r.nextGeometry++
	*refs = append(*refs, ref)
	record.geometry, record.count, record.box = ref, uint32(len(indices)), box
	return nil
}

// Open时按当前地形一次建全部网格；影子不入checkpoint／保存写集，恢复由冷目录与终态地形重建。
// R89：须在水系统建好之后调用，水面影子按s.water取水皮，湿角另取深度LUT的alpha。
func (r *Renderer) openGroundImages(s *sceneData, input []GroundImage, refs *[]rendering.SceneResourceRef) error {
	// 空目录也建容器，供后续单位作者热追加。
	s.groundImages = &groundImageData{}
	if len(input) == 0 {
		return nil
	}
	w := newGroundWater(s.water, s.terrain, nil)
	g := &groundImageData{records: make([]groundImageGPU, len(input))}
	for n, image := range input {
		if err := validGroundImage(s, image); err != nil {
			return fmt.Errorf("贴地图%d：%w", n, err)
		}
		record := &g.records[n]
		record.image, record.cells = image, groundImageCells(s.terrain, image)
		if err := r.buildGroundImage(s.terrain, s.terrain.state, record, refs, w); err != nil {
			return err
		}
		if image.Kind == GroundImageShadow {
			g.stats.Shadows++
		} else {
			g.stats.Splats++
		}
		if image.AboveWater {
			g.stats.WaterShadows++
		}
		if record.geometry.Valid() {
			g.stats.Meshes++
			g.stats.GeometryCreated++
		}
	}
	g.stats.Records = uint64(len(input))
	s.groundImages = g
	return nil
}

func validGroundImage(s *sceneData, image GroundImage) error {
	if image.Kind != GroundImageShadow && image.Kind != GroundImageSplat {
		return fmt.Errorf("%w：贴地图种类", ErrInvalidInput)
	}
	for axis := 0; axis < 2; axis++ {
		if !finite(image.Min[axis]) || math.Abs(float64(image.Min[axis])) > 1<<20 || !finite(image.Size[axis]) || image.Size[axis] <= 0 || image.Size[axis] > 65536 {
			return fmt.Errorf("%w：贴地图矩形", ErrInvalidInput)
		}
	}
	for _, c := range image.Color {
		if !finite(c) || c < 0 || c > 1 {
			return fmt.Errorf("%w：贴地图颜色", ErrInvalidInput)
		}
	}
	if _, ok := s.textures[image.Texture]; !ok {
		return fmt.Errorf("%w：贴地图纹理未登记", ErrInvalidInput)
	}
	return nil
}

// 原0x6F741570按变化矩形置脏；这里取实际surface变化cell及其角点相邻cell。
func groundImageDirty(t *terrainData, patch cliff.HeightPatch, points []TerrainPointChange) map[int]bool {
	dirty := map[int]bool{}
	for _, cell := range patch.ChangedSurfaceCells {
		dirty[int(cell)] = true
	}
	for _, p := range points {
		if p.Before != p.After {
			groundImageDirtyPoint(t, dirty, int(p.Index))
		}
	}
	for _, n := range patch.PointNormals {
		groundImageDirtyPoint(t, dirty, int(n.Point))
	}
	return dirty
}

// 角点index的四个相邻cell置脏，越界cell略过。
func groundImageDirtyPoint(t *terrainData, dirty map[int]bool, index int) {
	width, height := int(t.source.Width)-1, int(t.source.Height)-1
	x, y := index%int(t.source.Width), index/int(t.source.Width)
	for yy := y - 1; yy <= y; yy++ {
		for xx := x - 1; xx <= x; xx++ {
			if xx >= 0 && yy >= 0 && xx < width && yy < height {
				dirty[yy*width+xx] = true
			}
		}
	}
}

// 只重建与变化cell相交的记录；候选几何在发布前全部创建，失败由调用方整体退休。
// w为候选地形的水面视图（水位与水标志都在角点7B内，改动经dirty同样覆盖水面影子）。
// R89g：贴地图不再读special覆盖位（Z＋20已去），只改覆盖位的编辑不需另行置脏。
func (r *Renderer) planGroundImages(s *sceneData, next *cliff.State, dirty map[int]bool, refs *[]rendering.SceneResourceRef, w *groundWater, delta ChangeSet) (*groundImagePatch, error) {
	g := s.groundImages
	if g == nil {
		return nil, nil
	}
	p := &groundImagePatch{records: map[int]groundImageGPU{}}
	if len(delta.GroundImageOwners) != 0 {
		owners := make(map[ObjectID]bool, len(delta.GroundImageOwners))
		for _, id := range delta.GroundImageOwners {
			owners[id] = true
		}
		p.removed = map[int]bool{}
		for n := range g.records {
			if owners[g.records[n].image.Owner] {
				p.removed[n] = true
			}
		}
		for _, image := range delta.GroundImages {
			if !owners[image.Owner] {
				return nil, fmt.Errorf("%w：贴地图owner不在替换组", ErrInvalidInput)
			}
			if err := validGroundImage(s, image); err != nil {
				return nil, err
			}
			record := groundImageGPU{image: image, cells: groundImageCells(s.terrain, image)}
			if err := r.buildGroundImage(s.terrain, next, &record, refs, w); err != nil {
				return nil, err
			}
			p.added = append(p.added, record)
		}
	}
	if len(dirty) == 0 {
		return p, nil
	}
	width := int(s.terrain.source.Width) - 1
	box := [4]int{math.MaxInt, math.MaxInt, -1, -1}
	for cell := range dirty {
		x, y := cell%width, cell/width
		box = [4]int{min(box[0], x), min(box[1], y), max(box[2], x), max(box[3], y)}
	}
	for n := range g.records {
		c := g.records[n].cells
		if p.removed[n] || c[0] >= c[2] || c[1] >= c[3] || c[2] <= box[0] || c[0] > box[2] || c[3] <= box[1] || c[1] > box[3] {
			continue
		}
		hit := false
		for y := c[1]; y < c[3] && !hit; y++ {
			for x := c[0]; x < c[2] && !hit; x++ {
				hit = dirty[y*width+x]
			}
		}
		if !hit {
			continue
		}
		record := g.records[n]
		before := record.geometry.Valid()
		if err := r.buildGroundImage(s.terrain, next, &record, refs, w); err != nil {
			return nil, err
		}
		if record.geometry.Valid() {
			p.created++
		}
		if record.geometry.Valid() != before {
			if before {
				p.meshes--
			} else {
				p.meshes++
			}
		}
		p.records[n] = record
	}
	return p, nil
}

// 只在全部候选成功后调用；旧几何交由pendingRetire等在途帧完成。
func (g *groundImageData) commit(p *groundImagePatch) []rendering.SceneResourceRef {
	if g == nil || p == nil {
		return nil
	}
	var retired []rendering.SceneResourceRef
	for n, record := range p.records {
		if old := g.records[n].geometry; old.Valid() {
			retired = append(retired, old)
		}
		g.records[n] = record
	}
	g.stats.Meshes = uint64(int64(g.stats.Meshes) + p.meshes)
	g.stats.GeometryCreated += p.created
	g.stats.LastRebuilt = uint64(len(p.records))
	if p.removed != nil {
		count := func(record groundImageGPU, delta int64) {
			if record.image.Kind == GroundImageShadow {
				g.stats.Shadows = uint64(int64(g.stats.Shadows) + delta)
			} else {
				g.stats.Splats = uint64(int64(g.stats.Splats) + delta)
			}
			if record.image.AboveWater {
				g.stats.WaterShadows = uint64(int64(g.stats.WaterShadows) + delta)
			}
			if record.geometry.Valid() {
				g.stats.Meshes = uint64(int64(g.stats.Meshes) + delta)
			}
		}
		records := make([]groundImageGPU, 0, len(g.records)-len(p.removed)+len(p.added))
		for n, record := range g.records {
			if !p.removed[n] {
				records = append(records, record)
				continue
			}
			if record.geometry.Valid() {
				retired = append(retired, record.geometry)
			}
			count(record, -1)
		}
		for _, record := range p.added {
			if record.geometry.Valid() {
				g.stats.GeometryCreated++
			}
			count(record, 1)
			records = append(records, record)
		}
		g.records = records
		g.stats.Records = uint64(len(records))
	}
	g.stats.GeometryRetired += uint64(len(retired))
	return retired
}

// 原pass3以mode1只画无0x200的记录；AboveWater记录留给appendWaterGroundImages。
func (r *Renderer) appendGroundImages(pass *rendering.ScenePassPacket, kind GroundImageKind, vp [16]float32) error {
	return r.appendGroundImageRuns(pass, vp, func(image GroundImage) bool { return image.Kind == kind && !image.AboveWater })
}

// R89：原pass4（模型批之后）以mode2只画带0x200的记录，即水面第二张影子画在水面与模型之上。
func (r *Renderer) appendWaterGroundImages(pass *rendering.ScenePassPacket) error {
	return r.appendGroundImageRuns(pass, multiply(r.view.Projection, r.view.View), func(image GroundImage) bool { return image.AboveWater })
}

func (r *Renderer) appendGroundImageRuns(pass *rendering.ScenePassPacket, vp [16]float32, accept func(GroundImage) bool) error {
	g := r.scene.groundImages
	if g == nil {
		return nil
	}
	for n := range g.records {
		record := &g.records[n]
		if !accept(record.image) || !record.geometry.Valid() || !visible(record.box, vp) {
			continue
		}
		pipeline := r.target.groundImagePipelines[0]
		if record.image.Additive {
			pipeline = r.target.groundImagePipelines[1]
		}
		key := record.image.Texture
		binding, err := r.binding(r.target, pipeline, [4]AssetKey{key, key, key, key}, r.scene.textures)
		if err != nil {
			return err
		}
		// R83看图：火把立在建筑旁时ubersplat在光池里成暗洞。贴地图沿terrain.vert，
		// 取中心cell所在地表chunk的同组局部灯（world不参与变换，只携灯序与数量）。
		c := record.cells
		chunk := ((c[1]+c[3])/2/chunkTiles)*r.scene.terrain.columns + (c[0]+c[2])/2/chunkTiles
		var offset uint32
		// params.z未用；params.w=1时加性雾向黑色收敛。
		pass.Push, offset = appendPush(pass.Push, r.terrainLightWorld(chunk), record.image.Color, 1, 4.0/255, false, record.image.Additive)
		pass.Runs = append(pass.Runs, rendering.SceneDrawRun{Pipeline: pipeline, Bindings: binding, Geometry: record.geometry, IndexCount: record.count, InstanceCount: 1, PushOffset: offset, PushBytes: 96})
	}
	return nil
}

// 贴地图沿地表光照与雾，独立fragment；不写深度、LEQUAL、双面。
// R89起vertex改用groundimage.vert（=terrain.vert另透传顶点alpha），白顶点色时结果不变；参数vs不再使用。
func (r *Renderer) buildGroundImagePipelines(out *viewGPU, _ []byte, layout []rendering.SceneBindingLayout) error {
	vs, err := shader("groundimage.vert")
	if err != nil {
		return err
	}
	fs, err := shader("groundimage.frag")
	if err != nil {
		return err
	}
	for n, blend := range [2]BlendMode{BlendAlpha, BlendAdditive} {
		settings := pipelineSettings(pipelineKey{blend: blend, twoSided: true})
		ref, err := r.resources.CreateGraphicsPipeline(rendering.SceneGraphicsPipelineDesc{VertexSPV: vs, FragmentSPV: fs, PushBytes: 96, StandardVertex: true, Target: out.target, Bindings: layout, Pipeline: settings})
		if err != nil {
			return err
		}
		out.refs = append(out.refs, ref)
		out.groundImagePipelines[n] = ref
	}
	return nil
}
