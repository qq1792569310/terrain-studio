package editdoc

import (
	"bytes"
	"errors"
	"fmt"
	"testing"
)

func TestR8TerrainPolicyViewAndFullHalo(t *testing.T) {
	for _, empty := range []*TerrainPolicyView{nil, {}} {
		if _, err := empty.Info(); !errors.Is(err, ErrPolicyView) {
			t.Fatal("空Info未失败关闭", err)
		}
		if _, _, err := empty.Point(0, 0); !errors.Is(err, ErrPolicyView) {
			t.Fatal("空Point未失败关闭", err)
		}
	}
	t.Run("真实Apply-Stamp-Undo-Redo与远端未改点", func(t *testing.T) {
		d, _ := r8Fixture(t, 65, 65, BuildBlightDCT(100, 100, 100, 100, 100), 1)
		var retained []*TerrainPolicyView
		calls, probes := 0, 0
		d.terrainPolicy = func(v TerrainIntent) error {
			if len(v.Points)+len(v.DirtyChunks) == 0 && v.View == nil {
				probes++
				return nil
			}
			info, err := v.View.Info()
			if err != nil || info.DocID != d.id || info.BaseRevision != d.revision || info.Width != 65 || info.Height != 65 || len(v.DirtyChunks) == 0 {
				t.Fatal("同候选Info/dirty缺失", info, err)
			}
			for _, point := range v.Points {
				before, after, err := v.View.Point(point.X, point.Y)
				if err != nil || before != point.Before || after != point.After || before != d.pointValue(point.Y*65+point.X) {
					t.Fatal("净7B证与View不一致", err)
				}
			}
			for _, xy := range [][2]int{{0, 0}, {64, 64}, {59, 57}} {
				before, after, err := v.View.Point(xy[0], xy[1])
				if err != nil || before != after || before != d.pointValue(xy[1]*65+xy[0]) {
					t.Fatal("未改完整halo/远点被裁限或回退冷值", xy, err)
				}
			}
			for _, xy := range [][2]int{{-1, 0}, {0, -1}, {65, 0}, {0, 65}} {
				if _, _, err := v.View.Point(xy[0], xy[1]); !errors.Is(err, ErrInvalidEdit) {
					t.Fatal("越界被夹边", err)
				}
			}
			retained = append(retained, v.View)
			calls++
			return nil
		}
		expired := func() {
			for _, v := range retained {
				if _, err := v.Info(); !errors.Is(err, ErrPolicyView) {
					t.Fatal("调用后Info仍有效")
				}
				if _, _, err := v.Point(30, 30); !errors.Is(err, ErrPolicyView) {
					t.Fatal("旧View窥下一revision")
				}
			}
		}
		if _, err := d.Apply(command(d, "height"), Edit{Height: []HeightEdit{{Rect: [4]int{30, 30, 30, 30}, DeltaRaw: 256}}}); err != nil {
			t.Fatal(err)
		}
		expired()
		if _, err := d.Undo(command(d, "undo-height")); err != nil {
			t.Fatal(err)
		}
		expired()
		if _, err := d.Redo(command(d, "redo-height")); err != nil {
			t.Fatal(err)
		}
		expired()
		r8Begin(t, d, "blight", 1, BrushSquare)
		r8Stamp(t, d, "blight", 1, 30, 30, false)
		endOK(t, d, "blight", 1, false)
		expired()
		if calls != 4 || probes != 1 {
			t.Fatal("统一入口未全部调用同候选政策", calls, probes)
		}
		before := r8Points(t, d)
		cause := errors.New("保原政策cause")
		var rejected *TerrainPolicyView
		d.terrainPolicy = func(v TerrainIntent) error { rejected = v.View; return cause }
		if _, err := d.Apply(command(d, "reject"), Edit{Height: []HeightEdit{{Rect: [4]int{31, 31, 31, 31}, DeltaRaw: 1}}}); !errors.Is(err, cause) || !bytes.Equal(r8Points(t, d), before) {
			t.Fatal("政策失败部分提交或丢cause", err)
		}
		if _, err := rejected.Info(); !errors.Is(err, ErrPolicyView) {
			t.Fatal("失败借用未失效")
		}
	})
	t.Run("等待已开始读取再安装作者", func(t *testing.T) {
		d, _ := r8Fixture(t, 7, 7, BuildBlightDCT(0, 0, 0, 0, 0), 1)
		entered, release, returning := make(chan struct{}), make(chan struct{}), make(chan struct{})
		type reading struct {
			before, after [7]byte
			err           error
		}
		readDone := make(chan reading, 1)
		var view *TerrainPolicyView
		d.terrainPolicy = func(v TerrainIntent) error {
			view = v.View
			view.mu.Lock()
			read := view.point
			view.point = func(index int) [7]byte { close(entered); <-release; return read(index) }
			view.mu.Unlock()
			go func() { before, after, err := view.Point(3, 3); readDone <- reading{before, after, err} }()
			<-entered
			close(returning)
			return nil
		}
		finished := make(chan error, 1)
		go func() {
			_, err := d.Apply(Meta{CommandID: "lease", ExpectedRevision: 1}, Edit{Height: []HeightEdit{{Rect: [4]int{3, 3, 3, 3}, DeltaRaw: 256}}})
			finished <- err
		}()
		<-returning
		select {
		case err := <-finished:
			close(release)
			t.Fatal("借用读者结束前作者已完成", err)
		default:
		}
		close(release)
		read := <-readDone
		if err := <-finished; err != nil {
			t.Fatal(err)
		}
		if read.err != nil || read.before != ([7]byte{0, 32, 86, 37, 0, 77, 2}) || read.after != ([7]byte{0, 33, 86, 37, 0, 77, 2}) {
			t.Fatal("在途Point跨作者页读到了混合版本", read)
		}
		if _, _, err := view.Point(3, 3); !errors.Is(err, ErrPolicyView) {
			t.Fatal("借用终止后仍有效")
		}
	})
	t.Run("panic失效与对象only不伪造地形候选", func(t *testing.T) {
		terrain, rules, pathing := r8Input(7, 7, BuildBlightDCT(0, 0, 0, 0, 0))
		pathing.Placements = []PlacementPathingRule{{TypeID: [4]byte{'Z', 'P', 'f', 'w'}, Variation: 3, Kind: "doodad"}}
		d := r8OpenInput(t, terrain, rules, pathing, r8Process(t, 1), 0x40, "object")
		var view *TerrainPolicyView
		d.terrainPolicy = func(v TerrainIntent) error { view = v.View; panic("政策panic") }
		func() {
			defer func() {
				if recover() == nil {
					t.Fatal("未触及政策panic")
				}
			}()
			d.Apply(command(d, "panic"), Edit{Height: []HeightEdit{{Rect: [4]int{3, 3, 3, 3}, DeltaRaw: 1}}})
		}()
		if _, err := view.Info(); !errors.Is(err, ErrPolicyView) || d.revision != 1 {
			t.Fatal("panic后租约或作者污染")
		}
		d.terrainPolicy = nil
		if _, err := d.Apply(command(d, "object-only"), Edit{Add: []PlacementSpec{simplePlacement(128, 128)}}); err != nil {
			t.Fatal("对象only错误要求地形View", err)
		}
		if _, err := d.Apply(command(d, "height-no-policy"), Edit{Height: []HeightEdit{{Rect: [4]int{3, 3, 3, 3}, DeltaRaw: 1}}}); !errors.Is(err, ErrUnsupported) {
			t.Fatal("无政策允许实际地形写入", fmt.Sprint(err))
		}
	})
}
