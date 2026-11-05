package app

import (
	"context"
	"errors"
	"math"

	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/sceneimport"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/mdx"
	"terrainstudiokaijuv3/internal/war3/weather"
)

type weatherDocument struct {
	system       *weather.System
	catalog      *sceneimport.PreparedWeather
	quality      uint32
	generation   uint64
	useOwnerStep bool
	host         weather.HostInput
	// R85d：地图天气预览建立的区域句柄；mapSaved非nil即预览打开，记打开前宿主输入。
	mapHandles []weather.RegionHandle
	mapSaved   *mapWeatherSaved
	mapEntries []sceneimport.MapWeather
}

type weatherHeightView struct {
	surface *cliff.State
	width   uint32
}

func (v weatherHeightView) HeightAt(u, vv uint32) (float32, error) {
	if v.surface == nil {
		return 0, errors.New("天气缺少同版视觉高度")
	}
	p, e := v.surface.Point(cliff.PointID(u + vv*v.width))
	return p.Position[2], e
}

func makeWeatherScope(d *effectDocument, generation uint64) (weather.Scope, error) {
	if d == nil || d.native == nil || d.schedule == nil || d.width < 2 || d.height < 2 {
		return weather.Scope{}, errors.New("天气需要已接纳Native视觉地形")
	}
	a, e := d.native.PackedXY(0)
	if e != nil {
		return weather.Scope{}, e
	}
	b, e := d.native.PackedXY(d.width*d.height - 1)
	if e != nil {
		return weather.Scope{}, e
	}
	return weather.Scope{Stamp: weather.Stamp{DocID: d.docID, Revision: d.revision, TerrainOrder: d.terrainOrder, Generation: generation}, Bounds: weather.RectNative{a[1], a[0], b[1], b[0]}, NativeOrigin: [2]float32{a[1], a[0]}, MaxU: d.width - 1, MaxV: d.height - 1, Heights: weatherHeightView{d.schedule, d.width}}, nil
}

func weatherStamp(d *effectDocument, simulation, sample, generation, order uint64) weather.Stamp {
	return weather.Stamp{DocID: d.docID, Revision: d.revision, TerrainOrder: d.terrainOrder, Generation: generation, SimulationRevision: simulation, SampleSerial: sample, InputOrder: order}
}

func weatherSummary(d *effectDocument) WeatherSnapshot {
	if d == nil || d.weather == nil {
		return WeatherSnapshot{}
	}
	w := d.weather
	i := w.system.Info()
	return WeatherSnapshot{MapWeatherShown: w.mapSaved != nil, Initialized: true, ManagerCreated: i.ManagerCreated, ManagerGate: i.ManagerGate, UseOwnerStep: w.useOwnerStep, EmissionQuality: i.EmissionQuality, Bounds: [4]float32(i.Bounds), GridCount: i.GridCount, GridQ0Count: i.GridQ0Count, GridQ1Count: i.GridQ1Count, RegionCount: i.RegionCount, EmitterCount: i.EmitterCount, AliveCount: i.AliveCount, InputOrder: i.Stamp.InputOrder, SampleSerial: i.Stamp.SampleSerial}
}

func (r *ProcessRuntime) describeWeather(ctx context.Context, d *effectDocument, p *sceneimport.Prepared, control *WeatherControl, generation uint64) ([]weather.CreationNeed, *weatherDocument, error) {
	var needs []weather.CreationNeed
	var initial *weatherDocument
	err := r.run(ctx, func() error {
		if d == nil {
			return errors.New("天气Doc逻辑owner未安装")
		}
		w := d.weather
		if w == nil {
			if control.Initial == nil {
				return errors.New("天气首次运行需要显式Initial")
			}
			scope, e := makeWeatherScope(d, generation)
			if e != nil {
				return e
			}
			system, e := weather.New(scope, control.Initial.EmptyPoolSeed)
			if e != nil {
				return e
			}
			initial = &weatherDocument{system: system, catalog: p.Weather, quality: control.Initial.TextureRelativeQuality, generation: generation, host: weather.HostInput{EmissionQuality: 1}}
			w = initial
		} else if control.Initial != nil {
			return errors.New("已初始化天气不能重新指定Initial")
		}
		if control.Add != nil {
			var id weather.EffectID
			copy(id[:], control.Add.EffectID)
			var e error
			needs, e = w.system.DescribeAdd(weather.RectNative(control.Add.RectNative), id)
			return e
		}
		return nil
	})
	return needs, initial, err
}

// 自动输入只用本轮已有hostWall秒差，模型pause/speed不改变天气输入值。
func (r *ProcessRuntime) weatherHostRound(ctx context.Context, d *effectDocument, stamp mdx.PRE2ClockStamp, active bool) (WeatherSnapshot, error) {
	var out WeatherSnapshot
	err := r.run(ctx, func() error {
		if d == nil || d.weather == nil {
			return nil
		}
		w := d.weather
		if active && w.useOwnerStep && r.weatherDeltaPresent {
			host := w.host
			seconds := r.weatherDelta
			host.Step = &seconds
			if _, e := w.system.Host(weatherStamp(d, stamp.SimulationRevision, stamp.SampleSerial+1, w.generation, r.serving+1), host); e != nil {
				return e
			}
		}
		out = weatherSummary(d)
		return nil
	})
	return out, err
}

func freezeWeather(d *effectDocument, stamp mdx.PRE2ClockStamp) *weather.RenderSnapshot {
	if d == nil || d.weather == nil {
		return nil
	}
	w := d.weather
	return w.system.Freeze(weatherStamp(d, stamp.SimulationRevision, stamp.SampleSerial, w.generation, w.system.Info().Stamp.InputOrder))
}

func weatherBundleCurrent(d *effectDocument, input render.ModelFrameInput) bool {
	if d.weather == nil {
		return input.Weather == nil
	}
	return input.Weather != nil && input.Weather.Info().Stamp.InputOrder == d.weather.system.Info().Stamp.InputOrder
}

func rebaseWeather(d *effectDocument, change render.ChangeSet) error {
	if d.weather == nil || change.TerrainPlan == nil {
		return nil
	}
	after := change.TerrainPlan.AfterSurface()
	before := d.schedule
	if before == nil || after == nil {
		return errors.New("天气重基缺视觉前后根")
	}
	seen := map[cliff.PointID]bool{}
	ids := []uint32{}
	for _, cell := range change.TerrainPlan.SurfacePatch().ChangedSurfaceCells {
		x, y := uint32(cell)%(d.width-1), uint32(cell)/(d.width-1)
		base := cliff.PointID(y*d.width + x)
		for _, id := range [4]cliff.PointID{base, base + 1, base + cliff.PointID(d.width), base + cliff.PointID(d.width) + 1} {
			if seen[id] {
				continue
			}
			seen[id] = true
			a, e := before.Point(id)
			if e != nil {
				return e
			}
			b, e := after.Point(id)
			if e != nil {
				return e
			}
			if math.Float32bits(a.Position[2]) != math.Float32bits(b.Position[2]) {
				ids = append(ids, uint32(id))
			}
		}
	}
	i := d.weather.system.Info()
	stamp := i.Stamp
	stamp.Revision = change.Revision
	stamp.TerrainOrder = change.TerrainPlan.Info().AfterOrder
	_, e := d.weather.system.RebaseTerrain(stamp, weatherHeightView{after, d.width}, ids)
	return e
}

func (c *Controller) stageWeatherRecovery(r *render.Renderer, d *effectDocument, p *sceneimport.Prepared, sameDoc bool, generation uint64, refresh ...*mapWeatherWork) (*weatherDocument, func(), func(), error) {
	if !sameDoc || d == nil || d.weather == nil {
		return nil, func() {}, func() {}, nil
	}
	var next *weatherDocument
	var refs []weather.EmitterRef
	var candidate effectDocument
	err := c.runtime.run(c.ctx, func() error {
		candidate = *d
		w := *d.weather
		w.system = d.weather.system.Clone()
		w.catalog = p.Weather
		w.generation = generation
		w.host.Presented = append([]weather.GridID(nil), w.host.Presented...)
		w.host.Step = nil
		next = &w
		candidate.weather = next
		refs = w.system.EmitterRefs()
		return nil
	})
	if err != nil {
		return nil, nil, nil, err
	}
	if len(refresh) != 0 && refresh[0] != nil && refresh[0].refresh {
		stamp := next.system.Info().Stamp
		stamp.Revision, stamp.TerrainOrder, stamp.Generation = candidate.revision, candidate.terrainOrder, generation
		_, _, err = c.runtime.applyMapWeather(c.ctx, &candidate, refresh[0], stamp, func([]weather.EmitterRef, []weather.EmitterRef) {})
		if err != nil {
			next.system.Close()
			return nil, nil, nil, err
		}
		next = candidate.weather
		refs = next.system.EmitterRefs()
	}
	p.Weather = next.catalog
	commit, abort, err := r.PrepareWeatherBindings(next.catalog.Bindings())
	if err != nil {
		next.system.Close()
		return nil, nil, nil, err
	}
	return next, func() { commit(refs, nil) }, func() { abort(); next.system.Close() }, nil
}

// 接纳正文只局部修改当前owner；commit在相同调用线程中作无失败资源交换。
func (r *ProcessRuntime) acceptWeatherInput(ctx context.Context, w *weatherWork, stamp weather.Stamp, commit func([]weather.EmitterRef, []weather.EmitterRef)) (weather.CallResult, bool, WeatherSnapshot, error) {
	var result weather.CallResult
	var stepped bool
	var summary WeatherSnapshot
	d := w.document
	err := r.run(ctx, func() error {
		control := w.item.command.Weather
		current := d.weather
		if current == nil {
			current = w.initial
			if current != nil && current.system.Info().Stamp.TerrainOrder != d.terrainOrder {
				// 预审空scope未接纳、未抽随机；在途M后按当前视觉根和原seed重建。
				scope, e := makeWeatherScope(d, stamp.Generation)
				if e != nil {
					return e
				}
				system, e := weather.New(scope, control.Initial.EmptyPoolSeed)
				if e != nil {
					return e
				}
				current.system.Close()
				current.system = system
			}
		}
		if current == nil {
			return errors.New("天气初始owner缺失")
		}
		stamp.InputOrder = r.serving + 1
		if control.Host != nil {
			h := control.Host
			host := weather.HostInput{ManagerGate: h.ManagerGate, EmissionQuality: h.EmissionQuality, Step: h.Step}
			for _, id := range h.PresentedGridIDs {
				host.Presented = append(host.Presented, weather.GridID(id))
			}
			got, e := current.system.Host(stamp, host)
			if e != nil {
				return e
			}
			result.Changed, stepped = got.Changed, got.Stepped
			current.host = host
			current.host.Step = nil
			current.useOwnerStep = h.UseOwnerStep
		} else {
			call := weather.NativeCall{}
			var bindings []weather.CreationBinding
			if control.Add != nil {
				a := control.Add
				call.Kind, call.Rect = weather.Add, weather.RectNative(a.RectNative)
				copy(call.Effect[:], a.EffectID)
				needs, e := current.system.DescribeAdd(call.Rect, call.Effect)
				if e != nil {
					return e
				}
				if len(needs) != len(w.needs) || len(needs) != len(a.NewEmitterSeeds) {
					return errors.New("天气实际创建需求或seed数已改变")
				}
				for n, need := range needs {
					if need != w.needs[n] {
						return errors.New("天气创建顺序已改变")
					}
					bindings = append(bindings, weather.CreationBinding{Need: need, Profile: w.addition.Catalog.Profile(need.Effect), PrivateSeed: a.NewEmitterSeeds[n]})
				}
			} else if control.Enable != nil {
				call.Kind, call.Handle, call.Enabled = weather.Enable, weather.RegionHandle(control.Enable.Handle), control.Enable.Enabled
			} else {
				call.Kind, call.Handle = weather.Remove, weather.RegionHandle(control.Remove.Handle)
			}
			var e error
			result, e = current.system.ApplyCall(stamp, call, bindings)
			if e != nil {
				return e
			}
		}
		commit(result.Created, result.Retired)
		current.catalog = w.addition.Catalog.Retain(current.system.EmitterRefs())
		d.weather = current
		w.taken = true
		summary = weatherSummary(d)
		return nil
	})
	return result, stepped, summary, err
}
