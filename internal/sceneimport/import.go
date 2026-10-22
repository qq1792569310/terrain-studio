// Package sceneimport 只在打开或显式冷恢复时解析资源，不参与编辑热路。
package sceneimport

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/gamedata"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/obj"
	"terrainstudiokaijuv3/internal/war3/slk"
)

var ErrMissing = errors.New("资源明确缺失")

type Profile struct {
	TypeID           [4]byte
	Variation        int32
	Name, Kind, Path string
	Asset            render.AssetKey
	DefinitionScale  float32
	Flags, Life      byte
	Ready            bool
	Error            string
	TextureFile      string
	TextureID        uint32
}

type Unsupported struct {
	TypeID    string
	Variation int32
	Count     int
	Reason    string
}
type Prepared struct {
	GameDir     string
	Scene       render.InitialScene
	Profiles    []Profile
	Unsupported []Unsupported
	Terrain     editdoc.TerrainSeed
	GroundBytes []byte
	GamePaths   []string
}

type importer struct {
	ctx  context.Context
	doc  interface{ ReadOriginalMember(string) ([]byte, error) }
	game interface {
		Has(string) bool
		Read(string) ([]byte, error)
	}
	textures     map[render.AssetKey]render.TextureAsset
	models       map[render.AssetKey]render.ModelAsset
	modelCache   map[string]render.ModelAsset
	textureCache map[string]render.AssetKey
}

// Read严格区分地图缺失与坏读；坏地图覆盖不得被客户端同名资源掩盖。
func (i *importer) read(name string) ([]byte, error) {
	if err := i.ctx.Err(); err != nil {
		return nil, err
	}
	name = strings.ReplaceAll(strings.TrimSpace(name), "/", `\`)
	b, err := i.doc.ReadOriginalMember(name)
	if err == nil {
		return b, nil
	}
	if !errors.Is(err, editdoc.ErrMemberNotFound) {
		return nil, fmt.Errorf("地图成员%s：%w", name, err)
	}
	if !i.game.Has(name) {
		return nil, fmt.Errorf("%w：%s", ErrMissing, name)
	}
	return i.game.Read(name)
}

func (i *importer) table(name string) (*slk.Table, error) {
	b, e := i.read(name)
	if e != nil {
		return nil, e
	}
	return slk.Parse(b)
}
func (i *importer) objects(name string, leveled bool) (*obj.Table, error) {
	b, e := i.doc.ReadOriginalMember(name)
	if errors.Is(e, editdoc.ErrMemberNotFound) {
		return nil, nil
	}
	if e != nil {
		return nil, e
	}
	return obj.ParsePreservingTail(b, leveled)
}

// Prepare的所有输出在成功前均为私有；取消/出错由调用方关闭候选Document。
func Prepare(ctx context.Context, doc *editdoc.Document, gameDir string, progress func(string)) (*Prepared, error) {
	if progress == nil {
		progress = func(string) {}
	}
	progress("读取地形与对象")
	seed, err := doc.InitialScene()
	if err != nil {
		return nil, err
	}
	game, err := gamedata.Open(gameDir)
	if err != nil {
		return nil, err
	}
	defer game.Close()
	i := &importer{ctx: ctx, doc: doc, game: game, textures: map[render.AssetKey]render.TextureAsset{}, models: map[render.AssetKey]render.ModelAsset{}, modelCache: map[string]render.ModelAsset{}, textureCache: map[string]render.AssetKey{}}
	p := &Prepared{GameDir: gameDir, Terrain: seed.Terrain, GroundBytes: append([]byte(nil), seed.Terrain.Points...), GamePaths: game.Paths()}
	p.Scene = render.InitialScene{DocID: seed.DocID, Revision: seed.Revision}
	t := seed.Terrain
	if t.Width < 2 || t.Height < 2 || uint64(len(t.Points)) != uint64(t.Width)*uint64(t.Height)*7 {
		return nil, errors.New("地形格点正文长度无效")
	}
	p.Scene.Terrain = render.TerrainSource{Width: uint32(t.Width), Height: uint32(t.Height), Center: [2]float32{t.CenterX, t.CenterY}, Points: make([][7]byte, t.Width*t.Height)}
	for n := range p.Scene.Terrain.Points {
		copy(p.Scene.Terrain.Points[n][:], t.Points[n*7:n*7+7])
	}
	progress("准备地表贴图")
	ground, err := i.table(`TerrainArt\Terrain.slk`)
	if err != nil {
		return nil, fmt.Errorf("地表定义：%w", err)
	}
	for _, id := range t.GroundIDs {
		row := ground.Row(string(id[:]))
		if row == nil {
			return nil, fmt.Errorf("地表定义缺少%s", id)
		}
		path := strings.TrimRight(row["dir"], `\/`) + `\` + row["file"]
		key, err := i.texture(path, 0)
		if err != nil {
			return nil, fmt.Errorf("地表%s：%w", id, err)
		}
		image := i.textures[key].Levels[0]
		columns := image.Width * 4 / image.Height
		if image.Height%4 != 0 || image.Width*4%image.Height != 0 || (columns != 4 && columns != 8) {
			return nil, fmt.Errorf("地表%s尺寸不符合4行4/8列", id)
		}
		n := binary.LittleEndian.Uint32(id[:])
		p.Scene.Terrain.GroundTiles = append(p.Scene.Terrain.GroundTiles, n)
		p.Scene.Ground = append(p.Scene.Ground, render.GroundTexture{TileID: n, Texture: key, Columns: columns})
	}
	progress("解析普通模型定义")
	doodads, e1 := i.table(`Doodads\Doodads.slk`)
	destructs, e2 := i.table(`Units\DestructableData.slk`)
	dmods, e3 := i.objects("war3map.w3d", true)
	bmods, e4 := i.objects("war3map.w3b", false)
	if e3 != nil || e4 != nil {
		return nil, fmt.Errorf("物编表无效：%v / %v", e3, e4)
	}
	if e1 != nil && e2 != nil {
		return nil, fmt.Errorf("对象定义不可读：%v / %v", e1, e2)
	}
	if e1 != nil && !errors.Is(e1, ErrMissing) {
		return nil, e1
	}
	if e2 != nil && !errors.Is(e2, ErrMissing) {
		return nil, e2
	}
	type itemKey struct {
		ID        [4]byte
		Variation int32
	}
	profiles := map[itemKey]int{}
	for n, placement := range seed.Placements {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		key := itemKey{placement.TypeID, placement.Variation}
		idx, known := profiles[key]
		if !known {
			profile := resolveProfile(placement.TypeID, placement.Variation, doodads, destructs, dmods, bmods)
			if profile.Error == "" {
				model, loadErr := i.model(&profile)
				if loadErr != nil {
					profile.Error = loadErr.Error()
				} else {
					profile.Asset = model.Key
					profile.Ready = true
					i.models[model.Key] = model
				}
			}
			idx = len(p.Profiles)
			profiles[key] = idx
			p.Profiles = append(p.Profiles, profile)
		}
		profile := p.Profiles[idx]
		if !profile.Ready || placement.Life == 0 {
			reason := profile.Error
			if placement.Life == 0 {
				reason = "首期固定Stand不显示死亡姿态"
			}
			p.Unsupported = append(p.Unsupported, Unsupported{TypeID: string(placement.TypeID[:]), Variation: placement.Variation, Count: 1, Reason: reason})
			continue
		}
		p.Scene.Objects = append(p.Scene.Objects, ObjectFor(placement, profile))
		if n%128 == 0 {
			progress(fmt.Sprintf("准备普通模型 %d/%d", n+1, len(seed.Placements)))
		}
	}
	// 排序只稳定资产登记和GUI目录，不改变作者摆放顺序或身份。
	for _, v := range i.models {
		p.Scene.Models = append(p.Scene.Models, v)
	}
	for _, v := range i.textures {
		p.Scene.Textures = append(p.Scene.Textures, v)
	}
	sort.Slice(p.Scene.Models, func(a, b int) bool { return string(p.Scene.Models[a].Key[:]) < string(p.Scene.Models[b].Key[:]) })
	sort.Slice(p.Scene.Textures, func(a, b int) bool { return string(p.Scene.Textures[a].Key[:]) < string(p.Scene.Textures[b].Key[:]) })
	sort.Slice(p.Profiles, func(a, b int) bool {
		aa, bb := p.Profiles[a], p.Profiles[b]
		if aa.TypeID != bb.TypeID {
			return string(aa.TypeID[:]) < string(bb.TypeID[:])
		}
		return aa.Variation < bb.Variation
	})
	p.Unsupported = aggregateUnsupported(p.Unsupported)
	for _, u := range p.Unsupported {
		p.Scene.Unsupported = append(p.Scene.Unsupported, render.UnsupportedFeature{Feature: "未显示作者对象", Detail: fmt.Sprintf("%s/%d ×%d：%s", u.TypeID, u.Variation, u.Count, u.Reason)})
	}
	progress("资源准备完成，等待GPU登记")
	return p, nil
}

func resolveProfile(id [4]byte, variation int32, d, b *slk.Table, dm, bm *obj.Table) Profile {
	p := Profile{TypeID: id, Variation: variation, DefinitionScale: 1, Flags: 6, Life: 255}
	var row map[string]string
	var mods *obj.Table
	prefix := "d"
	if dm != nil {
		base := dm.BaseID(id)
		if d != nil {
			row = d.Row(string(base[:]))
		}
		if _, ok := dm.Find(id); ok {
			mods = dm
			p.Kind = "doodad"
		}
	}
	if row == nil && d != nil {
		row = d.Row(string(id[:]))
		if row != nil {
			mods = dm
			p.Kind = "doodad"
		}
	}
	if row == nil {
		prefix = "b"
		p.Kind = "destructible"
		p.Life = 100
		mods = bm
		base := id
		if bm != nil {
			base = bm.BaseID(id)
		}
		if b != nil {
			row = b.Row(string(base[:]))
		}
	}
	if row == nil {
		p.Error = "没有可用普通对象定义"
		return p
	}
	p.Name = row["name"]
	p.Path = row["file"]
	p.TextureFile = row["texfile"]
	n, _ := strconv.ParseUint(row["texid"], 10, 32)
	p.TextureID = uint32(n)
	if scale, e := strconv.ParseFloat(row["defscale"], 32); e == nil && scale > 0 {
		p.DefinitionScale = float32(scale)
	}
	if mods != nil {
		if v, ok := mods.ResolveString(id, prefix+"fil"); ok {
			p.Path = v
		}
		if v, ok := mods.ResolveString(id, "btxf"); ok {
			p.TextureFile = v
		}
		if v, ok := mods.ResolveInt(id, "btxi"); ok && v >= 0 {
			p.TextureID = uint32(v)
		}
		if mod, ok := findModification(mods, id, prefix+"sca"); ok {
			if mod.Type == obj.ValueReal || mod.Type == obj.ValueUnreal {
				p.DefinitionScale = mod.Real
			} else if mod.Type == obj.ValueInt {
				p.DefinitionScale = float32(mod.Value)
			}
		}
	}
	if strings.TrimSpace(p.Path) == "" || !finite(p.DefinitionScale) || p.DefinitionScale <= 0 || variation < 0 {
		p.Error = "对象模型/比例/变体定义无效"
	}
	return p
}

func findModification(t *obj.Table, id [4]byte, field string) (obj.Modification, bool) {
	seen := map[[4]byte]bool{}
	for !seen[id] {
		seen[id] = true
		e, ok := t.Find(id)
		if !ok {
			break
		}
		for _, m := range e.Mods {
			if m.FieldString() == field {
				return m, true
			}
		}
		if e.OldID == id {
			break
		}
		id = e.OldID
	}
	return obj.Modification{}, false
}
func finite(f float32) bool { return !math.IsNaN(float64(f)) && !math.IsInf(float64(f), 0) }

// ObjectFor将作者Z-up矩阵以P*W*P换到Kaiju Y-up；与顶点/相机共用XZY轴交换。
func ObjectFor(p editdoc.Placement, profile Profile) render.Object {
	s, c := float32(math.Sin(float64(p.Angle))), float32(math.Cos(float64(p.Angle)))
	sx, sy, sz := p.Scale[0]*profile.DefinitionScale, p.Scale[1]*profile.DefinitionScale, p.Scale[2]*profile.DefinitionScale
	return render.Object{ID: render.ObjectID{Slot: p.Handle.Slot, Generation: p.Handle.Generation}, Asset: profile.Asset, World: [16]float32{c * sx, 0, s * sx, 0, 0, sz, 0, 0, -s * sy, 0, c * sy, 0, p.Position[0], p.Position[2], p.Position[1], 1}, Tint: [4]float32{1, 1, 1, 1}}
}

func (p *Prepared) FindProfile(id [4]byte, variation int32) (Profile, bool) {
	for _, v := range p.Profiles {
		if v.TypeID == id && v.Variation == variation {
			return v, v.Ready
		}
	}
	return Profile{}, false
}
func aggregateUnsupported(input []Unsupported) []Unsupported {
	out := []Unsupported{}
	indices := map[string]int{}
	for _, v := range input {
		k := fmt.Sprintf("%s/%d/%s", v.TypeID, v.Variation, v.Reason)
		if n, ok := indices[k]; ok {
			out[n].Count += v.Count
		} else {
			indices[k] = len(out)
			out = append(out, v)
		}
	}
	return out
}
