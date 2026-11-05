package editdoc

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
)

// AppendPathingProfiles只追加受信宿主准备的放置规则；不重算格层、贡献、历史或保存状态。
// publish在当前Doc/revision写锁内执行，失败不换规则；回调不得重入Document。
func (d *Document) AppendPathingProfiles(docID string, expectedRevision uint64, additions []PlacementPathingRule, publish func() error) error {
	if err := d.lockWrite(); err != nil {
		return err
	}
	defer d.unlockWrite()
	if docID != d.id || expectedRevision != d.revision {
		return ErrRevisionConflict
	}
	if d.stroke != nil {
		return ErrStrokeActive
	}
	if d.pathing == nil {
		return fmt.Errorf("%w：完整寻路规则未就绪", ErrUnsupported)
	}
	next := *d.pathing
	next.profiles = make(map[pathingProfileKey]PlacementPathingRule, len(d.pathing.profiles)+len(additions))
	for key, rule := range d.pathing.profiles {
		next.profiles[key] = rule
	}
	next.rules.Placements = append([]PlacementPathingRule(nil), d.pathing.rules.Placements...)
	images := make(map[*byte]*FootprintImage)
	var imageBytes uint64
	if next.rules.SpecialRuntime != nil {
		imageBytes = next.rules.SpecialRuntime.Info().Cost.OwnedBytes
	}
	remember := func(image *FootprintImage) {
		if image != nil && len(image.RGBA) != 0 {
			key := &image.RGBA[0]
			if images[key] == nil {
				images[key] = image
				imageBytes += uint64(len(image.RGBA))
			}
		}
	}
	for _, rule := range next.rules.Placements {
		remember(rule.Alive)
		remember(rule.Dead)
	}
	for index := range next.rules.TerrainDoodads {
		remember(&next.rules.TerrainDoodads[index].Image)
	}
	cloneImage := func(source *FootprintImage) (*FootprintImage, error) {
		if source == nil {
			return nil, nil
		}
		if source.Width <= 0 || source.Height <= 0 || source.Width > 8192 || source.Height > 8192 || int64(source.Width)*int64(source.Height)*4 != int64(len(source.RGBA)) || len(source.SourceSHA256) != 64 {
			return nil, fmt.Errorf("%w：footprint尺寸/来源身份无效", ErrInvalidEdit)
		}
		if decoded, err := hex.DecodeString(source.SourceSHA256); err != nil || len(decoded) != sha256.Size {
			return nil, fmt.Errorf("%w：footprint来源身份不是SHA256", ErrInvalidEdit)
		}
		for _, image := range images {
			if image.Width == source.Width && image.Height == source.Height && image.SourceSHA256 == source.SourceSHA256 && bytes.Equal(image.RGBA, source.RGBA) {
				return image, nil
			}
		}
		if uint64(len(source.RGBA)) > 256<<20 || imageBytes > 256<<20-uint64(len(source.RGBA)) {
			return nil, fmt.Errorf("%w：footprint冷图像超过256MiB", ErrUnsupported)
		}
		image := *source
		image.RGBA = bytes.Clone(source.RGBA)
		remember(&image)
		return &image, nil
	}
	for _, rule := range additions {
		if rule.TypeID == ([4]byte{}) || rule.Variation < 0 || (rule.Kind != "doodad" && rule.Kind != "destructible") || rule.Kind != "destructible" && (rule.Walkable || rule.Dead != nil) {
			return fmt.Errorf("%w：追加对象寻路类别无效", ErrInvalidEdit)
		}
		key := pathingProfileKey{rule.TypeID, rule.Variation}
		if _, exists := next.profiles[key]; exists {
			return fmt.Errorf("%w：追加对象寻路行重复", ErrInvalidEdit)
		}
		var err error
		if rule.Alive, err = cloneImage(rule.Alive); err != nil {
			return err
		}
		if rule.Dead, err = cloneImage(rule.Dead); err != nil {
			return err
		}
		next.profiles[key] = rule
		next.rules.Placements = append(next.rules.Placements, rule)
	}
	if publish != nil {
		if err := publish(); err != nil {
			return err
		}
	}
	d.pathing = &next
	return nil
}
