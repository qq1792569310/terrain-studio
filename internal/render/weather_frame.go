package render

import (
	"fmt"
	"math"

	"kaijuengine.com/matrix"
	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/war3/weather"
)

type weatherDraw struct {
	ref           weather.EmitterRef
	image         rendering.SceneResourceRef
	flags, filter uint32
	vertices      []rendering.Vertex
	indices       []uint32
	hash          AssetKey
}
type weatherFrame struct {
	projection [16]float32
	draws      []*weatherDraw
	stats      WeatherFrameStats
	hash       AssetKey
}

// 输入已经拥有真正的VIEW四角；此处只复制成当前packet的顶点和索引。
func (r *Renderer) prepareWeatherFrame(snapshot *weather.RenderSnapshot, frame *classicFrame) error {
	if snapshot == nil {
		return nil
	}
	info := snapshot.Info()
	stamp := info.Stamp
	if stamp.DocID != r.scene.docID || stamp.Revision != frame.author || stamp.TerrainOrder != frame.terrain.order || stamp.SimulationRevision != frame.simulation || stamp.SampleSerial != frame.sample {
		return fmt.Errorf("%w：天气快照与同帧作者/地形/模拟身份不同", ErrConflict)
	}
	view := [12]float32(pre2View(r.view.View))
	geometry, err := weather.BuildGeometry(snapshot, weather.GeometryInput{ViewRevision: r.view.Revision, ViewEpoch: frame.viewEpoch, CameraRevision: r.view.Revision, WorldToNativeView: view})
	if err != nil {
		return err
	}
	out := &weatherFrame{projection: r.view.Projection}
	out.stats.SampleSerial = frame.sample
	w := newSnapshotDigest("v3/weather-completed-packet/v1\x00")
	w.bytes([]byte(stamp.DocID))
	w.u64(stamp.Revision)
	w.u64(stamp.TerrainOrder)
	w.u64(stamp.Generation)
	w.u64(stamp.SimulationRevision)
	w.u64(stamp.SampleSerial)
	w.u64(stamp.InputOrder)
	w.flag(info.ManagerGate)
	w.u64(frame.camera)
	w.u64(frame.viewEpoch)
	w.u64(uint64(snapshot.PresentedCount()))
	for i := 0; i < snapshot.PresentedCount(); i++ {
		w.u32(uint32(snapshot.Presented(i)))
	}
	for _, value := range view {
		w.f32(value)
	}
	for _, value := range out.projection {
		w.f32(value)
	}
	w.bytes(frame.uniform)
	for i := 0; i < snapshot.EmitterCount(); i++ {
		emitter := snapshot.Emitter(i)
		ref := emitter.Ref()
		profile := emitter.Profile().Info()
		binding := r.scene.weather.profiles[ref.ProfileID]
		if binding == nil || profile.ProfileID != ref.ProfileID || binding.binding.Profile.Info().ProfileID != profile.ProfileID {
			return fmt.Errorf("%w：天气profile与当前资源目录不同", ErrConflict)
		}
		out.stats.Emitters++
		out.stats.LiveParticles += uint64(emitter.LiveCount())
		if profile.Head {
			out.stats.Heads += uint64(emitter.LiveCount())
		}
		if profile.Tail {
			out.stats.Tails += uint64(emitter.LiveCount())
		}
		w.u32(uint32(ref.Grid))
		w.u64(uint64(ref.Emitter))
		w.u64(ref.ProfileID)
		w.bytes(profile.EffectID[:])
		w.u32(emitter.Flags())
		w.u32(profile.MaterialConfig)
		w.u32(profile.FilterMode)
		w.u32(profile.SamplerFlags)
		w.flag(profile.UseFog)
		w.bytes(binding.binding.Source[:])
		w.bytes(binding.imageKey[:])
		w.u32(binding.binding.SourceMip)
		for _, value := range emitter.Transform() {
			w.f32(value)
		}
		w.u64(uint64(emitter.LiveCount()))
		for j := 0; j < emitter.LiveCount(); j++ {
			live := emitter.Live(j)
			w.u32(live.Slot)
			for _, value := range live.Particle.Position {
				w.f32(value)
			}
			w.u32(live.Particle.Phase)
			for _, value := range live.Particle.Velocity {
				w.f32(value)
			}
			w.f32(live.Particle.Age)
		}
	}
	// 一个原run只沿连续区间拆分；不改变格、发射器或粒子顺序。
	const maxQuads = uint64(math.MaxUint32 / 6)
	for _, run := range geometry.Runs {
		binding := r.scene.weather.profiles[run.Ref.ProfileID]
		if binding == nil || run.FirstQuad > uint64(len(geometry.Quads)) || run.QuadCount > uint64(len(geometry.Quads))-run.FirstQuad {
			return fmt.Errorf("%w：天气run与真实资源/quad不同", ErrConflict)
		}
		profile := binding.binding.Profile.Info()
		flags := uint32(30) &^ profile.MaterialConfig
		for first, remaining := run.FirstQuad, run.QuadCount; remaining != 0; {
			n := min(remaining, maxQuads)
			draw := &weatherDraw{ref: run.Ref, image: binding.image, flags: flags, filter: profile.FilterMode, vertices: make([]rendering.Vertex, 0, int(n*4)), indices: make([]uint32, 0, int(n*6))}
			for _, quad := range geometry.Quads[int(first):int(first+n)] {
				base := uint32(len(draw.vertices))
				for _, vertex := range quad.Vertices {
					packed := vertex.PackedARGB
					unit := math.Float32frombits(0x3b808081)
					color := matrix.Color{float32((packed>>16)&255) * unit, float32((packed>>8)&255) * unit, float32(packed&255) * unit, float32(packed>>24) * unit}
					draw.vertices = append(draw.vertices, rendering.Vertex{Position: matrix.Vec3(vertex.Position), Normal: matrix.Vec3(vertex.Normal), UV0: matrix.Vec2(vertex.UV), Color: color})
				}
				for _, index := range [6]uint32{0, 1, 2, 3, 2, 1} {
					draw.indices = append(draw.indices, base+index)
				}
			}
			digest := newSnapshotDigest("v3/weather-draw/v1\x00")
			digest.u32(uint32(run.Ref.Grid))
			digest.u64(uint64(run.Ref.Emitter))
			digest.u64(run.Ref.ProfileID)
			digest.bytes(binding.imageKey[:])
			digest.bytes(binding.binding.Source[:])
			digest.u32(flags)
			digest.u32(profile.FilterMode)
			for _, vertex := range draw.vertices {
				for _, value := range vertex.Position {
					digest.f32(value)
				}
				for _, value := range vertex.Normal {
					digest.f32(value)
				}
				for _, value := range vertex.UV0 {
					digest.f32(value)
				}
				for _, value := range vertex.Color {
					digest.f32(value)
				}
			}
			for _, index := range draw.indices {
				digest.u32(index)
			}
			draw.hash = digest.finish()
			w.bytes(draw.hash[:])
			out.stats.Vertices += uint64(len(draw.vertices))
			out.stats.Indices += uint64(len(draw.indices))
			out.draws = append(out.draws, draw)
			first += n
			remaining -= n
		}
	}
	out.hash = w.finish()
	frame.weather = out
	return nil
}
