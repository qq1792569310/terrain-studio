package app

import (
	"bytes"
	"context"
	"errors"
	"math"
	"strings"
	"testing"
	"time"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/sceneimport"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/doo"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

// 四种实际消费者复用同一非单调祖先源，原序和值为事前独立手算输入。
func r46HostPrepared(t *testing.T, kind string) *sceneimport.Prepared {
	t.Helper()
	source := `Version { FormatVersion 800, }
Sequences 1 { Anim "Stand" { Interval {0,200}, } }
Textures 1 { Bitmap { Image "native.blp", } }
Materials 1 { Material { Layer { FilterMode Blend, Unshaded, static TextureID 0, static Alpha 1, } } }
Bone "root" { ObjectId 0, GeosetId Multiple, GeosetAnimId None,
Translation 4 { Linear, 0:{0,0,0}, 128:{128,0,0}, 32:{64,0,0}, 160:{64,0,0}, } }
`
	nodes := 1
	if kind != "plain" {
		start, end := strings.Index(r13EffectMDL, "ParticleEmitter2"), strings.Index(r13EffectMDL, "PivotPoints")
		source += strings.Replace(r13EffectMDL[start:end], "ObjectId 0,", "ObjectId 1, Parent 0,", 1)
		nodes++
	}
	if kind == "mixed" {
		source += `RibbonEmitter "strip" { ObjectId 2, Parent 0, static HeightAbove 1, static HeightBelow 1, static Alpha 1, static Color {1,1,1}, LifeSpan 2, TextureSlot 0, EmissionRate 4, Rows 1, Columns 1, MaterialID 0, Gravity 0, }`
		nodes++
	}
	if kind != "pre2" {
		source += `Geoset { Vertices 3 { {0,0,0},{32,0,0},{0,32,0}, } Normals 3 { {0,0,1},{0,0,1},{0,0,1}, } TVertices 3 { {0,0},{1,0},{0,1}, } VertexGroup {0,0,0,} Faces 1 3 { Triangles { {0,1,2}, } } Groups 1 1 { Matrices {0}, } MaterialID 0, }`
	}
	source += "PivotPoints " + string(rune('0'+nodes)) + " { " + strings.Repeat("{0,0,0},", nodes) + " }"
	encoded, err := mdx.CompileMDL([]byte(source))
	if err != nil {
		t.Fatal("R46合法模型编码失败", err)
	}
	parsed, err := mdx.ParseSource(encoded.Binary)
	if err != nil || len(parsed.Nodes) != nodes || len(parsed.Nodes[0].Translation.Keys) != 4 {
		t.Fatal("R46源节点目录不符", err)
	}
	for n, frame := range []int32{0, 128, 32, 160} {
		if parsed.Nodes[0].Translation.Keys[n].Frame != frame {
			t.Fatal("R46编码改变非单调源序")
		}
	}
	prepared, _ := r9AppPrepared(t, 0, false, func(files, _ map[string][]byte) {
		table := bytes.Replace(files[`doodads\doodads.slk`], []byte("C;X4;K\"pathTex\"\n"), []byte("C;X4;K\"pathTex\"\nC;X5;K\"shadow\"\n"), 1)
		files[`doodads\doodads.slk`] = append(table, []byte("C;X1;Y2;K\"R046\"\nC;X2;K\"r46\"\nC;X3;K1\nC;X4;K\"_\"\nC;X5;K0\n")...)
		files["r460.mdx"], files["native.tga"] = bytes.Clone(encoded.Binary), bytes.Clone(files["pixel.tga"])
		rows, e := doo.Parse(files["war3map.doo"])
		if e != nil {
			t.Fatal(e)
		}
		rows.Entries = nil
		for n := 0; n < 2; n++ {
			rows.Entries = append(rows.Entries, doo.Entry{TypeID: [4]byte{'R', '0', '4', '6'}, X: float32(n * 256), ScaleX: 1, ScaleY: 1, ScaleZ: 1, Flags: 2, Life: 255, ItemTable: -1, UniqueID: int32(n + 1)})
		}
		files["war3map.doo"], e = rows.Build()
		if e != nil {
			t.Fatal(e)
		}
	})
	if len(prepared.Scene.Objects) != 2 {
		t.Fatal("R46未形成两个真实DOO实例")
	}
	for _, asset := range prepared.Scene.Models {
		if asset.NodeDomain == mdx.ClassicNodeGameArithmetic && asset.NodePose == nil {
			t.Fatal("R46正式Game资源漏共同节点别名")
		}
	}
	return r33RuntimePrepared(prepared)
}

func r46HostNode(t *testing.T, doc *effectDocument, input render.ModelFrameInput, object render.Object, frame int32, x float32) *mdx.NodePoseResult {
	t.Helper()
	result, err := input.NodePoses.ResolveNodePoseResult(object.ID, object.Asset, object.ModelSourceKey)
	if err != nil || result == nil {
		t.Fatal("R46缺同实例节点结果", err)
	}
	info := result.Info()
	world, err := result.NodeWorld(0)
	if err != nil || info.Time.FrameMS != frame || world[9] != object.World[12]+x || info.SampleSerial != input.SampleSerial || info.PosePublishSerial != input.PosePublishSerial {
		t.Fatal("R46真实节点结果不符", info, world, err)
	}
	asset := doc.assets[playbackAsset{object.Asset, object.ModelSourceKey}]
	if asset.Ribbon != nil {
		if info.Ordinary || doc.objects[object.ID].publication.NodePose() != result {
			t.Fatal("R46 RIBB没有消费同一共同结果")
		}
	} else if !info.Ordinary || info.Key.ModelInstanceID != uint64(object.ID.Slot)+1 || info.Key.Generation != uint64(object.ID.Generation) {
		t.Fatal("R46普通结果索引域或代次不符")
	}
	if asset.Definition != nil {
		in := result.ClassicInput(object.Appearance.Opacity)
		if asset.Ribbon != nil {
			in = doc.objects[object.ID].publication.ClassicInput(object.Appearance.Opacity)
		}
		in.Scalar, err = input.ScalarResults.ResolveClassicScalarResult(object.ID, object.Asset, object.ModelSourceKey)
		if err != nil {
			t.Fatal(err)
		}
		sample, err := asset.Definition.NewSampler().Sample(in)
		if err != nil || len(sample.Groups) != 1 || sample.Groups[0][9] != world[9] {
			t.Fatal("R46共同结果没有进入真实GEOS组", err)
		}
	}
	if asset.PRE2 != nil {
		found := false
		for n := 0; n < input.PRE2.EmitterCount(); n++ {
			emitter, err := input.PRE2.Emitter(n)
			if err != nil {
				t.Fatal(err)
			}
			if emitter.ModelInstanceID == doc.objects[object.ID].key.ModelInstanceID {
				found = true
				if emitter.NodeWorld[9] != world[9] {
					t.Fatal("R46 PRE2共同祖先发生二次采样")
				}
			}
		}
		if !found {
			t.Fatal("R46缺实际PRE2 emitter")
		}
	}
	return result
}

func TestR46HostNodeHintHistoryAndConsumers(t *testing.T) {
	for _, kind := range []string{"plain", "pre2", "plain_pre2", "mixed"} {
		t.Run(kind, func(t *testing.T) {
			p := r46HostPrepared(t, kind)
			owner, tick := r36HostOwner(t)
			doc, clock, _ := r36HostInstall(t, owner, tick, p)
			a, b := p.Scene.Objects[0], p.Scene.Objects[1]
			first := r37HostSeek(t, owner, tick, doc, clock, a, 64)
			cold := r46HostNode(t, doc, first, a, 64, 64)
			paused := false
			if !r36HostControl(t, clock, PlaybackControl{Paused: &paused}) {
				t.Fatal("R46解除暂停未形成真实控制")
			}
			middle := r36HostStep(t, owner, tick, doc, clock, 86)
			warm := r46HostNode(t, doc, middle, a, 150, 64)
			if cold.Info().PreF || !warm.Info().PreF || cold.Info().BodyKey != warm.Info().BodyKey {
				t.Fatal("R46同正文两次pose没有保真实F和矩阵")
			}
			loop := r36HostStep(t, owner, tick, doc, clock, 186)
			r46HostNode(t, doc, loop, a, 50, 64)
			paused, frame := true, int32(50)
			if !r36HostControl(t, clock, PlaybackControl{Paused: &paused, Objects: []ObjectPlaybackControl{{Handle: editdoc.Handle{Slot: b.ID.Slot, Generation: b.ID.Generation}, Asset: b.Asset, FrameMS: &frame}}}) {
				t.Fatal("R46第二实例seek50未形成真实控制")
			}
			last := r36HostStep(t, owner, tick, doc, clock, 186)
			r46HostNode(t, doc, last, a, 50, 64)
			fresh := r46HostNode(t, doc, last, b, 50, 50)
			if fresh.Info().PreF || cold.Info().Time.FrameMS != 64 {
				t.Fatal("R46实例串写或旧冻结结果被修改")
			}
		})
	}
}

func TestR46HostNodeHintAcceptanceAndRecovery(t *testing.T) {
	t.Run("prepare_failure_retry_and_warm_keep_pose", func(t *testing.T) {
		p := r46HostPrepared(t, "plain_pre2")
		owner, tick := r36HostOwner(t)
		doc, clock, _ := r36HostInstall(t, owner, tick, p)
		object := p.Scene.Objects[0]
		accepted := r37HostSeek(t, owner, tick, doc, clock, object, 64)
		before, bundle, pose := doc.scalarObjects[object.ID], doc.lastBundle, owner.poseSerial
		freshScalarBytes, random := doc.scalarBytes, r8AppPeek(t, owner.random)
		if bundle.reframeScalarBytesKnown {
			t.Fatal("真实新pose沿用了旧重送计量")
		}
		view := r13EffectView(t)
		view.NativeCamera.Eye[0] = float32(math.NaN())
		if _, _, err := owner.publishEffects(context.Background(), doc, clock, view, time.Unix(400, 0)); err == nil || doc.scalarObjects[object.ID] != before || doc.lastBundle != bundle || owner.poseSerial != pose || bundle.reframeScalarBytesKnown || bundle.reframeScalarBytes != 0 {
			t.Fatal("R46节点准备失败改写已接纳前态", err)
		}
		if err := owner.modelFrameResult(context.Background(), doc, accepted, errors.New("R46模拟renderer后段失败")); err != nil {
			t.Fatal(err)
		}
		retry := r36HostStep(t, owner, tick, doc, clock, 0)
		result := r46HostNode(t, doc, retry, object, 64, 64)
		if retry.SampleSerial <= accepted.SampleSerial || retry.PosePublishSerial != accepted.PosePublishSerial || result.Info().LastPoseStamp != before.nodeResult.Info().LastPoseStamp || doc.scalarObjects[object.ID] != before || owner.poseSerial != pose {
			t.Fatal("R46 renderer失败重送重新推进节点历史")
		}
		measured, err := doc.scalarOwnedBytes()
		if err != nil || !doc.lastBundle.reframeScalarBytesKnown || measured != doc.scalarBytes || measured != doc.lastBundle.reframeScalarBytes || measured <= freshScalarBytes {
			t.Fatal("首轮重送未精确计入普通节点原头与重封头", freshScalarBytes, measured, doc.scalarBytes, err)
		}
		firstRetryInfo := result.Info()
		for range 2 {
			previous := retry
			if err = owner.modelFrameResult(context.Background(), doc, previous, errors.New("R86k连续重送")); err != nil {
				t.Fatal(err)
			}
			retry = r36HostStep(t, owner, tick, doc, clock, 0)
			current := r46HostNode(t, doc, retry, object, 64, 64)
			actual, measureErr := doc.scalarOwnedBytes()
			if measureErr != nil || !doc.lastBundle.reframeScalarBytesKnown || actual != measured || doc.lastBundle.reframeScalarBytes != measured || doc.scalarBytes != measured {
				t.Fatal("同pose连续重送计量与独立根并集不符", actual, measured, measureErr)
			}
			if retry.SampleSerial <= previous.SampleSerial || retry.PosePublishSerial != accepted.PosePublishSerial || current.Info().BodyKey != firstRetryInfo.BodyKey || current.Info().LastPoseStamp != firstRetryInfo.LastPoseStamp || result.Info() != firstRetryInfo || doc.scalarObjects[object.ID] != before || owner.poseSerial != pose || r8AppPeek(t, owner.random) != random {
				t.Fatal("连续重送改写旧帧、节点历史或RNG")
			}
		}
		warm, err := owner.installEffects(context.Background(), p, doc, nil)
		if err != nil || warm != doc || !doc.reframe {
			t.Fatal("R46同Doc暖恢复失败", err)
		}
		recovered := r36HostStep(t, owner, tick, doc, clock, 0)
		r46HostNode(t, doc, recovered, object, 64, 64)
		actual, err := doc.scalarOwnedBytes()
		if err != nil || recovered.PosePublishSerial != accepted.PosePublishSerial || doc.scalarObjects[object.ID] != before || !doc.lastBundle.reframeScalarBytesKnown || doc.lastBundle.reframeScalarBytes != measured || doc.scalarBytes != actual || actual != measured {
			t.Fatal("R46暖恢复冷建了节点历史")
		}
		// 显式seek必须产生新pose；即使分配尺寸相同，也不能继承旧bundle的known。
		next := r37HostSeek(t, owner, tick, doc, clock, object, 80)
		r46HostNode(t, doc, next, object, 80, 80)
		actual, err = doc.scalarOwnedBytes()
		// 每帧发布（seek后）只记不低估的上界；重送检查点（下方）再精确收敛。
		if err != nil || next.PosePublishSerial <= recovered.PosePublishSerial || doc.lastBundle.reframeScalarBytesKnown || actual > doc.scalarBytes {
			t.Fatal("真实新pose未失效重送计量或未重新量测", actual, doc.scalarBytes, err)
		}
		if err = owner.modelFrameResult(context.Background(), doc, next, render.ErrConflict); err != nil {
			t.Fatal(err)
		}
		r36HostStep(t, owner, tick, doc, clock, 0)
		actual, err = doc.scalarOwnedBytes()
		if err != nil || !doc.lastBundle.reframeScalarBytesKnown || doc.lastBundle.reframeScalarBytes != actual || doc.scalarBytes != actual {
			t.Fatal("新pose首次重送没有独立精确量测", actual, doc.scalarBytes, err)
		}
	})
	t.Run("real_schedule_pose_and_reframe_share_event", func(t *testing.T) {
		owner, tick := r36HostOwner(t)
		p, document := r42HostPrepared(t, owner, "geos_mixed_single", true)
		r42HostMaintain(t, p, document, owner, nil, nil, 1, true)
		doc, clock, _ := r36HostInstall(t, owner, tick, p)
		before := map[uint64]*mdx.NodePoseResult{}
		minX, maxX := float32(math.Inf(1)), float32(math.Inf(-1))
		for index, models := range doc.chunks {
			chunk, err := doc.schedule.ScheduleChunk(cliff.ChunkID(index))
			if err != nil {
				t.Fatal(err)
			}
			minX, maxX = min(minX, chunk.StoredBounds.Min[0]), max(maxX, chunk.StoredBounds.Min[0])
			for _, model := range models {
				if model.ribbon != nil {
					before[model.key.ModelInstanceID] = model.publication.NodePose()
				}
			}
		}
		if len(before) == 0 || minX >= maxX {
			t.Fatal("R46真实岸浪前置没有跨两个X分块")
		}
		runtime, err := document.TerrainRuntime(document.State().DocID, document.State().Revision)
		if err != nil {
			t.Fatal(err)
		}
		request := r11Request(runtime.Surface, 2, 1)
		request.Camera.Planes[0][3] = -(minX + maxX) / 2
		input, err := scheduleWorkerInput(runtime, request)
		if err != nil {
			t.Fatal(err)
		}
		change, err := document.PlanMaintenance(editdoc.Meta{CommandID: "r46-partial-schedule", ExpectedRevision: runtime.Revision, TerrainOrder: input.AfterOrder}, input)
		if err != nil {
			t.Fatal(err)
		}
		surface, err := newTerrainSurface(p)
		if err != nil {
			t.Fatal(err)
		}
		delta, err := bridgeDelta(change, p, p.Scene.Revision)
		if err != nil {
			t.Fatal(err)
		}
		plan, err := planTerrainDelta(surface, p, delta)
		if err != nil {
			t.Fatal(err)
		}
		if err = owner.maintainEffects(context.Background(), doc, delta); err != nil {
			t.Fatal(err)
		}
		if err = clock.apply(delta); err != nil {
			t.Fatal(err)
		}
		if err = publishWaterMirror(p, clock, change.Terrain); err != nil {
			t.Fatal(err)
		}
		publishTerrainMirror(p, plan, change.Terrain.AfterSurface())
		p.Scene.Blight.State, p.Blight.State = change.Terrain.AfterBlight(), change.Terrain.AfterBlight()
		updatePreparedMirror(p, change)
		p.Scene.Revision = change.Revision
		published := r36HostStep(t, owner, tick, doc, clock, 1)
		posed, held := 0, 0
		for index, models := range doc.chunks {
			chunk, err := doc.schedule.ScheduleChunk(cliff.ChunkID(index))
			if err != nil {
				t.Fatal(err)
			}
			for _, model := range models {
				if model.ribbon == nil {
					continue
				}
				result, old := model.publication.NodePose(), before[model.key.ModelInstanceID]
				if result == nil || old == nil || result.Info().PosePublishSerial != published.PosePublishSerial {
					t.Fatal("R46派生同事件共同结果身份不符")
				}
				if chunk.Flags&1 == 0 {
					held++
					if result.Info().LastPoseStamp != old.Info().LastPoseStamp || result.Info().BodyKey != old.Info().BodyKey {
						t.Fatal("R46 pose=false推进了旧节点body／历史")
					}
				} else {
					posed++
					if result.Info().LastPoseStamp.PosePublishSerial != published.PosePublishSerial {
						t.Fatal("R46实际pose未接纳本次节点结果")
					}
				}
			}
		}
		if held == 0 || posed == 0 {
			t.Fatal("R46真实调度未同时到达pose=false／true", held, posed)
		}
		for range 2 {
			if err = owner.modelFrameResult(context.Background(), doc, published, render.ErrConflict); err != nil {
				t.Fatal(err)
			}
			retry := r36HostStep(t, owner, tick, doc, clock, 1)
			actual, measureErr := doc.scalarOwnedBytes()
			if measureErr != nil || !doc.lastBundle.reframeScalarBytesKnown || actual != doc.scalarBytes || actual != doc.lastBundle.reframeScalarBytes || retry.SampleSerial <= published.SampleSerial || retry.PosePublishSerial != published.PosePublishSerial {
				t.Fatal("真实岸浪重送计量或共同pose身份不符", actual, doc.scalarBytes, measureErr)
			}
			published = retry
		}
	})
}
