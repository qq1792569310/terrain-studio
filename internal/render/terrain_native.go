package render

import (
	"fmt"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/war3/water"
)

func nativePointsKey(v *water.NativePointView) AssetKey {
	if v == nil {
		return AssetKey{}
	}
	return AssetKey(v.Info().Key)
}

func validateNativeSource(v *water.NativePointView, source TerrainSource) error {
	if v == nil {
		return nil
	}
	i := v.Info()
	if i.Key == ([32]byte{}) || i.SourceSHA == ([32]byte{}) || i.InitializationKey == ([32]byte{}) || i.Width != source.Width || i.Height != source.Height || uint64(i.PointCount) != uint64(source.Width)*uint64(source.Height) {
		return fmt.Errorf("%w：Native运行根与地形布局/来源不符", ErrConflict)
	}
	return nil
}

func (t *terrainData) nativeGroundView(patch map[uint32][7]byte) water.GroundView {
	return terrainGroundView(t.source, patch, t.native)
}

func (t *terrainData) pointValue(index uint32, patch map[uint32][7]byte) ([7]byte, error) {
	if t.native != nil {
		if q, ok := patch[index]; ok {
			// 仅用于已与opaque后根核对过的7B净证；原生采样从不读这份map。
			return q, nil
		}
		p, err := t.native.AuthorPoint(index)
		if err != nil {
			return [7]byte{}, err
		}
		return p, nil
	}
	if uint64(index) >= uint64(len(t.source.Points)) {
		return [7]byte{}, ErrInvalidInput
	}
	if p, ok := patch[index]; ok {
		return p, nil
	}
	return t.source.Points[index], nil
}

func nativeAfterChange(delta ChangeSet, before *water.NativePointView) (*water.NativePointView, error) {
	after := before
	if delta.NativePoints != nil {
		if err := delta.NativePoints.Validate(before); err != nil {
			return nil, err
		}
		after = delta.NativePoints.After()
	}
	if p := delta.TerrainPlan; p != nil && p.NativeBefore() != nil {
		if before == nil || nativePointsKey(p.NativeBefore()) != nativePointsKey(before) || p.NativeAfter() == nil {
			return nil, fmt.Errorf("%w：Plan Native前驱缺失或不同", ErrConflict)
		}
		if delta.NativePoints != nil && nativePointsKey(after) != nativePointsKey(p.NativeAfter()) {
			return nil, fmt.Errorf("%w：Native delta与Plan非同体根", ErrConflict)
		}
		after = p.NativeAfter()
	}
	if before != nil && len(delta.Terrain) != 0 && after == before && delta.NativePoints == nil && (delta.TerrainPlan == nil || delta.TerrainPlan.NativeAfter() == nil) {
		return nil, fmt.Errorf("%w：Native作者缺不可变实际后继", ErrConflict)
	}
	if after != nil && before != nil {
		a, b := after.Info(), before.Info()
		if a.SourceSHA != b.SourceSHA || a.InitializationKey != b.InitializationKey || a.Width != b.Width || a.Height != b.Height {
			return nil, fmt.Errorf("%w：Native冷来源被替换", ErrConflict)
		}
	}
	return after, nil
}

func planNativeAfter(p *editdoc.TerrainPlan, fallback *water.NativePointView) *water.NativePointView {
	if p != nil && p.NativeAfter() != nil {
		return p.NativeAfter()
	}
	return fallback
}
