package sceneimport

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/blight"
	"terrainstudiokaijuv3/internal/war3/w3e"
)

var blightDCTKeys = [5]string{"DCT_s1", "DCT_s2", "DCT_sd", "DCT_d1", "DCT_d2"}

type BlightDCTFieldEvidence struct {
	Key, State  string
	NativeValue int32
	Selected    ResourceSource
}
type BlightBrushRulesEvidence struct {
	RulesID      string
	Fields       [5]BlightDCTFieldEvidence
	GroundCount  int
	PriorityHash string
}

// 只有本次真正胜出的键绑定Selected；读过却缺键的文件不冒实际来源。
func (i *importer) miscWithBlightSources() (ini, [5]ResourceSource, error) {
	var selected [5]ResourceSource
	base, err := i.profile(`UI\MiscData.txt`)
	if err != nil {
		return nil, selected, err
	}
	for n, key := range blightDCTKeys {
		if _, present := base["blight"][strings.ToLower(key)]; present {
			selected[n] = i.source(`UI\MiscData.txt`)
		}
	}
	body, err := i.doc.ReadOriginalMember("war3mapMisc.txt")
	if errors.Is(err, editdoc.ErrMemberNotFound) {
		return base, selected, nil
	}
	if err != nil {
		return nil, selected, fmt.Errorf("地图Misc坏读：%w", err)
	}
	i.record("war3mapMisc.txt", "map", body)
	override, err := parseINI(body)
	if err != nil {
		return nil, selected, err
	}
	for n, key := range blightDCTKeys {
		if _, present := override["blight"][strings.ToLower(key)]; present {
			selected[n] = i.source("war3mapMisc.txt")
		}
	}
	mergeINI(base, override)
	return base, selected, nil
}

func (i *importer) blightBrushRules(palette [][4]byte, misc ini, selected [5]ResourceSource) (*editdoc.BlightBrushRules, *BlightBrushRulesEvidence, error) {
	rules := &editdoc.BlightBrushRules{Ground: make([]editdoc.BlightGroundRule, len(palette))}
	evidence := &BlightBrushRulesEvidence{GroundCount: len(palette)}
	var values [5]int32
	for n, key := range blightDCTKeys {
		field := BlightDCTFieldEvidence{Key: key, State: "logical-missing"}
		if raw, present := misc["blight"][strings.ToLower(key)]; present {
			// 本轮沿现INI容器适配，首逗号字段保显式空；不冒原producer全部语法。
			token, _, _ := strings.Cut(raw, ",")
			values[n] = nativeBlightIntegerToken(token)
			field.State, field.NativeValue, field.Selected = "present-token", values[n], selected[n]
		}
		evidence.Fields[n] = field
	}
	rules.DCT = editdoc.BuildBlightDCT(values[0], values[1], values[2], values[3], values[4])
	table, err := i.table(`TerrainArt\Terrain.slk`)
	if err != nil {
		return nil, nil, fmt.Errorf("荒芜priority表：%w", err)
	}
	if !tableHasColumn(table, "blightPri") {
		return nil, nil, errors.New("荒芜priority表缺blightPri列")
	}
	h := cliffHashWriter{sha256.New()}
	h.text("v3/blight-priority/v1")
	h.fixed(uint64(len(palette)))
	for n, id := range palette {
		row := table.Row(string(id[:]))
		rule := editdoc.BlightGroundRule{ID: id, Present: row != nil}
		if row != nil {
			value, err := strictSLKInt(row, "blightpri")
			if err != nil {
				return nil, nil, fmt.Errorf("荒芜priority原表第%d项%s：%w", n, id, err)
			}
			rule.Priority = value
		}
		rules.Ground[n] = rule
		h.fixed(id)
		h.fixed(rule.Present)
		h.fixed(rule.Priority)
	}
	evidence.PriorityHash = hex.EncodeToString(h.h.Sum(nil))
	return rules, evidence, nil
}

func (i *importer) originalBlightBrushRules(misc ini, selected [5]ResourceSource) (*editdoc.BlightBrushRules, *BlightBrushRulesEvidence, error) {
	body, err := i.doc.ReadOriginalMember("war3map.w3e")
	if errors.Is(err, editdoc.ErrMemberNotFound) {
		// R86e §6.1：平台／KKWE加密壳图包里没有可读的war3map.w3e，按testmaps README单列跳过。
		return nil, nil, fmt.Errorf("荒芜规则原W3E：地图包缺war3map.w3e，可能是受保护或加密的地图：%w", err)
	}
	if err != nil {
		return nil, nil, fmt.Errorf("荒芜规则原W3E：%w", err)
	}
	terrain, err := w3e.Parse(body)
	if err != nil {
		return nil, nil, err
	}
	i.record("war3map.w3e", "map", body)
	return i.blightBrushRules(terrain.GroundIDs, misc, selected)
}

// 给定token的原分支：不预trim、不按rune；ASCII以外locale仍属未闭域。
func nativeBlightIntegerToken(token string) int32 {
	if len(token) > 0 && token[0] == '\'' {
		var raw uint32
		for n := 1; n < len(token) && n <= 4 && token[n] != 0 && token[n] != '\''; n++ {
			raw = raw<<8 | uint32(token[n])
		}
		return int32(raw)
	}
	n := 0
	for n < len(token) && (token[n] == ' ' || token[n] == '\t' || token[n] == '\n' || token[n] == '\r' || token[n] == '\f' || token[n] == '\v') {
		n++
	}
	negative := false
	if n < len(token) && (token[n] == '+' || token[n] == '-') {
		negative = token[n] == '-'
		n++
	}
	base := uint64(10)
	if n < len(token) && token[n] == '0' {
		base = 8
		if n+2 < len(token) && (token[n+1] == 'x' || token[n+1] == 'X') && blightIntegerDigit(token[n+2]) < 16 {
			base = 16
			n += 2
		}
	}
	limit := uint64(2147483647)
	if negative {
		limit++
	}
	var value uint64
	for ; n < len(token); n++ {
		digit := blightIntegerDigit(token[n])
		if digit >= base {
			break
		}
		if value > (limit-digit)/base {
			value = limit
		} else {
			value = value*base + digit
		}
	}
	if negative {
		return int32(-int64(value))
	}
	return int32(value)
}
func blightIntegerDigit(v byte) uint64 {
	switch {
	case v >= '0' && v <= '9':
		return uint64(v - '0')
	case v >= 'a' && v <= 'f':
		return uint64(v - 'a' + 10)
	case v >= 'A' && v <= 'F':
		return uint64(v - 'A' + 10)
	default:
		return 255
	}
}

func sameBrushRules(a, b editdoc.BrushRules) bool {
	x, y := a.Blight, b.Blight
	a.Blight, b.Blight = nil, nil
	if a != b {
		return false
	}
	if x == nil || y == nil {
		return x == y
	}
	if x.DCT != y.DCT || len(x.Ground) != len(y.Ground) {
		return false
	}
	for n := range x.Ground {
		if x.Ground[n] != y.Ground[n] {
			return false
		}
	}
	return true
}

func (i *importer) brushRulesIdentity(rules editdoc.BrushRules) string {
	h := cliffHashWriter{sha256.New()}
	h.text("R13-brush-rules-v1")
	h.text(i.profileInfo().ID)
	h.fixed(rules.EnforceWaterLimits)
	h.fixed(rules.MinHeight)
	h.fixed(rules.MaxHeight)
	h.fixed(rules.MaxSlope)
	h.fixed(rules.SmoothNormal)
	h.fixed(rules.SmoothReverse)
	h.fixed(rules.TextureWeights)
	if rules.Blight == nil {
		h.fixed(false)
	} else {
		h.fixed(true)
		h.fixed(rules.Blight.DCT)
		h.fixed(uint64(len(rules.Blight.Ground)))
		for _, row := range rules.Blight.Ground {
			h.fixed(row.ID)
			h.fixed(row.Present)
			h.fixed(row.Priority)
		}
	}
	for _, source := range i.sourceList() {
		switch strings.ToLower(source.Path) {
		case `ui\miscdata.txt`, `ui\worldeditdata.txt`, `terrainart\terrain.slk`, `war3mapmisc.txt`, `war3map.w3e`:
			h.source(source)
		}
	}
	if i.blightRulesEvidence != nil {
		for _, field := range i.blightRulesEvidence.Fields {
			h.text(field.Key)
			h.text(field.State)
			h.fixed(field.NativeValue)
			h.source(field.Selected)
		}
	}
	return hex.EncodeToString(h.h.Sum(nil))
}

// 这是冷资源完整性，不能拿当前热revision与冷Prepared的stamp作相等判断。
func (p *Prepared) BlightAuthorReady() bool {
	if p == nil || p.Rules.Blight == nil || p.Blight == nil || p.Scene.Blight == nil || p.Blight.Definition == nil || p.Blight.State == nil || p.Blight.CatalogHash == (render.AssetKey{}) {
		return false
	}
	b, source := p.Blight, p.Scene.Blight
	info := b.State.Info()
	if info.GroundStamp.DocumentID != p.Scene.DocID || info.Key == (blight.Key{}) || info.DefinitionKey != b.Definition.Info().Key || source.Definition != b.Definition || source.State != b.State || source.Texture != b.Manifest.Binding || source.Profile != b.Manifest.Profile || source.Outcome != b.Manifest.Outcome || source.Extended != b.Manifest.Extended {
		return false
	}
	key, err := render.BlightResourceKey(b.Manifest.Binding, b.Manifest.Outcome, b.Manifest.Extended, b.Manifest.Profile)
	return err == nil && b.Definition.Info().ResourceKey == key
}
