package editdoc

import (
	"errors"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/water"
	"testing"
	"unsafe"
)

func TestR75TerrainMarkerC0Snapshots(t *testing.T) {
	limits := water.NativePointLimits{MaxOwnedBytes: 512 << 20, MaxWorkSteps: 1 << 20}
	points := make([][7]byte, 81)
	for n := range points {
		points[n][4] = 0x80
	}
	native, e := water.CompileNativePoints(water.NativePointColdInput{SourceSHA: [32]byte{0x75}, Width: 9, Height: 9, GroundCount: 1, DiskPoints: points, Limits: limits})
	if e != nil {
		t.Fatal(e)
	}
	rect, e := cliff.NormalizeMarkerRefresh(8, 8, [4]int64{2, 2, 3, 3})
	if e != nil {
		t.Fatal(e)
	}
	other, e := cliff.NormalizeMarkerRefresh(8, 8, [4]int64{4, 4, 6, 6})
	if e != nil {
		t.Fatal(e)
	}

	t.Run("真实法线根保来源而不持无关页", func(t *testing.T) {
		normal, e := native.WithNormals([]water.NativePointNormal{{Slot: 20, Normal: [3]float32{0, 0, 1}}}, limits)
		if e != nil || normal.Info().Key == native.Info().Key {
			t.Fatal("合法法线写未得到不同真实根", e)
		}
		trace := &terrainMarkerTrace{}
		upper, e := markerAppendUpper(trace, native, rect)
		if e != nil {
			t.Fatal(e)
		}
		before := markerTraceOwnedBytes(trace)
		if e = appendMarkerRefresh(trace, TerrainMarkerScheduledBuild, TerrainMarkerNoLeaf, 0, 1, [32]byte{1}, native, rect); e != nil {
			t.Fatal(e)
		}
		if markerTraceOwnedBytes(trace)-before > upper {
			t.Fatal("实际捕获超出首次分配前报价")
		}
		if e = appendMarkerRefresh(trace, TerrainMarkerScheduledBuild, TerrainMarkerNoLeaf, 0, 1, [32]byte{2}, normal, rect); e != nil {
			t.Fatal(e)
		}
		p := &TerrainPlan{markerTrace: trace}
		for n, source := range []*water.NativePointView{native, normal} {
			capture, e := p.MarkerRefreshC0(uint32(n))
			if e != nil || capture.Info().Key != source.Info().Key || capture.Info().SourceSHA != source.Info().SourceSHA || capture.Info().InitializationKey != source.Info().InitializationKey || capture.Info().SetSourceCellRect != rect.SetSourceCellRect {
				t.Fatal("捕获偷换实际来源或矩形", n, e)
			}
			got, e := capture.C0(20)
			want, prior := source.Require(20, [7]uint32{0, 0, 0, 0xc0})
			if e != nil || prior != nil || got != want.Words[3]&0xc0 {
				t.Fatal("冻结C0与原实际读取不符", n, got, e, prior)
			}
		}
		owned, e := water.NativePointsOwnedBytes([]*water.NativePointView{native, normal})
		if e != nil || trace.captureOwned >= owned-native.Info().OwnedBytes || unsafe.Sizeof(terrainMarkerC0Cell{}) != 32 {
			t.Fatal("紧凑正文仍按无关法线页收费", trace.captureOwned, owned, e)
		}
		if _, e = trace.captured[0].C0(0); e != ErrInvalidEdit {
			t.Fatal("捕获泄露矩形外读取", e)
		}
	})

	t.Run("值身份多矩形与冻结正文共享", func(t *testing.T) {
		record, e := native.Record(20)
		if e != nil {
			t.Fatal(e)
		}
		copyRoot, e := native.Apply([]water.NativePointWrite{{SourceSlot: 20, TargetSlot: 20, Before: record, After: record}}, limits)
		if e != nil || copyRoot.Next == native || copyRoot.Next.Info().Key != native.Info().Key {
			t.Fatal("值身份夹具没有保原读取内容", e)
		}
		child := &terrainMarkerTrace{}
		if e = appendMarkerRefresh(child, TerrainMarkerNothingImmediate, TerrainMarkerNoLeaf, 0, 1, [32]byte{1}, native, rect); e != nil {
			t.Fatal(e)
		}
		if e = appendMarkerRefresh(child, TerrainMarkerNothingImmediate, TerrainMarkerNoLeaf, 0, 1, [32]byte{1}, copyRoot.Next, other); e != nil {
			t.Fatal(e)
		}
		if len(child.prefix) != 1 || child.refresh[0].PrefixIndex != 0 || child.refresh[1].PrefixIndex != 0 || child.captured[0] == child.captured[1] {
			t.Fatal("值身份目录或逐call矩形被合并")
		}
		parent := &terrainMarkerTrace{}
		for n, capture := range []*TerrainMarkerC0Snapshot{child.captured[0], child.captured[1], child.captured[0]} {
			r := child.refresh[n%2]
			if e = appendCapturedMarkerRefresh(parent, r.Source, 0, r.BeforeOrder, r.AfterOrder, r.SourceTraceKey, capture, cliff.MarkerRefreshRect{ClearRawRect: r.ClearRawRect, SetSourceCellRect: r.SetSourceCellRect}); e != nil {
				t.Fatal(e)
			}
		}
		if len(parent.refresh) != 3 || parent.captureOwned != child.captureOwned || parent.captured[0] != parent.captured[2] {
			t.Fatal("合并重读、复制或按引用次数重复计正文")
		}
	})

	t.Run("捕获未知不拒绝读取保全原掩码", func(t *testing.T) {
		record, e := native.Record(20)
		if e != nil {
			t.Fatal(e)
		}
		after := record
		after.KnownMask = [7]uint32{0x1234, 0x5678, 0x9abc, record.KnownMask[3] &^ 0xc0, 0xdef0, 0x1357, 0x2468}
		unknown, e := native.Apply([]water.NativePointWrite{{SourceSlot: 20, TargetSlot: 20, Before: record, After: after}}, limits)
		if e != nil {
			t.Fatal(e)
		}
		trace := &terrainMarkerTrace{}
		if e = appendMarkerRefresh(trace, TerrainMarkerScheduledBuild, TerrainMarkerNoLeaf, 0, 1, [32]byte{1}, unknown.Next, rect); e != nil {
			t.Fatal("捕获阶段提前Require未知C0", e)
		}
		_, got := trace.captured[0].C0(20)
		_, want := unknown.Next.Require(20, [7]uint32{0, 0, 0, 0xc0})
		var actual, expected *water.NativePointUnknownError
		if !errors.As(got, &actual) || !errors.As(want, &expected) || *actual != *expected {
			t.Fatal("读取未知错误丢失原字段", got, want)
		}
	})

	t.Run("真实复合父子共享及端点预算封印", func(t *testing.T) {
		d := waterDoc(t)
		r25Begin(t, d, "c0-frozen", r25Nothing(RampNothing), 1)
		v := r25Stamp(t, d, "c0-frozen", 1, r25World(d, 8, 8), false)
		p := v.Change.Terrain
		if p == nil || p.markerTrace == nil || p.ValidateMarkerTraceSeal() != nil {
			t.Fatal("真实复合未形成合法捕获计划")
		}
		var roots [12]*water.NativePointView
		roots[0], roots[1] = p.nativeBefore, p.nativeAfter
		count := 2
		for _, child := range p.stages {
			roots[count], roots[count+1] = child.nativeBefore, child.nativeAfter
			count += 2
			if child.markerTrace == nil {
				continue
			}
			for _, capture := range child.markerTrace.captured {
				found := false
				for _, shared := range p.markerTrace.captured {
					found = found || shared == capture
				}
				if !found {
					t.Fatal("父计划没有共享真实子项捕获")
				}
			}
		}
		owned, e := water.NativePointsOwnedBytes(roots[:count])
		if e != nil {
			t.Fatal(e)
		}
		got, e := d.sealTerrainNativeBudget(p, 0)
		want := owned - p.nativeBefore.Info().OwnedBytes + p.markerTrace.captureOwned
		if e != nil || got != want {
			t.Fatal("真实端点与共享捕获账不闭合", got, want, e)
		}
		forged := *p.markerTrace.captured[0]
		forged.info.SetSourceCellRect[0]++
		trace := *p.markerTrace
		trace.captured = append([]*TerrainMarkerC0Snapshot(nil), trace.captured...)
		trace.captured[0] = &forged
		bad := *p
		bad.markerTrace = &trace
		if bad.ValidateMarkerTraceSeal() == nil {
			t.Fatal("错配矩形未被封印拒绝")
		}
	})
}
