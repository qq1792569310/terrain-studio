package app

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/sceneimport"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

type TerrainViewControl struct {
	ExpectedEnvironmentRevision uint64
	TimeOfDayHours              *float32
	ShowBlight                  *bool
	Fog                         *render.EnvironmentFog
	// R85c：雾开关none／map／custom（见view_controls.go）；ShowSky开关地图自身天空。
	FogSource *FogSource `json:",omitempty"`
	ShowSky   *bool      `json:",omitempty"`
	// R85d：Lighting开关光照（默认开）；ShowMapWeather开关地图自带天气预览（默认关），只能单独提交。
	Lighting       *bool `json:",omitempty"`
	ShowMapWeather *bool `json:",omitempty"`
}
type TerrainViewSnapshot struct {
	EnvironmentRevision uint64
	TimeOfDayHours      float32
	ShowBlight          bool
	Fog                 render.EnvironmentFog
	// R85c：MapFog是地图自身雾，开图不应用；FogSource由当前Fog推出。SkyModel为空表示地图没有可画天空。
	MapFog    render.EnvironmentFog
	FogSource FogSource
	ShowSky   bool
	SkyModel  string
	// R85d：MapFogOrigin为w3i／TerrainZFog，空表示地图雾不可用；MapWeatherCount是地图自带天气条目数。
	MapFogOrigin    string
	Lighting        bool
	MapWeatherCount int
	ShowMapWeather  bool
	Pending         bool
}

// 只描述已安装CPU准备事实；实际GPU与呈现必须另核同Doc完成回执。
type BlightResourceSnapshot struct {
	DocID                         string
	CatalogHash                   string
	Outcome                       render.BlightTextureOutcome
	NativeObjectPresent           bool
	Requested, Selected           string
	Source                        sceneimport.ResourceSource
	NativeSamplerFlags            uint32
	OriginalWidth, OriginalHeight uint32
	Extended                      bool
	Profile                       render.BlightProfile
	PreparedQuadCount             uint64
}

func blightResourceSnapshot(p *sceneimport.Prepared, docID string, loading bool) *BlightResourceSnapshot {
	if loading || p == nil || p.Blight == nil || p.Scene.Blight == nil || p.Scene.DocID == "" || p.Scene.DocID != docID {
		return nil
	}
	b := p.Blight
	m := b.Manifest
	s := &BlightResourceSnapshot{DocID: p.Scene.DocID, CatalogHash: hex.EncodeToString(b.CatalogHash[:]), Outcome: m.Outcome, NativeObjectPresent: m.NativeObjectPresent, Requested: m.Requested, Selected: m.Selected, NativeSamplerFlags: m.Binding.NativeSamplerFlags, OriginalWidth: m.OriginalWidth, OriginalHeight: m.OriginalHeight, Extended: m.Extended, Profile: m.Profile}
	if m.Outcome == render.BlightOrdinary {
		for _, a := range m.Attempts {
			if a.Stage == sceneimport.BlightConstructorSelected && a.Candidate == m.Selected {
				s.Source = a.Source
				break
			}
		}
	}
	if b.State != nil {
		s.PreparedQuadCount = b.State.Cost().QuadCount
	}
	return s
}

type terrainViewMemo struct {
	fingerprint [32]byte
	job         string
}

func cloneTerrainViewCommand(cmd *Command) error {
	if cmd.Action != "terrain.view" {
		if cmd.TerrainView != nil {
			return errors.New("非地表显示操作携带TerrainView正文")
		}
		return nil
	}
	p := cmd.TerrainView
	environment := p != nil && (p.ShowBlight != nil || p.Fog != nil || p.FogSource != nil || p.ShowSky != nil || p.Lighting != nil || p.TimeOfDayHours != nil)
	if p == nil || !environment && p.ShowMapWeather == nil || p.ExpectedEnvironmentRevision == 0 || cmd.Playback != nil || cmd.BrushBegin != nil || cmd.BrushStamp != nil || cmd.BrushEnd != nil || cmd.Path != "" || cmd.GameDir != "" || len(cmd.Edit.Height)+len(cmd.Edit.Add)+len(cmd.Edit.Remove)+len(cmd.Edit.Update) != 0 {
		return errors.New("地表显示操作需要ShowBlight、Fog、FogSource、ShowSky、Lighting、ShowMapWeather或TimeOfDayHours正文和非零环境版本")
	}
	// 地图天气走天气运行态、推进Simulation版本，不与环境显示项同次提交，免去跨两套状态的原子性。
	if p.ShowMapWeather != nil && environment {
		return errors.New("ShowMapWeather须单独提交")
	}
	if err := checkFogSource(p); err != nil {
		return err
	}
	owned := *p
	if p.Lighting != nil {
		value := *p.Lighting
		owned.Lighting = &value
	}
	if p.ShowMapWeather != nil {
		value := *p.ShowMapWeather
		owned.ShowMapWeather = &value
	}
	if p.FogSource != nil {
		value := *p.FogSource
		owned.FogSource = &value
	}
	if p.ShowSky != nil {
		value := *p.ShowSky
		owned.ShowSky = &value
	}
	if p.TimeOfDayHours != nil {
		value := *p.TimeOfDayHours
		owned.TimeOfDayHours = &value
	}
	if p.ShowBlight != nil {
		value := *p.ShowBlight
		owned.ShowBlight = &value
	}
	if p.Fog != nil {
		value := *p.Fog
		owned.Fog = &value
	}
	cmd.TerrainView = &owned
	return nil
}
func cloneTerrainEnvironment(e render.EnvironmentState) render.EnvironmentState {
	e.Terrain.Directional = append([]render.DirectionalLight(nil), e.Terrain.Directional...)
	e.Unit.Directional = append([]render.DirectionalLight(nil), e.Unit.Directional...)
	return e
}
func planTerrainView(e render.EnvironmentState, p TerrainViewControl) (render.EnvironmentState, bool, error) {
	// 唯一调用方acceptTerrainView已经resolveFogSource把FogSource换成Fog。
	if p.ShowBlight == nil && p.Fog == nil && p.ShowSky == nil && p.Lighting == nil && p.TimeOfDayHours == nil || p.ExpectedEnvironmentRevision == 0 || p.ExpectedEnvironmentRevision != e.Revision {
		return e, false, fmt.Errorf("%w：地表显示环境版本", editdoc.ErrRevisionConflict)
	}
	changed := p.ShowBlight != nil && *p.ShowBlight != e.ShowBlight || p.ShowSky != nil && *p.ShowSky == e.HideSky || p.Lighting != nil && *p.Lighting != e.LightingEnabled
	if hour := p.TimeOfDayHours; hour != nil {
		if math.IsNaN(float64(*hour)) || math.IsInf(float64(*hour), 0) || *hour < 0 || *hour >= 24 {
			return e, false, fmt.Errorf("%w：日时必须有限且在[0,24)", render.ErrInvalidInput)
		}
		changed = changed || math.Float32bits(*hour) != math.Float32bits(e.TimeOfDayHours)
	}
	if f := p.Fog; f != nil {
		// 显示参数保上传位型；即使None或数值相等，也不抹掉正负零差别。
		changed = changed || !sameFog(*f, e.Fog)
	}
	if !changed {
		return e, false, nil
	}
	if e.Revision == math.MaxUint64 {
		return e, false, errors.New("环境版本已用尽")
	}
	next := cloneTerrainEnvironment(e)
	if p.TimeOfDayHours != nil {
		next.TimeOfDayHours = *p.TimeOfDayHours
	}
	if p.ShowBlight != nil {
		next.ShowBlight = *p.ShowBlight
	}
	if p.Fog != nil {
		next.Fog = *p.Fog
	}
	if p.ShowSky != nil {
		next.HideSky = !*p.ShowSky
	}
	if p.Lighting != nil {
		next.LightingEnabled = *p.Lighting
	}
	next.Revision++
	return next, true, nil
}
func restoreTerrainView(previous, fresh *sceneimport.Prepared) error {
	if previous == nil || fresh == nil {
		return errors.New("地表显示恢复缺少资源目录")
	}
	if (previous.Blight == nil) != (fresh.Blight == nil) {
		return errors.New("恢复荒芜prepared域改变")
	}
	if !previous.DNC.SameSources(fresh.DNC) || previous.Scene.DNCBindings != fresh.Scene.DNCBindings {
		return errors.New("恢复DNC来源／定义改变")
	}
	if previous.Blight != nil && (previous.Blight.CatalogHash != fresh.Blight.CatalogHash || previous.Scene.Environment.Revision == 0) {
		return errors.New("恢复荒芜目录/视觉身份漂移")
	}
	fresh.Scene.Environment = cloneTerrainEnvironment(previous.Scene.Environment)
	return nil
}
func terrainViewPresented(view TerrainViewSnapshot, status render.Status) bool {
	r := status.LastPresented
	return r != nil && status.EnvironmentRevision == view.EnvironmentRevision && r.BlightSampleHash != (render.AssetKey{}) && r.Submission > 0 && r.DeviceEpoch > 0 && r.FlightCount > 0 && r.FlightSlot < r.FlightCount && r.Identity.View > 0 && r.Identity.ViewEpoch > 0 && r.Identity.EnvironmentRevision == view.EnvironmentRevision && r.Identity.DocID == status.DocID && r.Identity.Scene == status.Scene && r.Identity.Revision == status.AppliedRevision && r.Identity.CameraRevision == status.View.Revision && r.Identity.SimulationRevision == status.DesiredSimulationRevision && r.Identity.SampleSerial > 0 && !r.CompletedUTC.IsZero() && !r.PresentedUTC.IsZero()
}

// 受信GUI只在同worker绑定真实前态，外部正文始终保显式CAS。
func (c *Controller) queueTerrainView(item work) {
	c.mu.RLock()
	doc, p := c.doc, c.prepared
	if doc == nil || p == nil || p.Blight == nil {
		c.mu.RUnlock()
		c.fail(item.job, errors.New("荒芜显示模块尚未准备"))
		return
	}
	if item.command.gui {
		state := doc.State()
		if item.command.DocID != state.DocID {
			c.mu.RUnlock()
			c.fail(item.job, editdoc.ErrRevisionConflict)
			return
		}
		item.command.ExpectedRevision = state.Revision
		control := *item.command.TerrainView
		control.ExpectedEnvironmentRevision = p.Scene.Environment.Revision
		item.command.TerrainView = &control
	}
	c.mu.RUnlock()
	var mapWeather *mapWeatherWork
	if item.command.TerrainView.ShowMapWeather != nil {
		var err error
		if mapWeather, err = c.prepareMapWeather(item); err != nil {
			c.fail(item.job, err)
			return
		}
	}
	reply := make(chan error, 1)
	c.send(event{job: item.job, generation: item.generation, terrainView: &item, mapWeather: mapWeather, reply: reply})
	select {
	case <-reply:
	case <-item.ctx.Done():
		c.fail(item.job, item.ctx.Err())
	}
}
func (c *Controller) acceptTerrainView(e event) error {
	cmd := e.terrainView.command
	data, err := json.Marshal(struct {
		Doc      string
		Revision uint64
		Control  *TerrainViewControl
	}{cmd.DocID, cmd.ExpectedRevision, cmd.TerrainView})
	if err != nil {
		return err
	}
	fingerprint := sha256.Sum256(data)
	c.mu.Lock()
	doc, p, r := c.doc, c.prepared, c.renderer
	if c.closed || doc == nil || p == nil || p.Blight == nil || r == nil {
		c.mu.Unlock()
		return errors.New("荒芜显示所需文档/renderer未安装")
	}
	if memo, ok := c.terrainViewMemos[cmd.ID]; ok {
		if memo.fingerprint != fingerprint {
			c.mu.Unlock()
			return editdoc.ErrCommandConflict
		}
		old, ok := c.jobs[memo.job]
		goal, hasGoal := c.goals[memo.job]
		if !ok {
			c.mu.Unlock()
			return errors.New("地表显示重试的原作业已退出保留窗口")
		}
		if hasGoal {
			c.goals[e.job] = goal
		}
		c.mu.Unlock()
		c.updateJob(e.job, func(j *Job) {
			j.DocID = old.DocID
			j.Revision = old.Revision
			j.Replayed = true
			j.Noop = old.Noop
			j.Status = old.Status
			j.Error = old.Error
			j.StateAcceptedUTC = old.StateAcceptedUTC
			j.ApplyAcceptedUTC = old.ApplyAcceptedUTC
			j.CompletedUTC = old.CompletedUTC
			j.PresentedUTC = old.PresentedUTC
			if old.Receipt != nil {
				receipt := *old.Receipt
				j.Receipt = &receipt
			}
		})
		return nil
	}
	state := doc.State()
	if cmd.DocID != state.DocID || cmd.ExpectedRevision != state.Revision {
		c.mu.Unlock()
		return editdoc.ErrRevisionConflict
	}
	if c.renderBlocked {
		c.mu.Unlock()
		return errors.New("画面恢复前不能改变地表显示状态")
	}
	if e.mapWeather != nil {
		c.mu.Unlock()
		return c.acceptMapWeather(e, fingerprint)
	}
	if cmd.TerrainView.TimeOfDayHours != nil && (p.DNC == nil || c.dnc == nil || c.playback == nil) {
		c.mu.Unlock()
		return errors.New("日时所需真实DNC资源／运行态未准备")
	}
	control, err := resolveFogSource(*cmd.TerrainView, p.MapFog, p.MapFogOrigin != "")
	next, changed := p.Scene.Environment, false
	if err == nil {
		next, changed, err = planTerrainView(p.Scene.Environment, control)
	}
	beforeDNC, clock := c.dnc, c.playback
	c.mu.Unlock()
	if err != nil {
		return err
	}
	if changed {
		var dncCandidate *dncRuntime
		var dncCredit *terrainWorkspaceCredit
		if p.DNC != nil {
			if beforeDNC == nil || clock == nil {
				return errors.New("日时所需同Doc运行态未安装")
			}
			global := clock.globalMS()
			work, e := beforeDNC.workspace(next, global)
			if e != nil {
				return e
			}
			dncCredit, e = c.acquireTerrainWorkspace(work)
			if e != nil {
				return e
			}
			defer dncCredit.release()
			stamp := beforeDNC.snapshots[0].Info().Stamp
			stamp.DocID, stamp.Revision, stamp.SimulationRevision = state.DocID, state.Revision, clock.revision
			stamp.CameraRevision = r.Status().View.Revision
			var snapshots [2]*mdx.DNCSnapshot
			dncCandidate, snapshots, e = beforeDNC.prepare(next, global, stamp)
			if e != nil {
				return e
			}
			next, e = render.DNCEnvironment(next, snapshots)
			if e != nil {
				return e
			}
			dncCandidate.environmentBytes = dncEnvironmentBytes(next)
			if e = dncCandidate.measure(); e != nil {
				return e
			}
		}
		if err = r.SetEnvironment(next); err != nil {
			return err
		}
		c.mu.Lock()
		if c.doc != doc || c.prepared != p || c.renderer != r || c.dnc != beforeDNC {
			c.mu.Unlock()
			return editdoc.ErrRevisionConflict
		}
		if dncCandidate != nil {
			c.acceptDNCLocked(dncCandidate)
		}
		p.Scene.Environment = next
		c.mu.Unlock()
	}
	c.mu.Lock()
	if c.doc != doc || c.prepared != p || c.renderer != r {
		c.mu.Unlock()
		return editdoc.ErrRevisionConflict
	}
	c.rememberTerrainViewLocked(cmd.ID, fingerprint, e.job)
	c.mu.Unlock()
	c.updateJob(e.job, func(j *Job) {
		j.DocID = state.DocID
		j.Revision = state.Revision
		j.Noop = !changed
		j.StateAcceptedUTC = utcNow()
		j.Status = "state_accepted"
		if !changed {
			j.Status = "completed"
			j.CompletedUTC = utcNow()
		}
	})
	if changed {
		c.markFrameGoal(e.job, r.Status())
	}
	return nil
}
func (c *Controller) MenuTerrainView(show bool) (Job, error) {
	if err := c.EndPointer(false); err != nil {
		return Job{}, err
	}
	s := c.State()
	return c.Submit(Command{ID: NewID(), DocID: s.Document.DocID, ExpectedRevision: s.Document.Revision, Action: "terrain.view", TerrainView: &TerrainViewControl{ExpectedEnvironmentRevision: s.TerrainView.EnvironmentRevision, ShowBlight: &show}, gui: true})
}
