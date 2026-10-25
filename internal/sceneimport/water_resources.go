package sceneimport

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/slk"
	"terrainstudiokaijuv3/internal/war3/w3i"
	"terrainstudiokaijuv3/internal/war3/water"
)

// 水资源仅冷准备；正文及来源属于本次Prepared，不借用归档或可写配置。
type PreparedWater struct {
	Source   render.WaterSource
	Phase    []*water.PhaseDefinition
	Depth    []*water.DepthDefinition
	Manifest WaterManifest
}

type WaterFieldSource struct {
	Resource, Row, Field, Raw, State string
	Source, SHA256                   string
	Token                            string
	CellKind                         slk.CellKind
}
type WaterFrameSource struct {
	Index                        int
	Requested, Selected, Profile string
	Attempts                     []WaterTextureAttempt
	Levels                       []WaterMipSource
}
type WaterManifest struct {
	RequestedRow, SelectedRow string
	Fields                    []WaterFieldSource
	Frames                    []WaterFrameSource
	FallbackSlots             int
}

// WaterResourceError保留缺列/缺单元/空/非法值与真实来源，不能把坏值合成默认零。
type WaterResourceError struct {
	Field  WaterFieldSource
	Reason string
}

func (e *WaterResourceError) Error() string {
	f := e.Field
	return fmt.Sprintf("普通水资源%s 行%s 列%s（%s，来源%s SHA256=%s）：%s", f.Resource, f.Row, f.Field, f.State, f.Source, f.SHA256, e.Reason)
}

type waterRowReader struct {
	table  *slk.Table
	row    map[string]string
	id     string
	source ResourceSource
	fields *[]WaterFieldSource
}

func (r waterRowReader) cell(key string, empty bool) (string, error) {
	key = strings.ToLower(key)
	f := WaterFieldSource{Resource: r.source.Path, Row: r.id, Field: key, Source: r.source.Source, SHA256: r.source.SHA256}
	raw, present := r.row[key]
	f.Raw = raw
	info, typed := r.table.Cell(r.id, key)
	if typed {
		f.Token, f.CellKind = info.Token, info.Kind
	}
	switch {
	case !tableHasColumn(r.table, key):
		f.State = "missing-column"
	case !present:
		f.State = "omitted-cell"
	case strings.TrimSpace(raw) == "":
		f.State = "empty"
	default:
		f.State = "present"
	}
	if empty && present && f.State != "missing-column" {
		if info.MalformedQuote {
			f.State = "malformed-quote"
		} else if !typed || info.Kind != slk.CellString {
			f.State = "invalid-type"
		}
	}
	*r.fields = append(*r.fields, f)
	if f.State == "invalid-type" {
		return "", &WaterResourceError{f, "字段必须是实际字符串单元，不能将数值或布尔单元当prefix"}
	}
	if f.State == "malformed-quote" {
		return "", &WaterResourceError{f, "声明字符串的原K引号无效"}
	}
	if f.State == "missing-column" || !empty && f.State != "present" {
		return "", &WaterResourceError{f, "必需字段没有实际值"}
	}
	return strings.TrimSpace(raw), nil
}
func (r waterRowReader) invalid(reason string) error {
	n := len(*r.fields) - 1
	f := (*r.fields)[n]
	f.State = "invalid-value"
	(*r.fields)[n] = f
	return &WaterResourceError{f, reason}
}
func (r waterRowReader) number(key string) (float32, error) {
	raw, err := r.cell(key, false)
	if err != nil {
		return 0, err
	}
	v, e := strconv.ParseFloat(raw, 32)
	if e != nil || math.IsNaN(v) || math.IsInf(v, 0) {
		return 0, r.invalid("必须是有限float32")
	}
	return float32(v), nil
}
func (r waterRowReader) integer(key string) (int32, error) {
	raw, err := r.cell(key, false)
	if err != nil {
		return 0, err
	}
	v, e := strconv.ParseInt(raw, 10, 32)
	if e != nil {
		return 0, r.invalid("必须是int32整数")
	}
	return int32(v), nil
}
func (i *importer) source(name string) ResourceSource {
	return i.sources[strings.ToLower(strings.ReplaceAll(name, "/", `\`))]
}
func waterFlagsPresent(points [][7]byte) bool {
	for _, p := range points {
		if p[4]&0x40 != 0 {
			return true
		}
	}
	return false
}

// 缺失数值不采用V2查看器数字默认；真正空prefix仍保留原00等声明槽。
func (i *importer) prepareWater(p *Prepared, progress func(string)) error {
	return i.prepareWaterBudget(p, progress, waterColdBudget)
}

func (i *importer) prepareWaterBudget(p *Prepared, progress func(string), limit uint64) (err error) {
	return i.prepareWaterBudgetMode(p, progress, limit, false)
}

func (i *importer) prepareWaterBudgetMode(p *Prepared, progress func(string), limit uint64, potential bool) (err error) {
	if p == nil {
		return errors.New("普通水冷准备缺少场景")
	}
	if !potential && !waterFlagsPresent(p.Scene.Terrain.Points) {
		return nil
	}
	if progress == nil {
		progress = func(string) {}
	}
	stage, resource := "table-read", `TerrainArt\Water.slk`
	requested := string([]byte{p.Terrain.MainTileset}) + "Sha"
	selected := requested
	var w *PreparedWater
	defer func() {
		if err == nil {
			return
		}
		origin := i.source(resource)
		if origin.Path == "" {
			origin.Path = resource
		}
		context := &WaterColdError{Stage: stage, Resource: origin, RequestedRow: requested, Row: selected, Cause: err}
		if w != nil {
			context.Fields = append([]WaterFieldSource(nil), w.Manifest.Fields...)
		}
		var detail *WaterColdError
		if errors.As(err, &detail) {
			context.Stage, context.Resource, context.Frame = detail.Stage, detail.Resource, detail.Frame
		}
		var field *WaterResourceError
		if errors.As(err, &field) {
			context.Stage = "field-value"
			context.Resource = ResourceSource{Path: field.Field.Resource, Source: field.Field.Source, SHA256: field.Field.SHA256}
		}
		var capacity *WaterBudgetError
		if errors.As(err, &capacity) {
			context.Stage = "budget-preflight"
		}
		err = context
	}()
	rawTable, err := i.read(resource)
	if err != nil {
		return waterColdFailure("table-read", waterFailedReadSource(resource, err), nil, err)
	}
	stage = "table-parse"
	table, err := slk.Parse(rawTable)
	if err != nil {
		return fmt.Errorf("普通水定义：%w", err)
	}
	row := table.Row(selected)
	if row == nil {
		selected = "LSha"
		row = table.Row(selected)
	}
	if row == nil {
		stage = "row-missing"
		return fmt.Errorf("普通水定义同时缺少行%s与LSha", requested)
	}
	w = &PreparedWater{Manifest: WaterManifest{RequestedRow: requested, SelectedRow: selected}}
	stage = "field-value"
	r := waterRowReader{table: table, row: row, id: selected, source: i.source(`TerrainArt\Water.slk`), fields: &w.Manifest.Fields}
	d := render.WaterDefinition{TypeIndex: 0, RowID: selected, NativeSamplerFlags: 14, GlobalRGBA: [4]byte{255, 255, 255, 255}}
	height, err := r.number("height")
	if err != nil {
		return err
	}
	d.HeightOffset = height * 128
	if !finite(d.HeightOffset) {
		return r.invalid("height乘128后超出float32范围")
	}
	cells, err := r.integer("cells")
	if err != nil {
		return err
	}
	if cells <= 0 {
		return r.invalid("cells必须大于0")
	}
	d.Cells = uint32(cells)
	count, err := r.integer("numTex")
	if err != nil {
		return err
	}
	if count <= 0 {
		return r.invalid("numTex必须大于0")
	}
	// 预算完整拒绝，不修改真实N或压缩槽。沿V2水冷解码256MiB资源域，非格式上限。
	budget := &waterDecodeBudget{remaining: limit}
	if err = budget.reserve("slot-directory", resource, 0, uint64(count)*256); err != nil {
		return err
	}
	d.TextureRate, err = r.number("texRate")
	if err != nil {
		return err
	}
	d.TextureOffset, err = r.integer("texOffset")
	if err != nil {
		return err
	}
	for axis, key := range []string{"x", "y", "z"} {
		d.Motion.Min[axis], err = r.number("min" + key)
		if err != nil {
			return err
		}
		d.Motion.Max[axis], err = r.number("max" + key)
		if err != nil {
			return err
		}
		d.Motion.Rate[axis], err = r.number("rate" + key)
		if err != nil {
			return err
		}
	}
	for axis, key := range []string{"revX", "revY"} {
		v, e := r.integer(key)
		if e != nil {
			return e
		}
		d.Motion.ReverseUV[axis] = v != 0
	}
	lighting, err := r.integer("lighting")
	if err != nil {
		return err
	}
	d.Lighting = lighting != 0
	mode, err := r.integer("alphaMode")
	if err != nil {
		return err
	}
	if mode >= 0 && mode < 5 {
		d.FilterMode = [5]uint32{2, 3, 4, 5, 1}[mode]
	}
	for n, name := range []string{"Smin", "Smax", "Dmin", "Dmax"} {
		for channel, suffix := range []string{"R", "G", "B", "A"} {
			v, e := r.integer(name + "_" + suffix)
			if e != nil {
				return e
			}
			if v < 0 || v > 255 {
				return r.invalid("颜色通道必须在0..255")
			}
			d.DepthRGBA[n][channel] = byte(v)
		}
	}
	stage, resource = "misc-read", `UI\MiscData.txt`
	misc, origins, err := i.waterMisc()
	if err != nil {
		return err
	}
	for _, f := range []struct {
		section, key string
		out          *float32
	}{{"Water", "MinDepth", &d.MinDepth}, {"Water", "MaxDepth", &d.MaxDepth}, {"Water", "DeepLevel", &d.DeepLevel}} {
		*f.out, err = i.waterINIValue(misc, origins, f.section, f.key, &w.Manifest)
		if err != nil {
			return err
		}
	}
	maxHeight, err := i.waterINIValue(misc, origins, "Terrain", "MaxHeight", &w.Manifest)
	if err != nil {
		return err
	}
	stage = "ground-rules"
	if _, err = water.CompileGround(water.GroundRules{MaxHeight: maxHeight}); err != nil {
		return fmt.Errorf("普通水有效地面规则：%w", err)
	}
	stage, resource = "phase-rules", `TerrainArt\Water.slk`
	phase, err := water.CompilePhase(water.PhaseRules{Cells: cells, Min: d.Motion.Min, Max: d.Motion.Max, Rate: d.Motion.Rate, Reverse: d.Motion.ReverseUV, TextureCount: count, TextureOffset: d.TextureOffset, TextureRate: d.TextureRate})
	if err != nil {
		return fmt.Errorf("普通水行%s运动规则：%w", selected, err)
	}
	stage, resource = "depth-rules", `UI\MiscData.txt`
	depth, err := water.CompileDepth(water.DepthRules{MinDepth: d.MinDepth, MaxDepth: d.MaxDepth, DeepLevel: d.DeepLevel, SMin: d.DepthRGBA[0], SMax: d.DepthRGBA[1], DMin: d.DepthRGBA[2], DMax: d.DepthRGBA[3]})
	if err != nil {
		return fmt.Errorf("普通水行%s深度规则：%w", selected, err)
	}
	stage, resource = "map-color", "war3map.w3i"
	raw, err := i.doc.ReadOriginalMember("war3map.w3i")
	if err != nil {
		return waterColdFailure("map-color-read", ResourceSource{Path: "war3map.w3i", Source: "map"}, nil, err)
	}
	i.record("war3map.w3i", "map", raw)
	env, err := w3i.ParseEnvironment(raw)
	if err != nil {
		return err
	}
	if env.Flags&w3i.HasCustomWaterColor != 0 {
		b := env.WaterBGRA
		d.GlobalRGBA = [4]byte{b[2], b[1], b[0], b[3]}
	}
	stage, resource = "field-value", `TerrainArt\Water.slk`
	prefix, err := r.cell("texFile", true)
	if err != nil {
		return err
	}
	stage = "frame-prepare"
	for frame := int32(0); frame < count; frame++ {
		if err = i.ctx.Err(); err != nil {
			return err
		}
		progress(fmt.Sprintf("准备普通水贴图 %d/%d", frame+1, count))
		slot, source, e := i.waterTextureBudget(fmt.Sprintf("%s%02d", prefix, frame), int(frame), budget)
		if e != nil {
			return fmt.Errorf("普通水%s槽%d：%w", selected, frame, e)
		}
		d.Frames = append(d.Frames, slot)
		w.Manifest.Frames = append(w.Manifest.Frames, source)
		if slot.Profile == render.WaterSlotNullFallbackV2 {
			w.Manifest.FallbackSlots++
		}
	}
	// 自有定义身份覆盖原字段、全部槽和来源；catalog规范由render唯一入口生成。
	stage = "catalog"
	encoded, err := json.Marshal(struct {
		Definition render.WaterDefinition
		Manifest   WaterManifest
	}{d, w.Manifest})
	if err != nil {
		return err
	}
	d.Key = sha256.Sum256(append([]byte("v3-water-definition/source-v1\x00"), encoded...))
	w.Source = render.WaterSource{Definitions: []render.WaterDefinition{d}, GroundRules: water.GroundRules{MaxHeight: maxHeight}, Deformation: render.WaterDeformationNoneInPreview}
	catalog, err := render.WaterCatalogHash(w.Source)
	if err != nil {
		return err
	}
	state := phase.InitialState()
	w.Source.Phase = render.WaterFrameInput{CatalogHash: catalog, Types: []render.WaterPhaseState{{Definition: d.Key, Offset: state.Offset, Direction: state.Direction, TextureTime: state.TextureTime, TextureIndex: state.TextureIndex}}}
	w.Phase = []*water.PhaseDefinition{phase}
	w.Depth = []*water.DepthDefinition{depth}
	p.Water = w
	p.Scene.Water = &w.Source
	return nil
}

// 配置合并仍按真实显式键覆盖，逐键来源可回到原始成员，热路不再读取。
func (i *importer) waterMisc() (ini, map[string]string, error) {
	baseRaw, err := i.read(`UI\MiscData.txt`)
	if err != nil {
		return nil, nil, waterColdFailure("misc-read", waterFailedReadSource(`UI\MiscData.txt`, err), nil, err)
	}
	base, err := parseINI(baseRaw)
	if err != nil {
		return nil, nil, i.waterMipFailure(`UI\MiscData.txt`, "misc-parse", err)
	}
	origins := map[string]string{}
	for section, values := range base {
		for key := range values {
			origins[section+"/"+key] = `UI\MiscData.txt`
		}
	}
	raw, err := i.doc.ReadOriginalMember("war3mapMisc.txt")
	if errors.Is(err, editdoc.ErrMemberNotFound) {
		return base, origins, nil
	}
	if err != nil {
		return nil, nil, waterColdFailure("misc-read", ResourceSource{Path: "war3mapMisc.txt", Source: "map"}, nil, err)
	}
	i.record("war3mapMisc.txt", "map", raw)
	override, err := parseINI(raw)
	if err != nil {
		return nil, nil, i.waterMipFailure("war3mapMisc.txt", "misc-parse", err)
	}
	for section, values := range override {
		for key := range values {
			origins[section+"/"+key] = "war3mapMisc.txt"
		}
	}
	mergeINI(base, override)
	return base, origins, nil
}
func (i *importer) waterINIValue(values ini, origins map[string]string, section, key string, m *WaterManifest) (float32, error) {
	resource := origins[strings.ToLower(section+"/"+key)]
	if resource == "" {
		resource = `UI\MiscData.txt`
	}
	origin := i.source(resource)
	raw, present := values[strings.ToLower(section)][strings.ToLower(key)]
	f := WaterFieldSource{Resource: resource, Row: section, Field: key, Raw: raw, Source: origin.Source, SHA256: origin.SHA256, State: "present"}
	if !present {
		f.State = "omitted-cell"
	} else if strings.TrimSpace(raw) == "" {
		f.State = "empty"
	}
	v, e := strconv.ParseFloat(strings.TrimSpace(raw), 32)
	if e != nil || math.IsNaN(v) || math.IsInf(v, 0) {
		if f.State == "present" {
			f.State = "invalid-value"
		}
		m.Fields = append(m.Fields, f)
		return 0, &WaterResourceError{f, "必需配置不是有限float32"}
	}
	m.Fields = append(m.Fields, f)
	return float32(v), nil
}

// 同Doc恢复不允许换定义、来源或槽profile；相位由app暖态另行覆盖。
func sameWaterCatalog(a, b *Prepared) bool {
	if a == nil || b == nil {
		return false
	}
	if a.Water == nil || b.Water == nil {
		return a.Water == nil && b.Water == nil
	}
	return a.Water.Source.Phase.CatalogHash == b.Water.Source.Phase.CatalogHash
}
