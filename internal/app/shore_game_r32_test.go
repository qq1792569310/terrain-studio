package app

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"math"
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"
	"unsafe"

	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/sceneimport"
	"terrainstudiokaijuv3/internal/war3/kkwerand"
	"terrainstudiokaijuv3/internal/war3/mdx"
	"terrainstudiokaijuv3/internal/war3/slk"
	"terrainstudiokaijuv3/internal/war3/w3e"
	"terrainstudiokaijuv3/internal/war3/water"
)

// 此受信模型只有一个零rarity Stand和主网格，不引入效果随机开销。
const r32StandSource = `Version { FormatVersion 800, }
Sequences 1 { Anim "Stand" { Interval {0,1000}, } }
Textures 1 { Bitmap { Image "native.blp", } }
Materials 1 { Material { Layer { FilterMode None, static TextureID 0, } } }
Bone "root" { ObjectId 0, GeosetId Multiple, GeosetAnimId None, }
Geoset { Vertices 3 { {0,0,0},{32,0,0},{0,32,0}, } Normals 3 { {0,0,1},{0,0,1},{0,0,1}, } TVertices 3 { {0,0},{1,0},{0,1}, } VertexGroup {0,0,0,} Faces 1 3 { Triangles { {0,1,2}, } } Groups 1 1 { Matrices {0}, } MaterialID 0, }
PivotPoints 1 { {0,0,0}, }`

func r32StandAsset(t *testing.T) render.ModelAsset {
	t.Helper()
	d, err := mdx.CompileClassic([]byte(r32StandSource), mdx.ClassicCompileOptions{Format: mdx.ClassicTextMDL, Target: mdx.ClassicKKWEEditorD3D8})
	if err != nil {
		t.Fatal("唯一Stand夹具非法：", err)
	}
	model, _ := r13EffectAsset(t, true)
	model.Definition = d
	return model
}

// 原字节夹具走正式Prepare，槽冷叶由真实bank收据而非手造Prepared提供。
func r32InstallColdCreditFixture(t *testing.T, owner *ProcessRuntime) {
	t.Helper()
	original, doc := r9AppPrepared(t, 0, false, func(files, _ map[string][]byte) {
		terrain, err := w3e.Parse(files["war3map.w3e"])
		if err != nil {
			t.Fatal(err)
		}
		for n := 0; n < 289; n++ {
			x, y := n%17, n/17
			point := []byte{128, 31, 0, 32, 0, 7, 2}
			if x >= 4 && x <= 12 && y >= 4 && y <= 12 {
				point[4] = 0x40
			}
			copy(terrain.Points[n*7:], point)
		}
		files["war3map.w3e"] = terrain.Build()
		flags := binary.LittleEndian.Uint32(files["war3map.w3i"][72:])
		binary.LittleEndian.PutUint32(files["war3map.w3i"][72:], flags|1<<11|1<<12)
		row := map[string]string{"height": "0", "cells": "2", "numtex": "1", "texrate": "1", "texoffset": "0", "lighting": "1", "alphamode": "0", "texfile": `water\frame`, "revx": "1", "revy": "0", "mmred": "1", "mmgreen": "2", "mmblue": "3", "mmalpha": "4", "shoreinfog": "1", "impassable": "0", "shoresvar": "1", "shoreocvar": "0", "shoreicvar": "1", "shoredir": "shore", "shoresfile": "bad", "shoreicfile": "good"}
		for _, axis := range []string{"x", "y", "z"} {
			row["min"+axis] = "0"
			row["max"+axis] = "256"
			row["rate"+axis] = "8"
		}
		for _, name := range []string{"smin", "smax", "dmin", "dmax"} {
			for _, c := range []string{"r", "g", "b", "a"} {
				row[name+"_"+c] = "128"
			}
		}
		keys := make([]string, 0, len(row))
		for key := range row {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		var table strings.Builder
		table.WriteString("ID;PWXL;N;E\nC;X1;Y1;K\"waterID\"\nC;X1;Y2;K\"LSha\"\n")
		// SYLK仅将内部双引号加倍，不采用Go字符串反斜线转义。
		quote := func(value string) string { return `"` + strings.ReplaceAll(value, `"`, `""`) + `"` }
		for n, key := range keys {
			fmt.Fprintf(&table, "C;X%d;Y1;K%s\nC;X%d;Y2;K%s\n", n+2, quote(key), n+2, quote(row[key]))
		}
		table.WriteString("E\n")
		files[`terrainart\water.slk`] = []byte(table.String())
		files[`ui\miscdata.txt`] = append(files[`ui\miscdata.txt`], []byte("\n[Water]\nMinDepth=10\nMaxDepth=74\nDeepLevel=42\nWavesDepth=16\n")...)
		files[`water\frame00.tga`] = bytes.Clone(files["pixel.tga"])
		waterTable, parseErr := slk.Parse(files[`terrainart\water.slk`])
		if parseErr != nil || waterTable.Get("LSha", "texfile") != `water\frame` {
			t.Fatal("冷信用夹具的SYLK水贴图前缀不是单反斜线：", parseErr)
		}
		field, present := waterTable.Cell("LSha", "texfile")
		if !present || field.Kind != slk.CellString || field.MalformedQuote || field.Token != `"water\frame"` || len(files[`water\frame00.tga`]) == 0 {
			t.Fatal("冷信用夹具水贴图字符串或首帧成员前置不合法：", field)
		}
		files["native.tga"] = bytes.Clone(files["pixel.tga"])
		files[`shore\bad\bad0.mdl`] = []byte("text")
		binaryModel, err := mdx.CompileMDL([]byte(r32StandSource))
		if err != nil {
			t.Fatal(err)
		}
		files[`shore\good\good0.mdl`] = binaryModel.Binary
	})
	ctx := context.Background()
	credit, err := owner.newModelColdCredit(ctx)
	if err != nil {
		t.Fatal(err)
	}
	profile, err := sceneimport.ResolveEditorProfile("")
	if err != nil {
		t.Fatal(err)
	}
	prepared, err := sceneimport.PrepareWithProfile(ctx, doc, original.GameDir, profile, nil, credit)
	if err != nil || prepared == nil || prepared.Shore == nil || !prepared.Shore.Complete() || len(prepared.Shore.Families[0].Slots) != 1 || len(prepared.Shore.Families[2].Slots) != 1 || prepared.Shore.Families[0].Slots[0].Reject != sceneimport.ShoreRejectNativeBinary || prepared.Shore.Families[2].Slots[0].State != sceneimport.ShoreSlotReady {
		t.Fatal("真实岸浪producer信用前置失败：", err)
	}
	if err = credit.keep(prepared); err != nil {
		t.Fatal("真实冷收据接纳：", err)
	}
	rows := owner.sceneCold[credit]
	slot := unsafe.SliceData(prepared.Shore.Families[0].Slots)
	found := false
	for _, entry := range rows {
		if entry.identity == slot && entry.bytes == uint64(cap(prepared.Shore.Families[0].Slots))*uint64(unsafe.Sizeof(sceneimport.ShoreSlot{})) {
			found = true
		}
	}
	if !found {
		t.Fatal("真实槽冷叶没有进入sceneCold")
	}
	credit.release()
	if len(owner.sceneCold) != 1 {
		t.Fatal("安装返回过早释放scene冷叶")
	}
	credit.release()
	if len(owner.sceneCold) != 0 {
		t.Fatal("场景关闭后冷叶未释放")
	}
}

func r32AppOwner(t *testing.T, seed uint32) (*ProcessRuntime, *kkwerand.Process) {
	t.Helper()
	p, err := kkwerand.NewProcess(func() (uint32, error) { return seed, nil })
	if err != nil {
		t.Fatal(err)
	}
	o, err := NewProcessRuntime(p)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = o.Close() })
	return o, p
}
func r32RejectedSlot() sceneimport.ShoreSlot {
	return sceneimport.ShoreSlot{Ordinal: 0, State: sceneimport.ShoreSlotNativeRejected, Reject: sceneimport.ShoreRejectBothMissing, Requested: "missing.mdl"}
}
func r32RunShore(t *testing.T, owner *ProcessRuntime, family []sceneimport.ShoreSlot, copies int, abort bool) ([]effectModel, uint64, error) {
	t.Helper()
	tx, err := owner.random.Begin()
	if err != nil {
		t.Fatal(err)
	}
	directory := map[render.LogicalSourceKey]effectPrototype{}
	var proto, model uint64
	plans := make([]plannedShore, copies)
	for n := range plans {
		plans[n] = plannedShore{selection: water.ShoreCellSelection{}, family: family}
	}
	result, err := owner.constructShore(owner.system, directory, &proto, &model, &effectDocument{docID: "r32"}, plans, tx)
	draws := tx.Draws()
	if abort || err != nil {
		tx.Abort()
	} else {
		tx.Commit()
	}
	return result, draws, err
}

func TestR32ShoreSlotsRandomLifecycleAndRecovery(t *testing.T) {
	t.Run("zero_count_no_draw", func(t *testing.T) {
		o, p := r32AppOwner(t, 0)
		prepared := r13EffectPrepared(t, "zero", true, true)
		for n := range prepared.Shore.Families {
			prepared.Shore.Families[n] = sceneimport.ShoreFamily{CountKnown: true, Fact: sceneimport.PreparationFact{State: "complete"}}
		}
		d := &effectDocument{width: prepared.Scene.Terrain.Width, height: prepared.Scene.Terrain.Height, points: prepared.Scene.Terrain.Points, shore: prepared.Shore}
		for n := uint32(0); n < 4; n++ {
			plans, err := d.planChunk(n)
			if err != nil || len(plans) != 0 {
				t.Fatal("零声明族仍构造：", err)
			}
		}
		if got := r8AppPeek(t, p); got != 38 || len(o.prototypes) != 0 {
			t.Fatal("零槽偷抽随机：", got)
		}
	})
	t.Run("one_reject_consumes_range_only", func(t *testing.T) {
		o, p := r32AppOwner(t, 0)
		result, draws, err := r32RunShore(t, o, []sceneimport.ShoreSlot{r32RejectedSlot()}, 1, false)
		if err != nil || len(result) != 0 || draws != 1 || r8AppPeek(t, p) != 7719 || o.system.Cost().PrototypeCount != 0 {
			t.Fatal("拒槽未只消费单次Range：", draws, err)
		}
	})
	t.Run("two_slots_draw_before_qualification", func(t *testing.T) {
		ready := r32ReadyShoreFamily(r32StandAsset(t)).Slots[0]
		ready.Ordinal = 1
		for _, item := range []struct {
			seed       uint32
			wantModels int
			draws      uint64
			next       uint32
		}{{0, 0, 1, 7719}, {1, 1, 2, 6334}} {
			o, p := r32AppOwner(t, item.seed)
			result, draws, err := r32RunShore(t, o, []sceneimport.ShoreSlot{r32RejectedSlot(), ready}, 1, false)
			if err != nil || len(result) != item.wantModels || draws != item.draws || r8AppPeek(t, p) != item.next {
				t.Fatal("声明槽先选择及成功Stand随机顺序不同：", item, draws, err)
			}
		}
	})
	t.Run("ready_fx_shares_prototype_and_stand", func(t *testing.T) {
		o, _ := r32AppOwner(t, 1)
		model, _ := r13EffectAsset(t, false)
		slot := r32ReadyShoreFamily(model).Slots[0]
		result, draws, err := r32RunShore(t, o, []sceneimport.ShoreSlot{slot}, 2, false)
		if err != nil || len(result) != 2 || draws != 10 || o.system.Cost().PrototypeCount != 1 || o.system.Cost().ModelCount != 2 || result[0].key.ModelInstanceID == result[1].key.ModelInstanceID {
			t.Fatal("两实例原型共享或随机消费不符：", draws, err, o.system.Cost())
		}
	})
	t.Run("budget_failure_and_transactions", func(t *testing.T) {
		o, p := r32AppOwner(t, 0)
		tx, err := p.Begin()
		if err != nil {
			t.Fatal(err)
		}
		var proto uint64
		next := uint64(math.MaxUint64)
		slot := r32ReadyShoreFamily(r32StandAsset(t)).Slots[0]
		_, err = o.constructShore(o.system, map[render.LogicalSourceKey]effectPrototype{}, &proto, &next, &effectDocument{docID: "r32"}, []plannedShore{{family: []sceneimport.ShoreSlot{slot}}}, tx)
		draws := tx.Draws()
		tx.Abort()
		if err == nil || draws != 1 || r8AppPeek(t, p) != 38 || o.system.Cost().PrototypeCount != 0 {
			t.Fatal("事务失败仍提交随机或原型：", draws, err)
		}
	})
	t.Run("岸浪WORLD复用随phaseZ与水位更新", func(t *testing.T) {
		ctx := context.Background()
		o, _ := r32AppOwner(t, 1)
		p := r13EffectPrepared(t, "world-reposition", true, true)
		d, err := o.installEffects(ctx, p, nil, nil)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			if err := o.retireEffects(ctx, d); err != nil {
				t.Error("岸浪owner退休失败：", err)
			}
		})
		clock, view := r13EffectClock(t, p), r13EffectView(t)
		now := time.Unix(116, 0)
		var serial uint64
		sawRotation := false
		publish := func(phaseZ float32, elapsed time.Duration) render.ModelFrameInput {
			t.Helper()
			// 沿R13受信水时钟的冻结Offset输入；和既有呈现ack一样，下一次须真正走pose。
			if d.lastBundle != nil {
				d.lastBundle.pending = false
			}
			clock.water.states[0].Offset[2] = phaseZ
			frame, status, err := o.publishEffects(ctx, d, clock, view, now.Add(elapsed))
			if err != nil || frame.SampleSerial <= serial {
				t.Fatal("岸浪真实pose未推进：", err, frame.SampleSerial, serial)
			}
			serial = frame.SampleSerial
			worlds := map[uint64][16]float32{}
			for _, models := range d.chunks {
				for _, model := range models {
					position, err := d.shore.Ground.ShorePose(d.groundView(), model.selection, d.shore.Rules, phaseZ)
					if err != nil {
						t.Fatal(err)
					}
					// 旧完整数学入口独立作参考，不从新helper或got构造expected。
					want, err := mdx.ShoreModelWorld(position, model.selection.Rotation)
					if err != nil {
						t.Fatal(err)
					}
					for n := range want {
						if math.Float32bits(model.world[n]) != math.Float32bits(want[n]) {
							t.Fatalf("岸浪WORLD第%d字偏离旧数学：%08x/%08x", n, math.Float32bits(model.world[n]), math.Float32bits(want[n]))
						}
					}
					sawRotation = sawRotation || model.selection.Rotation != 0
					worlds[model.key.ModelInstanceID] = war3ModelWorld(want)
				}
			}
			if len(worlds) == 0 || status.ShoreInstances != uint64(len(worlds)) || len(frame.DerivedModels) != len(worlds) {
				t.Fatal("岸浪可信实例或绘制目录不完整：", len(worlds), status.ShoreInstances, len(frame.DerivedModels))
			}
			for _, model := range frame.DerivedModels {
				want, exists := worlds[model.ModelInstanceID]
				if !exists || model.Generation != 1 {
					t.Fatal("岸浪实例来源或代次漂移")
				}
				for n := range want {
					if math.Float32bits(model.World[n]) != math.Float32bits(want[n]) {
						t.Fatalf("派生WORLD第%d字未沿原换轴：%08x/%08x", n, math.Float32bits(model.World[n]), math.Float32bits(want[n]))
					}
				}
			}
			return frame
		}
		old := publish(0, 0)
		oldModels := append([]render.DerivedModelFrame(nil), old.DerivedModels...)
		oldDigest := old.PRE2.Info().Digest
		publish(7.25, 16*time.Millisecond)
		publish(7.25, 32*time.Millisecond)
		clock.paused = true
		publish(7.25, 48*time.Millisecond)
		clock.paused = false
		publish(-3.5, 64*time.Millisecond)
		if !sawRotation {
			t.Fatal("岸浪夹具未到非零旋转分支")
		}
		change := render.ChangeSet{DocID: d.docID, BaseRevision: d.revision, Revision: d.revision + 1, Dirty: []render.DirtyChunk{{X: 0, Y: 0, Mask: render.DirtyShoreline}, {X: 1, Y: 0, Mask: render.DirtyShoreline}, {X: 0, Y: 1, Mask: render.DirtyShoreline}, {X: 1, Y: 1, Mask: render.DirtyShoreline}}}
		for index, point := range d.points {
			if point[4]&0x40 != 0 {
				after := point
				binary.LittleEndian.PutUint16(after[2:4], binary.LittleEndian.Uint16(point[2:4])+4)
				change.Terrain = append(change.Terrain, render.TerrainPointChange{Index: uint32(index), Before: point, After: after})
			}
		}
		if err := o.maintainEffects(ctx, d, change); err != nil {
			t.Fatal("水位作者维护失败：", err)
		}
		publish(-3.5, 80*time.Millisecond)
		beforeSystem, beforePose := o.system, o.poseSerial
		beforeModels := make(map[uint64][16]float32)
		for _, models := range d.chunks {
			for _, model := range models {
				beforeModels[model.key.ModelInstanceID] = model.world
			}
		}
		// 非有限phase仍须在原ShorePose门拒绝，不能靠旧basis跳过输入校验。
		d.lastBundle.pending = false
		clock.water.states[0].Offset[2] = float32(math.NaN())
		if _, _, err := o.publishEffects(ctx, d, clock, view, now.Add(96*time.Millisecond)); err == nil || o.system != beforeSystem || o.poseSerial != beforePose {
			t.Fatal("非法phase未拒或失败接纳了候选：", err)
		}
		for _, models := range d.chunks {
			for _, model := range models {
				if model.world != beforeModels[model.key.ModelInstanceID] {
					t.Fatal("失败覆盖原岸浪WORLD")
				}
			}
		}
		publish(-3.5, 112*time.Millisecond)
		if old.PRE2.Info().Digest != oldDigest || !reflect.DeepEqual(old.DerivedModels, oldModels) {
			t.Fatal("新pose或失败污染旧冻结包")
		}
	})
	t.Run("dirty_shore_history_and_old_bundle", func(t *testing.T) {
		ctx := context.Background()
		o, _ := r32AppOwner(t, 1)
		p := r13EffectPrepared(t, "history", true, true)
		d, err := o.installEffects(ctx, p, nil, nil)
		if err != nil {
			t.Fatal(err)
		}
		clock, view := r13EffectClock(t, p), r13EffectView(t)
		now := time.Unix(200, 0)
		old, status, err := o.publishEffects(ctx, d, clock, view, now)
		if err != nil || status.ShoreInstances == 0 {
			t.Fatal("原岸浪缺帧：", err)
		}
		oldCount := len(old.DerivedModels)
		before := d.revision
		change := render.ChangeSet{DocID: "history", BaseRevision: before, Revision: before + 1, Dirty: []render.DirtyChunk{{X: 0, Y: 0, Mask: render.DirtyShoreline}, {X: 1, Y: 0, Mask: render.DirtyShoreline}, {X: 0, Y: 1, Mask: render.DirtyShoreline}, {X: 1, Y: 1, Mask: render.DirtyShoreline}}}
		if err = o.maintainEffects(ctx, d, change); err != nil {
			t.Fatal(err)
		}
		fresh, next, err := o.publishEffects(ctx, d, clock, view, now.Add(time.Millisecond))
		if err != nil || next.ShoreInstances != status.ShoreInstances || len(old.DerivedModels) != oldCount || len(fresh.DerivedModels) != oldCount {
			t.Fatal("岸格维护改旧bundle或丢实例：", err)
		}
		for n, point := range d.points {
			if point[4]&0x40 != 0 {
				after := point
				binary.LittleEndian.PutUint16(after[:], uint16((2048+64)*4))
				change.Terrain = append(change.Terrain, render.TerrainPointChange{Index: uint32(n), Before: point, After: after})
			}
		}
		change.BaseRevision = d.revision
		change.Revision = d.revision + 1
		if err = o.maintainEffects(ctx, d, change); err != nil {
			t.Fatal(err)
		}
		_, dry, err := o.publishEffects(ctx, d, clock, view, now.Add(2*time.Millisecond))
		if err != nil || dry.ShoreInstances != 0 || len(old.DerivedModels) != oldCount {
			t.Fatal("作者已提交后的重建或旧帧失真：", err)
		}
	})
	t.Run("same_doc_recovery_and_catalog_guards", func(t *testing.T) {
		ctx := context.Background()
		o, pRandom := r32AppOwner(t, 1)
		p := r13EffectPrepared(t, "recover", true, true)
		d, err := o.installEffects(ctx, p, nil, nil)
		if err != nil {
			t.Fatal(err)
		}
		next := r8AppPeek(t, pRandom)
		fresh, err := o.installEffects(ctx, p, d, nil)
		if err != nil || fresh != d || r8AppPeek(t, pRandom) != next {
			t.Fatal("同Doc恢复重建/重抽：", err)
		}
		changed := *p
		changedShore := *p.Shore
		changedShore.Key[0] ^= 1
		changed.Shore = &changedShore
		if _, err = o.installEffects(ctx, &changed, d, nil); err == nil || r8AppPeek(t, pRandom) != next || d.shore != p.Shore {
			t.Fatal("异目录暖恢复未拒或污染当前：", err)
		}
		r32InstallColdCreditFixture(t, o)
	})
}
