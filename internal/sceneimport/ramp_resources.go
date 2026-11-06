package sceneimport

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"path"
	"strings"
	"unsafe"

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
	Universe   *editdoc.MaterialUniverse
	Bindings   []render.TopologyGroundBinding
	Sources    []RampMaterialSource
	OwnedBytes uint64
	// Shadowed：因地图同名成员遮蔽成NULL而未进完整目录的地表行ID（目录账已按行预扣）。
	Shadowed [][4]byte
}

func (p *Prepared) RampReady() bool {
	return p.TopologyReady() && p.Cliffs.Topology.WaterReady && p.Ramp != nil && p.Ramp.Universe != nil && p.Scene.TerrainMaterials != nil && p.Scene.TerrainMaterials.Universe == p.Ramp.Universe
}

// Terrain表本身也先扣parse目录，不在完整包分叉之后留一个无账的SLK。
func (i *importer) rampTerrainTable(b *cliffBuilder) (*slk.Table, error) {
	raw, inputHeld, err := i.cliffBudgetRead(`TerrainArt\Terrain.slk`, b.budget)
	if err != nil {
		return nil, err
	}
	defer b.budget.refund(inputHeld)
	// 行/单元格上界不依赖未解析的坐标：每条C行最多新增一个row与cell。
	// 含原字符串、lines/fields、两层中间map、最终四个索引和CellInfo；稀疏X4096另扣。
	records := uint64(bytes.Count(raw, []byte("\n")) + 1)
	n, err := topologyMemoryBytes(topologyMemoryPart{uint64(len(raw)), 4}, topologyMemoryPart{records, 1024}, topologyMemoryPart{4097, uint64(unsafe.Sizeof(""))}, topologyMemoryPart{1, uint64(unsafe.Sizeof(slk.Table{})) + 512})
	if err != nil {
		return nil, err
	}
	if err = b.budget.reserve("ramp-terrain-table-parse", "TerrainArt/Terrain.slk", n); err != nil {
		return nil, err
	}
	b.budget.step("ramp-terrain-table-parse")
	i.rampTableParseBytes = n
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

// 预留下一次真正decode的临时输入/解码副本，解码后整笔退还。
// 已有cliffTextureLevels仍逐级扣真实RGBA；这里不能拿约54MiB替代实际头。
// 冷目录不建atlas；上传副本归渲染器（JPEG地表首绘才建），与原表地表一样不计入本账。
func (b *cliffBuilder) rampTextureWorkspace(dir, file string) (temporary uint64, result error) {
	base := strings.TrimSuffix(strings.ReplaceAll(strings.TrimRight(dir, `\/`)+`\`+file, `\`, "/"), path.Ext(file))
	shadowed := false
	for _, ext := range []string{".tga", ".blp"} {
		name := base + ext
		raw, inputHeld, err := b.importer.cliffTextureBudgetRead(name, b.budget)
		if errors.Is(err, ErrMissing) {
			continue
		}
		if err != nil {
			return 0, err
		}
		if waterTextureProbe(name, raw) != nil {
			b.budget.refund(inputHeld)
			shadowed = shadowed || b.importer.source(name).Source == "map"
			continue
		}
		defer b.budget.refund(inputHeld)
		var w, h uint64
		if ext == ".blp" {
			w, h = uint64(binary.LittleEndian.Uint32(raw[12:])), uint64(binary.LittleEndian.Uint32(raw[16:]))
			for w > 512 || h > 512 {
				w, h = max(uint64(1), w/2), max(uint64(1), h/2)
			}
		} else {
			w, h, err = waterTGAHeader(name, raw)
			if err != nil {
				return 0, err
			}
		}
		baseBytes, err := waterRGBABytes(w, h)
		if err != nil {
			return 0, err
		}
		all := baseBytes
		if ext == ".blp" {
			for w > 1 || h > 1 {
				w, h = max(uint64(1), w/2), max(uint64(1), h/2)
				n, e := waterRGBABytes(w, h)
				if e != nil {
					return 0, e
				}
				all, e = cliffAdd(all, n)
				if e != nil {
					return 0, e
				}
			}
		}
		temporary, err = cliffMul(all, 2)
		if err != nil {
			return 0, err
		}
		input, err := cliffMul(uint64(len(raw)), 2)
		if err != nil {
			return 0, err
		}
		temporary, err = cliffAdd(temporary, input)
		if err != nil {
			return 0, err
		}
		if err = b.budget.reserve("ramp-ground-decode-and-upload", name, temporary); err != nil {
			return 0, err
		}
		b.budget.step("ramp-ground-decode-and-upload")
		return temporary, nil
	}
	if shadowed {
		return 0, fmt.Errorf("%w：完整坡道材质%s/%s缺原可构造纹理（%w）", ErrMissing, dir, file, errRampMapShadowNull)
	}
	return 0, fmt.Errorf("%w：完整坡道材质%s/%s缺原可构造纹理", ErrMissing, dir, file)
}

// 原表地表先于可选完整目录首次解码；该临时峰值不能由后面的Master扣账追认。
// 真实RGBA由builder原账保留；附加工作区在解码后释放。
func (b *cliffBuilder) rampPreviewGround(id [4]byte, dir, file string) (render.GroundTexture, cliff.TextureObjectKey, error) {
	temporary, err := b.rampTextureWorkspace(dir, file)
	if err != nil {
		return render.GroundTexture{}, cliff.TextureObjectKey{}, err
	}
	defer b.budget.refund(temporary)
	return b.ground(id, dir, file)
}

func (i *importer) prepareRampMaterials(p *Prepared, table *slk.Table, b *cliffBuilder) error {
	if table == nil || len(table.Columns) < 2 || len(table.Rows) == 0 {
		return errors.New("完整材质表为空")
	}
	count := uint64(len(table.Rows))
	storage, err := topologyMemoryBytes(topologyMemoryPart{count, 2 * uint64(unsafe.Sizeof(editdoc.GroundMaterialRule{}))}, topologyMemoryPart{count, uint64(unsafe.Sizeof(RampMaterialSource{})) + 6*uint64(unsafe.Sizeof(CliffFieldSource{})) + 256}, topologyMemoryPart{count, uint64(unsafe.Sizeof(render.TopologyGroundBinding{})) + uint64(unsafe.Sizeof(editdoc.GroundPathingRule{}))}, topologyMapPart(len(table.Rows), unsafe.Sizeof([4]byte{}), unsafe.Sizeof(true)), topologyMemoryPart{1, 4096}, topologyMemoryPart{uint64(len(p.Terrain.GroundIDs)) + count, 32})
	if err != nil {
		return err
	}
	if err = b.budget.reserve("ramp-material-directory", "TerrainArt/Terrain.slk", storage); err != nil {
		return err
	}
	b.budget.step("ramp-material-directory")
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
		textBytes := uint64(len(text) + len(dir) + len(file))
		for _, key := range []string{"buildable", "walkable", "flyable", "blightpri", "dir", "file"} {
			if cell, ok := table.Cell(text, key); ok {
				textBytes += uint64(len(cell.Token) + len(row[key]) + len(key))
			}
		}
		if err = b.budget.reserve("ramp-material-fields", text, textBytes); err != nil {
			return err
		}
		temporary, e := b.rampTextureWorkspace(dir, file)
		if errors.Is(e, errRampMapShadowNull) {
			// 表头行已在开图循环严格加载，到此的只是未在本图地面表的候选；本图无可构造来源，不进完整目录。
			b.budget.refund(textBytes)
			shadowed = append(shadowed, id)
			continue
		}
		if e != nil {
			return e
		}
		texture, object, e := b.ground(id, dir, file)
		b.budget.refund(temporary)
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
	// NewMaterialUniverse复制行与精确索引，目录已在调用前按双份行/maps扣账。
	universe, err := editdoc.NewMaterialUniverse(editdoc.MaterialUniverseInput{RulesID: p.Rules.ID, SourceKey: source, Rows: rows, MaxOwnedBytes: min(b.budget.limit, storage)})
	if err != nil {
		return err
	}
	palette := append([][4]byte(nil), p.Terrain.GroundIDs...)
	key := rampPaletteKey(palette)
	p.Ramp = &PreparedRamp{Universe: universe, Bindings: bindings, Sources: sources, OwnedBytes: storage, Shadowed: shadowed}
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

// A导出seed与C两份7B镜像确实并存；行表/原N目录不靠append容量倍增隐去。
func rampColdMirrorBytes(seed editdoc.SceneSeed) (uint64, error) {
	// builder已扣Ground每项80B和manifest palette每项4B；这里另含seed原ID、实际精确目录的余量及切片头。
	return topologyMemoryBytes(topologyMemoryPart{uint64(len(seed.Terrain.Points)), 3}, topologyMemoryPart{uint64(len(seed.Terrain.GroundIDs)), 8}, topologyMemoryPart{uint64(len(seed.Terrain.CliffIDs)), 4}, topologyMemoryPart{uint64(len(seed.Placements)), uint64(unsafe.Sizeof(editdoc.Placement{}))}, topologyMapPart(len(seed.Placements), unsafe.Sizeof(editdoc.Handle{}), unsafe.Sizeof(editdoc.Placement{})), topologyMemoryPart{1, 256})
}
