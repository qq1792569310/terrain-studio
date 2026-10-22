package app

import (
	"encoding/binary"
	"errors"
	"math"
	"testing"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/sceneimport"
)

func TestControllerHeightPreservesReservedBits(t *testing.T) {
	before := [7]byte{0, 0xe0, 1, 2, 3, 4, 5}
	after := before
	binary.LittleEndian.PutUint16(after[:2], 0xe040)
	p := &sceneimport.Prepared{Scene: render.InitialScene{DocID: "doc"}, Terrain: editdoc.TerrainSeed{Width: 6, Height: 4}, GroundBytes: make([]byte, 6*4*7)}
	copy(p.GroundBytes[19*7:], before[:])
	change := editdoc.ChangeSet{DocID: "doc", BaseRevision: 1, Revision: 2, Points: []editdoc.TerrainPointChange{{X: 1, Y: 3, Before: before, After: after}}}
	delta, err := bridgeDelta(change, p, 1)
	if err != nil {
		t.Fatal(err)
	}
	point := delta.Terrain[0]
	if binary.LittleEndian.Uint16(point.After[:2]) != 0xe040 || point.Before != before || point.Index != 19 {
		t.Fatal("高度更新破坏高2位或原净证")
	}
	for n := 2; n < 7; n++ {
		if point.After[n] != before[n] {
			t.Fatal("高度更新改了非高度字节")
		}
	}
	change.Points[0].Before[2]++
	if _, err := bridgeDelta(change, p, 1); err == nil {
		t.Fatal("旧高度不符仍被接纳")
	}
}

func TestControllerRejectsCommandAfterDocumentSwitch(t *testing.T) {
	state := editdoc.State{DocID: "second", Revision: 1}
	for _, action := range []string{"edit", "undo", "redo", "save", "recover"} {
		if err := commandDocument(Command{Action: action, DocID: "first", ExpectedRevision: 1}, state); err == nil {
			t.Fatalf("%s跨图同代命令未拒绝", action)
		}
	}
	if err := commandDocument(Command{Action: "save", DocID: "second", ExpectedRevision: 0}, state); !errors.Is(err, editdoc.ErrRevisionConflict) {
		t.Fatal("保存未核作者代")
	}
	// 合法重试由作者memo先于CAS处理，app不能预先因旧ExpectedRevision拒绝。
	if err := commandDocument(Command{Action: "edit", DocID: "second", ExpectedRevision: 0}, state); err != nil {
		t.Fatal("app阻断作者层幂等重试")
	}
}

func TestControllerCameraMatchesVulkanProjection(t *testing.T) {
	c := Camera{Revision: 2, Eye: [3]float64{0, -10, 10}, Target: [3]float64{0, 0, 0}, FOV: math.Pi / 2, Near: 1, Far: 100}
	v, err := c.View(800, 600)
	if err != nil {
		t.Fatal(err)
	}
	m := multiply(v.Projection, v.View)
	inv, err := inverse(m)
	if err != nil {
		t.Fatal(err)
	}
	near, far := swap(unproject(inv, 0, 0, 0)), swap(unproject(inv, 0, 0, 1))
	ray := normalize(sub(far, near))
	expected := normalize(sub(c.Target, c.Eye))
	if dot(ray, expected) < .999999 {
		t.Fatalf("中心拾取与画面朝向不符：%v", ray)
	}
	if v.Projection[5] >= 0 || v.Projection[11] != -1 || v.Revision != 2 {
		t.Fatal("Vulkan投影Y或深度约定不符")
	}
	project := func(p [3]float64) (float64, float64) {
		v := [4]float64{p[0], p[2], p[1], 1}
		var out [4]float64
		for row := 0; row < 4; row++ {
			for col := 0; col < 4; col++ {
				out[row] += m[col*4+row] * v[col]
			}
		}
		return out[0] / out[3], out[1] / out[3]
	}
	centerX, centerY := project([3]float64{})
	rightX, _ := project([3]float64{1, 0, 0})
	_, aboveY := project([3]float64{0, 0, 1})
	if rightX <= centerX || aboveY >= centerY {
		t.Fatalf("公开War3方向镜像：右点%f/中心%f，上点%f/中心%f", rightX, centerX, aboveY, centerY)
	}
}

func TestControllerExpiredRecoverDoesNotCloseCurrentDocument(t *testing.T) {
	// 过期recover携带当前作者对象；其零值不可Close，若错误关闭则直接暴露生命周期回归。
	current := new(editdoc.Document)
	c := &Controller{doc: current}
	c.closeCandidate(current)
	c.closing.Wait()
}

func TestControllerHeightBrushUsesClosedPointBounds(t *testing.T) {
	if got := heightBrushRect(3, 4, 4, 5); got != [4]int{3, 4, 3, 4} {
		t.Fatalf("右上角传入了越界闭端：%v", got)
	}
	if got := heightBrushRect(1, 1, 4, 5); got != [4]int{1, 1, 2, 2} {
		t.Fatalf("内部笔刷闭区间错误：%v", got)
	}
}
