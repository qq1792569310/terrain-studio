package sceneimport

import (
	"fmt"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/w3e"
)

// 纯政策只消费A同体Plan和调用期View；不在Document/Process锁内查资源或规划宿主BVH。
func (m *CapabilityManifest) checkTerrainPlan(in editdoc.TerrainIntent, legacy ...bool) error {
	legacyHeight := len(legacy) == 1 && legacy[0]
	fail := func(text string) error { return fmt.Errorf("%w：%s", editdoc.ErrUnsupported, text) }
	p := in.Terrain
	if p == nil || m.topologyCatalog == nil || !m.blightReady {
		return fail("完整层级作者目录/荒芜真实准备未安装")
	}
	i := p.Info()
	v, e := in.View.Info()
	if e != nil {
		return e
	}
	catalogReady := i.CatalogKey == m.topologyCatalog.Info().Key
	if current := p.BeforeCatalog(); current != nil && current.Info().Key == i.CatalogKey && current.Info().UniverseKey != (cliff.Key{}) && current.Info().UniverseKey == m.topologyCatalog.Info().UniverseKey {
		catalogReady = true
	}
	if v.DocID != m.docID || v.Width != m.width || v.Height != m.height || v.BaseRevision != i.BaseRevision || i.DocID != m.docID || !catalogReady || p.AfterSurface() == nil || p.AfterBlight() == nil {
		return fail("同体Plan/View/目录身份不符")
	}
	if e = render.CheckTerrainPlanBudget(p); e != nil {
		return e
	}
	if m.specialRequired && !m.specialReady {
		return fail("完整special消费者未准备")
	}
	specialProof := false
	if transition := p.SpecialTransition(); transition != nil {
		t := transition.Info()
		a, b := p.BeforeCatalog(), p.AfterCatalog()
		if !m.specialReady || m.specialUniverseKey == (cliff.Key{}) || t.UniverseKey != m.specialUniverseKey || a == nil || b == nil || t.DocID != i.DocID || t.CommandID != i.CommandID || t.BaseRevision != i.BaseRevision || t.Revision != i.Revision || t.BeforeOrder != i.BeforeOrder || t.AfterOrder != i.AfterOrder || t.BeforeCatalogKey != a.Info().Key || t.AfterCatalogKey != b.Info().Key || p.NativeBefore() == nil || p.NativeAfter() == nil || t.BeforeNativeKey != p.NativeBefore().Info().Key || t.AfterNativeKey != p.NativeAfter().Info().Key {
			return fail("special唯一同体transition的目录/Native/事件身份不符")
		}
		specialProof = true
	}
	specialAuthor := i.Kind == editdoc.TerrainPlanSpecial || i.History && i.HistorySource == editdoc.TerrainHistorySpecial
	if specialAuthor && !specialProof {
		return fail("special作者没有不可伪造transition")
	}
	ramp := i.Kind == editdoc.TerrainPlanRamp || i.Ramp
	wi, hasWater := p.WaterInfo()
	waterAuthor := hasWater && wi.CatalogKey != ([32]byte{}) && (wi.Origin == editdoc.TerrainWaterOriginDeepShallow || wi.Origin == editdoc.TerrainWaterOriginCliffTail)
	if waterAuthor && (!m.waterHeightReady || !m.waterReady || m.waterCatalog != wi.CatalogKey) {
		return fail("原水作者/完整cliff水尾的同源普通水、岸浪消费者未准备")
	}
	if i.Kind == editdoc.TerrainPlanWater && !waterAuthor {
		return fail("深浅水计划缺少真实水作者来源")
	}
	heightMaterialHistory := i.History && i.HistorySource == editdoc.TerrainHistoryHeightMaterial
	if heightMaterialHistory && ramp {
		return fail("高度/材质历史不能携带Ramp作者来源")
	}
	// scheduled历史用Topology计划维护派生；准入仍核文档封存的原作者来源及真实7B。
	cliffAuthor := i.Kind == editdoc.TerrainPlanTopology && !heightMaterialHistory && !specialAuthor
	if ramp && (m.materials == nil || !m.waterReady || i.MaterialUniverseKey != cliff.Key(m.materials.Info().Key)) {
		return fail("完整Ramp材质/普通水消费者未准备或不同源")
	}
	seen := map[[2]int]bool{}
	for _, point := range in.Points {
		xy := [2]int{point.X, point.Y}
		if point.X < 0 || point.Y < 0 || point.X >= m.width || point.Y >= m.height || seen[xy] {
			return fail("净证越界或重复")
		}
		seen[xy] = true
		a, b, e := in.View.Point(point.X, point.Y)
		if e != nil {
			return e
		}
		if a != point.Before || b != point.After {
			return fail("净证与真实View不符")
		}
		blocked := byte(0xd0)
		if ramp {
			blocked = 0x40
		}
		if waterAuthor {
			blocked = 0
		}
		changedBlocked := (a[4] ^ b[4]) & blocked
		if specialProof && p.SpecialTransition().AllowsRampChange(cliff.PointChange{Index: cliff.PointID(point.Y*m.width + point.X), Before: a, After: b}) {
			changedBlocked &^= 0x10
		}
		if (a[1]^b[1])&0xc0 != 0 || (a[3]^b[3])&0xc0 != 0 || !waterAuthor && (a[2] != b[2] || a[3] != b[3]) || changedBlocked != 0 {
			return fail("尚未支持的作者位")
		}
		if (i.Kind != editdoc.TerrainPlanTopology || heightMaterialHistory) && !specialAuthor && !ramp && !waterAuthor && ((a[5]^b[5])&0xe0 != 0 || a[6] != b[6]) {
			return fail("普通计划不能伪装层级作者位")
		}
		if !ramp && !waterAuthor && (a[4]^b[4])&15 != 0 && int(b[4]&15) >= m.groundCount {
			return fail("作者纹理不在原表")
		}
	}
	checkCell := func(id cliff.CellID) error {
		if uint64(id) >= uint64(m.width-1)*uint64(m.height-1) {
			return fail("完整资格cell越界")
		}
		index := int(id)
		if index >= len(m.heightAllowed) || index >= len(m.heightReasons) {
			return fail("完整静态消费者域未准备")
		}
		if ramp {
			if index >= len(m.rampAllowed) || !m.rampAllowed[index] {
				return fail("Ramp静态消费者未闭")
			}
		} else if !m.heightAllowed[index] {
			return fail("静态消费者未闭：" + m.heightReasons[index])
		}
		x, y := index%(m.width-1), index/(m.width-1)
		for _, xy := range [4][2]int{{x, y}, {x + 1, y}, {x, y + 1}, {x + 1, y + 1}} {
			a, b, e := in.View.Project(xy[0], xy[1], [7]byte{0, 0, 0, 0, 0x70, 0, 0})
			if e != nil {
				return e
			}
			if (a[4]|b[4])&w3e.WaterFlag != 0 && (legacyHeight || !m.waterHeightReady || !ramp && cliffAuthor && !waterAuthor) {
				return fail("水/岸浪消费者未准备或缺少完整cliff水尾来源")
			}
			if !ramp && cliffAuthor && !waterAuthor && (a[4]|b[4])&w3e.RampFlag != 0 {
				return fail("本批只开放无ramp干陆层级作者")
			}
			if !ramp && !cliffAuthor && (a[4]|b[4])&0x20 != 0 {
				// 原高度作者门保持；纯材质不因此被永久冷表烙印。
				for _, net := range in.Points {
					if net.Before[0] != net.After[0] || (net.Before[1]^net.After[1])&63 != 0 {
						return fail("荒芜高度作者消费者未闭")
					}
				}
			}
		}
		return m.checkShoreSelection(in.View, x, y, p)
	}
	if e = p.QualificationCells(checkCell); e != nil {
		return e
	}
	if e = p.QualificationPoints(func(id cliff.PointID) error {
		if uint64(id) >= uint64(m.width)*uint64(m.height) {
			return fail("完整资格point越界")
		}
		x, y := int(id)%m.width, int(id)/m.width
		for cy := max(0, y-1); cy <= min(m.height-2, y); cy++ {
			for cx := max(0, x-1); cx <= min(m.width-2, x); cx++ {
				if e := checkCell(cliff.CellID(cy*(m.width-1) + cx)); e != nil {
					return e
				}
			}
		}
		return nil
	}); e != nil {
		return e
	}
	cw, ch := (m.width-2)/4+1, (m.height-2)/4+1
	return p.QualificationChunks(func(id cliff.ChunkID) error {
		if uint64(id) >= uint64(cw)*uint64(ch) {
			return fail("完整资格chunk越界")
		}
		x, y := int(id)%cw, int(id)/cw
		for cy := y * 4; cy <= min(m.height-2, y*4+3); cy++ {
			for cx := x * 4; cx <= min(m.width-2, x*4+3); cx++ {
				if e := checkCell(cliff.CellID(cy*(m.width-1) + cx)); e != nil {
					return e
				}
			}
		}
		return nil
	})
}
