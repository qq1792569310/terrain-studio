package cliff

import (
	"errors"
	"math/rand"
	"reflect"
	"runtime"
	"testing"
)

// 行段并行按段序取首个失败：较早行的error先于较晚行的panic，较早行的native读panic先于较晚行的error。
func TestSelectionBandsFirstFailureInRowOrder(t *testing.T) {
	defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(8))
	errored, faulted := errors.New("error行"), errors.New("native读panic行")
	run := func(errRow, panicRow int) func(b *selectionBand, y0, y1 int) error {
		return func(b *selectionBand, y0, y1 int) error {
			for y := y0; y < y1; y++ {
				if y == errRow {
					return errored
				}
				if y == panicRow {
					panic(nativeReadFault{faulted})
				}
				b.slots = append(b.slots, slotPlan{cell: CellID(y)})
				b.addReq(uint32(y%3), CliffFieldMask(1)<<(y%4))
			}
			return nil
		}
	}
	plan := func(errRow, panicRow int) error {
		_, e := guardNativeRead(func() ([]selectionBand, error) { return runSelectionBands(100, run(errRow, panicRow)) })
		return e
	}
	if e := plan(37, 61); e != errored {
		t.Fatal("较早行error应先于较晚行panic", e)
	}
	if e := plan(61, 37); e != faulted {
		t.Fatal("较早行panic应先于较晚行error", e)
	}
	bands, e := runSelectionBands(100, run(-1, -1))
	if e != nil || len(bands) < 2 {
		t.Fatal("未走并行段", len(bands), e)
	}
	var cells []CellID
	req := map[uint32]CliffFieldMask{}
	for _, b := range bands {
		for _, sp := range b.slots {
			cells = append(cells, sp.cell)
		}
		for k, v := range b.req {
			req[k] |= v
		}
	}
	for i, c := range cells {
		if c != CellID(i) {
			t.Fatal("段序合并错位", i, c)
		}
	}
	if len(cells) != 100 || req[0] != 15 || req[1] != 15 || req[2] != 15 {
		t.Fatal(len(cells), req)
	}
}

// 冷选择并行与GOMAXPROCS=1串行的计划逐字段相同（slot序与容量、reasons、display、需求、Key）。
func TestPlanSelectionParallelMatchesSerial(t *testing.T) {
	const w, h = 97, 81
	l, s := rsnapshot(t, w, h, Vec2{})
	r := rand.New(rand.NewSource(7))
	for i := range s.View.Points {
		x, y := i%w, i/w
		s.View.Points[i][5] = byte(r.Intn(8)) << 5
		s.View.Points[i][6] = byte(r.Intn(3))<<4 | 2
		if x%11 > 6 && y%9 > 5 && r.Intn(3) == 0 {
			s.View.Points[i][6] = s.View.Points[i][6]&0xf0 | byte(1+r.Intn(3))
		}
		if x > 3 && y > 3 && x < w-4 && y < h-4 && r.Intn(40) == 0 {
			s.View.Points[i][4] |= 16
		}
	}
	// 同TestR6的H/R构造：一行三个ramp点2,2,3，分散到多个chunk行段。
	for _, o := range [][2]int{{10, 6}, {40, 30}, {70, 50}, {20, 72}, {84, 14}} {
		for dy := -3; dy <= 3; dy++ {
			for dx := -3; dx <= 5; dx++ {
				s.View.Points[(o[1]+dy)*w+o[0]+dx][4] &^= 16
				s.View.Points[(o[1]+dy)*w+o[0]+dx][6] = 2
			}
		}
		for x := o[0]; x <= o[0]+2; x++ {
			s.View.Points[o[1]*w+x][4] |= 16
		}
		s.View.Points[o[1]*w+o[0]+2][6] = 3
	}
	in := SelectionInput{Layout: l, Snapshot: s, GroundIDs: []FourCC{{'L', 'd', 'r', 't'}}, CliffIDs: []FourCC{{'C', 'L', 'F', 'F'}, {'C', 'G', 'r', 's'}}, Special: []SpecialTerrain{{X: 30, Y: 20, FootprintWidth: 32, FootprintHeight: 24}}, Profile: KKWEEditorPreviewProfile(), Limits: rlimits()}
	prev := runtime.GOMAXPROCS(1)
	serial, e := PlanSelection(in)
	runtime.GOMAXPROCS(8)
	defer runtime.GOMAXPROCS(prev)
	if e != nil {
		t.Fatal(e)
	}
	parallel, e := PlanSelection(in)
	if e != nil {
		t.Fatal(e)
	}
	ramps, cliffs := 0, 0
	for _, sp := range serial.slots {
		if sp.ramp {
			ramps++
		} else {
			cliffs++
		}
	}
	if ramps < 5 || cliffs < 50 || len(serial.required) == 0 {
		t.Fatal("夹具未覆盖ramp/cliff", ramps, cliffs, serial.required)
	}
	if cap(serial.slots) != cap(parallel.slots) || !reflect.DeepEqual(serial, parallel) {
		t.Fatal("并行冷选择与串行不同", len(serial.slots), len(parallel.slots), cap(serial.slots), cap(parallel.slots))
	}
}
