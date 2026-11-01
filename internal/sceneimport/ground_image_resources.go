package sceneimport

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"math"
	"path"
	"strconv"
	"strings"

	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/obj"
	"terrainstudiokaijuv3/internal/war3/slk"
	"terrainstudiokaijuv3/internal/war3/units"
)

// GroundImageSource区分原参数来源，不互相借用（work37 docs/383 §3、§6）。
type GroundImageSource uint8

const (
	// 非建筑单位：unitShadow＋shadowW/H/X/Y，type0补ReplaceableTextures\Shadows\前缀。
	GroundImageUnitShadow GroundImageSource = 1
	// 建筑：buildingShadow是shadowTexture掩码；V3政策按固定bshd同解码、32单位texel。
	GroundImageBuildingShadow GroundImageSource = 2
	// 地上物品：[Misc]ItemShadowFile／Size／Offset，不读unit profile。
	GroundImageItemShadow GroundImageSource = 3
	// 建筑uberSplat：UberSplatData.slk行；V3静态显示middle色，不做出生／衰减。
	GroundImageUberSplat GroundImageSource = 4
)

// 固定bshd单层叠加后的shade索引：fixedShadowValue(0,true)=98（计数1、强度32×3），取Terrain无边界行。
const groundImageStampIndex = 98

// GroundImageEntry按原ordinal冷冻结；Reason非空表示该项未画及具体原因。
type GroundImageEntry struct {
	Ordinal uint32
	Source  GroundImageSource
	Name    string
	Texture render.AssetKey
	// 图像左下角＝摆放XY−Offset；建筑影子改由Anchor在32单位texel网格上定位。
	Offset, Size [2]float32
	// 带1px透明边的掩码中anchor texel，底行起算。
	Anchor   [2]int32
	Color    [4]float32
	Additive bool
	Reason   string
	// R89：单位shadowOnWater（ushr）为真时，原sub_6F64C1E0另建同名同尺寸第二张type0并置AboveWater两位。
	OnWater bool
}

type groundImageTexture struct {
	key    render.AssetKey
	anchor [2]int32
	size   [2]float32
	err    error
}

type groundImageResolver struct {
	i                   *importer
	ui, balance, splats *slk.Table
	mods                *obj.Table
	shadowColor         [4]float32
	shadowColorReason   string
	stampColor          [4]float32
	item                *GroundImageEntry
	textures            map[string]groundImageTexture
	entries             []GroundImageEntry
}

func (i *importer) newGroundImageResolver(readTable func(string) (*slk.Table, error), ui *slk.Table, mods *obj.Table, lut [4][256][4]byte) (*groundImageResolver, error) {
	g := &groundImageResolver{i: i, ui: ui, mods: mods, textures: map[string]groundImageTexture{}}
	var err error
	if g.balance, err = readTable(`Units\UnitBalance.slk`); err != nil {
		return nil, err
	}
	if g.splats, err = readTable(`Splats\UberSplatData.slk`); err != nil {
		return nil, err
	}
	misc := ini{}
	for _, name := range []string{`UI\MiscData.txt`, `Units\MiscData.txt`} {
		values, e := i.profile(name)
		if errors.Is(e, ErrMissing) {
			continue
		}
		if e != nil {
			return nil, e
		}
		mergeINI(misc, values)
	}
	body, err := i.doc.ReadOriginalMember("war3mapMisc.txt")
	if err == nil {
		i.record("war3mapMisc.txt", "map", body)
		values, e := parseINI(body)
		if e != nil {
			return nil, fmt.Errorf("war3mapMisc.txt：%w", e)
		}
		mergeINI(misc, values)
	} else if !errors.Is(err, editdoc.ErrMemberNotFound) {
		return nil, &ResourceReadError{Path: "war3mapMisc.txt", Source: "map", Cause: err}
	}
	// type0最终色＝全局影子色×image色（work63 §6），image色默认白。
	if raw, ok := misc["fogofwar"]["shadowimagecolor"]; !ok {
		g.shadowColorReason = "缺[FogOfWar]ShadowImageColor"
	} else if v, e := argb(raw); e != nil {
		g.shadowColorReason = "[FogOfWar]ShadowImageColor坏值：" + e.Error()
	} else {
		g.shadowColor = [4]float32{float32(v[1]) / 255, float32(v[2]) / 255, float32(v[3]) / 255, float32(v[0]) / 255}
	}
	for n, c := range lut[0][groundImageStampIndex] {
		g.stampColor[n] = float32(c) / 255
	}
	// 原Storm_GetIniString取不到ItemShadowFile即不建物品影子；其余两键缺失／坏值分别记原因。
	if name, ok := misc["misc"]["itemshadowfile"]; ok && !nonePath(name) {
		item := &GroundImageEntry{Source: GroundImageItemShadow, Name: shadowImagePath(name)}
		for _, field := range []struct {
			key string
			out *[2]float32
		}{{"ItemShadowSize", &item.Size}, {"ItemShadowOffset", &item.Offset}} {
			if _, present := misc["misc"][strings.ToLower(field.key)]; !present {
				item.Reason = "缺[Misc]" + field.key
				break
			}
			if *field.out, err = iniPair(misc, "Misc", field.key); err != nil {
				item.Reason = "[Misc]" + field.key + "坏值：" + err.Error()
				break
			}
		}
		if item.Reason == "" && (item.Size[0] <= 0 || item.Size[1] <= 0) {
			item.Reason = "[Misc]ItemShadowSize不是正尺寸"
		}
		g.item = item
	}
	return g, nil
}

func (g *groundImageResolver) add(e GroundImageEntry) {
	e.Name, e.Reason = strings.Clone(e.Name), strings.Clone(e.Reason)
	g.entries = append(g.entries, e)
}

// 只对已Ready的单位／地上物品建立；HP0单位按V3政策视为已死亡，不留影子／ubersplat。
func (g *groundImageResolver) resolve(ordinal uint32, entry UnitItemEntry, v units.Placement) {
	if entry.Kind == UnitItemGroundItem {
		if g.item != nil {
			e := *g.item
			e.Ordinal = ordinal
			if e.Reason == "" {
				g.shadow(&e)
			}
			g.add(e)
		}
		return
	}
	if entry.Kind != UnitItemUnit || v.HitPoints == 0 {
		return
	}
	base := g.mods.BaseID(v.TypeID)
	id, typeID := string(base[:]), string(v.TypeID[:])
	ui, balance := slkRow(g.ui, id), slkRow(g.balance, id)
	text := func(field string, row map[string]string, column string) (string, error) {
		if m, found := findModification(g.mods, v.TypeID, field); found {
			if m.Type != obj.ValueString {
				return "", fmt.Errorf("%s字段%s不是字符串", typeID, field)
			}
			return m.String, nil
		}
		return row[strings.ToLower(column)], nil
	}
	number := func(field string, row map[string]string, column string) (float32, error) {
		if m, found := findModification(g.mods, v.TypeID, field); found {
			switch m.Type {
			case obj.ValueInt:
				return float32(m.Value), nil
			case obj.ValueReal, obj.ValueUnreal:
				if finite(m.Real) {
					return m.Real, nil
				}
			}
			return 0, fmt.Errorf("%s字段%s不是有效数值", typeID, field)
		}
		raw := strings.TrimSpace(row[strings.ToLower(column)])
		if raw == "" || raw == "_" || raw == "-" {
			return 0, nil
		}
		x, err := strconv.ParseFloat(raw, 32)
		if err != nil || math.IsNaN(x) || math.IsInf(x, 0) {
			return 0, fmt.Errorf("%s字段%s数值无效", typeID, column)
		}
		return float32(x), nil
	}
	building, err := number("ubdg", balance, "isbldg")
	if err != nil {
		g.add(GroundImageEntry{Ordinal: ordinal, Source: GroundImageBuildingShadow, Reason: err.Error()})
		return
	}
	if building != 0 {
		// 原sub_6F64C1E0：建筑只取buildingShadow；uberSplat为V3静态政策。
		if name, err := text("ushb", ui, "buildingShadow"); err != nil {
			g.add(GroundImageEntry{Ordinal: ordinal, Source: GroundImageBuildingShadow, Reason: err.Error()})
		} else if !nonePath(name) {
			g.add(g.buildingShadow(ordinal, name))
		}
		if splat, err := text("uubs", ui, "uberSplat"); err != nil {
			g.add(GroundImageEntry{Ordinal: ordinal, Source: GroundImageUberSplat, Reason: err.Error()})
		} else if !nonePath(splat) {
			g.add(g.uberSplat(ordinal, strings.TrimSpace(splat)))
		}
		return
	}
	name, err := text("ushu", ui, "unitShadow")
	if err == nil && nonePath(name) {
		return
	}
	e := GroundImageEntry{Ordinal: ordinal, Source: GroundImageUnitShadow, Name: shadowImagePath(name)}
	if err != nil {
		e.Reason = err.Error()
		g.add(e)
		return
	}
	var values [4]float32
	for n, field := range [4][2]string{{"ushw", "shadowW"}, {"ushh", "shadowH"}, {"ushx", "shadowX"}, {"ushy", "shadowY"}} {
		if values[n], err = number(field[0], ui, field[1]); err != nil {
			e.Reason = err.Error()
			break
		}
	}
	e.Size, e.Offset = [2]float32{values[0], values[1]}, [2]float32{values[2], values[3]}
	if e.Reason == "" && (e.Size[0] <= 0 || e.Size[1] <= 0) {
		e.Reason = typeID + "的shadowW/H不是正尺寸"
	}
	if e.Reason == "" {
		// 原sub_6F339450读CUnitUI+0x90（shadowOnWater布尔）；建筑与物品不走此路（docs/383 §3）。
		onWater, err := number("ushr", ui, "shadowOnWater")
		if err != nil {
			e.Reason = err.Error()
		}
		e.OnWater = onWater != 0
	}
	if e.Reason == "" {
		g.shadow(&e)
	}
	g.add(e)
}

func (g *groundImageResolver) shadow(e *GroundImageEntry) {
	if g.shadowColorReason != "" {
		e.Reason = g.shadowColorReason
		return
	}
	t := g.texture(e.Name)
	e.Texture, e.Color = t.key, g.shadowColor
	if t.err != nil {
		e.Reason = textureReason(e.Name, t.err)
	}
}

// 建筑影子尺寸来源（sub_6F76D720→6F713B20）未闭：V3取贴图像素×32单位，颜色取固定bshd单层shade色。
func (g *groundImageResolver) buildingShadow(ordinal uint32, raw string) GroundImageEntry {
	name := shadowImagePath(raw)
	e := GroundImageEntry{Ordinal: ordinal, Source: GroundImageBuildingShadow, Name: name, Color: g.stampColor}
	key := "mask\x00" + strings.ToLower(name)
	t, ok := g.textures[key]
	if !ok {
		t = g.i.groundImageMask(name)
		g.textures[key] = t
	}
	e.Texture, e.Anchor, e.Size = t.key, t.anchor, t.size
	if t.err != nil {
		e.Reason = textureReason(name, t.err)
	}
	return e
}

// V3政策：Dir\file贴图，Scale为半边长，BlendMode1加性，其余alpha；静态显示middle RGBA。
func (g *groundImageResolver) uberSplat(ordinal uint32, id string) GroundImageEntry {
	e := GroundImageEntry{Ordinal: ordinal, Source: GroundImageUberSplat, Name: id}
	row := slkRowFold(g.splats, id)
	if row == nil {
		e.Reason = "UberSplatData.slk缺" + id + "行"
		return e
	}
	scale, err := strconv.ParseFloat(strings.TrimSpace(row["scale"]), 32)
	if err != nil || !(scale > 0) || scale > 32768 {
		e.Reason = "ubersplat " + id + "的Scale无效"
		return e
	}
	for n, column := range [4]string{"middler", "middleg", "middleb", "middlea"} {
		c, err := strconv.ParseFloat(strings.TrimSpace(row[column]), 32)
		if err != nil || math.IsNaN(c) {
			e.Reason = "ubersplat " + id + "的" + column + "无效"
			return e
		}
		e.Color[n] = float32(min(max(c, 0), 255) / 255)
	}
	if raw := strings.TrimSpace(row["blendmode"]); raw != "" {
		mode, err := strconv.Atoi(raw)
		if err != nil {
			e.Reason = "ubersplat " + id + "的BlendMode无效"
			return e
		}
		e.Additive = mode == 1
	}
	e.Offset, e.Size = [2]float32{float32(scale), float32(scale)}, [2]float32{float32(2 * scale), float32(2 * scale)}
	e.Name = strings.TrimRight(strings.ReplaceAll(strings.TrimSpace(row["dir"]), "/", `\`), `\`) + `\` + strings.TrimSpace(row["file"])
	t := g.texture(e.Name)
	e.Texture = t.key
	if t.err != nil {
		e.Reason = textureReason(e.Name, t.err)
	}
	return e
}

func (g *groundImageResolver) texture(name string) groundImageTexture {
	key := strings.ToLower(name)
	if t, ok := g.textures[key]; ok {
		return t
	}
	var t groundImageTexture
	levels, err := g.i.groundImageLevels(name)
	if err == nil {
		t.key = groundImageKey("v3/ground-image/texture/1", textureIdentity(levels, 0))
		g.i.textures[t.key] = render.TextureAsset{Key: t.key, Levels: levels, Sampling: render.SamplingExistingModel}
	}
	t.err = err
	g.textures[key] = t
	return t
}

// 原纹理工厂先.tga后.blp；地图覆盖优先，坏读不降格为缺失。
func (i *importer) groundImageLevels(name string) ([]rendering.TextureMipRGBA, error) {
	base := strings.ReplaceAll(strings.TrimSpace(name), `\`, "/")
	if ext := path.Ext(base); strings.EqualFold(ext, ".tga") || strings.EqualFold(ext, ".blp") {
		base = base[:len(base)-len(ext)]
	}
	var err error
	for _, candidate := range []string{base + ".tga", base + ".blp"} {
		var data []byte
		data, err = i.read(candidate)
		if errors.Is(err, ErrMissing) {
			continue
		}
		if err != nil {
			return nil, err
		}
		return textureLevels(candidate, data)
	}
	return nil, err
}

// 与固定bshd同解码（alpha>128、底行优先红anchor）；外加1px透明边，线性过滤即收成软边。
func (i *importer) groundImageMask(name string) groundImageTexture {
	image, source, err := i.r2Image(name)
	if err != nil {
		return groundImageTexture{err: err}
	}
	mask, err := fixedShadowFromImage(image, source)
	if err != nil {
		return groundImageTexture{err: err}
	}
	w, h := int(mask.Width)+2, int(mask.Height)+2
	pixels := make([]byte, w*h*4)
	for n := 0; n < w*h; n++ {
		pixels[n*4], pixels[n*4+1], pixels[n*4+2] = 255, 255, 255
	}
	for y := 0; y < int(mask.Height); y++ {
		for x := 0; x < int(mask.Width); x++ {
			pixels[((y+1)*w+x+1)*4+3] = mask.Mask[y*int(mask.Width)+x]
		}
	}
	t := groundImageTexture{key: groundImageKey("v3/ground-image/bshd-mask/1", mask.Key), anchor: [2]int32{mask.AnchorX + 1, mask.AnchorY + 1}, size: [2]float32{float32(w) * 32, float32(h) * 32}}
	i.textures[t.key] = render.TextureAsset{Key: t.key, Levels: []rendering.TextureMipRGBA{{Width: uint32(w), Height: uint32(h), Pixels: pixels}}, Sampling: render.SamplingExistingModel}
	return t
}

// type0与建筑影子都补同一目录前缀（docs/383 §3.5）；原拼接不判断名字是否已含路径。
func shadowImagePath(name string) string {
	return `ReplaceableTextures\Shadows\` + strings.TrimSpace(name)
}

func textureReason(name string, err error) string {
	if errors.Is(err, ErrMissing) {
		return name + "贴图明确缺失"
	}
	return name + "贴图坏读或坏正文：" + err.Error()
}

func groundImageKey(domain string, content render.AssetKey) (key render.AssetKey) {
	h := sha256.New()
	h.Write([]byte(domain))
	h.Write(content[:])
	copy(key[:], h.Sum(nil))
	return
}

func slkRow(t *slk.Table, id string) map[string]string {
	if t == nil {
		return nil
	}
	return t.Row(id)
}

func slkRowFold(t *slk.Table, id string) map[string]string {
	if t == nil {
		return nil
	}
	return t.RowFold(id)
}

// 在单位World镜像之后按真实地图原点定矩形；只读冻结目录，不重读资源。
func appendGroundImages(p *Prepared) {
	catalog := p.UnitItems
	origin := [2]float32{p.Terrain.CenterX, p.Terrain.CenterY}
	if p.Cliffs != nil && p.Cliffs.State != nil {
		origin = [2]float32(p.Cliffs.State.Layout().Info().NativeOrigin)
	}
	for _, e := range catalog.GroundImages {
		placement := catalog.File.Placements[e.Ordinal]
		if e.Reason != "" {
			p.Scene.Unsupported = append(p.Scene.Unsupported, render.UnsupportedFeature{Feature: "未画对象影子／ubersplat", Detail: fmt.Sprintf("ordinal=%d type=%s：%s", e.Ordinal, placement.TypeID, e.Reason)})
			continue
		}
		image := render.GroundImage{Kind: render.GroundImageShadow, Owner: p.UnitItemObjects[e.Ordinal].ID, Texture: e.Texture, Min: [2]float32{placement.X - e.Offset[0], placement.Y - e.Offset[1]}, Size: e.Size, Color: e.Color, Additive: e.Additive}
		if e.Source == GroundImageUberSplat {
			image.Kind = render.GroundImageSplat
		}
		if e.Source == GroundImageBuildingShadow {
			// 同固定bshd的_ftol量化：anchor texel落在trunc((pos−原点)/32)。
			for axis, value := range [2]float32{placement.X, placement.Y} {
				texel := math.Trunc((float64(value) - float64(origin[axis])) / 32)
				image.Min[axis] = float32(float64(origin[axis]) + (texel-float64(e.Anchor[axis]))*32)
			}
		}
		p.Scene.GroundImages = append(p.Scene.GroundImages, image)
		if e.OnWater {
			// 原第二张：同名、同wh／xy、同位置，随后sub_6F76F4E0(1)置0x200与0x400（两参取1为V3读法，待原生证）。
			image.AboveWater, image.WaterAlpha = true, true
			p.Scene.GroundImages = append(p.Scene.GroundImages, image)
		}
	}
}
