package editdoc

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"math"

	"terrainstudiokaijuv3/internal/war3/doo"
	"terrainstudiokaijuv3/internal/war3/special"
)

type pathingProfileKey struct {
	id        [4]byte
	variation int32
}

const maxPathingCells = 16 << 20

// BindPathingRules 只用于同一文档冷准备，不从原WPM推测四层残差。
// 失败不发布半套规则；运行写入口在此成功前失败关闭。调用方不得在政策里重入。
func (d *Document) BindPathingRules(rules PathingRules) error {
	if err := d.lockWrite(); err != nil {
		return err
	}
	defer d.unlockWrite()
	if d.pathing != nil || d.stroke != nil || d.revision != 1 || rules.DocID != d.id || rules.Revision != d.revision {
		return fmt.Errorf("%w：寻路规则只能绑定到未编辑的当前冷文档", ErrRevisionConflict)
	}
	s, err := d.buildPathingState(rules)
	if err != nil {
		return err
	}
	raw, err := d.ReadOriginalMember("war3map.wpm")
	if err != nil && !errors.Is(err, ErrMemberNotFound) {
		return fmt.Errorf("读取原寻路成员：%w", err)
	}
	count := s.width * s.height
	valid := err == nil && len(raw) == 16+count && string(raw[:4]) == "MP3W" && binary.LittleEndian.Uint32(raw[4:]) == 0 && uint64(binary.LittleEndian.Uint32(raw[8:])) == uint64(s.width) && uint64(binary.LittleEndian.Uint32(raw[12:])) == uint64(s.height)
	// 打开时记下每格派生基线；保存只写偏离基线的格，原图里派生不出的旧格原样保留。
	s.base = s.serialize()[16:]
	// 整图重排后边界与尺寸已变，WPM一律由完整寻路重生成整份写出。
	s.touched = d.resize != nil
	s.headerDiff = !valid || s.touched
	s.original = s.base
	stale := 0
	if !s.headerDiff {
		s.original = bytes.Clone(raw[16:])
		for i, v := range s.base {
			if v != s.original[i] {
				stale++
			}
		}
	}
	s.saved = s.original
	d.pathing = s
	d.publishState()
	d.logf("[V3寻路] 完整冷规则已绑定：%d×%d，原WPM有效=%t，与派生不同%d格（未改动时保留原字节）；整份重写=%t", s.width, s.height, valid, stale, s.headerDiff)
	return nil
}

func (d *Document) buildPathingState(input PathingRules) (*pathingState, error) {
	if input.ID == "" || len(input.ID) > 128 {
		return nil, fmt.Errorf("%w：寻路规则身份无效", ErrInvalidEdit)
	}
	w, h := (int(d.terrain.Width)-1)*4, (int(d.terrain.Height)-1)*4
	if w <= 0 || h <= 0 || int64(w)*int64(h) > maxPathingCells {
		return nil, fmt.Errorf("%w：寻路网格超过完整冷建预算", ErrUnsupported)
	}
	if d.nativePoints == nil && int64(d.terrain.Width)*int64(d.terrain.Height) > 1<<18 {
		return nil, fmt.Errorf("%w：原点身份的18位寻址范围不足以证明此图冷核", ErrUnsupported)
	}
	if !finite(d.terrain.CenterX) || !finite(d.terrain.CenterY) {
		return nil, fmt.Errorf("%w：地形世界原点不是有限值", ErrUnsupported)
	}
	for _, corner := range input.Bounds {
		for _, v := range corner {
			if !finite(v) {
				return nil, fmt.Errorf("%w：寻路边界不是有限值", ErrInvalidEdit)
			}
		}
	}
	// 原5E72C0最终使用已扩相机边距的矩形，四点按左下、右下、左上、右上。
	if input.Bounds[0][0] >= input.Bounds[3][0] || input.Bounds[0][1] >= input.Bounds[3][1] || input.Bounds[1] != ([2]float32{input.Bounds[3][0], input.Bounds[0][1]}) || input.Bounds[2] != ([2]float32{input.Bounds[0][0], input.Bounds[3][1]}) {
		return nil, fmt.Errorf("%w：需要原最终寻路矩形而非未解释的相机四点", ErrInvalidEdit)
	}
	if !finite(input.Water.Height) || !finite(input.Water.DeepLevelPathing) || input.Water.DeepLevelPathing < 0 {
		return nil, fmt.Errorf("%w：水寻路阈值无效", ErrInvalidEdit)
	}
	s := &pathingState{rules: input, width: w, height: h, ground: make(map[[4]byte]GroundPathingRule), profiles: make(map[pathingProfileKey]PlacementPathingRule), special: make(map[int]int)}
	s.rules.Ground = append([]GroundPathingRule(nil), input.Ground...)
	for _, r := range s.rules.Ground {
		if _, exists := s.ground[r.ID]; exists {
			return nil, fmt.Errorf("%w：地面寻路行重复", ErrInvalidEdit)
		}
		s.ground[r.ID] = r
	}
	// 只有被点引用的表行须有寻路规则；无点引用的未知行不会被寻路读取。
	used := d.groundIndexUsed()
	for index, id := range d.terrain.GroundIDs[:min(16, len(d.terrain.GroundIDs))] {
		if _, ok := s.ground[id]; !ok && used[index] {
			return nil, fmt.Errorf("%w：缺地面寻路行%q", ErrUnsupported, id)
		}
	}
	for i := 0; i < int(d.terrain.Width)*int(d.terrain.Height); i++ {
		v := d.pointValue(i)
		if d.nativePoints != nil {
			var e error
			v, e = d.nativePoints.ProjectAuthor(uint32(i), [7]byte{0, 0, 0, 0, 0x50})
			if e != nil {
				return nil, e
			}
		}
		if v[4]&0x40 != 0 && !input.Water.Present {
			return nil, fmt.Errorf("%w：原水域缺完整水寻路输入", ErrUnsupported)
		}
		if v[4]&0x10 != 0 && d.brushRules == nil {
			return nil, fmt.Errorf("%w：原坡道缺Terrain.MaxHeight规则", ErrUnsupported)
		}
	}
	var imageBytes int64
	if input.SpecialRuntime != nil {
		identity := special.Identity{DocumentID: d.id, W3ESHA: special.Key(sha256.Sum256(d.rawTerrain)), DOOTailSHA: special.Key(sha256.Sum256(d.dooSpecial)), Width: uint32(d.terrain.Width), Height: uint32(d.terrain.Height)}
		if err := input.SpecialRuntime.ValidateBinding(identity); err != nil {
			return nil, fmt.Errorf("%w：特殊runtime源身份：%w", ErrInvalidEdit, err)
		}
		info := input.SpecialRuntime.Info()
		if info.CapturedRevision != d.revision {
			return nil, fmt.Errorf("%w：初次特殊runtime不是本冷文档版本", ErrRevisionConflict)
		}
		imageBytes = int64(info.Cost.OwnedBytes)
		if imageBytes > 256<<20 {
			return nil, fmt.Errorf("%w：特殊目录超过共享冷预算", ErrUnsupported)
		}
	}
	images := make(map[[32]byte]*FootprintImage)
	cloneImage := func(src *FootprintImage) (*FootprintImage, error) {
		if src == nil {
			return nil, nil
		}
		if src.Width <= 0 || src.Height <= 0 || src.Width > 8192 || src.Height > 8192 || int64(src.Width)*int64(src.Height)*4 != int64(len(src.RGBA)) || len(src.SourceSHA256) != 64 {
			return nil, fmt.Errorf("%w：footprint尺寸/来源身份无效", ErrInvalidEdit)
		}
		if decoded, err := hex.DecodeString(src.SourceSHA256); err != nil || len(decoded) != sha256.Size {
			return nil, fmt.Errorf("%w：footprint来源身份不是SHA256", ErrInvalidEdit)
		}
		hash := sha256.New()
		var b [16]byte
		binary.LittleEndian.PutUint64(b[:8], uint64(src.Width))
		binary.LittleEndian.PutUint64(b[8:], uint64(src.Height))
		hash.Write(b[:])
		hash.Write([]byte(src.SourceSHA256))
		hash.Write(src.RGBA)
		var key [32]byte
		copy(key[:], hash.Sum(nil))
		if old := images[key]; old != nil {
			return old, nil
		}
		imageBytes += int64(len(src.RGBA))
		if imageBytes > 256<<20 {
			return nil, fmt.Errorf("%w：footprint冷图像超过256MiB", ErrUnsupported)
		}
		copyImage := *src
		copyImage.RGBA = bytes.Clone(src.RGBA)
		images[key] = &copyImage
		return &copyImage, nil
	}
	s.rules.Placements = make([]PlacementPathingRule, len(input.Placements))
	for i, r := range input.Placements {
		if r.TypeID == ([4]byte{}) || r.Variation < 0 || (r.Kind != "doodad" && r.Kind != "destructible" && r.Kind != "unknown") || r.Kind != "destructible" && (r.Walkable || r.Dead != nil) {
			return nil, fmt.Errorf("%w：对象寻路类别无效", ErrInvalidEdit)
		}
		var err error
		if r.Alive, err = cloneImage(r.Alive); err != nil {
			return nil, err
		}
		if r.Dead, err = cloneImage(r.Dead); err != nil {
			return nil, err
		}
		if r.Kind == "unknown" && (r.Alive != nil || r.Dead != nil) {
			return nil, fmt.Errorf("%w：未解析对象不能附会寻路图", ErrInvalidEdit)
		}
		key := pathingProfileKey{r.TypeID, r.Variation}
		if _, ok := s.profiles[key]; ok {
			return nil, fmt.Errorf("%w：对象寻路行重复", ErrInvalidEdit)
		}
		s.profiles[key] = r
		s.rules.Placements[i] = r
	}
	specials, err := doo.ParseSpecial(d.dooSpecial)
	if err != nil {
		return nil, fmt.Errorf("%w：完整寻路无法解释特殊DOO尾：%v", ErrUnsupported, err)
	}
	if len(specials) != len(input.TerrainDoodads) {
		return nil, fmt.Errorf("%w：特殊地形装饰物冷输入不完整", ErrUnsupported)
	}
	if input.SpecialRuntime != nil && input.SpecialRuntime.Info().RawCount != uint32(len(specials)) {
		return nil, fmt.Errorf("%w：特殊runtime原记录数不符", ErrInvalidEdit)
	}
	s.rules.TerrainDoodads = make([]TerrainDoodadPathingRule, len(specials))
	for i, record := range specials {
		r := input.TerrainDoodads[i]
		if r.TypeID != record.TypeID || r.Variation != record.Variation || r.X != record.X || r.Y != record.Y {
			return nil, fmt.Errorf("%w：特殊DOO冷输入身份不匹配", ErrInvalidEdit)
		}
		if input.SpecialRuntime != nil {
			fact, err := input.SpecialRuntime.Raw(uint32(i))
			if err != nil {
				return nil, err
			}
			if fact.Record.TypeID != special.FourCC(record.TypeID) || fact.Record.DiskValue != record.Variation || fact.Record.X != record.X || fact.Record.Y != record.Y {
				return nil, fmt.Errorf("%w：特殊runtime原序正文不符", ErrInvalidEdit)
			}
			if r.Image.Width != 0 || r.Image.Height != 0 || len(r.Image.RGBA) != 0 || r.Image.SourceSHA256 != "" {
				return nil, fmt.Errorf("%w：R9不得混入legacy特殊图像", ErrInvalidEdit)
			}
			var layerPoint [7]byte
			if fact.HasOriginLayer && d.nativePoints == nil {
				layerPoint = d.pointValue(int(record.Y)*int(d.terrain.Width) + int(record.X))
			}
			if fact.HasOriginLayer && d.nativePoints != nil {
				var e error
				layerPoint, e = d.nativePoints.ProjectAuthor(uint32(record.Y)*uint32(d.terrain.Width)+uint32(record.X), [7]byte{0, 0, 0, 0, 0, 0, 15})
				if e != nil {
					return nil, e
				}
			}
			if fact.HasOriginLayer && layerPoint[6]&15 != fact.OriginLayer {
				return nil, fmt.Errorf("%w：特殊准入origin层不是实际作者前态", ErrInvalidEdit)
			}
			s.rules.TerrainDoodads[i] = r
			continue
		}
		if r.Image.Width != 0 || r.Image.Height != 0 || len(r.Image.RGBA) != 0 {
			img, err := cloneImage(&r.Image)
			if err != nil {
				return nil, err
			}
			r.Image = *img
			if r.X < 0 || r.Y < 0 || r.Image.Width%4 != 0 || r.Image.Height%4 != 0 || int64(r.X)+int64(r.Image.Width/4) > int64(d.terrain.Width)-1 || int64(r.Y)+int64(r.Image.Height/4) > int64(d.terrain.Height)-1 {
				return nil, fmt.Errorf("%w：特殊地形footprint不在原网格内", ErrUnsupported)
			}
		}
		s.rules.TerrainDoodads[i] = r
		for y := int(r.Y); y < int(r.Y)+r.Image.Height/4; y++ {
			for x := int(r.X); x < int(r.X)+r.Image.Width/4; x++ {
				key := y*int(d.terrain.Width) + x
				if _, ok := s.special[key]; !ok {
					s.special[key] = i
				}
			}
		}
	}
	count := w * h
	for i := 0; i < count; i += pathingPageCells {
		s.pages = append(s.pages, make([]pathingCell, min(pathingPageCells, count-i)))
	}
	p := newPathingPlan(s, count)
	p.cold = true
	view := pointPlan{d: d}
	if err := p.rebuildAllTerrainCold(&view); err != nil {
		return nil, err
	}
	for _, slot := range d.orderedSlots() {
		if err := p.footprint(d, slot.placement, true); err != nil {
			return nil, err
		}
	}
	return s, nil
}

func footprintTransformChanged(a, b Placement) bool {
	const epsilon = 1.0 / (1 << 22)
	if a.TypeID != b.TypeID || a.Variation != b.Variation || a.Life != b.Life || a.Flags != b.Flags {
		return true
	}
	for i := range a.Position {
		if math.Abs(float64(a.Position[i])-float64(b.Position[i])) >= epsilon {
			return true
		}
	}
	return math.Abs(float64(a.RuntimeAngle)-float64(b.RuntimeAngle)) >= epsilon
}
