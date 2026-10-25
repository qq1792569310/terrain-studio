package app

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"time"
	"unsafe"

	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/mdx"
	"terrainstudiokaijuv3/internal/war3/water"
)

const effectMetadataLimit uint64 = 64 << 20
const effectFrozenLimit uint64 = 64 << 20
const maxShoreMaintenance = 256

// 只记录成功逻辑维护的真实调用输入；不含种子、随机值或可写控制。
type ShoreMaintenanceEvent struct {
	Order         uint64
	ActionOrdinal uint32
	Kind          cliff.ScheduleActionKind
	Chunk         uint32
	Created       bool
	Cells         uint32
}

type EffectSnapshot struct {
	Present                                               bool
	SystemDigest                                          [32]byte
	Revision, TerrainOrder, StepSerial, PosePublishSerial uint64
	ModelCount, ShoreInstances                            uint64
	DrawnShoreInstances                                   uint64
	ShoreFamilyCounts                                     [3]uint64
	ShoreMaskHash, ShoreInstanceHash                      [32]byte
	Runtime                                               mdx.PRE2Cost
	MetadataBytes, FrozenBytes                            uint64
	ColdRetainedBytes                                     uint64
	ShoreMaintenance                                      []ShoreMaintenanceEvent
	ShoreMaintenanceTruncated                             bool
}

// 上界只读小型计数，不枚举粒子getter或为预算先复制整个运行目录。
func effectFrozenQuote(cost mdx.PRE2Cost) (uint64, error) {
	return terrainMemoryBytes(terrainMemoryPart{1, 4096}, terrainMemoryPart{cost.EmitterCount, 256}, terrainMemoryPart{cost.LiveParticles, 40})
}

func (d *effectDocument) metadataBytes() (uint64, error) {
	if d == nil {
		return 0, nil
	}
	parts := []terrainMemoryPart{{1, uint64(unsafe.Sizeof(*d)) + 4096}, {uint64(cap(d.points)), 7}, {uint64(len(d.assets)), uint64(unsafe.Sizeof(render.ModelAsset{})) + 128}, {uint64(len(d.objects)), uint64(unsafe.Sizeof(effectModel{})) + 128}, {uint64(len(d.bindings)), uint64(unsafe.Sizeof(effectBinding{})) + 96}, {uint64(len(d.chunks)), 128}}
	parts = append(parts, terrainMemoryPart{uint64(cap(d.shoreMaintenance)), uint64(unsafe.Sizeof(ShoreMaintenanceEvent{}))})
	for _, m := range d.objects {
		parts = append(parts, terrainMemoryPart{uint64(cap(m.deltas)), uint64(unsafe.Sizeof(mdx.PRE2EmitterDelta{}))})
	}
	for _, models := range d.chunks {
		parts = append(parts, terrainMemoryPart{uint64(cap(models)), uint64(unsafe.Sizeof(effectModel{}))})
		for _, m := range models {
			parts = append(parts, terrainMemoryPart{uint64(cap(m.deltas)), uint64(unsafe.Sizeof(mdx.PRE2EmitterDelta{}))})
		}
	}
	return terrainMemoryBytes(parts...)
}

func (r *ProcessRuntime) metadataQuote(replacement *effectDocument, extra uint64) (uint64, error) {
	total := extra
	for id, d := range r.documents {
		if replacement != nil && id == replacement.docID {
			continue
		}
		n, err := d.metadataBytes()
		if err != nil {
			return 0, err
		}
		if total > effectMetadataLimit || n > effectMetadataLimit-total {
			return 0, mdx.ErrPRE2Budget
		}
		total += n
	}
	if replacement != nil {
		n, err := replacement.metadataBytes()
		if err != nil || n > effectMetadataLimit || total > effectMetadataLimit-n {
			return 0, mdx.ErrPRE2Budget
		}
		total += n
	}
	if total > effectMetadataLimit {
		return 0, mdx.ErrPRE2Budget
	}
	return total, nil
}

// 只在完整事件成功后发布；renderer重试只借这个不可变输入，不重进系统。
func (r *ProcessRuntime) publishEffects(ctx context.Context, d *effectDocument, clock *playbackClock, view render.ViewState, now time.Time) (render.ModelFrameInput, EffectSnapshot, error) {
	var input render.ModelFrameInput
	var status EffectSnapshot
	if d == nil || clock == nil {
		return input, status, errors.New("逻辑效果/模型时钟未完整安装")
	}
	err := r.run(ctx, func() error {
		if d.docID != clock.docID || view.Revision == 0 {
			return errors.New("效果发布Doc/相机身份无效")
		}
		if r.poseSerial == math.MaxUint64 || clock.lastSerial == math.MaxUint64 {
			return errors.New("效果发布序号已用尽")
		}
		owned, err := d.metadataBytes()
		if err != nil {
			return err
		}
		metadata, err := r.metadataQuote(d, owned)
		if err != nil {
			return err
		}
		cold, err := r.coldQuote(nil)
		if err != nil {
			return err
		}
		stamp := mdx.PRE2ClockStamp{DocID: d.docID, Revision: d.revision, TerrainOrder: d.terrainOrder, SimulationRevision: clock.revision, SampleSerial: clock.lastSerial + 1, StepSerial: r.stepSerial, PosePublishSerial: r.poseSerial + 1, CameraRevision: view.Revision}
		candidate, err := r.system.BeginStep(stamp)
		if err != nil {
			return err
		}
		objects := cloneEffectObjects(d.objects)
		chunks := make(map[uint32][]effectModel, len(d.chunks))
		anchor := d.nativeAnchor
		if anchor.IsZero() {
			anchor = now
		}
		if now.Before(anchor) {
			return errors.New("模型整数毫秒时基倒退")
		}
		absolute := uint32(now.Sub(anchor) / time.Millisecond)
		frozen := clock.paused || clock.suspended || d.poseSuspended
		waterIncrement := int32(0)
		phaseZ := float32(0)
		if clock.water != nil && len(clock.water.states) != 0 {
			phaseZ = clock.water.states[0].Offset[2]
			// 原5F13E0：传入f32秒×1000留扩展后_ftol，不直接复用整数delta。
			value := float64(water.SecondsFromMilliseconds(clock.water.lastDeltaMS)) * 1000
			if value < math.MinInt32 || value > math.MaxInt32 {
				return errors.New("岸浪控制器增量超原int32域")
			}
			waterIncrement = int32(math.Trunc(value))
		}
		derived := make([]render.DerivedModelFrame, 0)
		// 岸浪在普通对象pose之前发布；每chunk保原cell提交次序。
		ordinal := uint32(0)
		for _, index := range orderedShoreChunks(d.chunks) {
			if d.schedule != nil && d.schedule.Scheduled() {
				state, e := d.schedule.ScheduleChunk(cliff.ChunkID(index))
				if e != nil {
					return e
				}
				if state.Flags&1 == 0 {
					chunks[index] = d.chunks[index]
					continue
				}
			}
			models := append([]effectModel(nil), d.chunks[index]...)
			for n := range models {
				model := models[n]
				position, err := d.shore.Ground.ShorePose(d.groundView(), model.selection, d.shore.Rules, phaseZ)
				if err != nil {
					return err
				}
				model.world, err = mdx.ShoreModelWorld(position, model.selection.Rotation)
				if err != nil {
					return err
				}
				model.currentMS = int32(uint32(model.currentMS) + uint32(waterIncrement))
				if !frozen {
					model.sequenceElapsed += int64(waterIncrement)
				}
				asset := d.assets[model.asset]
				metadata, _, err := modelPlaybackDefinition(asset)
				if err != nil {
					return err
				}
				modelTime, err := resolveAnchor(playbackAnchor{asset: model.asset, sequence: model.sequence, frame: model.sequenceStart}, metadata, model.sequenceElapsed, uint32(model.sequenceElapsed))
				if err != nil {
					return err
				}
				if err = publishEffectModel(candidate, &model, asset, modelTime, view.NativeCamera, frozen); err != nil {
					return err
				}
				models[n] = model
				visible := true
				if d.schedule != nil && d.schedule.Scheduled() {
					state, e := d.schedule.ScheduleChunk(cliff.ChunkID(index))
					if e != nil {
						return e
					}
					visible = state.CachePresent
				}
				if visible {
					derived = append(derived, render.DerivedModelFrame{ModelInstanceID: model.key.ModelInstanceID, Generation: model.key.Generation, Asset: model.asset.key, SourceKey: model.asset.source, World: war3ModelWorld(model.world), Appearance: render.ModelAppearance{DefinitionRGB: [3]byte{255, 255, 255}, Opacity: 255, EffectiveScale: [3]float32{1, 1, 1}}, Time: modelTime, DrawOrdinal: ordinal})
					ordinal++
				}
			}
			chunks[index] = models
		}
		ids := make(map[render.ObjectID]uint64, len(objects))
		drawModels := make([]render.PRE2ModelIdentity, 0, len(objects)+len(derived))
		times := frozenModelTimes{clock: clock, timeline: clock.timelineMS(), global: clock.globalMS()}
		for _, id := range orderedEffectObjects(objects) {
			model := objects[id]
			model.currentMS = int32(absolute)
			modelTime, err := times.ResolveClassicTime(id, model.asset.key)
			if err != nil {
				return err
			}
			if err = publishEffectModel(candidate, &model, d.assets[model.asset], modelTime, view.NativeCamera, frozen); err != nil {
				return err
			}
			objects[id] = model
			ids[id] = model.key.ModelInstanceID
			drawModels = append(drawModels, render.PRE2ModelIdentity{ModelInstanceID: model.key.ModelInstanceID, Generation: model.key.Generation})
		}
		for _, model := range derived {
			if d.assets[playbackAsset{model.Asset, model.SourceKey}].PRE2 != nil {
				drawModels = append(drawModels, render.PRE2ModelIdentity{ModelInstanceID: model.ModelInstanceID, Generation: model.Generation})
			}
		}
		// 已退休模型不重新Draw；只有原系统引用归零才可解除其可信resolver。
		bindings := make(frozenEffectBindings, len(d.bindings))
		currentModels := map[uint64]bool{}
		for _, model := range objects {
			currentModels[model.key.ModelInstanceID] = true
		}
		for _, models := range chunks {
			for _, model := range models {
				currentModels[model.key.ModelInstanceID] = true
			}
		}
		for id, binding := range d.bindings {
			key := mdx.PRE2ModelKey{DocID: d.docID, ModelInstanceID: id, Generation: binding.generation}
			if currentModels[id] || candidate.ModelReferences(key) > 0 {
				bindings[id] = binding
			}
		}
		quote, err := effectFrozenQuote(candidate.Cost())
		if err != nil {
			return err
		}
		quote, err = terrainMemoryBytes(terrainMemoryPart{1, quote}, terrainMemoryPart{uint64(len(d.shoreMaintenance)), uint64(unsafe.Sizeof(ShoreMaintenanceEvent{}))})
		if err != nil {
			return err
		}
		retained := uint64(0)
		for _, doc := range r.documents {
			if doc.frozenBytes > effectFrozenLimit || retained > effectFrozenLimit-doc.frozenBytes {
				return mdx.ErrPRE2Budget
			}
			retained += doc.frozenBytes
		}
		if quote > effectFrozenLimit || retained > effectFrozenLimit-quote {
			return fmt.Errorf("%w：新旧只读效果快照并存", mdx.ErrPRE2Budget)
		}
		snapshot, err := candidate.Snapshot(mdx.PRE2SnapshotInput{Stamp: stamp})
		if err != nil {
			return err
		}
		info := snapshot.Info()
		r.system = candidate
		r.poseSerial++
		d.objects, d.chunks, d.bindings, d.nativeAnchor = objects, chunks, bindings, anchor
		d.poseSuspended = false
		d.lastSnapshot, d.frozenBytes = snapshot, quote
		clock.lastSerial = stamp.SampleSerial
		input = render.ModelFrameInput{DocID: clock.docID, SimulationRevision: clock.revision, SampleSerial: stamp.SampleSerial, TimelineMS: clock.timelineMS(), GlobalElapsedMS: clock.globalMS(), Times: times, Water: clock.water.input(), PRE2: snapshot, PRE2Bindings: bindings, PRE2ObjectInstances: ids, DerivedModels: derived, PRE2DrawModels: drawModels}
		status = EffectSnapshot{Present: true, SystemDigest: info.Digest, Revision: info.Revision, TerrainOrder: info.TerrainOrder, StepSerial: info.StepSerial, PosePublishSerial: info.PosePublishSerial, ModelCount: uint64(len(objects)), DrawnShoreInstances: uint64(len(derived)), Runtime: candidate.Cost(), MetadataBytes: metadata, FrozenBytes: quote, ColdRetainedBytes: cold}
		status.ShoreInstances, status.ShoreFamilyCounts, status.ShoreMaskHash, status.ShoreInstanceHash = shoreIdentity(chunks)
		status.ShoreMaintenance = append([]ShoreMaintenanceEvent(nil), d.shoreMaintenance...)
		status.ShoreMaintenanceTruncated = d.shoreMaintenanceTruncated
		return nil
	})
	return input, status, err
}

func shoreIdentity(chunks map[uint32][]effectModel) (uint64, [3]uint64, [32]byte, [32]byte) {
	mask, instances := sha256.New(), sha256.New()
	mask.Write([]byte("R13-shore-mask-v1\x00"))
	instances.Write([]byte("R13-shore-instance-v1\x00"))
	var count uint64
	var families [3]uint64
	for _, index := range orderedShoreChunks(chunks) {
		for _, model := range chunks[index] {
			count++
			families[model.selection.Family]++
			for _, h := range []interface{ Write([]byte) (int, error) }{mask, instances} {
				for _, v := range []uint32{index, model.selection.CellX, model.selection.CellY, uint32(model.selection.Mask), uint32(model.selection.Family), math.Float32bits(model.selection.Rotation)} {
					h.Write(binary.LittleEndian.AppendUint32(nil, v))
				}
			}
			instances.Write(binary.LittleEndian.AppendUint64(nil, model.key.ModelInstanceID))
			instances.Write(binary.LittleEndian.AppendUint64(nil, model.key.Generation))
			instances.Write(model.asset.key[:])
			instances.Write(model.asset.source[:])
			instances.Write(binary.LittleEndian.AppendUint32(nil, uint32(model.sequence)))
		}
	}
	var a, b [32]byte
	copy(a[:], mask.Sum(nil))
	copy(b[:], instances.Sum(nil))
	return count, families, a, b
}

func publishEffectModel(system *mdx.PRE2System, model *effectModel, asset render.ModelAsset, modelTime mdx.ClassicTime, camera mdx.ClassicCamera, paused bool) error {
	if asset.PRE2 == nil {
		return nil
	}
	delta := mdx.PRE2PublishDelta(model.currentMS, model.previousMS, model.first, paused)
	model.previousMS, model.first = model.currentMS, false
	// NativeAnimationHandleRetained包含静态PRE2，不用SEQS有无省掉可信FX尾写。
	// 本版没有外部sequence终止回调；若以后接回调，应保原中止时不覆盖缓存的分支。
	deltas := append([]mdx.PRE2EmitterDelta(nil), model.deltas...)
	for n := range deltas {
		deltas[n].Seconds = delta
	}
	model.deltas = deltas
	return system.PublishParams(model.key, mdx.PRE2PublishInput{Time: modelTime, ModelWorld: model.world, Camera: camera, Deltas: deltas})
}
