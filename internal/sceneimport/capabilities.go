package sceneimport

import (
	"errors"
	"fmt"
	"math"
	"path"
	"strings"
	"sync/atomic"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/war3/slk"
	"terrainstudiokaijuv3/internal/war3/texture"
	"terrainstudiokaijuv3/internal/war3/w3e"
)

type CapabilityStats struct {
	OrdinaryWaterPrepared                                       bool
	WaterFrameSlots, WaterFallbackSlots                         int
	SupportedCells, TotalCells, EditableProfiles, TotalProfiles int
	Rejected                                                    map[string]int
	SupportedExamples                                           [][2]int
}
type profileKey struct {
	ID        [4]byte
	Variation int32
}
type CapabilityManifest struct {
	docID         string
	width, height int
	groundCount   int
	allowed       []bool
	reasons       []string
	profiles      map[profileKey]Profile
	stats         CapabilityStats
}

// PolicyHolder一份Document只发布一次；恢复重新准备渲染资源不会偷换其作者规则。
type PolicyHolder struct {
	value atomic.Pointer[CapabilityManifest]
}

func (h *PolicyHolder) Publish(m *CapabilityManifest) error {
	if m == nil || !h.value.CompareAndSwap(nil, m) {
		return errors.New("能力清单为空或已发布")
	}
	return nil
}
func (h *PolicyHolder) Terrain(v editdoc.TerrainIntent) error {
	m := h.value.Load()
	if m == nil {
		return fmt.Errorf("%w：资源能力尚未准备", editdoc.ErrUnsupported)
	}
	return m.CheckTerrain(v)
}
func (h *PolicyHolder) Placement(v editdoc.PlacementIntent) error {
	m := h.value.Load()
	if m == nil {
		return fmt.Errorf("%w：资源能力尚未准备", editdoc.ErrUnsupported)
	}
	return m.CheckPlacement(v)
}
func (m *CapabilityManifest) Stats() CapabilityStats {
	out := m.stats
	out.Rejected = map[string]int{}
	for k, v := range m.stats.Rejected {
		out.Rejected[k] = v
	}
	out.SupportedExamples = append([][2]int(nil), m.stats.SupportedExamples...)
	return out
}
func nonePath(v string) bool {
	v = strings.ToLower(strings.TrimSpace(v))
	return v == "" || v == "_" || v == "-" || v == "none"
}
func tableHasColumn(t *slk.Table, name string) bool {
	if t == nil {
		return false
	}
	for _, column := range t.Columns {
		if strings.EqualFold(column, name) {
			return true
		}
	}
	return false
}
func modelConsumerKey(p Profile) string {
	return fmt.Sprintf("%s|%q|%d", strings.ToLower(p.Path), strings.ToLower(p.TextureFile), p.TextureID)
}
func qualifyProfile(p *Profile) {
	p.Editable = false
	switch {
	case !p.Ready:
		p.EditReason = p.Error
	case !p.PathingKnown:
		p.EditReason = "寻路定义未知"
	case !nonePath(p.Pathing) && !p.PathingPrepared:
		p.EditReason = "对象footprint尚未完整准备"
	case !p.ShadowKnown:
		p.EditReason = "投影handler定义未知"
	case !nonePath(p.Shadow) && !p.ShadowPrepared:
		p.EditReason = "对象固定阴影尚未完整准备"
	case p.ConsumerReason != "":
		p.EditReason = p.ConsumerReason
	default:
		p.Editable = true
		p.EditReason = ""
	}
}
func (i *importer) newCapabilityManifest(seed editdoc.SceneSeed, profiles []Profile) (*CapabilityManifest, error) {
	t := seed.Terrain
	if t.Width < 2 || t.Height < 2 || len(t.Points) != t.Width*t.Height*7 {
		return nil, errors.New("能力清单地形长度无效")
	}
	m := &CapabilityManifest{docID: seed.DocID, width: t.Width, height: t.Height, groundCount: min(16, len(t.GroundIDs)), profiles: map[profileKey]Profile{}, allowed: make([]bool, (t.Width-1)*(t.Height-1)), reasons: make([]string, (t.Width-1)*(t.Height-1)), stats: CapabilityStats{TotalCells: (t.Width - 1) * (t.Height - 1), TotalProfiles: len(profiles), Rejected: map[string]int{}}}
	for _, p := range profiles {
		m.profiles[profileKey{p.TypeID, p.Variation}] = p
		if p.Editable {
			m.stats.EditableProfiles++
		}
	}
	point := func(x, y int) []byte { return t.Points[(y*t.Width+x)*7 : (y*t.Width+x+1)*7] }
	for y := 0; y < t.Height-1; y++ {
		for x := 0; x < t.Width-1; x++ {
			reason := ""
			layer := point(x, y)[6] & 15
			for _, xy := range [][2]int{{x, y}, {x + 1, y}, {x, y + 1}, {x + 1, y + 1}} {
				p := point(xy[0], xy[1])
				switch {
				case p[4]&w3e.RampFlag != 0:
					reason = "坡道派生尚未支持"
				case p[4]&w3e.BlightFlag != 0:
					reason = "荒芜选图派生尚未支持"
				case p[4]&w3e.WaterFlag != 0:
					reason = "普通水可预览；该高度域仍需岸线/复杂水地形作者消费者"
				case p[6]&15 != layer:
					reason = "悬崖层边界尚未支持"
				}
			}
			if reason == "" {
				m.allowed[y*(t.Width-1)+x] = true
			} else {
				m.reasons[y*(t.Width-1)+x] = reason
				m.stats.Rejected[reason]++
			}
		}
	}
	// dshd保持显式bake资格；bshd已准备则由独立固定贡献/receiver消费，
	// 不能再把它们误当每次编辑都必须重烘焙或始终未知的全图域。
	for _, object := range seed.Placements {
		p, known := m.profiles[profileKey{object.TypeID, object.Variation}]
		if !known || !p.ShadowKnown {
			m.blockAll("现有对象投影定义未知")
			continue
		}
		if nonePath(p.Shadow) {
			continue
		}
		if p.Kind == "destructible" && p.ShadowPrepared {
			continue
		}
		if p.Kind != "destructible" {
			m.blockAll("未支持的投影handler影响域未知")
			continue
		}
		bounds, err := i.shadowInfluence(p.Shadow, object.Position, t)
		if err != nil {
			m.blockAll("固定影子正文/范围未证：" + err.Error())
			continue
		}
		m.blockRect(bounds, "固定bshd接收域尚未支持")
	}
	for _, allowed := range m.allowed {
		if allowed {
			m.stats.SupportedCells++
		}
	}
	for y := 0; y < t.Height-1 && len(m.stats.SupportedExamples) < 16; y += 4 {
		for x := 0; x < t.Width-1 && len(m.stats.SupportedExamples) < 16; x += 4 {
			px, py := min(x+2, t.Width-1), min(y+2, t.Height-1)
			if m.CheckTerrain(editdoc.TerrainIntent{Points: []editdoc.TerrainPointChange{{X: px, Y: py}}, DirtyChunks: []editdoc.DirtyChunk{{X: x / 4, Y: y / 4, Mask: editdoc.DirtyGeometry}}}) == nil {
				m.stats.SupportedExamples = append(m.stats.SupportedExamples, [2]int{px, py})
			}
		}
	}
	return m, nil
}
func (m *CapabilityManifest) blockAll(reason string) {
	for n, allowed := range m.allowed {
		if allowed {
			m.allowed[n] = false
			m.reasons[n] = reason
			m.stats.Rejected[reason]++
		}
	}
}
func (m *CapabilityManifest) blockRect(bounds [4]int, reason string) {
	for y := max(0, bounds[1]); y <= min(m.height-2, bounds[3]); y++ {
		for x := max(0, bounds[0]); x <= min(m.width-2, bounds[2]); x++ {
			n := y*(m.width-1) + x
			if m.allowed[n] {
				m.allowed[n] = false
				m.reasons[n] = reason
				m.stats.Rejected[reason]++
			}
		}
	}
}
func (i *importer) shadowInfluence(name string, position [3]float32, t editdoc.TerrainSeed) ([4]int, error) {
	var bounds [4]int
	name = strings.ReplaceAll(strings.TrimSpace(name), `\`, "/")
	base := strings.TrimSuffix(name, path.Ext(name))
	if !strings.Contains(base, "/") {
		base = "ReplaceableTextures/Shadows/" + base
	}
	for _, ext := range []string{".tga", ".blp"} {
		data, err := i.read(base + ext)
		if errors.Is(err, ErrMissing) {
			continue
		}
		if err != nil {
			return bounds, err
		}
		image, err := texture.Decode(base+ext, data)
		if err != nil {
			return bounds, err
		}
		ax, ay := 0, 0
		for y := image.Height - 1; y >= 0; y-- {
			for x := 0; x < image.Width; x++ {
				if image.Pix[(y*image.Width+x)*4] > 0 {
					ax, ay = x, image.Height-1-y
				}
			}
		}
		// 原handler不旋转/缩放bitmap。边界再扩大一texel及6像素平滑halo，
		// 此处只拒绝潜在影响，不声称已经绘制该影子。
		x := math.Trunc((float64(position[0])-float64(t.CenterX))/32) - float64(ax)
		y := math.Trunc((float64(position[1])-float64(t.CenterY))/32) - float64(ay)
		if !finite(position[0]) || !finite(position[1]) || math.Abs(x) > 1e10 || math.Abs(y) > 1e10 {
			return bounds, errors.New("影子位置无效")
		}
		return [4]int{int(math.Floor((x - 7) / 4)), int(math.Floor((y - 7) / 4)), int(math.Floor((x + float64(image.Width) + 7) / 4)), int(math.Floor((y + float64(image.Height) + 7) / 4))}, nil
	}
	return bounds, fmt.Errorf("%w：%s", ErrMissing, name)
}
func (m *CapabilityManifest) CheckPlacement(intent editdoc.PlacementIntent) error {
	if !intent.BeforePresent && !intent.AfterPresent {
		return fmt.Errorf("%w：空对象意图", editdoc.ErrUnsupported)
	}
	for _, v := range []struct {
		present bool
		p       editdoc.Placement
	}{{intent.BeforePresent, intent.Before}, {intent.AfterPresent, intent.After}} {
		if !v.present {
			continue
		}
		p, ok := m.profiles[profileKey{v.p.TypeID, v.p.Variation}]
		if !ok || !p.Editable || v.p.Life == 0 {
			return fmt.Errorf("%w：%s/%d %s", editdoc.ErrUnsupported, v.p.TypeID, v.p.Variation, p.EditReason)
		}
	}
	return nil
}
func (m *CapabilityManifest) CheckTerrain(intent editdoc.TerrainIntent) error {
	// A的Shoreline是潜在消费者查询；只有冷拓扑证明整halo无水/岸线才接受，绝不宣布已实现岸线。
	const allowedMask = editdoc.DirtyGeometry | editdoc.DirtyGroundMaterial | editdoc.DirtyPathing | editdoc.DirtyBounds | editdoc.DirtyGroundedObjects | editdoc.DirtyShoreline
	check := func(x0, y0, x1, y1 int) error {
		for y := max(0, y0); y <= min(m.height-2, y1); y++ {
			for x := max(0, x0); x <= min(m.width-2, x1); x++ {
				if !m.allowed[y*(m.width-1)+x] {
					reason := "未实现的作者派生消费者"
					if index := y*(m.width-1) + x; index < len(m.reasons) && m.reasons[index] != "" {
						reason = m.reasons[index]
					}
					return fmt.Errorf("%w：实际高度/法线/阴影halo涉及地块%d,%d：%s", editdoc.ErrUnsupported, x, y, reason)
				}
			}
		}
		return nil
	}
	for _, p := range intent.Points {
		if p.X < 0 || p.Y < 0 || p.X >= m.width || p.Y >= m.height {
			return fmt.Errorf("%w：点越界", editdoc.ErrUnsupported)
		}
		if (p.Before[1]^p.After[1])&0xc0 != 0 || p.Before[2] != p.After[2] || p.Before[3] != p.After[3] || (p.Before[4]^p.After[4])&0xf0 != 0 || (p.Before[5]^p.After[5])&0xe0 != 0 || p.Before[6] != p.After[6] {
			return fmt.Errorf("%w：普通地表变化包含尚未支持的作者位", editdoc.ErrUnsupported)
		}
		if (p.Before[4]^p.After[4])&15 != 0 && int(p.After[4]&15) >= m.groundCount {
			return fmt.Errorf("%w：纹理索引未指向原已驻留表", editdoc.ErrUnsupported)
		}
		// 修改点既影响四邻地面，也影响相邻点法线所读的外圈；不只看初始笔刷。
		if err := check(p.X-2, p.Y-2, p.X+1, p.Y+1); err != nil {
			return err
		}
	}
	for _, chunk := range intent.DirtyChunks {
		if chunk.X < 0 || chunk.Y < 0 || chunk.X*4 >= m.width-1 || chunk.Y*4 >= m.height-1 || chunk.Mask&^allowedMask != 0 {
			return fmt.Errorf("%w：未知派生域或块越界", editdoc.ErrUnsupported)
		}
		if err := check(chunk.X*4-1, chunk.Y*4-1, chunk.X*4+4, chunk.Y*4+4); err != nil {
			return err
		}
	}
	return nil
}
