package water

import (
	"encoding/binary"
	"fmt"
)

// checkCliffView只检查本次形状；完整overlay键域由同步借用的入口统一预检。
func checkCliffView(view GroundView, index uint32) error {
	n := uint64(view.Width) * uint64(view.Height)
	if view.Width == 0 || view.Height == 0 || n > uint64(^uint32(0)) || n != view.PointCount() || uint64(index) >= n || view.Native != nil && len(view.Patch) != 0 {
		return invalid("崖坡共享ground维度或索引无效")
	}
	if view.Deformation != GroundDeformationInactive {
		return fmt.Errorf("%w：崖坡共享ground形变源未接入", ErrUnsupported)
	}
	return nil
}

// GroundBaseHeight对应静态flags4，只取实际记录raw，不含层级与坡道。
func GroundBaseHeight(view GroundView, index uint32) (float32, error) {
	if err := checkCliffView(view, index); err != nil {
		return 0, err
	}
	k := groundKernel{view: view}
	p := k.project(index, [7]byte{255, 63})
	return float32(int32(binary.LittleEndian.Uint16(p[:2])&0x3fff)-8192) * .25, k.readError
}

// GroundSurfaceHeight复用已封存H7；无规则仅允许实际不读坡道分支。
func GroundSurfaceHeight(view GroundView, index uint32, rules *GroundDefinition) (float32, error) {
	if rules != nil {
		return rules.GroundHeight(view, index)
	}
	if err := checkCliffView(view, index); err != nil {
		return 0, err
	}
	k := groundKernel{view: view}
	if k.point(index)[4]&0x10 != 0 {
		return 0, fmt.Errorf("%w：坡道H7缺真实GroundRules", ErrUnsupported)
	}
	a := k.alias(index)
	z := k.height(index, int(a%view.Width), int(a/view.Width))
	return z, k.readError
}

// RampClassAt保5A8370的实际坐标域；第二别名只属于原orientation。
func (d *GroundDefinition) RampClassAt(view GroundView, x, y uint32) (byte, error) {
	if x >= view.Width || y >= view.Height {
		return 0, invalid("坡道class坐标越界")
	}
	if err := d.check(view, y*view.Width+x); err != nil {
		return 0, err
	}
	k := groundKernel{view: view, minimum: int(d.initialMinLayer)}
	c := k.class(int(x), int(y))
	return c, k.readError
}

// InitialMinLayer只发布真实规则初始化的值，不以15代替未知输入。
func (d *GroundDefinition) InitialMinLayer() (int32, error) {
	if d == nil || !d.compiled {
		return 0, invalid("ground定义未编译")
	}
	return d.initialMinLayer, nil
}
