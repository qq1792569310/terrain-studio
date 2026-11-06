package sceneimport

import (
	"fmt"
	"slices"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/slk"
)

// palette-edge：原图地面／崖表头里没有点引用的未知行不准备资源、不进候选，保存仍按原表头字节写回；
// 被点引用的行仍须在Terrain.slk／CliffTypes.slk内真实存在。

// groundIndexUsed按W3E点byte4低4位统计被引用的地面表下标；越出表长的下标走stock，不算引用表行。
func groundIndexUsed(points []byte) [16]bool {
	var used [16]bool
	for q := 4; q < len(points); q += 7 {
		used[points[q]&15] = true
	}
	return used
}

// unusedUnknownGround返回原表头里不在known（Terrain.slk实际行）且无点引用的地面ID。崖目录要求
// 表头每行都在Ground池内；这些行只作池成员登记，不准备纹理、不进材质universe与候选。
func unusedUnknownGround(t editdoc.TerrainSeed, known []cliff.FourCC) []cliff.FourCC {
	in := map[cliff.FourCC]bool{}
	for _, id := range known {
		in[id] = true
	}
	used := groundIndexUsed(t.Points)
	var out []cliff.FourCC
	for index, id := range t.GroundIDs {
		if q := cliff.FourCC(id); !in[q] && (index >= 16 || !used[index]) {
			in[q] = true
			out = append(out, q)
		}
	}
	return out
}

// cliffRowAlias：崖表头行ID不在CliffTypes时的取行替身。原KKWE按ID取行（4F73D0→4F7110）缺行返回NULL，
// 崖模型/坡道/纹理/display消费者（50A480、57DFB0、5A8810、5804E0）整格跳过并报"Invalid cliff ID"，
// 被引用的空崖行在原编辑器里成洞。V3政策：全零ID（空崖行）与无点引用的未知行按表头首个真实存在的
// 崖型取模型/坡道/纹理/地面字段（同底图同族崖体；原坡道取行亦以类型0兜底15哨兵），表头ID与字节不变；
// 被点引用的未知非空ID仍按缺行失败。
func cliffRowAlias(table *slk.Table, ids [][4]byte, points []byte) map[[4]byte]string {
	if table == nil {
		return nil
	}
	target := ""
	for _, id := range ids {
		if table.Row(string(id[:])) != nil {
			target = string(id[:])
			break
		}
	}
	if target == "" {
		return nil
	}
	var used [16]bool
	for q := 6; q < len(points); q += 7 {
		used[points[q]>>4] = true
	}
	var out map[[4]byte]string
	for index, id := range ids {
		if table.Row(string(id[:])) == nil && (id == [4]byte{} || index >= 15 || !used[index]) {
			if out == nil {
				out = map[[4]byte]string{}
			}
			out[id] = target
		}
	}
	return out
}

// cliffTileReason：Master崖型行的GroundTile/UpperTile不在完整材质目录时返回不可选原因。
// 追加该崖型后display会把该地表追加进地面表，paletteDelta必按非universe材质拒绝；
// 冷封的universe Failures早于材质目录且参与目录身份，故在候选与报价处按材质目录判定。
func (p *Prepared) cliffTileReason(id [4]byte) string {
	row, ok := p.Cliffs.Topology.Universe.Rows[id]
	if !ok {
		return ""
	}
	for _, tile := range []cliff.CliffTileField{row.GroundTile, row.UpperTile} {
		if tile.Kind != cliff.CliffTileID || tile.ID == (cliff.FourCC{}) {
			continue
		}
		if _, ok := p.Ramp.Universe.Rule([4]byte(tile.ID)); ok {
			continue
		}
		if slices.Contains(p.Ramp.Shadowed, [4]byte(tile.ID)) {
			return fmt.Sprintf("所需地表行%s被地图同名成员遮蔽，不在完整目录", tile.ID)
		}
		return fmt.Sprintf("所需地表行%s不在完整目录", tile.ID)
	}
	return ""
}
