package sceneimport

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"

	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/mdx"
	"terrainstudiokaijuv3/internal/war3/slk"
)

const eventResourceFeature = "模型事件资源未就绪"

// 原表名：SPN→Splats\SpawnData.slk（CSpawnModel）、SPL/FPT→Splats\SplatData.slk、UBR→Splats\UberSplatData.slk。
var eventTableNames = [3]string{`Splats\SpawnData.slk`, `Splats\SplatData.slk`, `Splats\UberSplatData.slk`}

// 三表与图集解码一次读取后只读共享；纹理登记仍逐次写进当前importer，失败fork不留引用。
// 命中时把首次读取登记的来源补进当前importer，manifest与逐次重读相同。
type eventTables struct {
	tables  [3]*slk.Table
	errs    [3]error
	loaded  [3]bool
	sources [3]*ResourceSource
	levels  map[string]eventTextureLevels
}

type eventTextureLevels struct {
	levels []rendering.TextureMipRGBA
	err    error
	key    render.AssetKey
	source *ResourceSource
}

func (i *importer) eventTable(n int) (*slk.Table, error) {
	if i.events == nil {
		i.events = &eventTables{levels: map[string]eventTextureLevels{}}
	}
	t := i.events
	if !t.loaded[n] {
		var b []byte
		b, t.errs[n] = i.read(eventTableNames[n])
		if t.errs[n] == nil {
			t.sources[n] = i.recordedSource(eventTableNames[n])
			t.tables[n], t.errs[n] = slk.Parse(b)
		}
		t.loaded[n] = true
	} else if t.sources[n] != nil {
		i.sources[t.sources[n].Path] = *t.sources[n]
	}
	return t.tables[n], t.errs[n]
}

// recordedSource 取刚由read登记的来源，供共享缓存命中时补登。
func (i *importer) recordedSource(name string) *ResourceSource {
	source := i.sources[normalizedResource(name)]
	return &source
}

// 事件贴图同R78 image族：先.tga后.blp，内容身份为键，Sampling沿既有模型。
func (i *importer) eventTexture(name string) (render.AssetKey, error) {
	if i.events == nil {
		i.events = &eventTables{levels: map[string]eventTextureLevels{}}
	}
	cacheKey := strings.ToLower(strings.TrimSpace(name))
	cached, ok := i.events.levels[cacheKey]
	if !ok {
		var read string
		cached.levels, read, cached.err = i.groundImageLevelsRead(name)
		if read != "" {
			cached.source = i.recordedSource(read)
		}
		if cached.err == nil {
			cached.key = groundImageKey("v3/ground-image/texture/1", textureIdentity(cached.levels, 0))
		}
		i.events.levels[cacheKey] = cached
	} else if cached.source != nil {
		i.sources[cached.source.Path] = *cached.source
	}
	if cached.err != nil {
		return render.AssetKey{}, cached.err
	}
	key := cached.key
	i.textures[key] = render.TextureAsset{Key: key, Levels: cached.levels, Sampling: render.SamplingExistingModel}
	return key, nil
}

// 逐可视EVTS源对象解析冷资源；单项失败只具名不画，预算／取消错误整体返回。
// 与附件共用实际加载栈，只切真实循环边；非循环子孙及成功兄弟完整绑定。
func (i *importer) eventResources(actual string, parent *Profile, definition *mdx.EventDefinition, canonical *bytes.Buffer, unsupported *[]render.UnsupportedFeature) ([]render.EventResourceBinding, error) {
	name := normalizedResource(actual)
	for _, active := range i.attachmentLoadStack {
		if active == name {
			return nil, fmt.Errorf("事件资源循环：%s → %s", strings.Join(i.attachmentLoadStack, " → "), name)
		}
	}
	previous := i.attachmentLoadStack
	i.attachmentLoadStack = append(i.attachmentLoadStack, name)
	defer func() { i.attachmentLoadStack = previous }()
	events := definition.Events()
	mark := func(e mdx.EventObjectInfo, reason string) {
		*unsupported = append(*unsupported, render.UnsupportedFeature{Feature: eventResourceFeature, Detail: fmt.Sprintf("%s EVTS源%d %s：%s", actual, e.Ordinal, e.Name, reason)})
	}
	var bindings []render.EventResourceBinding
	for _, e := range events {
		if !e.Kind.Visual() {
			continue
		}
		table, err := i.eventTable(eventTableIndex(e.Kind))
		if err != nil {
			if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
				return nil, err
			}
			mark(e, eventTableNames[eventTableIndex(e.Kind)]+"不可用："+err.Error())
			continue
		}
		row := table.Row(e.ID)
		if row == nil {
			mark(e, eventTableNames[eventTableIndex(e.Kind)]+"缺"+e.ID+"行")
			continue
		}
		binding := render.EventResourceBinding{SourceOrdinal: e.Ordinal, Kind: e.Kind}
		var reason string
		switch e.Kind {
		case mdx.EventSpawn:
			reason, err = i.eventSpawn(row, parent, &binding)
		case mdx.EventSplat, mdx.EventFootprint:
			reason, err = i.eventSplat(table, row, &binding)
		case mdx.EventUberSplat:
			reason, err = i.eventUber(row, &binding)
		}
		if err != nil {
			return nil, err
		}
		if reason != "" {
			mark(e, reason)
			continue
		}
		bindings = append(bindings, binding)
		binary.Write(canonical, binary.LittleEndian, [2]uint32{binding.SourceOrdinal, uint32(binding.Kind)})
		canonical.Write(binding.Asset[:])
		canonical.Write(binding.SourceKey[:])
		canonical.Write(binding.Texture[:])
		binary.Write(canonical, binary.LittleEndian, binding.Splat)
		binary.Write(canonical, binary.LittleEndian, binding.Uber)
		// R89：只在有水上别名行时追加，无别名的既有冷身份字节不变。
		if binding.HasWaterSplat {
			canonical.WriteString("water-splat/1")
			binary.Write(canonical, binary.LittleEndian, binding.WaterSplat)
		}
	}
	return bindings, nil
}

func eventTableIndex(kind mdx.EventKind) int {
	switch kind {
	case mdx.EventSpawn:
		return 0
	case mdx.EventUberSplat:
		return 2
	}
	return 1
}

// SPN：原76C710取CSpawnModel的Model列建精灵并播一次；子模型沿PREM同一Game加载栈。
// V3政策：原五类之外接实际可视EVTS或LITE提供者；纯SND/unknown不因事件定义非空取得资格。
func (i *importer) eventSpawn(row map[string]string, parent *Profile, binding *render.EventResourceBinding) (string, error) {
	name := strings.TrimSpace(row["model"])
	if nonePath(name) {
		return "SpawnData行Model为空", nil
	}
	profile := Profile{Path: name, DefinitionScale: 1, DefinitionRGB: [3]byte{255, 255, 255}, teamColorKnown: parent.teamColorKnown, teamColor: parent.teamColor}
	child, evidence, err := i.modelRequestDomain(&profile, true, mdx.ClassicMaterialGameD3D9, true, modelDispatchSelectedExtension)
	if err != nil {
		var budget *ModelPreparationBudgetError
		if errors.As(err, &budget) || errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) || errors.Is(err, mdx.ErrPRE2Budget) || errors.Is(err, mdx.ErrRibbonBudget) {
			return "", err
		}
		if evidence.Source.Path != "" {
			if i.sources == nil {
				i.sources = map[string]ResourceSource{}
			}
			i.sources[normalizedResource(evidence.Source.Path)] = evidence.Source
		}
		return name + "：" + err.Error(), nil
	}
	if child.Definition == nil && child.PRE2 == nil && child.Ribbon == nil && child.PREM == nil && child.Attachments == nil && (child.Events == nil || child.Events.Info().VisualCount == 0) && (child.Lights == nil || child.Lights.Info().LightCount == 0) {
		return name + "：SPN子模型没有合格网格、FX、附件或可视事件/局部灯提供者", nil
	}
	i.registerModel(child)
	binding.Asset, binding.SourceKey = child.Key, child.SourceKey
	return "", nil
}

type eventNumbers struct {
	row    map[string]string
	table  string
	reason string
}

// 空、"_"、"-"按0；坏值只记首个原因。
func (n *eventNumbers) get(column string) float64 {
	if n.reason != "" {
		return 0
	}
	raw := strings.TrimSpace(n.row[column])
	if raw == "" || raw == "_" || raw == "-" {
		return 0
	}
	v, err := strconv.ParseFloat(raw, 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
		n.reason = n.table + "列" + column + "无效"
	}
	return v
}

func (n *eventNumbers) color(prefix string) [4]uint8 {
	var out [4]uint8
	for k, channel := range [4]string{"r", "g", "b", "a"} {
		out[k] = uint8(math.Round(min(max(n.get(prefix+channel), 0), 255)))
	}
	return out
}

func eventTexturePath(row map[string]string) string {
	return strings.TrimRight(strings.ReplaceAll(strings.TrimSpace(row["dir"]), "/", `\`), `\`) + `\` + strings.TrimSpace(row["file"])
}

// SPL/FPT：原762EF0两段key取本行寿命／衰减／UV格／重复／三色；贴图与行列只取INIT行（76C4A0/765660）。
// V3政策：BlendMode=1加性，其余alpha（同R78 ubersplat）；Scale为半边长。
func (i *importer) eventSplat(table *slk.Table, row map[string]string, binding *render.EventResourceBinding) (string, error) {
	init := table.Row("INIT")
	if init == nil {
		return "SplatData.slk缺INIT行（原图集来源）", nil
	}
	head := eventNumbers{row: init, table: "SplatData INIT"}
	rows, columns := head.get("rows"), head.get("columns")
	if head.reason != "" {
		return head.reason, nil
	}
	if rows < 1 || rows > 256 || columns < 1 || columns > 256 {
		return "SplatData INIT行列数无效", nil
	}
	p, reason := eventSplatRow(row, uint32(rows), uint32(columns))
	if reason != "" {
		return reason, nil
	}
	// R89：原7646D0水上分支取本行Water列前4字符为别名行（5字节含终止符）；空串或无此行即不画。
	// 别名行只用一次、不再跟随其Water列；坏别名行只关水上分支，不拒陆上行。
	if alias := strings.TrimSpace(row["water"]); alias != "" {
		if len(alias) > 4 {
			alias = alias[:4]
		}
		if waterRow := table.Row(alias); waterRow != nil {
			if wp, reason := eventSplatRow(waterRow, uint32(rows), uint32(columns)); reason == "" {
				binding.WaterSplat, binding.HasWaterSplat = wp, true
			}
		}
	}
	name := eventTexturePath(init)
	texture, err := i.eventTexture(name)
	if err != nil {
		if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			return "", err
		}
		return textureReason(name, err), nil
	}
	binding.Texture, binding.Splat = texture, p
	return "", nil
}

// 一行SplatData的两段key参数；图集行列由INIT行给出，非空reason表示该行不可画。
func eventSplatRow(row map[string]string, rows, columns uint32) (render.EventSplatParams, string) {
	n := eventNumbers{row: row, table: "SplatData"}
	p := render.EventSplatParams{Rows: rows, Columns: columns}
	scale, life, decay := n.get("scale"), n.get("lifespan"), n.get("decay")
	uv := [4]float64{n.get("uvlifespanstart"), n.get("uvlifespanend"), n.get("uvdecaystart"), n.get("uvdecayend")}
	repeat := [2]float64{n.get("lifespanrepeat"), n.get("decayrepeat")}
	blend := n.get("blendmode")
	p.Start, p.Middle, p.End = n.color("start"), n.color("middle"), n.color("end")
	if n.reason != "" {
		return p, n.reason
	}
	cells := float64(rows * columns)
	if !(scale > 0) || scale > 1024 || life < 0 || decay < 0 || life+decay > 86400 || repeat[0] < 0 || repeat[1] < 0 || repeat[0] > 1024 || repeat[1] > 1024 {
		return p, "SplatData行尺度／寿命／重复无效"
	}
	for _, v := range uv {
		if v < 0 || v >= cells {
			return p, "SplatData行UV格越出INIT图集"
		}
	}
	p.Scale, p.Lifespan, p.Decay = float32(scale), float32(life), float32(decay)
	p.UVLifespanStart, p.UVLifespanEnd, p.UVDecayStart, p.UVDecayEnd = uint32(uv[0]), uint32(uv[1]), uint32(uv[2]), uint32(uv[3])
	p.LifespanRepeat, p.DecayRepeat = uint32(repeat[0]), uint32(repeat[1])
	p.Additive = blend == 1
	return p, ""
}

// UBR：原763420取BirthTime/PauseTime/Decay/Scale/Dir\file/三色；原未读BlendMode。
// V3政策：BlendMode=1加性沿R78静态ubersplat，以免同表静态与事件两套外观。
func (i *importer) eventUber(row map[string]string, binding *render.EventResourceBinding) (string, error) {
	n := eventNumbers{row: row, table: "UberSplatData"}
	p := render.EventUberParams{}
	scale, birth, pause, decay := n.get("scale"), n.get("birthtime"), n.get("pausetime"), n.get("decay")
	blend := n.get("blendmode")
	p.Start, p.Middle, p.End = n.color("start"), n.color("middle"), n.color("end")
	if n.reason != "" {
		return n.reason, nil
	}
	if !(scale > 0) || scale > 1024 || birth < 0 || pause < 0 || decay < 0 || birth+pause+decay > 86400 {
		return "UberSplatData行尺度或时长无效", nil
	}
	p.Scale, p.Birth, p.Pause, p.Decay, p.Additive = float32(scale), float32(birth), float32(pause), float32(decay), blend == 1
	name := eventTexturePath(row)
	texture, err := i.eventTexture(name)
	if err != nil {
		if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			return "", err
		}
		return textureReason(name, err), nil
	}
	binding.Texture, binding.Uber = texture, p
	return "", nil
}
