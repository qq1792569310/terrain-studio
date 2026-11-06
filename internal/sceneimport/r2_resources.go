package sceneimport

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"math"
	"path"
	"sort"
	"strconv"
	"strings"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/blp"
	"terrainstudiokaijuv3/internal/war3/doo"
	"terrainstudiokaijuv3/internal/war3/obj"
	"terrainstudiokaijuv3/internal/war3/slk"
	"terrainstudiokaijuv3/internal/war3/texture"
	"terrainstudiokaijuv3/internal/war3/w3i"
)

// 冷资源逐候选按地图/客户端优先级读取；坏的地图覆盖绝不降格为缺失。
func (i *importer) r2Image(name string) (*blp.Image, string, error) {
	name = strings.ReplaceAll(strings.TrimSpace(name), "\\", "/")
	base := strings.TrimSuffix(name, path.Ext(name))
	for _, ext := range []string{".tga", ".blp"} {
		actual := base + ext
		body, err := i.read(actual)
		if errors.Is(err, ErrMissing) {
			continue
		}
		if err != nil {
			return nil, "", err
		}
		image, err := texture.Decode(actual, body)
		if err == nil && len(body) >= 4 && string(body[:4]) == "BLP1" {
			image, err = blp.DecodeNativeMip(body, 0)
		}
		if err != nil {
			return nil, "", fmt.Errorf("派生图像%s：%w", actual, err)
		}
		if image.Width <= 0 || image.Height <= 0 || uint64(image.Width)*uint64(image.Height) > 16<<20 || uint64(len(image.Pix)) != uint64(image.Width)*uint64(image.Height)*4 {
			return nil, "", fmt.Errorf("派生图像%s尺寸/正文无效或超过16Mi像素预算", actual)
		}
		sum := sha256.Sum256(body)
		return image, hex.EncodeToString(sum[:]), nil
	}
	return nil, "", fmt.Errorf("%w：派生图像%s", ErrMissing, name)
}

func fixedShadowFromImage(image *blp.Image, sourceSHA string) (render.FixedShadowMask, error) {
	var out render.FixedShadowMask
	if image == nil || image.Width <= 0 || image.Height <= 0 || uint64(image.Width)*uint64(image.Height) > 16<<20 || uint64(len(image.Pix)) != uint64(image.Width)*uint64(image.Height)*4 {
		return out, errors.New("固定影子图像正文无效")
	}
	out.Width, out.Height = uint32(image.Width), uint32(image.Height)
	out.Mask = make([]byte, image.Width*image.Height)
	// 标记按原底行优先扫描，最后一个RED>0胜；alpha不参与anchor判断。
	for y := image.Height - 1; y >= 0; y-- {
		for x := 0; x < image.Width; x++ {
			if image.Pix[(y*image.Width+x)*4] > 0 {
				out.AnchorX, out.AnchorY = int32(x), int32(image.Height-1-y)
			}
		}
	}
	for n := range out.Mask {
		if image.Pix[n*4+3] > 128 {
			out.Mask[n] = 255
		}
	}
	h := sha256.New()
	fmt.Fprintf(h, "bshd-v1\x00%s\x00", sourceSHA)
	for _, v := range []uint32{out.Width, out.Height, uint32(out.AnchorX), uint32(out.AnchorY)} {
		_ = binary.Write(h, binary.LittleEndian, v)
	}
	h.Write(out.Mask)
	copy(out.Key[:], h.Sum(nil))
	return out, nil
}
func (i *importer) fixedShadow(name string) (render.FixedShadowMask, error) {
	name = strings.ReplaceAll(strings.TrimSpace(name), "\\", "/")
	if !strings.Contains(name, "/") {
		name = "ReplaceableTextures/Shadows/" + name
	}
	image, source, err := i.r2Image(name)
	if err != nil {
		return render.FixedShadowMask{}, err
	}
	return fixedShadowFromImage(image, source)
}
func (i *importer) footprint(name string) (*editdoc.FootprintImage, error) {
	if nonePath(name) {
		return nil, nil
	}
	image, sha, err := i.r2Image(name)
	if err != nil {
		return nil, err
	}
	return &editdoc.FootprintImage{Width: image.Width, Height: image.Height, RGBA: append([]byte(nil), image.Pix...), SourceSHA256: sha}, nil
}

// 单个普通对象的完整直接派生，冷加载与按需准备共用，不重算地形或已有摆放贡献。
func (i *importer) prepareProfileR2(v *Profile) (editdoc.PlacementPathingRule, *render.FixedShadowMask, error) {
	var rule editdoc.PlacementPathingRule
	if !v.PathingKnown {
		return rule, nil, fmt.Errorf("完整寻路对象%s/%d的类型/活死footprint定义未知", v.TypeID, v.Variation)
	}
	if !v.WalkableKnown {
		reason := v.WalkableReason
		if reason == "" {
			reason = "没有已核对的类型/walkable定义"
		}
		return rule, nil, fmt.Errorf("完整寻路对象%s/%d：%s", v.TypeID, v.Variation, reason)
	}
	alive, err := i.footprint(v.PathingAlive)
	if err != nil {
		return rule, nil, fmt.Errorf("对象%s/%d alive footprint：%w", v.TypeID, v.Variation, err)
	}
	dead, err := i.footprint(v.PathingDead)
	if err != nil {
		return rule, nil, fmt.Errorf("对象%s/%d dead footprint：%w", v.TypeID, v.Variation, err)
	}
	rule = editdoc.PlacementPathingRule{TypeID: v.TypeID, Variation: v.Variation, Kind: v.Kind, Walkable: v.Walkable, Alive: alive, Dead: dead}
	v.PathingPrepared = true
	if !v.ShadowKnown {
		return rule, nil, fmt.Errorf("对象%s/%d影子类型未知", v.TypeID, v.Variation)
	}
	var mask *render.FixedShadowMask
	if !nonePath(v.Shadow) {
		if v.Kind != "destructible" {
			return rule, nil, fmt.Errorf("对象%s使用未支持的固定影子handler", v.TypeID)
		}
		value, err := i.fixedShadow(v.Shadow)
		if err != nil {
			return rule, nil, fmt.Errorf("对象%s/%d bshd：%w", v.TypeID, v.Variation, err)
		}
		v.ShadowMask, mask = value.Key, &value
	}
	v.ShadowPrepared = true
	qualifyProfile(v)
	return rule, mask, nil
}
func strictSLKInt(row map[string]string, key string) (int32, error) {
	raw, exists := row[strings.ToLower(key)]
	value, err := strconv.ParseInt(strings.TrimSpace(raw), 10, 32)
	if !exists || err != nil {
		return 0, fmt.Errorf("定义列%s缺失或不是整数", key)
	}
	return int32(value), nil
}

// 仅对已声明的destructible bool列接纳稀疏空值，参考V2的稀疏SLK查询与数值零默认。
// 这不是KKWE通用缺值getter已证结论；非空坏值、缺列及坏资源仍拒绝，不合并客户端表。
func destructibleWalkable(table *slk.Table, row map[string]string) (bool, error) {
	if row == nil {
		return false, errors.New("缺少destructible定义行")
	}
	if !tableHasColumn(table, "walkable") {
		return false, errors.New("destructible表未声明walkable列")
	}
	raw := strings.TrimSpace(row["walkable"])
	if raw == "" {
		return false, nil
	}
	value, err := strconv.ParseInt(raw, 10, 32)
	if err != nil {
		return false, fmt.Errorf("walkable非空单元%q不是int32整数", raw)
	}
	return value != 0, nil
}

func (i *importer) prepareR2Resources(p *Prepared, seed editdoc.SceneSeed, ground, doodads *slk.Table, dmods *obj.Table) error {
	rules := editdoc.PathingRules{DocID: seed.DocID, Revision: seed.Revision}
	seenGround := map[[4]byte]bool{}
	used := groundIndexUsed(seed.Terrain.Points)
	for index, id := range seed.Terrain.GroundIDs {
		if seenGround[id] {
			continue
		}
		seenGround[id] = true
		row := ground.Row(string(id[:]))
		if row == nil && (index >= 16 || !used[index]) {
			continue
		}
		if row == nil {
			return fmt.Errorf("完整寻路缺少地表定义%s", id)
		}
		g := editdoc.GroundPathingRule{ID: id}
		for _, entry := range []struct {
			key string
			dst *int32
		}{{"buildable", &g.Buildable}, {"walkable", &g.Walkable}, {"flyable", &g.Flyable}} {
			v, err := strictSLKInt(row, entry.key)
			if err != nil {
				return fmt.Errorf("完整寻路地表%s：%w", id, err)
			}
			*entry.dst = v
		}
		rules.Ground = append(rules.Ground, g)
	}
	masks := map[render.AssetKey]render.FixedShadowMask{}
	for n := range p.Profiles {
		v := &p.Profiles[n]
		// 资源定义独立于主mesh能否解析；完整DOO贡献不能只取可编辑目录。
		rule, mask, err := i.prepareProfileR2(v)
		if err != nil {
			return err
		}
		rules.Placements = append(rules.Placements, rule)
		if mask != nil {
			masks[mask.Key] = *mask
		}
	}
	// 特殊terrain表不按普通DOO或主mesh目录过滤，原variation不用于拼资源后缀。
	body, err := i.doc.ReadOriginalMember(doo.FileName)
	if p.Special != nil {
		if err != nil {
			return fmt.Errorf("特殊terrain原DOO坏读：%w", err)
		}
		rules.SpecialRuntime = p.Special.Definition
		if p.specialCurrent != nil {
			rules.SpecialRuntime = p.specialCurrent
		}
		for _, raw := range p.Special.Manifest.Raw {
			v := raw.Record
			rules.TerrainDoodads = append(rules.TerrainDoodads, editdoc.TerrainDoodadPathingRule{TypeID: [4]byte(v.TypeID), Variation: v.DiskValue, X: v.X, Y: v.Y})
		}
	} else if err == nil {
		i.record(doo.FileName, "map", body)
		file, err := doo.Parse(body)
		if err != nil {
			return err
		}
		special, err := doo.ParseSpecial(file.Special)
		if err != nil {
			return err
		}
		for _, v := range special {
			profile := resolveProfile(v.TypeID, 0, doodads, nil, dmods, nil)
			if profile.Kind != "doodad" || !profile.PathingKnown {
				return fmt.Errorf("特殊terrain构件%s pathTex定义未知", v.TypeID)
			}
			image, err := i.footprint(profile.PathingAlive)
			if err != nil {
				return fmt.Errorf("特殊terrain构件%s：%w", v.TypeID, err)
			}
			rule := editdoc.TerrainDoodadPathingRule{TypeID: v.TypeID, Variation: v.Variation, X: v.X, Y: v.Y}
			// 原getter明确无图时保留原表身份，零图表示已证零贡献，不冒未知资源。
			if image != nil {
				rule.Image = *image
			}
			rules.TerrainDoodads = append(rules.TerrainDoodads, rule)
		}
	} else if !errors.Is(err, editdoc.ErrMemberNotFound) {
		return fmt.Errorf("特殊terrain源坏读：%w", err)
	}
	rules.Bounds, err = i.pathingBounds(seed.Terrain)
	if err != nil {
		return err
	}
	rules.Water, err = i.pathingWater(seed.Terrain)
	if err != nil {
		return err
	}
	h := sha256.New()
	for _, source := range i.sourceList() {
		fmt.Fprintf(h, "%s\x00%s\x00%s\n", source.Path, source.Source, source.SHA256)
	}
	if p.Special != nil {
		writeSpecialManifest(cliffHashWriter{h}, p.Special.Manifest)
	}
	rules.ID = hex.EncodeToString(h.Sum(nil))
	p.PathingRules = rules
	for _, mask := range masks {
		p.Scene.ShadowMasks = append(p.Scene.ShadowMasks, mask)
	}
	sort.Slice(p.Scene.ShadowMasks, func(a, b int) bool {
		return string(p.Scene.ShadowMasks[a].Key[:]) < string(p.Scene.ShadowMasks[b].Key[:])
	})
	return nil
}

// 纹理输入只允许已驻留且原低4位可寻址的第一同ID项，绝不截断原palette。
func (p *Prepared) GroundChoices() []GroundChoice {
	if p == nil {
		return nil
	}
	out := make([]GroundChoice, 0, len(p.Terrain.GroundIDs))
	seen := map[[4]byte]bool{}
	for n, id := range p.Terrain.GroundIDs {
		v := GroundChoice{Index: n, ID: id, Editable: n < 16 && !seen[id]}
		seen[id] = true
		if n >= 16 {
			v.Reason = "原v11低4位无法寻址此项"
		} else if !v.Editable {
			v.Reason = "同ID仅使用原表首次匹配项"
		}
		out = append(out, v)
	}
	return out
}

type GroundChoice struct {
	Index    int
	ID       [4]byte
	Editable bool
	Reason   string
}

func (p *Prepared) CanPaint(id [4]byte) bool {
	for _, v := range p.GroundChoices() {
		if v.ID == id {
			return v.Editable
		}
	}
	return false
}

// 位置与全部投影输入仍须有限；bitmap坐标不消费模型角度/scale。
func validShadowPosition(v [3]float32) bool {
	for _, x := range v {
		if math.IsNaN(float64(x)) || math.IsInf(float64(x), 0) {
			return false
		}
	}
	return true
}

func (i *importer) pathingBounds(t editdoc.TerrainSeed) ([4][2]float32, error) {
	var result [4][2]float32
	data, err := i.doc.ReadOriginalMember("war3map.w3i")
	if err != nil {
		return result, fmt.Errorf("完整寻路地图边界：%w", err)
	}
	i.record("war3map.w3i", "map", data)
	env, err := w3i.ParseEnvironment(data)
	if err != nil {
		return result, err
	}
	if env.Flags&0x400 != 0 {
		return pathingBoundsFromEnvironment(t, env, [4]float32{}, [4]float32{})
	}
	misc, err := i.misc()
	if err != nil {
		return result, err
	}
	var margins, unpathable [4]float32
	section := "CameraMargins"
	present, err := cameraBoundsPresent(env)
	if err != nil {
		return result, err
	}
	if !present {
		section = "UnpathableMargins"
	}
	for n, key := range []string{"Left", "Right", "Bottom", "Top"} {
		margins[n], err = iniFloat(misc, section, key)
		if err != nil {
			return result, err
		}
		if margins[n] != float32(math.Trunc(float64(margins[n]))) {
			return result, fmt.Errorf("[%s]%s不是原整值", section, key)
		}
	}
	if !present {
		unpathable, margins = margins, [4]float32{}
	}
	return pathingBoundsFromEnvironment(t, env, margins, unpathable)
}

// CameraBounds补边路径与显式相机路径分开解释；不把8个原float直接当最终寻路四点。
func pathingBoundsFromEnvironment(t editdoc.TerrainSeed, e *w3i.Environment, margins, unpathable [4]float32) ([4][2]float32, error) {
	var result [4][2]float32
	if e == nil || t.Width < 2 || t.Height < 2 || !finite(t.CenterX) || !finite(t.CenterY) {
		return result, errors.New("寻路边界缺少有效地形/地图信息")
	}
	var xmin, xmax, ymin, ymax float32
	if e.Flags&0x400 != 0 {
		xmin = t.CenterX + float32(e.CameraBoundsComplements[0])*128
		xmax = t.CenterX + float32(t.Width-1)*128 - float32(e.CameraBoundsComplements[1])*128
		ymin = t.CenterY + float32(e.CameraBoundsComplements[2])*128
		ymax = t.CenterY + float32(t.Height-1)*128 - float32(e.CameraBoundsComplements[3])*128
	} else {
		present, err := cameraBoundsPresent(e)
		if err != nil {
			return result, err
		}
		for _, values := range [2][4]float32{margins, unpathable} {
			for _, v := range values {
				if !finite(v) {
					return result, errors.New("原相机边距含非有限值")
				}
			}
		}
		if present {
			xmin = e.CameraBounds[0][0] - margins[0]*128
			xmax = e.CameraBounds[1][0] + margins[1]*128
			ymin = e.CameraBounds[0][1] - margins[2]*128
			ymax = e.CameraBounds[1][1] + margins[3]*128
		} else {
			// 原默认camera先减CameraMargins，扩回后只剩实际UnpathableMargins。
			xmin = t.CenterX + unpathable[0]*128
			xmax = t.CenterX + float32(t.Width-1)*128 - unpathable[1]*128
			ymin = t.CenterY + unpathable[2]*128
			ymax = t.CenterY + float32(t.Height-1)*128 - unpathable[3]*128
		}
	}
	if !finite(xmin) || !finite(xmax) || !finite(ymin) || !finite(ymax) || xmin >= xmax || ymin >= ymax {
		return result, errors.New("最终寻路矩形无效")
	}
	return [4][2]float32{{xmin, ymin}, {xmax, ymin}, {xmin, ymax}, {xmax, ymax}}, nil
}

func cameraBoundsPresent(e *w3i.Environment) (bool, error) {
	present := false
	for _, corner := range e.CameraBounds {
		for _, v := range corner {
			if !finite(v) {
				return false, errors.New("原相机边界含非有限值")
			}
			present = present || math.Abs(float64(v)) >= math.Ldexp(1, -22)
		}
	}
	return present, nil
}

func (i *importer) pathingWater(t editdoc.TerrainSeed) (editdoc.WaterPathingRule, error) {
	var result editdoc.WaterPathingRule
	table, err := i.table(`TerrainArt\Water.slk`)
	if err != nil {
		return result, fmt.Errorf("完整寻路水定义：%w", err)
	}
	row := table.Row(string([]byte{t.MainTileset}) + "Sha")
	if row == nil {
		row = table.Row("LSha")
	}
	if row == nil {
		return result, errors.New("完整寻路缺少主地形Sha及LSha水定义")
	}
	height, err := strconv.ParseFloat(strings.TrimSpace(row["height"]), 32)
	if err != nil || math.IsNaN(height) || math.IsInf(height, 0) {
		return result, errors.New("水定义height缺失或不是有限原值")
	}
	result.Special, err = strictSLKInt(row, "impassable")
	if err != nil {
		return result, err
	}
	misc, err := i.misc()
	if err != nil {
		return result, err
	}
	result.DeepLevelPathing, err = iniFloat(misc, "Water", "DeepLevelPathing")
	if err != nil || result.DeepLevelPathing < 0 {
		return result, errors.New("[Water]DeepLevelPathing缺失或无效")
	}
	// 原4F48E0只在Water.slk的height处乘128；深水阈值保持实际配置单位。
	result.Present = true
	result.Height = float32(height) * 128
	if !finite(result.Height) {
		return editdoc.WaterPathingRule{}, errors.New("水height换算溢出")
	}
	return result, nil
}

// 原pathing资源身份和完整Master共同签名；规则值来自同次成功冷目录。
func bindRampPathingRules(p *Prepared, rows []editdoc.GroundMaterialRule) {
	ground := make([]editdoc.GroundPathingRule, len(rows))
	for j, r := range rows {
		ground[j] = editdoc.GroundPathingRule{ID: r.ID, Buildable: r.Buildable, Walkable: r.Walkable, Flyable: r.Flyable}
	}
	h := sha256.New()
	h.Write([]byte("v3/ramp-pathing-rules/1\x00"))
	h.Write([]byte(p.PathingRules.ID))
	key := p.Ramp.Universe.Info().Key
	h.Write(key[:])
	p.PathingRules.ID = hex.EncodeToString(h.Sum(nil))
	p.PathingRules.Ground = ground
}
