package render

import (
	"fmt"
	"math"

	"kaijuengine.com/matrix"
	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/water"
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
	// WaterAlpha：逐顶点alpha继承该角点水面alpha（原0x6F741330未逐行，V3政策待原生证）。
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

// 原type0的Z偏移为+1.0（work63 §5表）；splat无原证，V3沿同值抬离地表避免深度冲突。
const groundImageLift = 1

// 原0x6F740F10：角点flag(+12)&8时该顶点Z＋20.0，在水皮max之后、type偏移之前（work63 §5）。
// R89b：V3把+12对应NativePointRecord.Words[3]，bit3即5F2DF0写的special doodad覆盖位；
// 两者同一位的对应只按记录布局推得，V3政策，待原生证（docs/R89b §4）。
const groundImageSpecialLift = 20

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
// w只在AboveWater／WaterAlpha记录使用；无水系统时这类记录不建网格。
func groundImageMesh(t *terrainData, state *cliff.State, image GroundImage, cells [4]int, w *groundWater) ([]rendering.Vertex, []uint32, bounds, error) {
	var vertices []rendering.Vertex
	var indices []uint32
	var box bounds
	if (image.AboveWater || image.WaterAlpha) && w == nil {
		return nil, nil, box, nil
	}
	// 读state自身的Native根：Open时即冷根（含special覆盖），编辑时即候选后根。旧dense夹具无Native根，不抬。
	native := state.NativePoints()
	for y := cells[1]; y < cells[3]; y++ {
		for x := cells[0]; x < cells[2]; x++ {
			var water [4]groundWaterCorner
			if image.AboveWater || image.WaterAlpha {
				wet := false
				for ci, c := range corners {
					var err error
					if water[ci], err = w.corner(uint32((y+c[1])*int(t.source.Width) + x + c[0])); err != nil {
						return nil, nil, box, err
					}
					wet = wet || water[ci].wet
				}
				// V3政策：WaterAlpha沿水面网格的cell集合（任一角湿才画），无水cell的水面alpha按0不建。
				if image.WaterAlpha && !wet {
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
				if native != nil {
					record, err := native.Record(at)
					if err != nil {
						return nil, nil, box, err
					}
					if record.Words[3]&0x08 != 0 {
						z += groundImageSpecialLift
					}
				}
				if image.WaterAlpha {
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
// R89：须在水系统建好之后调用，水面影子按s.water取水皮与水面alpha。
func (r *Renderer) openGroundImages(s *sceneData, input []GroundImage, refs *[]rendering.SceneResourceRef) error {
	if len(input) == 0 {
		return nil
	}
	w := newGroundWater(s.water, s.terrain, nil)
	g := &groundImageData{records: make([]groundImageGPU, len(input))}
	for n, image := range input {
		if image.Kind != GroundImageShadow && image.Kind != GroundImageSplat {
			return fmt.Errorf("%w：贴地图%d种类", ErrInvalidInput, n)
		}
		for axis := 0; axis < 2; axis++ {
			if !finite(image.Min[axis]) || math.Abs(float64(image.Min[axis])) > 1<<20 || !finite(image.Size[axis]) || image.Size[axis] <= 0 || image.Size[axis] > 65536 {
				return fmt.Errorf("%w：贴地图%d矩形", ErrInvalidInput, n)
			}
		}
		for _, c := range image.Color {
			if !finite(c) || c < 0 || c > 1 {
				return fmt.Errorf("%w：贴地图%d颜色", ErrInvalidInput, n)
			}
		}
		if _, ok := s.textures[image.Texture]; !ok {
			return fmt.Errorf("%w：贴地图%d纹理未登记", ErrInvalidInput, n)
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

// R89c：special Place／Remove及其撤销重做可只改角点覆盖位（Words[3]&8），作者7B与surface都不变，
// ChangedSurfaceCells不含与覆盖角点共享、却在footprint外的cell。覆盖key不同时逐点比覆盖位，
// 变化角点的相邻cell置脏，使Z＋20随覆盖增删。key相同时覆盖未变，作者写入已由points覆盖。
func groundImageCoverageDirty(t *terrainData, dirty map[int]bool, before, after *water.NativePointView) {
	if before == nil || after == nil || before.SpecialCoverageInfo().CoverageKey == after.SpecialCoverageInfo().CoverageKey {
		return
	}
	count := after.Info().PointCount
	for slot := uint32(0); slot < count; slot++ {
		a, _ := before.Record(slot)
		b, _ := after.Record(slot)
		if (a.Words[3]^b.Words[3])&0x08 != 0 {
			groundImageDirtyPoint(t, dirty, int(slot))
		}
	}
}

// 只重建与变化cell相交的记录；候选几何在发布前全部创建，失败由调用方整体退休。
// w为候选地形的水面视图（水位与水标志都在角点7B内，改动经dirty同样覆盖水面影子）。
func (r *Renderer) planGroundImages(s *sceneData, next *cliff.State, dirty map[int]bool, refs *[]rendering.SceneResourceRef, w *groundWater) (*groundImagePatch, error) {
	g := s.groundImages
	if g == nil {
		return nil, nil
	}
	p := &groundImagePatch{records: map[int]groundImageGPU{}}
	groundImageCoverageDirty(s.terrain, dirty, s.terrain.state.NativePoints(), next.NativePoints())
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
		if c[0] >= c[2] || c[1] >= c[3] || c[2] <= box[0] || c[0] > box[2] || c[3] <= box[1] || c[1] > box[3] {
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
	g.stats.GeometryRetired += uint64(len(retired))
	g.stats.LastRebuilt = uint64(len(p.records))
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
