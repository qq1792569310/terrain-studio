package render

import (
	"reflect"
	"sync"
	"testing"
	"time"
)

// 固定值来自types.go的Status／Receipt声明，只验查询副本，不冒真实完成帧。
// 256项诊断与两个非空指针是固定CPU输入，不按该规模推算真实场景收益。
func r86akStatusFixture() Status {
	id := FrameIdentity{DocID: "r86ak-doc", Scene: 7, Token: 31, Revision: 11, View: 5, ViewEpoch: 4, CameraRevision: 13, EnvironmentRevision: 17, SimulationRevision: 19, SampleSerial: 23, Order: 29, RequiredAuthorOrder: 27, VisibleExecutedThroughOrder: 29, AuthorKey: AssetKey{1}, PaletteKey: AssetKey{2}, MaterialUniverseKey: AssetKey{3}, DerivedKey: AssetKey{4}, ScheduleKey: AssetKey{5}, ScopeKey: AssetKey{6}, CoverageKey: AssetKey{7}}
	unsupported := make([]UnsupportedFeature, 256)
	for i := range unsupported {
		unsupported[i] = UnsupportedFeature{Asset: AssetKey{8, byte(i)}, Feature: "固定诊断", Detail: "仅供状态读取CPU夹具"}
	}
	return Status{
		DocID: "r86ak-doc", Scene: 7, AppliedRevision: 11, LastToken: 31,
		View:                ViewState{Revision: 13, Width: 640, Height: 480, View: [16]float32{1, 2, 3, 4}, Projection: [16]float32{5, 6, 7, 8}, Clear: [4]float32{.1, .2, .3, 1}},
		EnvironmentRevision: 17, DesiredSimulationRevision: 19, ReadySimulationRevision: 19, ReadySampleSerial: 23,
		Models: ModelFrameStats{SampledInstances: 3, SamplerCalls: 2, ReusedSnapshots: 1},
		PRE2:   PRE2FrameStats{LiveParticles: 5}, Ribbon: RibbonFrameStats{NonEmptyStrips: 6}, Weather: WeatherFrameStats{SampleSerial: 23}, Water: WaterFrameStats{Types: 7},
		Cliffs: CliffFrameStats{ActiveChunks: 8}, CliffUpdate: CliffUpdateStats{ReplayCount: 9}, Blight: BlightFrameStats{Prepared: true, ShowBlight: true, Quads: 10},
		TerrainScope:  TerrainScopeStatus{DesiredScopeKey: AssetKey{6}, AcceptedScopeKey: AssetKey{6}, AuthorKey: AssetKey{1}, PaletteKey: AssetKey{2}, MaterialUniverseKey: AssetKey{3}, ScheduleKey: AssetKey{5}, DerivedKey: AssetKey{4}, PendingKey: AssetKey{9}, CoverageKey: AssetKey{7}, Order: 29, RequiredAuthorOrder: 27, VisibleExecutedThroughOrder: 29, Tick: 12, ResidentCount: 13, PendingCount: 14, ScopePending: true},
		LastPresented: &Receipt{Identity: id, Submission: 41, DeviceEpoch: 43, FlightSlot: 1, FlightCount: 3, Width: 640, Height: 480, CompletedUTC: time.Unix(200, 0).UTC(), PresentedUTC: time.Unix(201, 0).UTC(), TimelineMS: 47, GlobalElapsedMS: 53, ModelSampleHash: AssetKey{10}, PRE2SampleHash: AssetKey{11}, RibbonSampleHash: AssetKey{12}, WaterSampleHash: AssetKey{13}, CliffSampleHash: AssetKey{14}, BlightSampleHash: AssetKey{15}, WeatherSampleHash: AssetKey{16}, TerrainDerivedHash: AssetKey{17}},
		LastError:     &FrameError{Stage: "presentation", Identity: id, Submission: 37, Message: "固定失败原件", RecoverRequired: true},
		Unsupported:   unsupported, Stats: ResourceStats{Objects: 59, VisibleObjects: 61}, ShadowUpdate: ShadowUpdateStats{Events: 67}, GroundImages: GroundImageStats{Records: 71}, Sky: SkyStats{Path: "固定天空", Draws: 73}, ShadowRestoreRevision: 79, ShadowReplayCount: 83, Suspended: true, PresentationPending: true,
	}
}

func TestR86akFrameStatusOwnership(t *testing.T) {
	t.Run("固定值及独占副本", func(t *testing.T) {
		r := &Renderer{status: r86akStatusFixture()}
		want := r86akStatusFixture()
		full, frame, other := r.Status(), r.FrameStatus(), r.FrameStatus()
		if !reflect.DeepEqual(full, want) {
			t.Fatal("完整状态丢失固定字段")
		}
		want.Unsupported = nil
		if !reflect.DeepEqual(frame, want) || !reflect.DeepEqual(other, want) {
			t.Fatal("逐帧状态除诊断目录外改变了原值")
		}
		if full.LastPresented == frame.LastPresented || frame.LastPresented == other.LastPresented || full.LastError == frame.LastError || frame.LastError == other.LastError {
			t.Fatal("不同查询共享可写回执或错误")
		}
		frame.LastPresented.Identity.Revision = 999
		frame.LastError.Message = "窄副本污染"
		full.LastPresented.Identity.CameraRevision = 999
		full.LastError.RecoverRequired = false
		full.Unsupported[0].Detail = "目录副本污染"
		if !reflect.DeepEqual(other, want) || !reflect.DeepEqual(r.Status(), r86akStatusFixture()) {
			t.Fatal("返回值修改污染了renderer或另一查询")
		}
		if got := (&Renderer{}).FrameStatus(); !reflect.DeepEqual(got, Status{}) {
			t.Fatal("空状态被合成非零值", got)
		}
	})
	t.Run("更新关闭期间查询", func(t *testing.T) {
		r, _ := testRenderer(t, 9)
		p := testFrame(t, r)
		completeTestFrame(r, p)
		presentTestFrame(r, p)
		var wg sync.WaitGroup
		start := make(chan struct{})
		for n := 0; n < 4; n++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				<-start
				for i := 0; i < 64; i++ {
					s := r.FrameStatus()
					if s.Unsupported != nil || s.DocID != "文档一" || s.LastPresented == nil || s.LastPresented.Identity.Revision != 1 {
						t.Error("窄查询丢失原帧身份或带回诊断目录")
						return
					}
					s.LastPresented.Identity.DocID = "外部副本"
				}
			}()
		}
		close(start)
		for revision := uint64(1); revision < 8; revision++ {
			if err := r.Apply(ChangeSet{DocID: "文档一", BaseRevision: revision, Revision: revision + 1}); err != nil {
				t.Fatal(err)
			}
		}
		if err := r.Close(); err != nil {
			t.Fatal(err)
		}
		wg.Wait()
		if !r.FrameStatus().Closed {
			t.Fatal("窄查询丢失真实关闭状态")
		}
	})
}

var r86akStatusBenchSink Status

func BenchmarkR86akStatusSnapshot(b *testing.B) {
	r := &Renderer{status: r86akStatusFixture()}
	for _, query := range []struct {
		name string
		read func() Status
	}{{"完整诊断目录", r.Status}, {"逐帧状态", r.FrameStatus}} {
		b.Run(query.name, func(b *testing.B) {
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				r86akStatusBenchSink = query.read()
			}
		})
	}
}
