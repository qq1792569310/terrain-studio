package render

import (
	"testing"

	"kaijuengine.com/engine"
)

// 两路均包含完整Prepare、实际fake Capture编码、完成与释放，不以纯lookup小探针冒整帧。
// 参考是固定cfb准备算法，并非重建/计时旧EXE；定义编译在计时外且两路相同。
func BenchmarkR4RendererPrepareCapture(b *testing.B) {
	shapes := []struct {
		name, kind string
		count      int
		cold, edit bool
		clock      func(int) int32
	}{
		{"Cold64", "static", 64, true, false, func(int) int32 { return 0 }},
		{"WarmPaused16321", "static", 16321, false, false, func(int) int32 { return 0 }},
		{"StaticPlaying16321", "static", 16321, false, false, func(i int) int32 { return int32(i % 1001) }},
		{"StepPlatform64", "step", 64, false, false, func(i int) int32 { return int32(1 + i%999) }},
		{"StepBoundary64", "step", 64, false, false, func(i int) int32 { return int32((i % 2) * 1000) }},
		{"OneEdit16321", "static", 16321, false, true, func(int) int32 { return 0 }},
		{"Continuous64", "dynamic", 64, false, false, func(i int) int32 { return int32(i % 1001) }},
	}
	for _, shape := range shapes {
		input := r4Scene(shape.kind, shape.count)
		// 代表局部视口：全实例仍参与准备，只有前138个在视口内；不是提前cull资格。
		// 夹具为单组简单主网格，不冒Western实际每模型palette或材质复杂度。
		if shape.count > 1000 {
			for i := range input.Objects {
				input.Objects[i].World[12] = 10000
				if i < 138 {
					input.Objects[i].World[12] = float32(i%12)*64 - 352
					input.Objects[i].World[14] = float32(i/12)*64 - 352
				}
			}
		}
		for _, reference := range []bool{true, false} {
			name := "Snapshot"
			if reference {
				name = "Reference"
			}
			b.Run(shape.name+"/"+name, func(b *testing.B) {
				var r *Renderer
				var calls, reused, copied, logical uint64
				prepare := func(input ModelFrameInput) error {
					if reference {
						return prepareR4ReferenceModelFrame(r, input)
					}
					return r.PrepareModelFrame(input)
				}
				if !shape.cold {
					r, _ = r4Open(b, input)
					if e := prepare(r4Input(r, r4Times{assets: input.Models})); e != nil {
						b.Fatal(e)
					}
				}
				b.ReportAllocs()
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					if shape.cold {
						r, _ = r4Open(b, input)
					}
					if shape.edit {
						before := r.scene.objects[input.Objects[0].ID].object
						after := before
						after.World[12] = float32(1 + i%64)
						if e := r.Apply(ChangeSet{DocID: r.scene.docID, BaseRevision: r.scene.revision, Revision: r.scene.revision + 1, Updated: []ObjectUpdate{{Before: before, After: after, ChangeMask: ObjectChangePosition}}}); e != nil {
							b.Fatal(e)
						}
					}
					times := r4Times{assets: input.Models, frame: shape.clock(i), global: uint32(i)}
					if e := prepare(r4Input(r, times)); e != nil {
						b.Fatal(e)
					}
					packets, e := r.CaptureSceneFrame(engine.RenderFrame{Width: 64, Height: 64})
					if e != nil || len(packets) != 1 {
						b.Fatal("完整组件没有实际编码冻结包", e, len(packets))
					}
					completeTestFrame(r, packets[0])
					presentTestFrame(r, packets[0])
					packets[0].Lease.Release()
					stats := r.modelFrame.stats
					if reference {
						calls += stats.SampledInstances
						copied += stats.PaletteBytes
					} else {
						calls += stats.SamplerCalls
						copied += stats.PaletteCopiedBytes
						reused += stats.ReusedSnapshots
					}
					logical += stats.PaletteBytes
					if shape.cold {
						if e := r.Close(); e != nil {
							b.Fatal(e)
						}
					}
				}
				b.StopTimer()
				if r != nil && !shape.cold {
					b.ReportMetric(float64(uint64(len(r.modelSnapshots.entries))), "cache-B")
					if e := r.Close(); e != nil {
						b.Fatal(e)
					}
				}
				b.ReportMetric(float64(input.Models[0].Definition.Info().RetainedBytes), "definition-B")
				b.ReportMetric(float64(calls)/float64(b.N), "sampler/op")
				b.ReportMetric(float64(reused)/float64(b.N), "reuse/op")
				b.ReportMetric(float64(copied)/float64(b.N), "copied-B/op")
				b.ReportMetric(float64(logical)/float64(b.N), "logical-palette-B/op")
			})
		}
	}
}
