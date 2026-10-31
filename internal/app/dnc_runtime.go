package app

import (
	"errors"
	"math"
	"unsafe"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/sceneimport"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

// 本Doc仅持两份实际运行态；不可变冷定义继续由Prepared拥有。
type dncRuntime struct {
	prepared         *sceneimport.PreparedDNC
	states           [2]*mdx.DNCState
	snapshots        [2]*mdx.DNCSnapshot
	hour             float32
	global           uint32
	environment      uint64
	coldSnapshots    bool
	environmentBytes uint64
	ownedBytes       uint64
}

// 私有值参数只描述额外DNC工作及可重贴的global，不另建帧配额。
type dncFrameWork struct {
	steps  uint64
	reuse  bool
	global uint32
}

func (w dncFrameWork) forGlobal(global uint32) uint64 {
	if w.reuse && w.global == global {
		return 0
	}
	return w.steps
}

func (d *dncRuntime) frameWork(e render.EnvironmentState) (dncFrameWork, error) {
	if d == nil {
		return dncFrameWork{}, nil
	}
	quote, err := d.prepared.RuntimeQuote()
	if err != nil {
		return dncFrameWork{}, err
	}
	return dncFrameWork{steps: quote.WorkStepsUpper, reuse: d.sameInput(e, d.global), global: d.global}, nil
}

func dncCloneWorkspace(p *sceneimport.Prepared) (uint64, error) {
	if p == nil || p.DNC == nil {
		return 0, nil
	}
	quote, err := p.DNC.RuntimeQuote()
	if err != nil {
		return 0, err
	}
	return terrainMemoryBytes(terrainMemoryPart{1, quote.CloneBytes}, terrainMemoryPart{1, quote.LightingCopyBytes}, terrainMemoryPart{1, uint64(unsafe.Sizeof(dncRuntime{}))})
}

func newDNCRuntime(p *sceneimport.Prepared) (*dncRuntime, error) {
	if p == nil || p.DNC == nil {
		return nil, nil
	}
	next := &dncRuntime{prepared: p.DNC, snapshots: p.DNC.InitialSnapshots, hour: p.Scene.Environment.TimeOfDayHours, environment: p.Scene.Environment.Revision, coldSnapshots: true}
	for slot, state := range p.DNC.InitialStates {
		if state == nil || next.snapshots[slot] == nil {
			return nil, errors.New("DNC缺少完整冷初态")
		}
		next.states[slot] = state.Clone()
	}
	if err := next.measure(); err != nil {
		return nil, err
	}
	return next, nil
}

func (d *dncRuntime) cloneFor(p *sceneimport.Prepared) (*dncRuntime, error) {
	if d == nil {
		if p != nil && p.DNC != nil {
			return nil, errors.New("DNC暖恢复丢失原运行态")
		}
		return nil, nil
	}
	if p == nil || !d.prepared.SameSources(p.DNC) || d.snapshots[0].Info().Stamp.DocID != p.Scene.DocID {
		return nil, errors.New("DNC暖恢复Doc／来源改变")
	}
	next := *d
	next.prepared = p.DNC
	for slot, state := range d.states {
		next.states[slot] = state.Clone()
	}
	if next.coldSnapshots {
		next.snapshots = p.DNC.InitialSnapshots
	}
	next.environmentBytes = dncEnvironmentBytes(p.Scene.Environment)
	if err := next.measure(); err != nil {
		return nil, err
	}
	return &next, nil
}

func (d *dncRuntime) measure() error {
	if d == nil {
		return nil
	}
	var roots [2]mdx.DNCBudgetRoot
	for slot, state := range d.states {
		roots[slot].State = state
		// 冷snapshot已经在冷receipt，重贴header不使其正文成为另一份热分配。
		if !d.coldSnapshots {
			roots[slot].Snapshot = d.snapshots[slot]
		}
	}
	bytes, err := terrainMemoryBytes(terrainMemoryPart{1, uint64(unsafe.Sizeof(*d))}, terrainMemoryPart{1, d.environmentBytes})
	if err != nil {
		return err
	}
	err = mdx.VisitDNCAllocations(roots[:], func(_ any, amount uint64) error {
		var err error
		bytes, err = terrainMemoryBytes(terrainMemoryPart{1, bytes}, terrainMemoryPart{1, amount})
		return err
	})
	if err == nil {
		d.ownedBytes = bytes
	}
	return err
}

func dncEnvironmentBytes(e render.EnvironmentState) uint64 {
	return uint64(cap(e.Terrain.Directional)+cap(e.Unit.Directional)) * uint64(unsafe.Sizeof(render.DirectionalLight{}))
}

func (d *dncRuntime) sameInput(e render.EnvironmentState, global uint32) bool {
	return d != nil && d.environment == e.Revision && math.Float32bits(d.hour) == math.Float32bits(e.TimeOfDayHours) && d.global == global
}

func (d *dncRuntime) workspace(e render.EnvironmentState, global uint32) (uint64, error) {
	if d == nil {
		return 0, nil
	}
	quote, err := d.prepared.RuntimeQuote()
	if err != nil {
		return 0, err
	}
	if quote.WorkStepsUpper > modelPublishMaxWorkSteps {
		return 0, mdx.ErrPRE2Budget
	}
	peak := quote.PreparePeakBytes
	if d.sameInput(e, global) {
		peak = quote.ReframeBytes
	}
	return terrainMemoryBytes(terrainMemoryPart{1, peak}, terrainMemoryPart{1, quote.LightingCopyBytes}, terrainMemoryPart{1, uint64(unsafe.Sizeof(dncRuntime{}))})
}

// 两源成功前不改before；同逻辑输入只重贴真实sample身份，不再推进hint。
func (d *dncRuntime) prepare(e render.EnvironmentState, global uint32, stamp mdx.RibbonFrameStamp) (*dncRuntime, [2]*mdx.DNCSnapshot, error) {
	var output [2]*mdx.DNCSnapshot
	if d == nil {
		return nil, output, nil
	}
	if d.sameInput(e, global) {
		for slot, snapshot := range d.snapshots {
			output[slot] = snapshot.Reframe(stamp)
		}
		return d, output, nil
	}
	next := *d
	next.hour, next.global, next.environment, next.coldSnapshots = e.TimeOfDayHours, global, e.Revision, false
	for slot, source := range d.prepared.Sources {
		state, snapshot, err := source.Definition.Prepare(d.states[slot], mdx.DNCPrepareInput{Stamp: stamp, Hour: e.TimeOfDayHours, GlobalElapsedMS: global, EnvironmentRevision: e.Revision})
		if err != nil {
			return nil, output, err
		}
		next.states[slot], next.snapshots[slot], output[slot] = state, snapshot, snapshot
	}
	if err := next.measure(); err != nil {
		return nil, output, err
	}
	return &next, output, nil
}

func (c *Controller) acceptDNCLocked(next *dncRuntime) {
	c.dnc = next
	c.terrainBudget.dncOwned = 0
	if next != nil {
		c.terrainBudget.dncOwned = next.ownedBytes
	}
}

// 只有publishEffects最终返回的global和stamp能用于本次真正光采样。
func (c *Controller) prepareDNCFrame(input render.ModelFrameInput, view render.ViewState) (render.ModelFrameInput, *terrainWorkspaceCredit, error) {
	c.mu.RLock()
	before, prepared, environment := c.dnc, c.prepared, render.EnvironmentState{}
	if prepared != nil {
		environment = prepared.Scene.Environment
	}
	stamp := mdx.RibbonFrameStamp{DocID: input.DocID, Revision: c.mirrorRevision, TerrainOrder: c.terrainAcceptedOrder, SimulationRevision: input.SimulationRevision, SampleSerial: input.SampleSerial, PosePublishSerial: input.PosePublishSerial, CameraRevision: view.Revision}
	c.mu.RUnlock()
	if prepared == nil || prepared.DNC == nil {
		return input, nil, nil
	}
	if before == nil || before.prepared != prepared.DNC {
		return input, nil, errors.New("DNC样本缺少同源运行态")
	}
	work, err := before.workspace(environment, input.GlobalElapsedMS)
	if err != nil {
		return input, nil, err
	}
	credit, err := c.acquireTerrainWorkspace(work)
	if err != nil {
		return input, nil, err
	}
	next, snapshots, err := before.prepare(environment, input.GlobalElapsedMS, stamp)
	if err != nil {
		credit.release()
		return input, nil, err
	}
	c.mu.Lock()
	if c.closed || c.prepared != prepared || c.dnc != before || c.prepared.Scene.Environment.Revision != environment.Revision {
		c.mu.Unlock()
		credit.release()
		return input, nil, editdoc.ErrRevisionConflict
	}
	c.acceptDNCLocked(next)
	c.mu.Unlock()
	input.DNC = snapshots
	return input, credit, nil
}
