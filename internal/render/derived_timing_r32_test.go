package render

import (
	"bytes"
	"errors"
	"testing"

	"terrainstudiokaijuv3/internal/war3/mdx"
)

// 本地KGTR与逐实例GLBS共用真实GEOS；不把派生时钟替换为文档scalar。
func r32DerivedTimingScene(t *testing.T) InitialScene {
	t.Helper()
	source := classicFixtureSource(48, 1, 0, false, true) + `
GlobalSequences 1 { Duration 1000, }
GeosetAnim { GeosetId 0, Alpha 2 { DontInterp, GlobalSeqId 0, 0:0.25, 500:0.75, } }`
	definition, err := mdx.CompileClassicGame([]byte(source), mdx.ClassicCompileOptions{Format: mdx.ClassicTextMDL, Target: mdx.ClassicKKWEEditorD3D8}, mdx.ClassicMaterialGameD3D9)
	if err != nil {
		t.Fatal("真实local/GLBS夹具编译前置：", err)
	}
	scene := testScene(9)
	asset := scene.Models[0]
	asset.Definition, asset.PRE2, asset.Ribbon = definition, nil, nil
	scene.Models, scene.Objects = []ModelAsset{asset}, nil
	return scene
}

func r32DerivedTimingInput(r *Renderer, asset ModelAsset, times ...mdx.ClassicTime) ModelFrameInput {
	input := ModelFrameInput{DocID: r.scene.docID, SimulationRevision: r.modelState.SimulationRevision, SampleSerial: r.lastSampleSerial + 1, GlobalElapsedMS: 300}
	for n, time := range times {
		input.DerivedModels = append(input.DerivedModels, DerivedModelFrame{ModelInstanceID: uint64(n + 1), Generation: 1, Asset: asset.Key, SourceKey: asset.SourceKey, World: identity(), Appearance: classicFixtureAppearance(), Time: time, DrawOrdinal: uint32(n + 1)})
	}
	return input
}

func r32AssertDerivedTiming(t *testing.T, r *Renderer, index int, translation, alpha float32) {
	t.Helper()
	if r.modelFrame == nil || index >= len(r.modelFrame.geos) {
		t.Fatal("真实派生GEOS未入冻结帧")
	}
	geo := r.modelFrame.geos[index]
	if len(geo.groups) != 1 || geo.groups[0][9] != translation || geo.state.RawAlpha != alpha || !geo.state.Visible {
		t.Fatal("实际local矩阵或逐实例GLBS样本不同：", index, geo.groups, geo.state, translation, alpha)
	}
}

func TestR32DerivedClassicTimingContract(t *testing.T) {
	t.Run("per_instance_local_and_global_time", func(t *testing.T) {
		scene := r32DerivedTimingScene(t)
		r, _ := r4Open(t, scene)
		defer r.Close()
		input := r32DerivedTimingInput(r, scene.Models[0], mdx.ClassicTime{Sequence: 0, FrameMS: 250, GlobalElapsedMS: 299}, mdx.ClassicTime{Sequence: 0, FrameMS: 750, GlobalElapsedMS: 700})
		if err := r.PrepareModelFrame(input); err != nil {
			t.Fatal("独立派生时基未达真实消费者：", err)
		}
		if len(r.modelFrame.geos) != 2 || r.Status().Models.SamplerCalls != 2 {
			t.Fatal("两个完整派生实例没有分别采样")
		}
		// KGTR从0到256，本地250/750分别为64/192；GLBS299/700分别选0.25/0.75。
		r32AssertDerivedTiming(t, r, 0, 64, 0.25)
		r32AssertDerivedTiming(t, r, 1, 192, 0.75)
	})
	t.Run("global_sequences_follow_each_derived_clock", func(t *testing.T) {
		scene := r32DerivedTimingScene(t)
		r, _ := r4Open(t, scene)
		defer r.Close()
		input := r32DerivedTimingInput(r, scene.Models[0], mdx.ClassicTime{Sequence: 0, FrameMS: 250, GlobalElapsedMS: 299}, mdx.ClassicTime{Sequence: 0, FrameMS: 250, GlobalElapsedMS: 700})
		if err := r.PrepareModelFrame(input); err != nil {
			t.Fatal(err)
		}
		old := r.modelFrame
		r32AssertDerivedTiming(t, r, 0, 64, 0.25)
		r32AssertDerivedTiming(t, r, 1, 64, 0.75)
		input = r32DerivedTimingInput(r, scene.Models[0], mdx.ClassicTime{Sequence: 0, FrameMS: 250, GlobalElapsedMS: 700}, mdx.ClassicTime{Sequence: 0, FrameMS: 250, GlobalElapsedMS: 299})
		if err := r.PrepareModelFrame(input); err != nil {
			t.Fatal(err)
		}
		r32AssertDerivedTiming(t, r, 0, 64, 0.75)
		r32AssertDerivedTiming(t, r, 1, 64, 0.25)
		if old.geos[0].state.RawAlpha != 0.25 || old.geos[1].state.RawAlpha != 0.75 {
			t.Fatal("新GLBS样本改写旧冻结正文")
		}
	})
	t.Run("camera_source_frame_and_instance_guards", func(t *testing.T) {
		for _, name := range []string{"camera", "source", "generation", "duplicate", "document", "simulation", "sample", "ordinary_global"} {
			scene := r32DerivedTimingScene(t)
			if name == "ordinary_global" {
				scene.Objects = []Object{{ID: ObjectID{1, 1}, Asset: scene.Models[0].Key, ModelSourceKey: scene.Models[0].SourceKey, World: identity(), Appearance: classicFixtureAppearance()}}
			}
			r, _ := r4Open(t, scene)
			input := r32DerivedTimingInput(r, scene.Models[0], mdx.ClassicTime{Sequence: 0, FrameMS: 250, GlobalElapsedMS: 299})
			want := ErrConflict
			switch name {
			case "camera":
				view := testView()
				view.Revision++
				view.NativeCamera = mdx.ClassicCamera{}
				if err := r.SetView(view); err != nil {
					t.Fatal("缺相机负例未达准备门：", err)
				}
			case "source":
				input.DerivedModels[0].SourceKey = LogicalSourceKey{255}
				want = ErrInvalidInput
			case "generation":
				input.DerivedModels[0].Generation = 0
			case "duplicate":
				duplicate := input.DerivedModels[0]
				duplicate.DrawOrdinal++
				input.DerivedModels = append(input.DerivedModels, duplicate)
			case "document":
				input.DocID += "-foreign"
			case "simulation":
				input.SimulationRevision++
			case "sample":
				input.SampleSerial = 0
			case "ordinary_global":
				input.DerivedModels = nil
				input.Times = r4Times{assets: scene.Models, frame: 250, global: 299}
			}
			err := r.PrepareModelFrame(input)
			if !errors.Is(err, want) || r.modelFrame != nil {
				t.Fatal("原身份/普通DOO时间门被放宽：", name, err)
			}
			if err := r.Close(); err != nil {
				t.Fatal(err)
			}
		}
	})
	t.Run("old_packet_and_failed_replacement_stay_frozen", func(t *testing.T) {
		scene := r32DerivedTimingScene(t)
		r, _ := r4Open(t, scene)
		defer r.Close()
		input := r32DerivedTimingInput(r, scene.Models[0], mdx.ClassicTime{Sequence: 0, FrameMS: 250, GlobalElapsedMS: 299})
		if err := r.PrepareModelFrame(input); err != nil {
			t.Fatal(err)
		}
		oldFrame := r.modelFrame
		old := r13Freeze(t, r)
		defer old.Lease.Release()
		oldPush := append([]byte(nil), old.Passes[0].Push...)
		uploads := make([][]byte, len(old.Uploads))
		for n, upload := range old.Uploads {
			uploads[n] = append([]byte(nil), upload.Source...)
		}
		input = r32DerivedTimingInput(r, scene.Models[0], mdx.ClassicTime{Sequence: 0, FrameMS: 750, GlobalElapsedMS: 700})
		if err := r.PrepareModelFrame(input); err != nil {
			t.Fatal(err)
		}
		r32AssertDerivedTiming(t, r, 0, 192, 0.75)
		freshFrame := r.modelFrame
		fresh := r13Freeze(t, r)
		defer fresh.Lease.Release()
		if bytes.Equal(oldPush, fresh.Passes[0].Push) {
			t.Fatal("新时基没有改变实际GPU push正文")
		}
		if oldFrame.geos[0].state.RawAlpha != 0.25 || oldFrame.geos[0].groups[0][9] != 64 || !bytes.Equal(oldPush, old.Passes[0].Push) {
			t.Fatal("新时基改写旧flight")
		}
		for n, upload := range old.Uploads {
			if !bytes.Equal(uploads[n], upload.Source) {
				t.Fatal("新时基改写旧上传：", n)
			}
		}
		completeTestFrame(r, fresh)
		presentTestFrame(r, fresh)
		latest := *r.Status().LastPresented
		presentTestFrame(r, old)
		completeTestFrame(r, old)
		if *r.Status().LastPresented != latest {
			t.Fatal("旧回调倒退新票据")
		}
		input = r32DerivedTimingInput(r, scene.Models[0], mdx.ClassicTime{Sequence: 123456, FrameMS: 750, GlobalElapsedMS: 700})
		if err := r.PrepareModelFrame(input); err == nil || r.modelFrame != freshFrame {
			t.Fatal("非法local序列未由实际采样资格拒绝或替换旧帧：", err)
		}
		if !bytes.Equal(oldPush, old.Passes[0].Push) {
			t.Fatal("失败准备改写旧packet")
		}
	})
}
