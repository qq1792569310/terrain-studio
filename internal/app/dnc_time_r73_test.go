package app

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"testing"

	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/sceneimport"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

type r73OwnerOracle struct {
	SchemaVersion                                                     int
	Policy, Version, TerrainSource, UnitSource, TerrainFile, UnitFile string
	Scaled, Day                                                       float32
}

// 本主核真实DNC纯核到C候选／owner输入和暖态，不冒HTTP或GPU已运行。
func TestR73DNCEnvironmentOwner(t *testing.T) {
	body, err := os.ReadFile(os.Getenv("TERRAIN_V3_R73_EXPECTED_PATH"))
	if err != nil {
		t.Fatal(err)
	}
	var oracle r73OwnerOracle
	if err = json.Unmarshal(body, &oracle); err != nil {
		t.Fatal(err)
	}
	if oracle.SchemaVersion != 1 || oracle.Policy != "r73-native-dnc-time-independent-r0" || oracle.Version != "0.17.47" {
		t.Fatal("R73独立源表身份不符")
	}
	prepared := func(docID string) *sceneimport.Prepared {
		p := &sceneimport.Prepared{DNC: &sceneimport.PreparedDNC{}, Blight: &sceneimport.PreparedBlight{CatalogHash: render.AssetKey{1}}, Scene: render.InitialScene{DocID: docID, Revision: 1, Environment: render.EnvironmentState{Revision: 1, TimeOfDayHours: 12, LightingEnabled: true}}}
		for slot, input := range [2]struct{ name, body string }{{oracle.TerrainFile, oracle.TerrainSource}, {oracle.UnitFile, oracle.UnitSource}} {
			model, e := mdx.ParseMDLSource([]byte(input.body))
			if e != nil {
				t.Fatal(e)
			}
			source := mdx.ClassicDefinitionKey(sha256.Sum256([]byte(input.body)))
			definition, e := mdx.CompileDNCGame(model, source, mdx.ClassicCompileOptions{Format: mdx.ClassicTextMDL, Target: mdx.ClassicKKWEEditorD3D8}, mdx.DNCCompileConfig{ScaledAnimTime: oracle.Scaled, DayHours: oracle.Day})
			if e != nil {
				t.Fatal(e)
			}
			state, e := definition.NewState()
			if e != nil {
				t.Fatal(e)
			}
			state, sample, e := definition.Prepare(state, mdx.DNCPrepareInput{Stamp: mdx.RibbonFrameStamp{DocID: docID, Revision: 1, SimulationRevision: 1}, Hour: 12, EnvironmentRevision: 1})
			if e != nil {
				t.Fatal(e)
			}
			p.DNC.Sources[slot] = sceneimport.DNCSource{Resource: sceneimport.ResourceSource{Path: input.name, Source: "fixture", SHA256: fmt.Sprintf("%x", source), Bytes: len(input.body)}, Definition: definition}
			p.DNC.InitialStates[slot], p.DNC.InitialSnapshots[slot] = state, sample
			info := definition.Info()
			p.Scene.DNCBindings[slot] = render.DNCBinding{DefinitionKey: info.Key, SourceSHA: info.SourceSHA}
		}
		p.Scene.Environment, err = render.DNCEnvironment(p.Scene.Environment, p.DNC.InitialSnapshots)
		if err != nil {
			t.Fatal(err)
		}
		return p
	}
	p := prepared("r73-owner")
	state, err := newDNCRuntime(p)
	if err != nil {
		t.Fatal(err)
	}
	if state.states[0] == p.DNC.InitialStates[0] || state.states[1] == p.DNC.InitialStates[1] || state.ownedBytes == 0 {
		t.Fatal("冷运行态未克隆／计量")
	}
	hour := float32(0)
	command := Command{Action: "terrain.view", TerrainView: &TerrainViewControl{ExpectedEnvironmentRevision: 1, TimeOfDayHours: &hour}}
	if err = cloneTerrainViewCommand(&command); err != nil {
		t.Fatal(err)
	}
	hour = 12
	if *command.TerrainView.TimeOfDayHours != 0 {
		t.Fatal("日时正文借可写指针")
	}
	environment, changed, err := planTerrainView(p.Scene.Environment, *command.TerrainView)
	if err != nil || !changed || environment.Revision != 2 || environment.TimeOfDayHours != 0 || p.Scene.Environment.TimeOfDayHours != 12 {
		t.Fatal("日时控制未形成单个候选", err)
	}
	stamp := mdx.RibbonFrameStamp{DocID: p.Scene.DocID, Revision: 1, SimulationRevision: 1}
	control, samples, err := state.prepare(environment, 1500, stamp)
	if err != nil {
		t.Fatal(err)
	}
	if state.environment != 1 || state.hour != 12 || control == state || len(samples[1].Lighting().Directional) != 1 {
		t.Fatal("控制候选修改前态或未消费独立global")
	}
	environment, err = render.DNCEnvironment(environment, samples)
	if err != nil {
		t.Fatal(err)
	}
	// R89b：DNC方向只取节点线性部分，夹具灯只有平移轨，故方向保持-Z（XZY为(0,-1,0)）。
	if environment.Terrain.Directional[0].Direction != ([3]float32{0, -1, 0}) || environment.Terrain.Directional[0].Diffuse != ([3]float32{1, 0, 0}) || environment.Unit.Directional[0].Diffuse != ([3]float32{0, 0, 1}) {
		t.Fatal("C接入丢失真实方向／双槽", environment)
	}
	control.environmentBytes = dncEnvironmentBytes(environment)
	if err = control.measure(); err != nil {
		t.Fatal(err)
	}
	extraWork, err := control.frameWork(environment)
	if err != nil {
		t.Fatal(err)
	}
	dncSteps := extraWork.forGlobal(0)
	if extraWork.forGlobal(1500) != 0 || dncSteps == 0 || dncSteps > modelPublishMaxWorkSteps || !modelPublishWorkAllowed(modelPublishMaxWorkSteps-dncSteps, 0, dncSteps) || modelPublishWorkAllowed(modelPublishMaxWorkSteps-dncSteps+1, 0, dncSteps) || !modelPublishWorkAllowed(modelPublishMaxWorkSteps, 0, 0) {
		t.Fatal("DNC与FX未合守原工作量／同输入重复计pose")
	}
	p.Scene.Environment = environment
	c := &Controller{prepared: p, playback: &playbackClock{globalOffset: 9999}, mirrorRevision: 1}
	c.acceptDNCLocked(control)
	input := render.ModelFrameInput{DocID: p.Scene.DocID, SimulationRevision: 1, SampleSerial: 1, PosePublishSerial: 1, GlobalElapsedMS: 0}
	frame, credit, err := c.prepareDNCFrame(input, render.ViewState{Revision: 1})
	if err != nil {
		t.Fatal(err)
	}
	credit.release()
	if frame.DNC[1].Info().Time.GlobalElapsedMS != 0 || len(frame.DNC[1].Lighting().Directional) != 0 || p.Scene.Environment.Revision != 2 || p.Scene.Environment.TimeOfDayHours != 0 {
		t.Fatal("本sample未使用返回input的global或误增控制代")
	}
	input.GlobalElapsedMS, input.SampleSerial = 1500, 2
	frame, credit, err = c.prepareDNCFrame(input, render.ViewState{Revision: 1})
	if err != nil {
		t.Fatal(err)
	}
	credit.release()
	if frame.DNC[1].Info().Time.GlobalElapsedMS != 1500 || len(frame.DNC[1].Lighting().Directional) != 1 || c.dnc.global != 1500 || p.Scene.Environment.Revision != 2 {
		t.Fatal("普通playing样本未更新GLBS")
	}
	before := c.dnc
	input.SampleSerial = 3
	frame, credit, err = c.prepareDNCFrame(input, render.ViewState{Revision: 1})
	if err != nil {
		t.Fatal(err)
	}
	credit.release()
	if c.dnc != before || frame.DNC[0].Info().Stamp.SampleSerial != 3 || before.snapshots[0].Info().Stamp.SampleSerial == 3 {
		t.Fatal("同输入未纯Reframe或修改旧snapshot")
	}
	bad := *before
	badSource := *bad.prepared
	badSource.Sources[1].Definition = badSource.Sources[0].Definition
	bad.prepared = &badSource
	badEnvironment := environment
	badEnvironment.Revision++
	badEnvironment.TimeOfDayHours = 12
	if _, _, e := bad.prepare(badEnvironment, 0, stamp); e == nil || bad.states != before.states || bad.snapshots != before.snapshots || bad.global != 1500 {
		t.Fatal("一槽失败仍部分接纳", e)
	}
	for _, invalid := range [4]float32{-1, 24, float32(math.Inf(1)), float32(math.NaN())} {
		if got, changed, e := planTerrainView(environment, TerrainViewControl{ExpectedEnvironmentRevision: 2, TimeOfDayHours: &invalid}); e == nil || changed || got.Revision != 2 {
			t.Fatal("坏日时仍部分接纳")
		}
	}
	zero := float32(0)
	if got, changed, e := planTerrainView(environment, TerrainViewControl{ExpectedEnvironmentRevision: 2, TimeOfDayHours: &zero}); e != nil || changed || got.Revision != 2 {
		t.Fatal("相同日时未no-op", e)
	}
	fresh := prepared(p.Scene.DocID)
	if err = restoreTerrainView(p, fresh); err != nil {
		t.Fatal(err)
	}
	warm, err := before.cloneFor(fresh)
	if err != nil || warm.states[0] == before.states[0] || warm.states[1] == before.states[1] || warm.global != 1500 || warm.hour != 0 || fresh.Scene.Environment.Revision != 2 {
		t.Fatal("暖恢复丢失实际状态或复用可写hint", err)
	}
	if next, samples, e := warm.prepare(fresh.Scene.Environment, 1500, mdx.RibbonFrameStamp{DocID: p.Scene.DocID, Revision: 1, SimulationRevision: 1, SampleSerial: 4, CameraRevision: 1}); e != nil || next != warm || samples[0].Info().Stamp.SampleSerial != 4 {
		t.Fatal("暖恢复同输入重跑了pose", e)
	}
	cold := prepared("r73-cold")
	coldState, err := newDNCRuntime(cold)
	if err != nil || coldState.hour != 12 || coldState.global != 0 || len(coldState.snapshots[1].Lighting().Directional) != 0 {
		t.Fatal("新Doc未冷12h/global0", err)
	}
}
