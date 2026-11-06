package sceneimport

import (
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"strings"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/slk"
)

// RampMaterialSource属于一次成功的私有冷包；发布后不改来源、规则或行序。
type RampMaterialSource struct {
	Rule        editdoc.GroundMaterialRule
	Dir, File   string
	TableSource ResourceSource
	Fields      []CliffFieldSource
}
type PreparedRamp struct {
	Universe *editdoc.MaterialUniverse
	Bindings []render.TopologyGroundBinding
	Sources  []RampMaterialSource
	// Shadowed保因地图同名成员遮蔽成NULL而未进完整目录的地表行ID。
	Shadowed [][4]byte
}

func (p *Prepared) RampReady() bool {
	return p.TopologyReady() && p.Cliffs.Topology.WaterReady && p.Ramp != nil && p.Ramp.Universe != nil && p.Scene.TerrainMaterials != nil && p.Scene.TerrainMaterials.Universe == p.Ramp.Universe
}

// 记录真实Terrain表来源，供同次准备的作者规则核对。
func (i *importer) rampTerrainTable(b *cliffBuilder) (*slk.Table, error) {
	raw, err := i.terrainRead(`TerrainArt\Terrain.slk`, b.preparation)
	if err != nil {
		return nil, err
	}
	b.preparation.step("ramp-terrain-table-parse")
	i.rampTerrainSource = i.source(`TerrainArt\Terrain.slk`)
	return slk.Parse(raw)
}

func rampGroundProfileKey(p render.GroundProfile) [32]byte {
	h := sha256.New()
	h.Write([]byte("v3/ramp-ground-profile/1\x00"))
	_ = binary.Write(h, binary.LittleEndian, p)
	var key [32]byte
	copy(key[:], h.Sum(nil))
	return key
}

// errRampMapShadowNull：地图自带同名成员遮住客户端纹理，但其正文不是扩展名对应的原构造格式
// （如TGA正文存成.blp），原CTexture按扩展名构造得NULL；该行在本图没有可构造来源。
var errRampMapShadowNull = errors.New("地图同名成员正文不符原构造格式")

func (i *importer) prepareRampMaterials(p *Prepared, table *slk.Table, b *cliffBuilder) error {
	if table == nil || len(table.Columns) < 2 || len(table.Rows) == 0 {
		return errors.New("完整材质表为空")
	}
	b.preparation.step("ramp-material-directory")
	rows := make([]editdoc.GroundMaterialRule, 0, len(table.Rows))
	sources := make([]RampMaterialSource, 0, len(table.Rows))
	bindings := make([]render.TopologyGroundBinding, 0, len(table.Rows))
	var shadowed [][4]byte
	seen := make(map[[4]byte]bool, len(table.Rows))
	column := strings.ToLower(table.Columns[1])
	profile := rampGroundProfileKey(p.Scene.GroundProfile)
	tableSource := i.source(`TerrainArt\Terrain.slk`)
	w := cliffHashWriter{sha256.New()}
	w.text("v3/ramp-material-master/1")
	w.text(p.Rules.ID)
	w.source(tableSource)
	w.fixed(profile)
	for rowIndex, original := range table.Rows {
		text := original[column]
		if len(text) != 4 {
			return fmt.Errorf("完整材质ID不是精确四字：%q", text)
		}
		var id [4]byte
		copy(id[:], text)
		if seen[id] {
			continue
		}
		seen[id] = true
		row := table.ByID[text]
		if row == nil {
			return fmt.Errorf("完整材质%s缺精确行", id)
		}
		rule := editdoc.GroundMaterialRule{ID: id, ProfileKey: profile}
		for _, field := range []struct {
			name string
			dst  *int32
		}{{"buildable", &rule.Buildable}, {"walkable", &rule.Walkable}, {"flyable", &rule.Flyable}, {"blightpri", &rule.BlightPriority}} {
			v, e := strictSLKInt(row, field.name)
			if e != nil {
				return fmt.Errorf("完整材质%s：%w", id, e)
			}
			*field.dst = v
		}
		dir, file := row["dir"], row["file"]
		if dir == "" || file == "" {
			return fmt.Errorf("完整材质%s缺真实dir/file", id)
		}
		texture, object, e := b.ground(id, dir, file)
		if errors.Is(e, errRampMapShadowNull) {
			// 表头行已在开图严格加载；此处只排除无可构造来源的候选行。
			shadowed = append(shadowed, id)
			continue
		}
		if e != nil {
			return e
		}
		binding, e := b.topologyGroundObject(object, texture.Texture)
		if e != nil {
			return e
		}
		rule.SourceKey = [32]byte(binding.SourceKey)
		rule.ObjectKey = [32]byte(object)
		rule.TextureKey = [32]byte(texture.Texture)
		bindings = append(bindings, render.TopologyGroundBinding{Ground: texture, ObjectKey: object, SourceKey: binding.SourceKey, ProfileKey: render.LogicalSourceKey(profile)})
		fields := make([]CliffFieldSource, 0, 6)
		for _, key := range []string{"dir", "file", "buildable", "walkable", "flyable", "blightpri"} {
			cell, _ := table.Cell(text, key)
			fields = append(fields, CliffFieldSource{PaletteIndex: uint32(rowIndex), ID: text, Field: key, State: "parsed", Raw: row[key], Effective: row[key], Cell: cell, Resource: tableSource})
			w.text(key)
			w.text(cell.Token)
			w.text(row[key])
		}
		sources = append(sources, RampMaterialSource{Rule: rule, Dir: dir, File: file, TableSource: tableSource, Fields: fields})
		rows = append(rows, rule)
		w.fixed(rule)
	}
	var source [32]byte
	copy(source[:], w.h.Sum(nil))
	universe, err := editdoc.NewMaterialUniverse(editdoc.MaterialUniverseInput{RulesID: p.Rules.ID, SourceKey: source, Rows: rows})
	if err != nil {
		return err
	}
	palette := append([][4]byte(nil), p.Terrain.GroundIDs...)
	key := rampPaletteKey(palette)
	p.Ramp = &PreparedRamp{Universe: universe, Bindings: bindings, Sources: sources, Shadowed: shadowed}
	known := make([]cliff.FourCC, 0, len(rows))
	for _, row := range rows {
		known = append(known, cliff.FourCC(row.ID))
	}
	var unbound [][4]byte
	for _, id := range unusedUnknownGround(p.Terrain, known) {
		unbound = append(unbound, [4]byte(id))
	}
	p.Scene.TerrainMaterials = &render.TerrainMaterialState{Universe: universe, PaletteKey: key, GroundIDs: palette, Bindings: bindings, Unbound: unbound}
	bindRampPathingRules(p, rows)
	return nil
}

func rampPaletteKey(ids [][4]byte) cliff.Key {
	h := sha256.New()
	h.Write([]byte("R11/Palette/1"))
	h.Write(binary.LittleEndian.AppendUint32(nil, uint32(len(ids))))
	for _, id := range ids {
		h.Write(id[:])
	}
	var key cliff.Key
	copy(key[:], h.Sum(nil))
	return key
}

func rampHasWater(points []byte) bool {
	for j := 4; j < len(points); j += 7 {
		if points[j]&0x40 != 0 {
			return true
		}
	}
	return false
}
