package sceneimport

import (
	"context"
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

	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/gamedata"
	"terrainstudiokaijuv3/internal/mpq"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/mdx"
	"terrainstudiokaijuv3/internal/war3/w3i"
)

// ResourceSource记录本次实际读到的来源与正文，绝不把请求路径当已加载来源。
type ResourceSource struct {
	Path, Source, SHA256 string
	Bytes                int
}

func SameResources(a, b *Prepared) bool {
	if a != nil && b != nil && !sameWeatherResources(a.Weather, b.Weather) {
		return false
	}
	if a == nil || b == nil || !sameUnitItems(a.UnitItems, b.UnitItems) || a.EditorProfile.Info() != b.EditorProfile.Info() || !a.DNC.SameSources(b.DNC) || !sameShoreResources(a.Shore, b.Shore) || !sameBrushRules(a.Rules, b.Rules) || !sameCliffCatalog(a, b) || !sameBlightCatalog(a, b) || !sameSpecialResources(a, b) || len(a.Sources) != len(b.Sources) || len(a.Profiles) != len(b.Profiles) {
		return false
	}
	for n := range a.Sources {
		if a.Sources[n] != b.Sources[n] {
			return false
		}
	}
	for n := range a.Profiles {
		if a.Profiles[n] != b.Profiles[n] {
			return false
		}
	}
	return true
}

func (i *importer) record(name, source string, data []byte) {
	if i.sources == nil {
		i.sources = map[string]ResourceSource{}
	}
	digest := sha256.Sum256(data)
	name = strings.ToLower(strings.ReplaceAll(strings.TrimSpace(name), "/", `\`))
	// 同名同源同正文重读沿用已登记值，manifest与各attempt共享同一组字符串，不再逐次新建。
	var sha [64]byte
	hex.Encode(sha[:], digest[:])
	if old, ok := i.sources[name]; ok && old.Source == source && old.Bytes == len(data) && old.SHA256 == string(sha[:]) {
		return
	}
	i.sources[name] = ResourceSource{Path: name, Source: source, SHA256: string(sha[:]), Bytes: len(data)}
}
func (i *importer) sourceList() []ResourceSource {
	out := make([]ResourceSource, 0, len(i.sources))
	for _, source := range i.sources {
		out = append(out, source)
	}
	sort.Slice(out, func(a, b int) bool { return strings.ToLower(out[a].Path) < strings.ToLower(out[b].Path) })
	return out
}

type ini map[string]map[string]string

// 雾按原PROFILE追加值链；DNC仅两键保首token，其它配置保持原冲突策略。
func parseINI(data []byte) (ini, error) {
	out, _, err := parseINIWithFog(data)
	return out, err
}

func parseINIWithFog(data []byte) (ini, map[string][]string, error) {
	out := ini{}
	fog := map[string][]string{}
	section := ""
	for lineNo, raw := range strings.Split(strings.TrimPrefix(string(data), "\ufeff"), "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "//") || strings.HasPrefix(line, ";") || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			section = strings.ToLower(strings.TrimSpace(line[1 : len(line)-1]))
			if out[section] == nil {
				out[section] = map[string]string{}
			}
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok || section == "" {
			return nil, nil, fmt.Errorf("配置第%d行缺少节或赋值", lineNo+1)
		}
		key = strings.ToLower(strings.TrimSpace(key))
		value = strings.TrimSpace(value)
		if key == "" {
			return nil, nil, fmt.Errorf("配置第%d行键为空", lineNo+1)
		}
		if section == "misc" && (key == "scaledanimtime" || key == "dayhours") {
			// 先行profile读者也须接受同两键的合法追加；显式空首值不由后项补齐。
			if _, found := out[section][key]; !found {
				var token string
				if strings.HasPrefix(value, "\"") {
					token, _, _ = strings.Cut(value[1:], "\"")
				} else {
					token, _, _ = strings.Cut(value, ",")
				}
				out[section][key] = token
			}
			continue
		}
		if section == "terrainzfog" {
			// 其它旧读者只需标量视图；实际雾必须读取完整token链。
			if _, found := out[section][key]; !found {
				out[section][key] = strings.Trim(value, "\"")
			}
			chain := fog[key]
			for value != "" {
				var token string
				if value[0] == '"' {
					token, value, _ = strings.Cut(value[1:], "\"")
					value = strings.TrimPrefix(value, ",")
				} else {
					token, value, _ = strings.Cut(value, ",")
				}
				chain = append(chain, token)
			}
			fog[key] = chain
			continue
		}
		value = strings.Trim(value, "\"")
		if old, found := out[section][key]; found && old != value {
			return nil, nil, fmt.Errorf("配置[%s]%s重复且冲突", section, key)
		}
		out[section][key] = value
	}
	return out, fog, nil
}
func mergeINI(base, override ini) {
	for section, values := range override {
		if base[section] == nil {
			base[section] = map[string]string{}
		}
		for key, value := range values {
			base[section][key] = value
		}
	}
}
func (i *importer) profile(name string) (ini, error) {
	data, err := i.read(name)
	if err != nil {
		return nil, err
	}
	p, err := parseINI(data)
	if err != nil {
		return nil, fmt.Errorf("%s：%w", name, err)
	}
	return p, nil
}
func (i *importer) misc() (ini, error) {
	profile, _, err := i.miscWithBlightSources()
	return profile, err
}
func iniFloat(p ini, section, key string) (float32, error) {
	raw, ok := p[strings.ToLower(section)][strings.ToLower(key)]
	if !ok {
		return 0, fmt.Errorf("配置缺少[%s]%s", section, key)
	}
	v, err := strconv.ParseFloat(strings.TrimSpace(raw), 32)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
		return 0, fmt.Errorf("配置[%s]%s不是有限数", section, key)
	}
	return float32(v), nil
}
func iniPair(p ini, section, key string) ([2]float32, error) {
	var result [2]float32
	parts := strings.Split(p[strings.ToLower(section)][strings.ToLower(key)], ",")
	if len(parts) != 2 {
		return result, fmt.Errorf("配置[%s]%s需要两元素", section, key)
	}
	for n, v := range parts {
		x, err := strconv.ParseFloat(strings.TrimSpace(v), 32)
		if err != nil || math.IsNaN(x) || math.IsInf(x, 0) {
			return result, fmt.Errorf("配置%s元素无效", key)
		}
		result[n] = float32(x)
	}
	return result, nil
}
func (i *importer) brushRules() (editdoc.BrushRules, error) {
	var rules editdoc.BrushRules
	rules.EnforceWaterLimits = i.profileInfo().EnforceWaterLimits
	misc, selected, err := i.miscWithBlightSources()
	if err != nil {
		return rules, err
	}
	editor, err := i.profile(`UI\WorldEditData.txt`)
	if err != nil {
		return rules, err
	}
	// 地图杂项只覆盖明确存在的键；不以研究样本值或源码缺键fallback冒安装值。
	if values := misc["worldeditmisc"]; values != nil {
		mergeINI(editor, ini{"worldeditmisc": values})
	}
	if values := misc["terraincellrarity"]; values != nil {
		mergeINI(editor, ini{"terraincellrarity": values})
	}
	for _, field := range []struct {
		key string
		out *float32
	}{{"MinHeight", &rules.MinHeight}, {"MaxHeight", &rules.MaxHeight}, {"MaxSlope", &rules.MaxSlope}} {
		*field.out, err = iniFloat(misc, "Terrain", field.key)
		if err != nil {
			return rules, err
		}
	}
	rules.SmoothNormal, err = iniPair(editor, "WorldEditMisc", "SmoothBrushWeightsNormal")
	if err != nil {
		return rules, err
	}
	rules.SmoothReverse, err = iniPair(editor, "WorldEditMisc", "SmoothBrushWeightsReverse")
	if err != nil {
		return rules, err
	}
	if rules.MinHeight > rules.MaxHeight || rules.MaxSlope < 0 {
		return rules, errors.New("高度上下界或坡度范围无效")
	}
	var total int64
	for n := range rules.TextureWeights {
		key := fmt.Sprintf("%02d", n)
		raw, exists := editor["terraincellrarity"][key]
		weight, parseErr := strconv.ParseInt(strings.TrimSpace(raw), 10, 32)
		if !exists || parseErr != nil || weight < 0 {
			return rules, fmt.Errorf("配置[TerrainCellRarity]%s缺失或不是非负整数", key)
		}
		rules.TextureWeights[n] = int32(weight)
		total += weight
	}
	if total == 0 || total > math.MaxInt32 {
		return rules, errors.New("普通纹理权重总量无效")
	}
	rules.Blight, i.blightRulesEvidence, err = i.originalBlightBrushRules(misc, selected)
	if err != nil {
		return rules, err
	}
	rules.ID = i.brushRulesIdentity(rules)
	i.blightRulesEvidence.RulesID = rules.ID
	return rules, nil
}

type archiveReader struct{ archive mpq.Archive }

func (a archiveReader) ReadOriginalMember(name string) ([]byte, error) {
	if !a.archive.Has(name) {
		return nil, editdoc.ErrMemberNotFound
	}
	return a.archive.Read(name)
}

// ReadOpenRules在作者Open前只读准备配置。随后Prepare在作者原包副本重读并核ID，
// 两次读取不一致则拒绝发布候选，政策本身永不执行磁盘I/O。
func ReadOpenRules(ctx context.Context, mapPath, gameDir, workDir string) (editdoc.BrushRules, error) {
	profile, _ := ResolveEditorProfile("")
	return ReadOpenRulesWithProfile(ctx, mapPath, gameDir, workDir, profile)
}

func ReadOpenRulesWithProfile(ctx context.Context, mapPath, gameDir, workDir string, profile EditorProfile) (editdoc.BrushRules, error) {
	if !profile.valid() {
		return editdoc.BrushRules{}, errors.New("打开缺少登记的编辑器profile")
	}
	a, err := mpq.OpenWithTemporaryDirectory(mapPath, workDir)
	if err != nil {
		return editdoc.BrushRules{}, err
	}
	defer a.Close()
	g, err := gamedata.Open(gameDir)
	if err != nil {
		return editdoc.BrushRules{}, err
	}
	defer g.Close()
	i := &importer{ctx: ctx, doc: archiveReader{a}, game: g, editorProfile: profile}
	return i.brushRules()
}

func (i *importer) groundTexture(name string, profile render.GroundProfile) (render.AssetKey, uint32, error) {
	if profile.Target != render.GroundKKWEEditorD3D8 || profile.TextureQuality > 2 || profile.LegacyMaxDimension == 0 {
		return render.AssetKey{}, 0, errors.New("普通地表兼容配置无效")
	}
	// 原4EFCA0先去已有扩展，再按每种格式分别走地图/客户端来源。
	// 不能让地图BLP抢过客户端TGA，也不只对无扩展请求使用该顺序。
	actual := strings.ReplaceAll(name, `\`, "/")
	base := strings.TrimSuffix(actual, path.Ext(actual))
	candidates := []string{base + ".tga", base + ".blp"}
	var data []byte
	var err error
	for _, candidate := range candidates {
		data, err = i.read(candidate)
		if err == nil {
			actual = candidate
			break
		}
		if !errors.Is(err, ErrMissing) {
			return render.AssetKey{}, 0, err
		}
	}
	if err != nil {
		return render.AssetKey{}, 0, err
	}
	levels, err := textureLevels(actual, data)
	if err != nil {
		return render.AssetKey{}, 0, err
	}
	selected := 0
	if strings.EqualFold(path.Ext(actual), ".tga") {
		// 原7022F0直接以CImage原尺寸创建，无BLP capsFold。当前只冻结
		// 质量2的高颜色/mip0单级域；不能仅因质量1选级相同便冒颜色等效。
		if profile.TextureQuality != 2 {
			return render.AssetKey{}, 0, errors.New("TGA当前仅开放已闭合的质量2域；其余质量的颜色或低级生成不能猜测")
		}
	} else {
		selected, err = selectGroundMip(levels, profile)
		if err != nil {
			return render.AssetKey{}, 0, err
		}
	}
	one := []rendering.TextureMipRGBA{levels[selected]}
	key := nativeGroundIdentity(one, uint32(selected), profile)
	i.textures[key] = render.TextureAsset{Key: key, Levels: one, Sampling: render.SamplingNativeGroundSingleLevel}
	return key, uint32(selected), nil
}
func selectGroundMip(levels []rendering.TextureMipRGBA, p render.GroundProfile) (int, error) {
	if len(levels) == 0 || p.LegacyMaxDimension == 0 || p.TextureQuality > 2 {
		return 0, errors.New("地表mip配置无效")
	}
	fold := 0
	for levels[fold].Width > p.LegacyMaxDimension || levels[fold].Height > p.LegacyMaxDimension {
		fold++
		if fold >= len(levels) {
			return 0, errors.New("BLP缺少设备选级要求的原mip")
		}
	}
	if p.TextureQuality == 0 && fold+1 < len(levels) {
		fold++
	}
	return fold, nil
}
func nativeGroundIdentity(levels []rendering.TextureMipRGBA, mip uint32, p render.GroundProfile) render.AssetKey {
	h := sha256.New()
	base := textureIdentity(levels, 0)
	h.Write(base[:])
	binary.Write(h, binary.LittleEndian, mip)
	h.Write([]byte{byte(render.SamplingNativeGroundSingleLevel), byte(p.Target), p.TextureQuality, p.UVQualityCache})
	binary.Write(h, binary.LittleEndian, p.LegacyMaxDimension)
	var out render.AssetKey
	copy(out[:], h.Sum(nil))
	return out
}

func argb(raw string) ([4]byte, error) {
	var out [4]byte
	parts := strings.Split(raw, ",")
	if len(parts) != 4 {
		return out, errors.New("颜色需要A,R,G,B四通道")
	}
	for n, p := range parts {
		v, err := strconv.ParseUint(strings.TrimSpace(p), 10, 8)
		if err != nil {
			return out, err
		}
		out[n] = byte(v)
	}
	return out, nil
}
func shadeLUT(p ini, dark bool) ([4][256][4]byte, error) {
	var out [4][256][4]byte
	masked := "blackmasked"
	if dark {
		masked = "darkmasked"
	}
	keys := [4][3]string{{"", "foggedterrain", masked + "terrain"}, {"boundaryterrain", "foggedboundaryterrain", masked + "terrain"}, {"", "foggedobject", masked + "object"}, {"boundaryobject", "foggedboundaryobject", masked + "object"}}
	for row, names := range keys {
		var ends [3][4]byte
		if row == 2 {
			ends[0] = [4]byte{255, 255, 255, 255}
		}
		for n, key := range names {
			if key == "" {
				continue
			}
			raw, ok := p["fogofwar"][key]
			if !ok {
				return out, fmt.Errorf("缺少[FogOfWar]%s", key)
			}
			value, err := argb(raw)
			if err != nil {
				return out, fmt.Errorf("[FogOfWar]%s：%w", key, err)
			}
			ends[n] = value
		}
		for index := 0; index < 256; index++ {
			for channel, argbChannel := range [4]int{1, 2, 3, 0} {
				a, b, den := 0, 1, 128
				weight := index
				if index >= 128 {
					a, b, den, weight = 1, 2, 127, index-128
				}
				out[row][index][channel] = byte(((den-weight)*int(ends[a][argbChannel]) + weight*int(ends[b][argbChannel])) / den)
			}
		}
	}
	return out, nil
}

func (i *importer) prepareEnvironment(p *Prepared, tileset byte) error {
	mapInfo, err := i.doc.ReadOriginalMember("war3map.w3i")
	if err != nil {
		return fmt.Errorf("地图环境：%w", err)
	}
	i.record("war3map.w3i", "map", mapInfo)
	env, err := w3i.ParseEnvironment(mapInfo)
	if err != nil {
		return err
	}
	misc, err := i.misc()
	if err != nil {
		return err
	}
	p.Scene.Shade.LUT, err = shadeLUT(misc, env.Flags&w3i.UseDarkMaskedAreas != 0)
	if err != nil {
		return err
	}
	p.Scene.Shade.ShadowEnabled, p.Scene.Shade.BoundaryEnabled = true, true
	shd, err := i.doc.ReadOriginalMember("war3map.shd")
	if err == nil {
		want := uint64(p.Terrain.Width-1) * uint64(p.Terrain.Height-1) * 16
		if uint64(len(shd)) != want {
			return fmt.Errorf("原SHD尺寸不符：%d/%d", len(shd), want)
		}
		i.record("war3map.shd", "map", shd)
		p.Scene.Shade.SavedPresent = true
		p.Scene.Shade.SavedSHD = append([]byte(nil), shd...)
	} else if !errors.Is(err, editdoc.ErrMemberNotFound) {
		return fmt.Errorf("原SHD坏读：%w", err)
	}
	world, err := i.profile(`UI\WorldEditData.txt`)
	if err != nil {
		return err
	}
	if env.HasEnvironment && env.LightTileset != 0 {
		tileset = env.LightTileset
	}
	clock, err := i.dncConfig()
	if err != nil {
		return err
	}
	// R85c用户裁决：雾是显示项，开图默认无雾；地图雾只暴露在MapFog，经terrain.view取用。
	// R85d：地图雾取不到不阻断开图；地图天气只列条目，经terrain.view ShowMapWeather才创建。
	i.mapFog(p, env)
	i.mapWeather(p, env)
	p.Scene.Environment = render.EnvironmentState{Revision: 1, TimeOfDayHours: 12, LightingEnabled: true}
	var names [2]string
	for slot, key := range [2]string{"terrainlights", "unitlights"} {
		name := world[key][strings.ToLower(string(tileset))]
		if name == "" {
			name = world[key]["l"]
		}
		if name == "" {
			return fmt.Errorf("DNC缺少%s/%c", key, tileset)
		}
		names[slot] = name
	}
	return i.prepareDNC(p, names, mdx.DNCCompileConfig{ScaledAnimTime: clock[0], DayHours: clock[1]})
}
func (i *importer) dncConfig() ([2]float32, error) {
	values := ini{"misc": map[string]string{}}
	for n, name := range []string{`Units\MiscData.txt`, `UI\MiscData.txt`, `UI\MiscUI.txt`, `UI\SoundInfo\MiscData.txt`, `Units\MiscGame.txt`, `war3campaignMisc.txt`, `war3mapMisc.txt`} {
		p, err := i.profile(name)
		if errors.Is(err, ErrMissing) {
			continue
		}
		if err != nil {
			return [2]float32{}, err
		}
		for _, key := range []string{"scaledanimtime", "dayhours"} {
			value, found := p["misc"][key]
			if !found {
				continue
			}
			// 基础四文件追加到同一PROFILE；后三层各自按键覆盖。
			if _, present := values["misc"][key]; n < 4 && present {
				continue
			}
			values["misc"][key] = value
		}
	}
	a, err := iniFloat(values, "Misc", "ScaledAnimTime")
	if err != nil {
		return [2]float32{}, err
	}
	b, err := iniFloat(values, "Misc", "DayHours")
	if err != nil || b <= 0 {
		return [2]float32{}, errors.New("DNC日时分母缺失或无效")
	}
	return [2]float32{a, b}, nil
}
func (i *importer) lightModel(name string) (*mdx.Model, error) {
	base := modelBasename(strings.ReplaceAll(name, `\`, "/"))
	for _, candidate := range []string{base + ".mdx", base + ".mdl"} {
		data, err := i.read(candidate)
		if errors.Is(err, ErrMissing) {
			continue
		}
		if err != nil {
			return nil, err
		}
		var m *mdx.Model
		if strings.HasSuffix(candidate, ".mdl") {
			m, err = mdx.ParseMDLSource(data)
		} else {
			m, err = mdx.ParseSource(data)
		}
		if err != nil {
			return nil, err
		}
		rig, rigErr := m.BuildSceneLightRig()
		if rigErr != nil {
			return nil, rigErr
		}
		if rig.CameraDependent {
			return nil, errors.New("固定DNC含依赖相机的灯节点，不能使用猜测朝向")
		}
		return m, nil
	}
	return nil, fmt.Errorf("%w：DNC %s", ErrMissing, name)
}
func sampleDNC(model *mdx.Model, hour, scaled, day float32) (render.LightingState, error) {
	return sampleDNCSource(model, hour, scaled, day, false)
}

// 旧固定采样入口保留R70／Legacy调用；正式Game冷准备改走持久DNC定义。
func sampleDNCSource(model *mdx.Model, hour, scaled, day float32, gameColor bool) (render.LightingState, error) {
	var out render.LightingState
	sampleColor := mdx.SampleLightColor
	if gameColor {
		sampleColor = mdx.SampleLightColorGame
	}
	pose, err := model.FixedDNCPose(hour, scaled, day)
	if err != nil {
		return out, err
	}
	nodes := model.AnimationNodes()
	groups := make([][]uint32, len(model.Lights))
	for n, l := range model.Lights {
		groups[n] = []uint32{uint32(l.NodeIndex)}
	}
	identity := [16]float64{1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1}
	palette, err := mdx.SampleSkinPalette(nodes, groups, pose, model.GlobalSequences, mdx.SkinContext{InstanceWorld: identity, CameraDirection: [3]float64{0, 1, 0}})
	if err != nil {
		return out, err
	}
	for n, l := range model.Lights {
		if l.Type != 1 && l.Type != 2 {
			return out, errors.New("DNC含本批未支持的局部点灯")
		}
		if l.VisibilityTrack.Sample(pose, model.GlobalSequences, [3]float32{1})[0] <= 0 {
			continue
		}
		intensity := max(0, l.IntensityTrack.Sample(pose, model.GlobalSequences, [3]float32{l.Intensity})[0])
		ambient := max(0, l.AmbientIntensityTrack.Sample(pose, model.GlobalSequences, [3]float32{l.AmbientIntensity})[0])
		color := sampleColor(l.ColorTrack, pose, model.GlobalSequences, l.Color, intensity)
		amb := sampleColor(l.AmbientColorTrack, pose, model.GlobalSequences, l.AmbientColor, ambient)
		for c := range out.Ambient {
			if !finite(color[c]) || !finite(amb[c]) {
				return out, errors.New("DNC颜色非有限")
			}
			out.Ambient[c] += amb[c]
		}
		if l.Type == 1 {
			w := palette[n]
			length := float32(math.Sqrt(float64(w[8]*w[8] + w[9]*w[9] + w[10]*w[10])))
			if length == 0 || !finite(length) {
				return out, errors.New("DNC方向退化")
			}
			out.Directional = append(out.Directional, render.DirectionalLight{Direction: [3]float32{-w[8] / length, -w[10] / length, -w[9] / length}, Diffuse: color})
		}
	}
	return out, nil
}
