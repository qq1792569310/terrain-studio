package sceneimport

import (
	"errors"
	"fmt"
	"math"
	"path"
	"strings"
	"sync/atomic"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/slk"
	"terrainstudiokaijuv3/internal/war3/texture"
	"terrainstudiokaijuv3/internal/war3/w3e"
)

type CapabilityStats struct {
	CliffsPrepared                                              bool
	HeightSupportedCells                                        int
	HeightRejected                                              map[string]int
	HeightSupportedExamples                                     [][2]int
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
	docID              string
	width, height      int
	groundCount        int
	allowed            []bool
	reasons            []string
	heightAllowed      []bool
	heightReasons      []string
	heightDependencies *cliff.HeightDependencies
	topologyCatalog    *cliff.TopologyCatalog
	materials          *editdoc.MaterialUniverse
	rampAllowed        []bool
	rampReasons        []string
	waterReady         bool
	waterCatalog       [32]byte
	waterHeightReady   bool
	shore              *PreparedShore
	blightReady        bool
	specialRequired    bool
	specialReady       bool
	specialUniverseKey cliff.Key
	profiles           map[profileKey]Profile
	stats              CapabilityStats
}

// PolicyHolder初次发布后保地形准入；对象目录仅通过同Doc当前清单的显式交换追加。
type PolicyHolder struct {
	value        atomic.Pointer[CapabilityManifest]
	legacyHeight atomic.Bool
}

func (h *PolicyHolder) Publish(m *CapabilityManifest) error {
	if m == nil || !h.value.CompareAndSwap(nil, m) {
		return errors.New("能力清单为空或已发布")
	}
	return nil
}

// 只交换对象目录候选，不重新计算地形资格；调用方以已接纳资源对应的当前清单做CAS。
func (h *PolicyHolder) ReplaceProfiles(previous, next *CapabilityManifest) error {
	if h == nil || previous == nil || next == nil || previous.docID == "" || previous.docID != next.docID || !h.value.CompareAndSwap(previous, next) {
		return errors.New("对象能力清单不是同Doc当前候选")
	}
	return nil
}

func (m *CapabilityManifest) withProfile(profile Profile) *CapabilityManifest {
	next := *m
	next.profiles = make(map[profileKey]Profile, len(m.profiles)+1)
	for key, value := range m.profiles {
		next.profiles[key] = value
	}
	next.profiles[profileKey{profile.TypeID, profile.Variation}] = profile
	next.stats.TotalProfiles = len(next.profiles)
	if profile.Editable {
		next.stats.EditableProfiles++
	}
	return &next
}
func (h *PolicyHolder) Terrain(v editdoc.TerrainIntent) error {
	m := h.value.Load()
	if m == nil {
		return fmt.Errorf("%w：资源能力尚未准备", editdoc.ErrUnsupported)
	}
	return m.checkTerrain(v, h.legacyHeight.Load())
}

// 仅作者worker包围真实Apply；memo/CAS/Noop仍先由Document处理，政策只检查真正新候选。
// 该标记不进入公众DTO或规则，不包围Undo/Redo，也不改变已发布manifest。
func (h *PolicyHolder) WithLegacyHeight(apply func() error) error {
	if h == nil {
		return apply()
	}
	if !h.legacyHeight.CompareAndSwap(false, true) {
		return editdoc.ErrBusy
	}
	defer h.legacyHeight.Store(false)
	return apply()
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
	out.HeightRejected = map[string]int{}
	for k, v := range m.stats.HeightRejected {
		out.HeightRejected[k] = v
	}
	out.HeightSupportedExamples = append([][2]int(nil), m.stats.HeightSupportedExamples...)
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
func (i *importer) newCapabilityManifest(seed editdoc.SceneSeed, profiles []Profile, prepared ...capabilityPreparation) (*CapabilityManifest, error) {
	t := seed.Terrain
	if t.Width < 2 || t.Height < 2 || len(t.Points) != t.Width*t.Height*7 {
		return nil, errors.New("能力清单地形长度无效")
	}
	m := &CapabilityManifest{docID: seed.DocID, width: t.Width, height: t.Height, groundCount: min(16, len(t.GroundIDs)), profiles: map[profileKey]Profile{}, allowed: make([]bool, (t.Width-1)*(t.Height-1)), reasons: make([]string, (t.Width-1)*(t.Height-1)), stats: CapabilityStats{TotalCells: (t.Width - 1) * (t.Height - 1), TotalProfiles: len(profiles), Rejected: map[string]int{}}}
	var ready *PreparedCliffs
	if len(prepared) > 0 {
		m.waterHeightReady = prepared[0].Water != nil && prepared[0].Shore.RuntimeReady()
		if prepared[0].Water != nil {
			m.waterCatalog = [32]byte(prepared[0].Water.Source.Phase.CatalogHash)
		}
		m.shore = prepared[0].Shore
		ready = prepared[0].Cliffs
	}
	if ready != nil {
		if ready.Topology != nil {
			m.topologyCatalog = ready.Topology.Catalog
			m.materials = ready.Topology.Materials
			m.waterReady = ready.Topology.WaterReady
			if m.materials != nil {
				m.rampAllowed = make([]bool, len(m.allowed))
				m.rampReasons = make([]string, len(m.allowed))
				for j := range m.rampAllowed {
					m.rampAllowed[j] = true
				}
			}
		}
		if ready.State == nil || ready.Ground == nil || ready.State.Info().GroundStamp.DocumentID != seed.DocID || ready.State.Info().GroundStamp.Revision != seed.Revision {
			return nil, errors.New("height准入缺少同版完整崖坡准备")
		}
		m.heightDependencies = ready.State.HeightDependencies()
		if m.heightDependencies == nil {
			return nil, errors.New("height静态依赖未准备")
		}
		m.heightAllowed = make([]bool, len(m.allowed))
		m.heightReasons = make([]string, len(m.allowed))
		m.stats.CliffsPrepared = true
	}
	if len(prepared) > 0 {
		m.blightReady = prepared[0].blightReady(seed)
		m.specialRequired = prepared[0].Special != nil || ready != nil && ready.State.SpecialRuntime() != nil
		m.specialReady = prepared[0].specialReady(seed)
		if prepared[0].SpecialUniverse != nil {
			m.specialUniverseKey = prepared[0].SpecialUniverse.ResourceUniverseKey()
		}
		if m.specialRequired && !m.specialReady {
			return nil, fmt.Errorf("%w：特殊地形未以同一完整准备体接入能力清单", editdoc.ErrUnsupported)
		}
	}
	for _, p := range profiles {
		m.profiles[profileKey{p.TypeID, p.Variation}] = p
		if p.Editable {
			m.stats.EditableProfiles++
		}
	}
	point := func(x, y int) ([7]byte, error) {
		if len(prepared) != 0 && prepared[0].Native != nil {
			return prepared[0].Native.ProjectAuthor(uint32(y*t.Width+x), [7]byte{0, 0, 0, 0, w3e.WaterFlag | w3e.RampFlag, 0, 15})
		}
		var p [7]byte
		copy(p[:], t.Points[(y*t.Width+x)*7:(y*t.Width+x+1)*7])
		return p, nil
	}
	for y := 0; y < t.Height-1; y++ {
		for x := 0; x < t.Width-1; x++ {
			reason := ""
			heightReason := ""
			first, firstErr := point(x, y)
			layer := first[6] & 15
			if firstErr != nil {
				reason, heightReason = firstErr.Error(), firstErr.Error()
			}
			for _, xy := range [][2]int{{x, y}, {x + 1, y}, {x, y + 1}, {x + 1, y + 1}} {
				p, err := point(xy[0], xy[1])
				if err != nil {
					reason, heightReason = err.Error(), err.Error()
					continue
				}
				if p[4]&w3e.WaterFlag != 0 && !m.waterHeightReady {
					heightReason = "水/岸线作者门保持，仅允许干陆高度及普通水派生"
				}
				switch {
				case p[4]&w3e.RampFlag != 0:
					reason = "坡道派生尚未支持"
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
			if ready != nil {
				m.heightAllowed[y*(t.Width-1)+x] = heightReason == ""
				m.heightReasons[y*(t.Width-1)+x] = heightReason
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
		origin := [2]float32{t.CenterX, t.CenterY}
		if ready != nil {
			origin = [2]float32(ready.State.Layout().NativeOrigin())
		}
		bounds, err := i.shadowInfluence(p.Shadow, object.Position, t, origin)
		if err != nil {
			m.blockAll("固定影子正文/范围未证：" + err.Error())
			continue
		}
		m.blockRect(bounds, "固定bshd接收域尚未支持")
	}
	// special的pathing footprint不裁剪5F2FD0真实模型XY读取；任意实际记录都不新增R6高度许可。
	// 这项新资料不追溯收紧R5原合法干陆域：恢复原表、原完整halo和原dirty资格。
	if ready != nil && len(ready.Manifest.Special) > 0 && !m.specialReady {
		m.heightDependencies = nil
		for n, allowed := range m.allowed {
			m.heightAllowed[n] = allowed
			if allowed {
				m.heightReasons[n] = ""
			} else {
				m.heightReasons[n] = "特殊terrain模型height消费者未闭，本批不增加许可：" + m.reasons[n]
			}
		}
	}
	for _, allowed := range m.allowed {
		if allowed {
			m.stats.SupportedCells++
		}
	}
	m.stats.HeightRejected = map[string]int{}
	if ready != nil {
		for n, allowed := range m.heightAllowed {
			if allowed {
				m.stats.HeightSupportedCells++
			} else {
				m.stats.HeightRejected[m.heightReasons[n]]++
			}
		}
	} else {
		m.stats.HeightSupportedCells = m.stats.SupportedCells
	}
	for y := 0; y < t.Height-1 && len(m.stats.SupportedExamples) < 16; y += 4 {
		for x := 0; x < t.Width-1 && len(m.stats.SupportedExamples) < 16; x += 4 {
			px, py := min(x+2, t.Width-1), min(y+2, t.Height-1)
			if m.checkRect(px-2, py-2, px+1, py+1, false) == nil && m.checkRect(x/4*4-1, y/4*4-1, x/4*4+4, y/4*4+4, false) == nil {
				m.stats.SupportedExamples = append(m.stats.SupportedExamples, [2]int{px, py})
			}
		}
	}
	for y := 0; y < t.Height-1 && len(m.stats.HeightSupportedExamples) < 16; y += 4 {
		for x := 0; x < t.Width-1 && len(m.stats.HeightSupportedExamples) < 16; x += 4 {
			px, py := min(x+2, t.Width-1), min(y+2, t.Height-1)
			if m.checkHeightClosure([]cliff.PointID{cliff.PointID(py*t.Width + px)}) == nil {
				m.stats.HeightSupportedExamples = append(m.stats.HeightSupportedExamples, [2]int{px, py})
			}
		}
	}
	return m, nil
}
func (m *CapabilityManifest) blockAll(reason string) {
	m.blockHeightAll(reason)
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
			if len(m.rampAllowed) > n {
				m.rampAllowed[n] = false
				m.rampReasons[n] = reason
			}
			if len(m.heightAllowed) > n {
				m.heightAllowed[n] = false
				m.heightReasons[n] = reason
			}
			if m.allowed[n] {
				m.allowed[n] = false
				m.reasons[n] = reason
				m.stats.Rejected[reason]++
			}
		}
	}
}
func (m *CapabilityManifest) blockHeightAll(reason string) {
	for n := range m.rampAllowed {
		m.rampAllowed[n] = false
		m.rampReasons[n] = reason
	}
	for n := range m.heightAllowed {
		m.heightAllowed[n] = false
		m.heightReasons[n] = reason
	}
}
func (m *CapabilityManifest) checkCell(x, y int, height bool) error {
	if x < 0 || y < 0 || x >= m.width-1 || y >= m.height-1 {
		return nil
	}
	i := y*(m.width-1) + x
	allowed, reasons := m.allowed, m.reasons
	if height && len(m.heightAllowed) != 0 {
		allowed, reasons = m.heightAllowed, m.heightReasons
	}
	if i >= len(allowed) || !allowed[i] {
		reason := "未实现的实际作者消费者"
		if i < len(reasons) && reasons[i] != "" {
			reason = reasons[i]
		}
		return fmt.Errorf("%w：地块%d,%d：%s", editdoc.ErrUnsupported, x, y, reason)
	}
	return nil
}
func (m *CapabilityManifest) checkRect(x0, y0, x1, y1 int, height bool) error {
	for y := max(0, y0); y <= min(m.height-2, y1); y++ {
		for x := max(0, x0); x <= min(m.width-2, x1); x++ {
			if e := m.checkCell(x, y, height); e != nil {
				return e
			}
		}
	}
	return nil
}
func (m *CapabilityManifest) checkHeightClosure(points []cliff.PointID) error {
	if m.heightDependencies == nil {
		for _, p := range points {
			if uint64(p) >= uint64(m.width)*uint64(m.height) {
				return fmt.Errorf("%w：高度点越界", editdoc.ErrUnsupported)
			}
			x, y := int(p)%m.width, int(p)/m.width
			if e := m.checkRect(x-2, y-2, x+1, y+1, true); e != nil {
				return e
			}
		}
		return nil
	}
	closure, e := m.heightDependencies.Query(points)
	if e != nil {
		return fmt.Errorf("%w：完整高度闭包：%w", editdoc.ErrUnsupported, e)
	}
	for _, id := range closure.QualificationCells {
		if uint64(id) >= uint64(m.width-1)*uint64(m.height-1) {
			return errors.New("高度资格闭包返回越界cell")
		}
		if e = m.checkCell(int(id)%(m.width-1), int(id)/(m.width-1), true); e != nil {
			return e
		}
	}
	for _, id := range closure.QualificationPoints {
		if uint64(id) >= uint64(m.width)*uint64(m.height) {
			return errors.New("高度资格闭包返回越界point")
		}
		x, y := int(id)%m.width, int(id)/m.width
		if e = m.checkRect(x-1, y-1, x, y, true); e != nil {
			return e
		}
	}
	for _, id := range closure.QualificationChunks {
		cw := (m.width-2)/4 + 1
		ch := (m.height-2)/4 + 1
		if uint64(id) >= uint64(cw)*uint64(ch) {
			return errors.New("高度资格闭包返回越界chunk")
		}
		x, y := int(id)%cw, int(id)/cw
		if e = m.checkRect(x*4, y*4, x*4+3, y*4+3, true); e != nil {
			return e
		}
	}
	return nil
}
func (i *importer) shadowInfluence(name string, position [3]float32, t editdoc.TerrainSeed, origins ...[2]float32) ([4]int, error) {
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
		origin := [2]float32{t.CenterX, t.CenterY}
		if len(origins) > 0 {
			origin = origins[0]
		}
		x := math.Trunc((float64(position[0])-float64(origin[0]))/32) - float64(ax)
		y := math.Trunc((float64(position[1])-float64(origin[1]))/32) - float64(ay)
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
