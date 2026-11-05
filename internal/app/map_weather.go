package app

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/sceneimport"
	"terrainstudiokaijuv3/internal/war3/weather"
)

// mapWeatherWork是terrain.view ShowMapWeather的预备：打开时先在worker上备好天气纹理资源。
// 地图天气复用显式weather同一运行态（Add→Enable→Host），不另写粒子。
type mapWeatherWork struct {
	show     bool
	refresh  bool
	prepared *sceneimport.Prepared
	addition *sceneimport.PreparedWeatherAddition
}

// 区域作者提交后，唯一worker捕获同版目录；后续作者命令等待本次owner接纳。
func (c *Controller) prepareRegionWeather(item work, doc *editdoc.Document, revision uint64) (*mapWeatherWork, error) {
	regions, err := doc.ReadRegionTable(item.command.DocID, revision)
	if err != nil {
		return nil, err
	}
	c.mu.RLock()
	if c.prepared == nil {
		c.mu.RUnlock()
		return nil, errors.New("区域天气所需准备目录未安装")
	}
	next := *c.prepared
	next.MapWeather = sceneimport.MapWeatherForRegions(next.MapWeather, regions)
	next.Scene.Revision = revision
	c.mu.RUnlock()
	return c.prepareMapWeatherRefresh(item, doc, &next)
}

func (c *Controller) prepareMapWeatherRefresh(item work, doc *editdoc.Document, prepared *sceneimport.Prepared) (*mapWeatherWork, error) {
	c.mu.RLock()
	d := c.fx
	c.mu.RUnlock()
	w := &mapWeatherWork{prepared: prepared}
	quality := uint32(0)
	if err := c.runtime.run(item.ctx, func() error {
		if d != nil && d.weather != nil {
			w.show = d.weather.mapSaved != nil
			w.refresh = w.show && !slices.Equal(prepared.MapWeather, d.weather.mapEntries)
			quality = d.weather.quality
			prepared.Weather = d.weather.catalog
		}
		return nil
	}); err != nil {
		return nil, err
	}
	if !w.refresh {
		return w, nil
	}
	var needs []weather.CreationNeed
	for _, entry := range prepared.MapWeather {
		needs = append(needs, weather.CreationNeed{Effect: weather.EffectID(entry.Effect)})
	}
	var err error
	w.addition, err = sceneimport.PrepareWeatherResources(item.ctx, doc, prepared, needs, quality)
	return w, err
}

// 作者已经提交；沿现weather资源事务接纳直接消费者，失败由完整作者尾恢复。
func (c *Controller) applyRegionWeather(e event, p *sceneimport.Prepared, r *render.Renderer, d *effectDocument, clock *playbackClock) error {
	w := e.mapWeather
	if w == nil || !w.refresh {
		return nil
	}
	if d == nil || clock == nil || clock.revision == ^uint64(0) || clock.lastSerial == ^uint64(0) {
		return errors.New("区域天气所需运行态或Simulation身份不可用")
	}
	commit, abort, err := r.PrepareWeatherBindings(w.addition.Bindings)
	if err != nil {
		return err
	}
	nextSimulation := clock.revision + 1
	changed, summary, err := c.runtime.applyMapWeather(c.ctx, d, w, weatherStamp(d, nextSimulation, clock.lastSerial+1, e.generation, 0), commit)
	if err != nil || !changed {
		abort()
		return err
	}
	c.mu.Lock()
	p.Weather = mapWeatherCatalog(d)
	clock.revision, clock.dirty = nextSimulation, true
	c.weather = summary
	c.mu.Unlock()
	if err = r.SetModelState(render.ModelState{DocID: d.docID, SimulationRevision: nextSimulation}); err != nil {
		return fmt.Errorf("区域天气已接纳，模型状态同步失败：%w", err)
	}
	return nil
}

// mapWeatherSaved记打开地图天气前的宿主输入，关闭时恢复。
// R85f：created表示天气系统是打开预览时才建的（此前没有显式weather建过），关闭时整体丢掉。
type mapWeatherSaved struct {
	host         weather.HostInput
	useOwnerStep bool
	created      bool
}

// V3政策：地图天气的发射器私有种子按（条目序号，发射器序号）固定派生，冷开与暖恢复都可复现。
func mapWeatherSeed(entry, emitter int) uint32 {
	x := uint32(entry)<<16 | uint32(emitter)
	x += 0x9e3779b9
	x ^= x >> 16
	x *= 0x7feb352d
	x ^= x >> 15
	x *= 0x846ca68b
	x ^= x >> 16
	return x
}

// 调用方持c.mu；环境显示与地图天气共用同一terrain.view memo窗口。
func (c *Controller) rememberTerrainViewLocked(id string, fingerprint [32]byte, job string) {
	if c.terrainViewMemos == nil {
		c.terrainViewMemos = map[string]terrainViewMemo{}
	}
	for len(c.terrainViewMemoOrder) >= 1024 {
		delete(c.terrainViewMemos, c.terrainViewMemoOrder[0])
		c.terrainViewMemoOrder = c.terrainViewMemoOrder[1:]
	}
	c.terrainViewMemos[id] = terrainViewMemo{fingerprint, job}
	c.terrainViewMemoOrder = append(c.terrainViewMemoOrder, id)
}

func cloneWeatherHost(h weather.HostInput) weather.HostInput {
	h.Presented = append([]weather.GridID(nil), h.Presented...)
	h.Step = nil
	return h
}

func (c *Controller) prepareMapWeather(item work) (*mapWeatherWork, error) {
	c.mu.RLock()
	doc, p, d := c.doc, c.prepared, c.fx
	c.mu.RUnlock()
	if doc == nil || p == nil || d == nil {
		return nil, errors.New("地图天气所需文档及逻辑owner未安装")
	}
	w := &mapWeatherWork{show: *item.command.TerrainView.ShowMapWeather, prepared: p}
	var needs []weather.CreationNeed
	if w.show {
		for _, m := range p.MapWeather {
			needs = append(needs, weather.CreationNeed{Effect: weather.EffectID(m.Effect)})
		}
	}
	quality := uint32(0)
	if err := c.runtime.run(item.ctx, func() error {
		if d.weather != nil {
			quality = d.weather.quality
		}
		return nil
	}); err != nil {
		return nil, err
	}
	var err error
	w.addition, err = sceneimport.PrepareWeatherResources(item.ctx, doc, p, needs, quality)
	return w, err
}

// R85f：预览建的天气系统整体丢掉后，资源目录也回到从未建过天气的nil，
// 之后显式weather照首次规则重新指定Initial（含纹理相对质量），不被丢掉前的质量卡住。
// 丢掉时渲染侧全部发射器已退役、profile全清，ProfileID从头分配不撞旧身份。
func mapWeatherCatalog(d *effectDocument) *sceneimport.PreparedWeather {
	if d.weather == nil {
		return nil
	}
	return d.weather.catalog
}

// 只改天气运行态并推进Simulation；环境版本不动，ExpectedEnvironmentRevision只核不推进。
func (c *Controller) acceptMapWeather(e event, fingerprint [32]byte) error {
	w, cmd := e.mapWeather, e.terrainView.command
	c.mu.Lock()
	doc, p, d, r, clock := c.doc, c.prepared, c.fx, c.renderer, c.playback
	if doc == nil || p != w.prepared || d == nil || r == nil || clock == nil || cmd.TerrainView.ExpectedEnvironmentRevision != p.Scene.Environment.Revision {
		c.mu.Unlock()
		return editdoc.ErrRevisionConflict
	}
	if clock.revision == ^uint64(0) || clock.lastSerial == ^uint64(0) {
		c.mu.Unlock()
		return errors.New("天气Simulation/sample身份已用尽")
	}
	state := doc.State()
	nextSimulation, sample := clock.revision+1, clock.lastSerial+1
	c.mu.Unlock()
	commit, abort, err := r.PrepareWeatherBindings(w.addition.Bindings)
	if err != nil {
		return err
	}
	changed, summary, err := c.runtime.applyMapWeather(e.terrainView.ctx, d, w, weatherStamp(d, nextSimulation, sample, e.generation, 0), commit)
	if err != nil || !changed {
		abort()
	}
	if err != nil {
		return err
	}
	c.mu.Lock()
	if changed {
		nextPrepared := *p
		nextPrepared.Weather = mapWeatherCatalog(d)
		c.prepared = &nextPrepared
		clock.revision = nextSimulation
		clock.dirty = true
		c.weather = summary
	}
	c.rememberTerrainViewLocked(cmd.ID, fingerprint, e.job)
	c.mu.Unlock()
	c.updateJob(e.job, func(j *Job) {
		j.DocID, j.Revision = state.DocID, state.Revision
		j.Noop = !changed
		j.StateAcceptedUTC = utcNow()
		j.Status = "state_accepted"
		if !changed {
			j.Status = "completed"
			j.CompletedUTC = utcNow()
		}
	})
	if !changed {
		return nil
	}
	if err = r.SetModelState(render.ModelState{DocID: state.DocID, SimulationRevision: nextSimulation}); err != nil {
		c.blockRender()
		return fmt.Errorf("地图天气已接纳，模型状态同步失败：%w", err)
	}
	c.markFrameGoal(e.job, r.Status())
	return nil
}

// 在克隆上依次Add＋Enable（相当于WE生成的AddWeatherEffect＋EnableWeatherEffect）并打开宿主，
// 全部成功才换入，失败不改当前天气。关闭时：天气系统是预览建的就整体丢掉，全部发射器退役、计数归零；
// 打开前已有的，移除这些区域并恢复打开前的宿主输入。
func (r *ProcessRuntime) applyMapWeather(ctx context.Context, d *effectDocument, w *mapWeatherWork, stamp weather.Stamp, commit func([]weather.EmitterRef, []weather.EmitterRef)) (bool, WeatherSnapshot, error) {
	changed := false
	var summary WeatherSnapshot
	err := r.run(ctx, func() error {
		current := d.weather
		shown := current != nil && current.mapSaved != nil
		if w.show == shown && !w.refresh || w.show && !shown && len(w.prepared.MapWeather) == 0 {
			summary = weatherSummary(d)
			return nil
		}
		stamp.InputOrder = r.serving + 1
		var next weatherDocument
		if current == nil {
			scope, e := makeWeatherScope(d, stamp.Generation)
			if e != nil {
				return e
			}
			system, e := weather.New(scope, 0)
			if e != nil {
				return e
			}
			next = weatherDocument{system: system, generation: stamp.Generation, host: weather.HostInput{EmissionQuality: 1}}
		} else {
			next = *current
			next.system = current.system.Clone()
		}
		ok := false
		defer func() {
			if !ok {
				next.system.Close()
			}
		}()
		var created, retired []weather.EmitterRef
		drop := !w.show && current.mapSaved.created
		if w.show {
			if shown && w.refresh {
				for _, handle := range next.mapHandles {
					got, e := next.system.ApplyCall(stamp, weather.NativeCall{Kind: weather.Remove, Handle: handle}, nil)
					if e != nil {
						return e
					}
					retired = append(retired, got.Retired...)
				}
			} else {
				next.mapSaved = &mapWeatherSaved{host: cloneWeatherHost(next.host), useOwnerStep: next.useOwnerStep, created: current == nil}
			}
			next.mapHandles = nil
			next.mapEntries = w.prepared.MapWeather
			for n, m := range w.prepared.MapWeather {
				call := weather.NativeCall{Kind: weather.Add, Rect: weather.RectNative(m.Rect), Effect: weather.EffectID(m.Effect)}
				needs, e := next.system.DescribeAdd(call.Rect, call.Effect)
				if e != nil {
					return fmt.Errorf("地图天气%d：%w", n, e)
				}
				bindings := make([]weather.CreationBinding, len(needs))
				for k, need := range needs {
					bindings[k] = weather.CreationBinding{Need: need, Profile: w.addition.Catalog.Profile(need.Effect), PrivateSeed: mapWeatherSeed(n, k)}
				}
				got, e := next.system.ApplyCall(stamp, call, bindings)
				if e != nil {
					return fmt.Errorf("地图天气%d：%w", n, e)
				}
				created = append(created, got.Created...)
				if _, e = next.system.ApplyCall(stamp, weather.NativeCall{Kind: weather.Enable, Handle: got.Handle, Enabled: true}, nil); e != nil {
					return e
				}
				next.mapHandles = append(next.mapHandles, got.Handle)
			}
			// 预览呈现全部格；之后由owner按宿主秒差自动步进。
			host := weather.HostInput{ManagerGate: true, EmissionQuality: 1}
			for id := uint32(0); id < next.system.Info().GridCount; id++ {
				host.Presented = append(host.Presented, weather.GridID(id))
			}
			if _, e := next.system.Host(stamp, host); e != nil {
				return e
			}
			next.host, next.useOwnerStep = host, true
		} else if drop {
			// 逐区域Remove会留下同类别跨id共享的发射器，门关后冻结不动；整体丢掉则全部退役。
			retired = next.system.EmitterRefs()
		} else {
			for _, h := range next.mapHandles {
				got, e := next.system.ApplyCall(stamp, weather.NativeCall{Kind: weather.Remove, Handle: h}, nil)
				if e != nil {
					return e
				}
				retired = append(retired, got.Retired...)
			}
			saved := next.mapSaved
			if _, e := next.system.Host(stamp, saved.host); e != nil {
				return e
			}
			next.host, next.useOwnerStep = cloneWeatherHost(saved.host), saved.useOwnerStep
			next.mapHandles, next.mapSaved, next.mapEntries = nil, nil, nil
		}
		commit(created, retired)
		ok = true
		if current != nil {
			current.system.Close()
		}
		if drop {
			next.system.Close()
			d.weather = nil
		} else {
			next.catalog = w.addition.Catalog.Retain(next.system.EmitterRefs())
			d.weather = &next
		}
		changed = true
		summary = weatherSummary(d)
		return nil
	})
	return changed, summary, err
}
