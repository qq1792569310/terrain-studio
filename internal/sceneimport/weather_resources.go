package sceneimport

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"path"
	"sort"
	"strings"

	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/gamedata"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/blp"
	"terrainstudiokaijuv3/internal/war3/slk"
	"terrainstudiokaijuv3/internal/war3/weather"
)

type preparedWeatherProfile struct {
	profile *weather.Profile
	binding render.WeatherTextureBinding
	sources []ResourceSource
}

// PreparedWeather只持不可变已消费目录；运行粒子及随机态属于app逻辑owner。
type PreparedWeather struct {
	profiles    map[weather.EffectID]preparedWeatherProfile
	nextID      uint64
	quality     uint32
	table       *slk.Table
	tableSource ResourceSource
}

type PreparedWeatherAddition struct {
	Catalog  *PreparedWeather
	Bindings []render.WeatherTextureBinding
}

func (p *PreparedWeather) Profile(id weather.EffectID) *weather.Profile {
	if p == nil {
		return nil
	}
	return p.profiles[id].profile
}

func (p *PreparedWeather) Bindings() []render.WeatherTextureBinding {
	if p == nil {
		return nil
	}
	ids := make([]weather.EffectID, 0, len(p.profiles))
	for id := range p.profiles {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(a, b int) bool {
		return p.profiles[ids[a]].binding.ProfileID < p.profiles[ids[b]].binding.ProfileID
	})
	out := make([]render.WeatherTextureBinding, 0, len(ids))
	for _, id := range ids {
		out = append(out, p.profiles[id].binding)
	}
	return out
}

func (p *PreparedWeather) Sources() []ResourceSource {
	if p == nil {
		return nil
	}
	byPath := map[string]ResourceSource{}
	for _, v := range p.profiles {
		for _, s := range v.sources {
			byPath[s.Path] = s
		}
	}
	out := make([]ResourceSource, 0, len(byPath))
	for _, s := range byPath {
		out = append(out, s)
	}
	sort.Slice(out, func(a, b int) bool { return out[a].Path < out[b].Path })
	return out
}

func cloneWeatherCatalog(p *PreparedWeather, quality uint32) *PreparedWeather {
	next := &PreparedWeather{profiles: map[weather.EffectID]preparedWeatherProfile{}, quality: quality}
	if p != nil {
		next.nextID, next.table, next.tableSource = p.nextID, p.table, p.tableSource
		for id, v := range p.profiles {
			next.profiles[id] = v
		}
	}
	return next
}

func (p *PreparedWeather) Retain(refs []weather.EmitterRef) *PreparedWeather {
	if p == nil {
		return nil
	}
	next := cloneWeatherCatalog(p, p.quality)
	used := map[uint64]bool{}
	for _, ref := range refs {
		used[ref.ProfileID] = true
	}
	for id, v := range next.profiles {
		if !used[v.binding.ProfileID] {
			delete(next.profiles, id)
		}
	}
	if len(next.profiles) == 0 {
		next.table, next.tableSource = nil, ResourceSource{}
	}
	return next
}

func sameWeatherResources(a, b *PreparedWeather) bool {
	if a == nil || b == nil {
		return a == b
	}
	if a.quality != b.quality || len(a.profiles) != len(b.profiles) {
		return false
	}
	for id, v := range a.profiles {
		w, ok := b.profiles[id]
		if !ok || v.profile.Info() != w.profile.Info() || v.binding.Source != w.binding.Source || v.binding.Texture.Key != w.binding.Texture.Key {
			return false
		}
	}
	x, y := a.Sources(), b.Sources()
	if len(x) != len(y) {
		return false
	}
	for n := range x {
		if x[n] != y[n] {
			return false
		}
	}
	return true
}

// 只为真正新建的needs准备资源，类别复用不触发未消费行或纹理的错误。
func PrepareWeatherResources(ctx context.Context, doc *editdoc.Document, p *Prepared, needs []weather.CreationNeed, quality uint32) (*PreparedWeatherAddition, error) {
	if doc == nil || p == nil || doc.State().DocID != p.Scene.DocID {
		return nil, errors.New("天气资源缺少同Doc准备")
	}
	next := cloneWeatherCatalog(p.Weather, quality)
	if p.Weather != nil && p.Weather.quality != quality {
		return nil, errors.New("天气纹理相对质量不能在同scope隐式替换")
	}
	addition := &PreparedWeatherAddition{Catalog: next}
	if len(needs) == 0 {
		return addition, nil
	}
	game, err := gamedata.Open(p.GameDir)
	if err != nil {
		return nil, err
	}
	defer game.Close()
	i := &importer{ctx: ctx, doc: doc.ResourceView(), game: game, sources: map[string]ResourceSource{}}
	seen := map[weather.EffectID]bool{}
	for _, need := range needs {
		if seen[need.Effect] {
			continue
		}
		seen[need.Effect] = true
		if cached, ok := next.profiles[need.Effect]; ok {
			addition.Bindings = append(addition.Bindings, cached.binding)
			continue
		}
		if next.table == nil {
			next.table, err = i.table(`TerrainArt\Weather.slk`)
			if err != nil {
				return nil, fmt.Errorf("天气表：%w", err)
			}
			next.tableSource = i.source(`TerrainArt\Weather.slk`)
		}
		definition, e := gamedata.ParseWeatherDefinition(next.table.Row(string(need.Effect[:])))
		if e != nil {
			return nil, e
		}
		if next.nextID == ^uint64(0) {
			return nil, errors.New("天气profile身份已用尽")
		}
		next.nextID++
		profile, e := weather.Compile(next.nextID, *definition)
		if e != nil {
			return nil, e
		}
		i.sources = map[string]ResourceSource{next.tableSource.Path: next.tableSource}
		binding, e := i.weatherTexture(definition.TexturePath, quality)
		if e != nil {
			return nil, fmt.Errorf("天气%s贴图：%w", definition.ID, e)
		}
		binding.ProfileID, binding.Profile = next.nextID, profile
		next.profiles[need.Effect] = preparedWeatherProfile{profile: profile, binding: binding, sources: i.sourceList()}
		addition.Bindings = append(addition.Bindings, binding)
	}
	return addition, nil
}

func (i *importer) weatherTexture(name string, quality uint32) (render.WeatherTextureBinding, error) {
	base := strings.TrimSuffix(strings.ReplaceAll(name, `\`, "/"), path.Ext(name))
	var raw []byte
	var err error
	actual := ""
	for _, candidate := range []string{base + ".tga", base + ".blp"} {
		raw, err = i.read(candidate)
		if err == nil {
			actual = candidate
			break
		}
		if !errors.Is(err, ErrMissing) {
			return render.WeatherTextureBinding{}, err
		}
	}
	if actual == "" {
		return render.WeatherTextureBinding{}, err
	}
	isBLP := strings.EqualFold(path.Ext(actual), ".blp")
	input := raw
	if !isBLP {
		input = waterTGAInput(raw)
	}
	levels, err := textureLevels(actual, input)
	if err != nil {
		return render.WeatherTextureBinding{}, err
	}
	if !isBLP {
		external := true
		last := levels[0]
		for level, w, h := 1, max(uint32(1), levels[0].Width/2), max(uint32(1), levels[0].Height/2); levels[len(levels)-1].Width > 1 || levels[len(levels)-1].Height > 1; level, w, h = level+1, max(uint32(1), w/2), max(uint32(1), h/2) {
			var next []rendering.TextureMipRGBA
			if external {
				candidate := fmt.Sprintf("%s_mip%d.tga", actual[:len(actual)-4], level)
				data, e := i.read(candidate)
				if errors.Is(e, ErrMissing) {
					external = false
				} else if e != nil {
					return render.WeatherTextureBinding{}, e
				} else {
					next, e = textureLevels(candidate, waterTGAInput(data))
					if e != nil {
						return render.WeatherTextureBinding{}, e
					}
					if next[0].Width != w || next[0].Height != h {
						return render.WeatherTextureBinding{}, errors.New("天气外挂mip尺寸不符")
					}
					last = next[0]
				}
			}
			if len(next) == 0 {
				image, e := waterGeneratedTGAMip(&blp.Image{Width: int(last.Width), Height: int(last.Height), Pix: last.Pixels}, int(w), int(h))
				if e != nil {
					return render.WeatherTextureBinding{}, e
				}
				next = []rendering.TextureMipRGBA{{Width: w, Height: h, Pixels: image.Pix}}
			}
			levels = append(levels, next[0])
		}
	}
	key := textureIdentity(levels, 0xE)
	return render.WeatherTextureBinding{Texture: render.TextureAsset{Key: key, Levels: levels, RepeatU: true, RepeatV: true, Sampling: render.SamplingExistingModel, ModelSampler: true, NativeSamplerFlags: 0xE}, Source: i.logicalSource("weather-texture", name, actual, "gx=14"), SourceMip: 0, RelativeQuality: quality, IsBLP: isBLP, HasMips: isBLP && len(raw) >= 28 && binary.LittleEndian.Uint32(raw[24:28]) != 0}, nil
}

// 暖恢复只重核已依赖源，不从资源重新出生或重放运行输入。
func RetainWeatherResources(ctx context.Context, doc *editdoc.Document, previous, fresh *Prepared) error {
	if previous == nil || previous.Weather == nil {
		return nil
	}
	game, err := gamedata.Open(previous.GameDir)
	if err != nil {
		return err
	}
	defer game.Close()
	i := &importer{ctx: ctx, doc: doc.ResourceView(), game: game, sources: map[string]ResourceSource{}}
	for _, source := range previous.Weather.Sources() {
		if _, err = i.read(source.Path); err != nil {
			return err
		}
		if i.source(source.Path) != source {
			return fmt.Errorf("同Doc天气资源改变：%s", source.Path)
		}
	}
	fresh.Weather = previous.Weather
	return nil
}
