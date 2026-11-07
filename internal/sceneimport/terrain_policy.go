package sceneimport

import (
	"fmt"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/w3e"
	"terrainstudiokaijuv3/internal/war3/water"
)

type capabilityPreparation struct {
	Rules           editdoc.BrushRules
	Cliffs          *PreparedCliffs
	Blight          *PreparedBlight
	Special         *PreparedSpecial
	SpecialUniverse *PreparedSpecialUniverse
	Water           *PreparedWater
	Shore           *PreparedShore
	Native          *water.NativePointView
}

func (c capabilityPreparation) specialReady(seed editdoc.SceneSeed) bool {
	s := c.Special
	if s == nil || s.Definition == nil || s.Height == nil || c.Cliffs == nil || c.Cliffs.State == nil || c.Cliffs.Manifest.SpecialRuntime == nil {
		return false
	}
	current := c.Cliffs.State.SpecialRuntime()
	if current == nil {
		return false
	}
	if u := c.SpecialUniverse; u != nil {
		if !u.sealed || u.Universe == nil || current.ResourceUniverse() != u.Universe || c.Cliffs.Topology != nil && c.Cliffs.Topology.Catalog.Info().UniverseKey != u.ResourceUniverseKey() {
			return false
		}
		g := c.Cliffs.State.Info().GroundStamp
		i := current.Info()
		return i.Identity.DocumentID == seed.DocID && i.Identity.Width == uint32(seed.Terrain.Width) && i.Identity.Height == uint32(seed.Terrain.Height) && [32]byte(i.Identity.W3ESHA) == g.SourceSHA && i.Identity == s.Manifest.Identity && i.Height == s.Height.Info() && s.Height.Ground() == c.Cliffs.Ground && c.Cliffs.Manifest.SpecialRuntime == &s.Manifest
	}
	if current != s.Definition {
		return false
	}
	i := s.Definition.Info()
	g := c.Cliffs.State.Info().GroundStamp
	if i.Identity.DocumentID != seed.DocID || i.Identity.Width != uint32(seed.Terrain.Width) || i.Identity.Height != uint32(seed.Terrain.Height) || [32]byte(i.Identity.W3ESHA) != g.SourceSHA || i.Key != s.Manifest.DefinitionKey || i.Identity != s.Manifest.Identity || i.Height != s.Height.Info() || s.Height.Ground() != c.Cliffs.Ground {
		return false
	}
	if i.RawCount != uint32(len(s.Manifest.Raw)) || i.RuntimeCount != uint32(len(s.Manifest.Runtime)) || i.RawCount == 0 {
		return false
	}
	return c.Cliffs.Manifest.SpecialRuntime == &s.Manifest
}

func (c capabilityPreparation) blightReady(seed editdoc.SceneSeed) bool {
	if c.Rules.Blight == nil || c.Cliffs == nil || c.Cliffs.State == nil || c.Blight == nil || c.Blight.State == nil || c.Blight.Definition == nil {
		return false
	}
	if len(c.Rules.Blight.Ground) != len(seed.Terrain.GroundIDs) {
		return false
	}
	for n, id := range seed.Terrain.GroundIDs {
		if c.Rules.Blight.Ground[n].ID != id {
			return false
		}
	}
	info := c.Blight.State.Info()
	if info.GroundStamp.DocumentID != seed.DocID || info.GroundStamp.Revision != seed.Revision || info.SurfaceKey != c.Cliffs.State.Info().Key || info.LayoutKey != c.Cliffs.State.Layout().Info().Key {
		return false
	}
	b := c.Blight
	p := &Prepared{Rules: c.Rules, Blight: b, Scene: render.InitialScene{DocID: seed.DocID, Blight: &render.BlightSource{Definition: b.Definition, State: b.State, Texture: b.Manifest.Binding, Outcome: b.Manifest.Outcome, Extended: b.Manifest.Extended, Profile: b.Manifest.Profile}}}
	return p.BlightAuthorReady()
}

type terrainPolicyRead struct {
	m            *CapabilityManifest
	view         terrainQualificationView
	points       map[[2]int][2][7]byte
	legacyHeight bool
}

func (r *terrainPolicyRead) point(x, y int) ([7]byte, [7]byte, error) {
	key := [2]int{x, y}
	if pair, ok := r.points[key]; ok {
		return pair[0], pair[1], nil
	}
	before, after, err := r.view.Point(x, y)
	if err != nil {
		return before, after, fmt.Errorf("%w：资格读取%d,%d：%w", editdoc.ErrUnsupported, x, y, err)
	}
	r.points[key] = [2][7]byte{before, after}
	return before, after, nil
}
func (r *terrainPolicyRead) cell(x, y int, height bool) error {
	if err := r.m.checkCell(x, y, height); err != nil {
		return err
	}
	if x < 0 || y < 0 || x >= r.m.width-1 || y >= r.m.height-1 {
		return nil
	}
	var shoreWet [2]bool
	for _, xy := range [4][2]int{{x, y}, {x + 1, y}, {x, y + 1}, {x + 1, y + 1}} {
		before, after, err := r.view.Project(xy[0], xy[1], [7]byte{0, 0, 0, 0, 0x70, 0, 0})
		if err != nil {
			return err
		}
		shoreWet[0] = shoreWet[0] || before[4]&w3e.WaterFlag != 0
		shoreWet[1] = shoreWet[1] || after[4]&w3e.WaterFlag != 0
		if (before[4]|after[4])&0x20 != 0 && (height || !r.m.blightReady) {
			return fmt.Errorf("%w：地块%d,%d：荒芜作者消费者未闭或资源未准备", editdoc.ErrUnsupported, x, y)
		}
		if (before[4]|after[4])&w3e.WaterFlag != 0 && (r.legacyHeight || !r.m.waterHeightReady) {
			return fmt.Errorf("%w：地块%d,%d水/岸浪完整消费者未准备", editdoc.ErrUnsupported, x, y)
		}
	}
	return r.m.checkShoreSelection(r.view, x, y, shoreWet)
}

// wet依次记录Before、After资格投影中的湿角，岸浪基础目录门先于阶段选择。
func (m *CapabilityManifest) checkShoreSelection(view terrainQualificationView, x, y int, wet [2]bool, plans ...*editdoc.TerrainPlan) error {
	s := m.shore
	if s == nil {
		return nil
	}
	rules := s.Rules
	beforeCreated, afterCreated := rules.TypeCreated, rules.TypeCreated
	if prefix, ok := view.(interface{ waterCreated() (bool, bool, bool) }); ok {
		if before, after, bound := prefix.waterCreated(); bound {
			beforeCreated, afterCreated = before, after
		}
	} else if len(plans) == 1 && plans[0] != nil {
		if wi, ok := plans[0].WaterInfo(); ok {
			beforeCreated, afterCreated = wi.BeforeCreated, wi.AfterCreated
		}
	}
	rules.TypeCreated = afterCreated
	if !rules.TypeCreated || !rules.Enabled || !rules.CliffShore && !rules.RollingShore {
		return nil
	}
	if !s.BaseReady() {
		return fmt.Errorf("%w：岸浪基础目录未准备", editdoc.ErrUnsupported)
	}
	for phase, after := range [2]bool{false, true} {
		phaseRules := rules
		phaseRules.TypeCreated = beforeCreated
		if after {
			phaseRules.TypeCreated = afterCreated
		}
		if !phaseRules.TypeCreated || !wet[phase] {
			continue
		}
		ground := water.GroundView{Width: uint32(m.width), Height: uint32(m.height), Deformation: water.GroundDeformationInactive}
		ground.Native = view.NativeBefore()
		if after {
			ground.Native = view.NativeAfter()
		}
		if len(plans) == 1 && plans[0] != nil {
			ground.Native = plans[0].NativeBefore()
			if after {
				ground.Native = plans[0].NativeAfter()
			}
		}
		selection, err := s.Ground.ShoreCellRead(ground, uint32(x), uint32(y), phaseRules, func(index uint32) ([7]byte, error) {
			a, b, e := view.Point(int(index)%m.width, int(index)/m.width)
			if after {
				return b, e
			}
			return a, e
		})
		if err != nil {
			return fmt.Errorf("%w：实际岸浪资格：%w", editdoc.ErrUnsupported, err)
		}
		if selection.Present {
			family := int(selection.Family)
			if family < 0 || family >= len(s.Families) || !s.Families[family].Complete() {
				return fmt.Errorf("%w：实际岸浪所需族%d未准备", editdoc.ErrUnsupported, family)
			}
		}
	}
	return nil
}
func (r *terrainPolicyRead) rect(x0, y0, x1, y1 int, height bool) error {
	for y := max(0, y0); y <= min(r.m.height-2, y1); y++ {
		for x := max(0, x0); x <= min(r.m.width-2, x1); x++ {
			if err := r.cell(x, y, height); err != nil {
				return err
			}
		}
	}
	return nil
}
func (r *terrainPolicyRead) heightClosure(points []cliff.PointID) error {
	m := r.m
	if m.specialRequired && !m.specialReady {
		return fmt.Errorf("%w：特殊地形完整派生/真实资源未准备", editdoc.ErrUnsupported)
	}
	if m.heightDependencies == nil {
		for _, id := range points {
			x, y := int(id)%m.width, int(id)/m.width
			if err := r.rect(x-2, y-2, x+1, y+1, true); err != nil {
				return err
			}
		}
		return nil
	}
	closure, err := m.heightDependencies.Query(points)
	if err != nil {
		return fmt.Errorf("%w：完整高度闭包：%w", editdoc.ErrUnsupported, err)
	}
	for _, id := range closure.QualificationCells {
		if uint64(id) >= uint64(m.width-1)*uint64(m.height-1) {
			return fmt.Errorf("%w：资格cell越界", editdoc.ErrUnsupported)
		}
		if err = r.cell(int(id)%(m.width-1), int(id)/(m.width-1), true); err != nil {
			return err
		}
	}
	for _, id := range closure.QualificationPoints {
		if uint64(id) >= uint64(m.width)*uint64(m.height) {
			return fmt.Errorf("%w：资格point越界", editdoc.ErrUnsupported)
		}
		x, y := int(id)%m.width, int(id)/m.width
		if err = r.rect(x-1, y-1, x, y, true); err != nil {
			return err
		}
	}
	cw, ch := (m.width-2)/4+1, (m.height-2)/4+1
	for _, id := range closure.QualificationChunks {
		if uint64(id) >= uint64(cw)*uint64(ch) {
			return fmt.Errorf("%w：资格chunk越界", editdoc.ErrUnsupported)
		}
		x, y := int(id)%cw, int(id)/cw
		if err = r.rect(x*4, y*4, x*4+3, y*4+3, true); err != nil {
			return err
		}
	}
	return nil
}

func (m *CapabilityManifest) BlightReady() bool { return m != nil && m.blightReady }

func (m *CapabilityManifest) CheckTerrain(intent editdoc.TerrainIntent) error {
	return m.checkTerrain(intent, false)
}
func (m *CapabilityManifest) checkTerrain(intent editdoc.TerrainIntent, legacyHeight bool) error {
	if m == nil {
		return fmt.Errorf("%w：能力清单未准备", editdoc.ErrUnsupported)
	}
	if intent.Terrain != nil {
		return m.checkTerrainPlan(intent, legacyHeight)
	}
	if len(intent.Points) == 0 && len(intent.DirtyChunks) == 0 {
		return nil
	}
	info, err := intent.View.Info()
	if err != nil {
		return fmt.Errorf("%w：%w", editdoc.ErrUnsupported, err)
	}
	if info.DocID != m.docID || info.Width != m.width || info.Height != m.height || info.BaseRevision == 0 {
		return fmt.Errorf("%w：作者View身份或尺寸不符", editdoc.ErrUnsupported)
	}
	r := terrainPolicyRead{m: m, view: intent.View, points: map[[2]int][2][7]byte{}, legacyHeight: legacyHeight}
	allowedMask := editdoc.DirtyGeometry | editdoc.DirtyGroundMaterial | editdoc.DirtyPathing | editdoc.DirtyBounds | editdoc.DirtyGroundedObjects | editdoc.DirtyShoreline
	if m.heightDependencies != nil {
		allowedMask |= editdoc.DirtyCliff | editdoc.DirtyWater
	}
	var heights []cliff.PointID
	seen := map[[2]int]bool{}
	for _, p := range intent.Points {
		xy := [2]int{p.X, p.Y}
		if p.X < 0 || p.Y < 0 || p.X >= m.width || p.Y >= m.height || seen[xy] {
			return fmt.Errorf("%w：净证点越界或重复", editdoc.ErrUnsupported)
		}
		seen[xy] = true
		if (p.Before[1]^p.After[1])&0xc0 != 0 || p.Before[2] != p.After[2] || p.Before[3] != p.After[3] || (p.Before[4]^p.After[4])&0xd0 != 0 || (p.Before[5]^p.After[5])&0xe0 != 0 || p.Before[6] != p.After[6] {
			return fmt.Errorf("%w：尚未支持的作者位", editdoc.ErrUnsupported)
		}
		if (p.Before[4]^p.After[4])&15 != 0 && int(p.After[4]&15) >= m.groundCount {
			return fmt.Errorf("%w：纹理索引未指向原已驻留表", editdoc.ErrUnsupported)
		}
		if (p.Before[4]^p.After[4])&0x20 != 0 && !m.blightReady {
			return fmt.Errorf("%w：荒芜作者资源未完整准备", editdoc.ErrUnsupported)
		}
		before, after, err := r.point(p.X, p.Y)
		if err != nil {
			return err
		}
		if before != p.Before || after != p.After {
			return fmt.Errorf("%w：净证与实际作者View不符", editdoc.ErrUnsupported)
		}
		height := p.Before[0] != p.After[0] || (p.Before[1]^p.After[1])&63 != 0
		material := (p.Before[4]^p.After[4])&0x2f != 0 || (p.Before[5]^p.After[5])&31 != 0
		if height {
			heights = append(heights, cliff.PointID(p.Y*m.width+p.X))
		}
		if material || !height {
			if err := r.rect(p.X-2, p.Y-2, p.X+1, p.Y+1, false); err != nil {
				return err
			}
		}
	}
	if len(heights) > 0 {
		if err := r.heightClosure(heights); err != nil {
			return err
		}
	}
	for _, chunk := range intent.DirtyChunks {
		if chunk.X < 0 || chunk.Y < 0 || chunk.X >= (m.width-2)/4+1 || chunk.Y >= (m.height-2)/4+1 || chunk.Mask&^allowedMask != 0 {
			return fmt.Errorf("%w：未知派生域或块越界", editdoc.ErrUnsupported)
		}
		if chunk.Mask&editdoc.DirtyGroundMaterial != 0 || len(heights) == 0 {
			if err := r.rect(chunk.X*4-1, chunk.Y*4-1, chunk.X*4+4, chunk.Y*4+4, false); err != nil {
				return err
			}
		}
		if len(heights) > 0 {
			if err := r.rect(chunk.X*4-1, chunk.Y*4-1, chunk.X*4+4, chunk.Y*4+4, true); err != nil {
				return err
			}
		}
	}
	return nil
}
