package sceneimport

import (
	"crypto/sha256"
	"errors"
	"fmt"

	"terrainstudiokaijuv3/internal/war3/water"
)

// 原盘正文仅作保护基线；所有运行读取借同一不可变Native根，不以disk补未知。
func (i *importer) prepareNativePoints(p *Prepared, budget *cliffBudget) error {
	if p == nil || budget == nil {
		return errors.New("Native冷准备缺少地形或预算")
	}
	raw, err := i.doc.ReadOriginalMember("war3map.w3e")
	if err != nil {
		return fmt.Errorf("Native原W3E身份：%w", err)
	}
	i.record("war3map.w3e", "map", raw)
	view, err := water.CompileNativePoints(water.NativePointColdInput{SourceSHA: sha256.Sum256(raw), Width: p.Scene.Terrain.Width, Height: p.Scene.Terrain.Height, GroundCount: uint32(len(p.Terrain.GroundIDs)), CenterX: p.Terrain.CenterX, CenterY: p.Terrain.CenterY, DiskPoints: p.Scene.Terrain.Points, Limits: water.NativePointLimits{MaxOwnedBytes: budget.remaining, MaxWorkSteps: 16777216}})
	if err != nil {
		return fmt.Errorf("Native冷record：%w", err)
	}
	if err = budget.reserve("native-runtime-root", "war3map.w3e", view.Info().OwnedBytes); err != nil {
		return err
	}
	budget.nativeRootBytes += view.Info().OwnedBytes
	p.Scene.NativePoints = view
	return nil
}

// 旧dense夹具保明确来源；真实产品始终安装Native根。
func preparedWaterCreated(p *Prepared) (bool, error) {
	if p == nil {
		return false, errors.New("水创建证明缺少场景")
	}
	if p.Scene.NativePoints != nil {
		return p.Scene.NativePoints.HasWaterFlag()
	}
	return waterFlagsPresent(p.Scene.Terrain.Points), nil
}

func preparedPoint(p *Prepared, index uint32) ([7]byte, error) {
	if p == nil || uint64(index) >= uint64(len(p.Scene.Terrain.Points)) {
		return [7]byte{}, errors.New("实际地形读取越界")
	}
	if p.Scene.NativePoints != nil {
		return p.Scene.NativePoints.AuthorPoint(index)
	}
	return p.Scene.Terrain.Points[index], nil
}

func preparedLayerPoint(p *Prepared, index uint32) ([7]byte, error) {
	if p != nil && p.Scene.NativePoints != nil {
		return p.Scene.NativePoints.ProjectAuthor(index, [7]byte{0, 0, 0, 0, 0, 0, 15})
	}
	return preparedPoint(p, index)
}

func nativeSpecialGroundView(view *water.NativePointView) water.GroundView {
	if view == nil {
		return water.GroundView{}
	}
	info := view.Info()
	return water.GroundView{Width: info.Width, Height: info.Height, Native: view, Deformation: water.GroundDeformationInactive}
}

// 仅在唯一CompileCold成功后安装它实际生产的根；空cold不补coverage Known0。
// 调用者已预留原根和完整候选峰值，这里只转移最终根的存活信用。
func installSpecialColdNative(p *Prepared, b *cliffBudget, view *water.NativePointView) error {
	if p == nil || b == nil || view == nil || p.Scene.NativePoints == nil {
		return errors.New("特殊冷构造缺少原生前后根")
	}
	old, next := p.Scene.NativePoints.Info(), view.Info()
	if old.SourceSHA != next.SourceSHA || old.Width != next.Width || old.Height != next.Height {
		return errors.New("特殊冷构造改变原Native来源或尺寸")
	}
	if next.OwnedBytes > old.OwnedBytes {
		if err := b.reserve("special-native-final-root", "", next.OwnedBytes-old.OwnedBytes); err != nil {
			return err
		}
	} else {
		b.refund(old.OwnedBytes - next.OwnedBytes)
	}
	b.nativeRootBytes = b.nativeRootBytes - old.OwnedBytes + next.OwnedBytes
	p.Scene.NativePoints = view
	return nil
}
