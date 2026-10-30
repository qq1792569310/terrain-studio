package app

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/sceneimport"
	"terrainstudiokaijuv3/internal/war3/weather"
)

type weatherMemo struct {
	fingerprint [32]byte
	job         string
}
type weatherWork struct {
	item        work
	fingerprint [32]byte
	prepared    *sceneimport.Prepared
	document    *effectDocument
	order       uint64
	needs       []weather.CreationNeed
	initial     *weatherDocument
	addition    *sceneimport.PreparedWeatherAddition
	taken       bool
}

func (w *weatherWork) closeUnused() {
	if w != nil && w.initial != nil && !w.taken {
		w.initial.system.Close()
		w.initial = nil
	}
}

func cloneWeatherCommand(cmd *Command) error {
	if cmd.Action != "weather" {
		if cmd.Weather != nil {
			return errors.New("非天气命令携带天气正文")
		}
		return nil
	}
	if cmd.Weather == nil || cmd.Playback != nil || cmd.TerrainView != nil || cmd.Special != nil || cmd.BrushBegin != nil || cmd.BrushStamp != nil || cmd.BrushEnd != nil || len(cmd.Edit.Add)+len(cmd.Edit.Remove)+len(cmd.Edit.Update)+len(cmd.Edit.Height) != 0 || cmd.Path != "" || cmd.GameDir != "" {
		return errors.New("天气命令需要唯一typed正文")
	}
	w := *cmd.Weather
	if w.ExpectedSimulationRevision == 0 {
		return errors.New("天气缺少ExpectedSimulationRevision")
	}
	n := 0
	if w.Initial != nil {
		v := *w.Initial
		w.Initial = &v
	}
	if w.Add != nil {
		n++
		v := *w.Add
		if len(v.EffectID) != 4 {
			return errors.New("天气EffectID需要四原字节")
		}
		v.NewEmitterSeeds = append([]uint32(nil), v.NewEmitterSeeds...)
		w.Add = &v
	}
	if w.Enable != nil {
		n++
		v := *w.Enable
		w.Enable = &v
	}
	if w.Remove != nil {
		n++
		v := *w.Remove
		w.Remove = &v
	}
	if w.Host != nil {
		n++
		v := *w.Host
		v.PresentedGridIDs = append([]uint32(nil), v.PresentedGridIDs...)
		if v.UseOwnerStep && v.Step != nil {
			return errors.New("天气自动owner步与显式Step互斥")
		}
		if v.Step != nil {
			x := *v.Step
			v.Step = &x
		}
		w.Host = &v
	}
	if n != 1 {
		return errors.New("天气Add/Enable/Remove/Host必须恰选一个")
	}
	cmd.Weather = &w
	return nil
}

func weatherFingerprint(cmd Command) ([32]byte, error) {
	b, e := json.Marshal(struct {
		Doc      string
		Revision uint64
		Control  *WeatherControl
	}{cmd.DocID, cmd.ExpectedRevision, cmd.Weather})
	if e != nil {
		return [32]byte{}, e
	}
	return sha256.Sum256(b), nil
}

func (c *Controller) queueWeather(item work) {
	fingerprint, err := weatherFingerprint(item.command)
	if err != nil {
		c.fail(item.job, err)
		return
	}
	c.mu.RLock()
	doc, p, d, clock := c.doc, c.prepared, c.fx, c.playback
	_, replay := c.weatherMemos[item.command.ID]
	c.mu.RUnlock()
	if doc == nil || p == nil || d == nil || clock == nil {
		c.fail(item.job, errors.New("天气所需文档及逻辑owner未安装"))
		return
	}
	w := &weatherWork{item: item, fingerprint: fingerprint, prepared: p, document: d}
	if !replay {
		state := doc.State()
		if state.DocID != item.command.DocID || state.Revision != item.command.ExpectedRevision {
			c.fail(item.job, editdoc.ErrRevisionConflict)
			return
		}
		w.needs, w.initial, err = c.runtime.describeWeather(item.ctx, d, p, item.command.Weather, item.generation)
		if err != nil {
			w.closeUnused()
			c.fail(item.job, err)
			return
		}
		quality := uint32(0)
		err = c.runtime.run(item.ctx, func() error {
			w.order = d.terrainOrder
			if w.initial != nil {
				quality = w.initial.quality
			} else if d.weather != nil {
				quality = d.weather.quality
			}
			return nil
		})
		if err != nil {
			w.closeUnused()
			c.fail(item.job, err)
			return
		}
		w.addition, err = sceneimport.PrepareWeatherResources(item.ctx, doc, p, w.needs, quality)
		if err != nil {
			w.closeUnused()
			c.fail(item.job, err)
			return
		}
	}
	reply := make(chan error, 1)
	select {
	case c.events <- event{job: item.job, generation: item.generation, weather: w, reply: reply}:
	case <-item.ctx.Done():
		w.closeUnused()
		c.fail(item.job, item.ctx.Err())
		return
	}
	select {
	case <-reply:
	case <-item.ctx.Done():
		c.fail(item.job, item.ctx.Err())
	}
}

func (c *Controller) acceptWeather(e event) error {
	w := e.weather
	cmd := w.item.command
	c.mu.Lock()
	if memo, ok := c.weatherMemos[cmd.ID]; ok {
		if memo.fingerprint != w.fingerprint {
			c.mu.Unlock()
			return editdoc.ErrCommandConflict
		}
		old, ok := c.jobs[memo.job]
		goal, hasGoal := c.goals[memo.job]
		if !ok {
			c.mu.Unlock()
			return errors.New("天气重送原作业已退出保留窗口")
		}
		if hasGoal {
			c.goals[e.job] = goal
		}
		c.mu.Unlock()
		c.updateJob(e.job, func(j *Job) {
			id, order, generation := j.ID, j.order, j.generation
			*j = old
			j.ID, j.order, j.generation = id, order, generation
			j.Replayed = true
			if old.Weather != nil {
				x := *old.Weather
				x.Diagnostics = append([]string(nil), x.Diagnostics...)
				j.Weather = &x
			}
		})
		return nil
	}
	doc, p, d, r, clock := c.doc, c.prepared, c.fx, c.renderer, c.playback
	if c.closed || doc == nil || p == nil || d == nil || r == nil || clock == nil || c.renderBlocked {
		c.mu.Unlock()
		return errors.New("天气接纳所需运行根或画面未就绪")
	}
	state := doc.State()
	// 同作者前态的合法M可前进；owner仍以当前needs和首次当前视觉根接纳。
	if state.DocID != cmd.DocID || state.Revision != cmd.ExpectedRevision || p != w.prepared || d != w.document || d.terrainOrder < w.order || cmd.Weather.ExpectedSimulationRevision != clock.revision {
		c.mu.Unlock()
		return editdoc.ErrRevisionConflict
	}
	if clock.revision == ^uint64(0) || clock.lastSerial == ^uint64(0) {
		c.mu.Unlock()
		return errors.New("天气Simulation/sample身份已用尽")
	}
	baseSimulation := clock.revision
	nextSimulation := baseSimulation + 1
	sample := clock.lastSerial + 1
	c.mu.Unlock()
	commit, abort, err := r.PrepareWeatherBindings(w.addition.Bindings)
	if err != nil {
		return err
	}
	accepted := false
	defer func() {
		if !accepted {
			abort()
		}
	}()
	result, stepped, summary, err := c.runtime.acceptWeatherInput(w.item.ctx, w, weatherStamp(d, nextSimulation, sample, w.item.generation, 0), commit)
	if err != nil {
		return err
	}
	accepted = true
	c.mu.Lock()
	nextPrepared := *p
	nextPrepared.Weather = d.weather.catalog
	c.prepared = &nextPrepared
	clock.revision = nextSimulation
	clock.dirty = true
	c.weather = summary
	if c.weatherMemos == nil {
		c.weatherMemos = map[string]weatherMemo{}
	}
	for len(c.weatherMemoOrder) >= 1024 {
		delete(c.weatherMemos, c.weatherMemoOrder[0])
		c.weatherMemoOrder = c.weatherMemoOrder[1:]
	}
	c.weatherMemos[cmd.ID] = weatherMemo{w.fingerprint, e.job}
	c.weatherMemoOrder = append(c.weatherMemoOrder, cmd.ID)
	c.mu.Unlock()
	receipt := &WeatherReceipt{DocID: state.DocID, BaseSimulationRevision: baseSimulation, SimulationRevision: nextSimulation, SampleSerial: sample, InputOrder: summary.InputOrder, Handle: uint64(result.Handle), Changed: result.Changed, Stepped: stepped}
	for _, diagnostic := range result.Diagnostics {
		receipt.Diagnostics = append(receipt.Diagnostics, fmt.Sprintf("%s handle=%d grid=%d effect=%s", diagnostic.Code, diagnostic.Handle, diagnostic.Grid, string(diagnostic.Effect[:])))
	}
	c.updateJob(e.job, func(j *Job) {
		j.DocID = state.DocID
		j.Revision = state.Revision
		j.Weather = receipt
		j.Status = "state_accepted"
		j.StateAcceptedUTC = utcNow()
	})
	// 天气已接纳后才发布共同Sim；后续渲染失败保原运行态，不能重放或回滚随机。
	if err = r.SetModelState(render.ModelState{DocID: state.DocID, SimulationRevision: nextSimulation}); err != nil {
		c.blockRender()
		return fmt.Errorf("天气状态已接纳，模型状态同步失败：%w", err)
	}
	c.markFrameGoal(e.job, r.Status())
	return nil
}
