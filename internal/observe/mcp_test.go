package observe

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"terrainstudiokaijuv3/internal/app"
	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/mpq"
	"terrainstudiokaijuv3/internal/sceneimport"
	"terrainstudiokaijuv3/internal/war3/blight"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/kkwerand"
	"terrainstudiokaijuv3/internal/war3/special"
	"terrainstudiokaijuv3/internal/war3/w3e"
	"terrainstudiokaijuv3/internal/war3/water"
)

type r10MCPWork struct {
	id      string
	command app.Command
}

// 真实作者文档＋受信测试有界队列的适配合同；不是Controller/GPU接纳或真实呈现证据。
type r10MCPQueue struct {
	*fakeController
	doc       *editdoc.Document
	rules     string
	cliff     [4]byte
	queue     chan r10MCPWork
	done      chan struct{}
	lock      sync.Mutex
	jobs      map[string]app.Job
	accepted  int
	materials *editdoc.MaterialUniverse
}

func (q *r10MCPQueue) State() app.Snapshot {
	s := q.fakeController.State()
	s.Document = q.doc.State()
	s.BrushRulesID = q.rules
	return s
}
func (q *r10MCPQueue) ReadTerrain(doc string, rev uint64, rect [4]int) (editdoc.TerrainView, error) {
	if doc != q.doc.State().DocID {
		return editdoc.TerrainView{}, editdoc.ErrRevisionConflict
	}
	return q.doc.ReadTerrain(rev, rect)
}
func (q *r10MCPQueue) ReadCliffChoices(doc string, rev uint64, offset, limit int) (app.CliffChoicesSnapshot, error) {
	s := q.doc.State()
	if doc != s.DocID || rev != s.Revision {
		return app.CliffChoicesSnapshot{}, editdoc.ErrRevisionConflict
	}
	if offset < 0 || offset > 1 || limit < 1 || limit > 256 {
		return app.CliffChoicesSnapshot{}, editdoc.ErrInvalidEdit
	}
	page := app.CliffChoicesSnapshot{DocID: doc, Revision: rev, RulesID: q.rules, TopologyPrepared: true, Offset: uint32(offset), Total: 1}
	if offset == 0 {
		page.Choices = []sceneimport.CliffChoice{{ID: q.cliff, Selectable: true}}
	}
	return page, nil
}
func (q *r10MCPQueue) Submit(cmd app.Command) (app.Job, error) {
	q.lock.Lock()
	defer q.lock.Unlock()
	if len(q.queue) == cap(q.queue) {
		return app.Job{}, editdoc.ErrBusy
	}
	if cmd.BrushBegin != nil {
		v := *cmd.BrushBegin
		v.Composite = editdoc.CloneCompositeBrush(v.Composite)
		if v.Cliff != nil {
			c := *v.Cliff
			v.Cliff = &c
		}
		if v.Ramp != nil {
			r := *v.Ramp
			if r.Material != nil {
				m := *r.Material
				if m.GroundID != nil {
					x := *m.GroundID
					m.GroundID = &x
				}
				if m.Variation != nil {
					x := *m.Variation
					m.Variation = &x
				}
				r.Material = &m
			}
			v.Ramp = &r
		}
		cmd.BrushBegin = &v
	}
	q.accepted++
	job := app.Job{ID: fmt.Sprintf("real-%d", q.accepted), CommandID: cmd.ID, DocID: cmd.DocID, Status: "queued"}
	q.jobs[job.ID] = job
	q.queue <- r10MCPWork{job.ID, cmd}
	return job, nil
}
func (q *r10MCPQueue) Job(id string) (app.Job, bool) {
	q.lock.Lock()
	defer q.lock.Unlock()
	j, ok := q.jobs[id]
	return boundedJob(j), ok
}
func (q *r10MCPQueue) run() {
	defer close(q.done)
	for work := range q.queue {
		cmd := work.command
		meta := editdoc.Meta{CommandID: cmd.ID, ExpectedRevision: cmd.ExpectedRevision}
		var receipt editdoc.BrushReceipt
		var e error
		switch cmd.Action {
		case "brush.begin":
			if b := cmd.BrushBegin.Composite; b != nil && b.Material.Kind == editdoc.RampGround {
				snap, err := q.doc.ReadTerrainPalette(cmd.ExpectedRevision)
				e = err
				if e == nil {
					cmd.BrushBegin.MaterialGrant, e = q.materials.Grant(cmd.DocID, snap.CurrentPaletteKey, *b.Material.GroundID)
				}
			}
			if cmd.BrushBegin.Tool == editdoc.BrushRamp && cmd.BrushBegin.Ramp != nil && cmd.BrushBegin.Ramp.Entry == editdoc.RampComposite && cmd.BrushBegin.Ramp.Material != nil && cmd.BrushBegin.Ramp.Material.Kind == editdoc.RampGround {
				snap, err := q.doc.ReadTerrainPalette(cmd.ExpectedRevision)
				e = err
				if e == nil {
					cmd.BrushBegin.MaterialGrant, e = q.materials.Grant(cmd.DocID, snap.CurrentPaletteKey, *cmd.BrushBegin.Ramp.Material.GroundID)
				}
			}
			if e == nil {
				receipt, e = q.doc.BeginBrush(meta, *cmd.BrushBegin)
			}
		case "brush.stamp":
			receipt, e = q.doc.StampBrush(meta, *cmd.BrushStamp)
		case "brush.end":
			receipt, e = q.doc.EndBrush(meta, *cmd.BrushEnd)
		default:
			e = editdoc.ErrUnsupported
		}
		q.lock.Lock()
		j := q.jobs[work.id]
		if e != nil {
			j.Status, j.Error = "failed", e.Error()
		} else {
			d := receipt.Change
			d.Terrain = nil
			receipt.Change = editdoc.ChangeSet{}
			j.Delta, j.Brush = &d, &receipt
			j.DocID, j.Revision, j.Noop, j.Replayed = d.DocID, d.Revision, d.Noop, d.Replayed
			j.Status = "author_committed"
			if d.Noop || d.Replayed {
				j.Status = "completed"
			}
		}
		q.jobs[work.id] = j
		q.lock.Unlock()
	}
}

func r10MCPServer(t *testing.T, ramp ...bool) (*Server, *r10MCPQueue) {
	t.Helper()
	const width = 17
	groundID := [4]byte{'L', 'd', 'r', 't'}
	cliffID := [4]byte{'C', 'L', 'd', 'i'}
	raw := bytes.Repeat([]byte{0, 32, 0, 0, 0, 11, 0xf2}, 289)
	if len(ramp) > 0 && ramp[0] {
		for j := 0; j < 289; j++ {
			raw[j*7+5] = 0
			raw[j*7+6] = 2
			if j%17 >= 5 {
				raw[j*7+6] = 3
			}
		}
	}
	points := make([][7]byte, 289)
	for n := range points {
		copy(points[n][:], raw[n*7:n*7+7])
	}
	body := (&w3e.Terrain{Version: 11, MainTileset: 'L', Custom: 1, Width: width, Height: width, CenterX: -1024, CenterY: -1024, GroundIDs: [][4]byte{groundID}, CliffIDs: [][4]byte{cliffID}, Points: raw}).Build()
	path := filepath.Join(t.TempDir(), "mcp.w3x")
	archive, e := mpq.Create(path, 4096)
	if e != nil {
		t.Fatal(e)
	}
	doo := make([]byte, 24)
	copy(doo, "W3do")
	doo[4], doo[8] = 8, 11
	wpm := make([]byte, 4112)
	copy(wpm, "MP3W")
	binary.LittleEndian.PutUint32(wpm[8:], 64)
	binary.LittleEndian.PutUint32(wpm[12:], 64)
	for n := 16; n < len(wpm); n++ {
		wpm[n] = 0x40
	}
	for name, b := range map[string][]byte{"war3map.w3e": body, "war3map.doo": doo, "war3map.wpm": wpm} {
		if e = archive.Upsert(name, b); e != nil {
			_ = archive.Close()
			t.Fatal(e)
		}
	}
	if e = archive.Close(); e != nil {
		t.Fatal(e)
	}
	rules := editdoc.BrushRules{ID: "mcp-real-rules", MinHeight: -128, MaxHeight: 1536, MaxSlope: 50, Blight: &editdoc.BlightBrushRules{DCT: editdoc.BuildBlightDCT(0, 0, 0, 0, 0), Ground: []editdoc.BlightGroundRule{{ID: groundID, Present: true, Priority: 1}}}}
	for n := range rules.TextureWeights {
		rules.TextureWeights[n] = 1
	}
	random, e := kkwerand.NewProcess(func() (uint32, error) { return 1, nil })
	if e != nil {
		t.Fatal(e)
	}
	doc, e := editdoc.Open(path, editdoc.OpenOptions{DocumentID: "doc-1", WorkDir: t.TempDir(), BrushRules: &rules, Random: random, TerrainPolicy: func(editdoc.TerrainIntent) error { return nil }})
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { _ = doc.Close() })
	height, e := special.CompileHeight(special.HeightInput{Value: 1536, SourceKey: special.Key{1}})
	if e != nil {
		t.Fatal(e)
	}
	layout, e := cliff.CompileLayout(cliff.GridInput{Width: width, Height: width, AuthorOrigin: cliff.Vec2{-1024, -1024}})
	if e != nil {
		t.Fatal(e)
	}
	snapshot := cliff.GroundSnapshot{Stamp: cliff.GroundStamp{DocumentID: "doc-1", Revision: 1, SourceSHA: sha256.Sum256(body)}, Ground: height.Ground(), View: water.GroundView{Width: width, Height: width, Points: points, Deformation: water.GroundDeformationInactive}}
	// R25独立full夹具显式绑定真实28B；旧legacy/ramp夹具原域保持。
	if len(ramp) > 1 && ramp[1] {
		native, e := water.CompileNativePoints(water.NativePointColdInput{SourceSHA: sha256.Sum256(body), Width: width, Height: width, CenterX: -1024, CenterY: -1024, GroundCount: 1, DiskPoints: points, Limits: water.NativePointLimits{MaxOwnedBytes: 512 << 20, MaxWorkSteps: 1 << 24}})
		if e != nil {
			t.Fatal(e)
		}
		if e = doc.BindNativePoints("doc-1", 1, native); e != nil {
			t.Fatal(e)
		}
		snapshot.View.Native = native
	}
	limits := cliff.Limits{MaxOwnedBytes: 512 << 20, MaxExportBytes: 512 << 20}
	input := cliff.SelectionInput{Layout: layout, Snapshot: snapshot, GroundIDs: []cliff.FourCC{cliff.FourCC(groundID)}, CliffIDs: []cliff.FourCC{cliff.FourCC(cliffID)}, Profile: cliff.KKWEEditorPreviewProfile(), Limits: limits}
	planSelection, compileCold := cliff.PlanSelection, cliff.CompileCold
	compileBlight := blight.CompileCold
	logicalCold := len(ramp) > 0 && ramp[0]
	if logicalCold {
		planSelection, compileCold, compileBlight = cliff.PlanLogicalSelection, cliff.CompileLogicalCold, blight.CompileLogicalCold
	}
	plan, e := planSelection(input)
	if e != nil {
		t.Fatal(e)
	}
	var initialRows []cliff.CliffTypeRow
	for _, r := range plan.RequiredCliffTypes() {
		initialRows = append(initialRows, cliff.CliffTypeRow{PaletteIndex: r.PaletteIndex, ID: r.ID, ModelStem: `Cliffs\Cliffs`, RampStem: `CliffTrans\CliffTrans`, GroundTile: cliff.CliffTileField{Kind: cliff.CliffTileID, ID: input.GroundIDs[0]}, UpperTile: cliff.CliffTileField{Kind: cliff.CliffTileID, ID: input.GroundIDs[0]}})
	}
	selected, e := cliff.BeginSelection(plan, initialRows)
	for e == nil && selected.Selection == nil {
		answers := make([]cliff.ModelPresence, len(selected.Probes))
		for j, probe := range selected.Probes {
			answers[j] = cliff.ModelPresence{ProbeID: probe.ID, Path: probe.Path}
		}
		selected, e = cliff.AdvanceSelection(selected.Cursor, answers)
	}
	if e != nil || selected.Selection == nil {
		t.Fatal(e)
	}
	surface, e := compileCold(cliff.ColdInput{Layout: layout, Snapshot: snapshot, Selection: selected.Selection, Limits: limits})
	if e != nil {
		t.Fatal(e)
	}
	full, e := cliff.PlanTopologyCatalog(cliff.TopologyCatalogInput{Initial: input, InitialSelection: selected.Selection, Height: height, SourceKey: cliff.Key{2}})
	if e != nil {
		t.Fatal(e)
	}
	step, e := cliff.BeginTopologyCatalog(full, []cliff.CliffTypeRow{{ID: input.CliffIDs[0], ModelStem: `Cliffs\Cliffs`, RampStem: `CliffTrans\CliffTrans`, GroundTile: cliff.CliffTileField{Kind: cliff.CliffTileID, ID: input.GroundIDs[0]}, UpperTile: cliff.CliffTileField{Kind: cliff.CliffTileID, ID: input.GroundIDs[0]}}})
	for e == nil && step.Selection == nil {
		p := step.Probes[0]
		step, e = cliff.AdvanceTopologyCatalog(step.Cursor, cliff.ModelPresence{ProbeID: p.ID, Path: p.Path})
	}
	if e != nil {
		t.Fatal(e)
	}
	catalog, e := cliff.CompileTopologyCatalog(step.Selection, cliff.TopologyCatalogResources{GroundIDs: step.Selection.RequiredGroundIDs(), SourceKey: cliff.Key{2}, OwnedBytes: 1 << 20})
	if e != nil {
		t.Fatal(e)
	}
	layers, e := special.CompileLayerState(special.LayerInput{Width: width, Height: width, Point: func(id uint32) ([7]byte, error) { return points[id], nil }, Limits: special.LayerLimits{MaxOwnedBytes: 512 << 20, MaxValidationPoints: 16777216}})
	if e != nil {
		t.Fatal(e)
	}
	surface, e = cliff.BindTopology(surface, cliff.TopologyBindInput{Catalog: catalog, Layers: layers, Snapshot: snapshot, Limits: limits})
	if e != nil {
		t.Fatal(e)
	}
	if logicalCold {
		surface, e = cliff.ColdSchedule(surface, limits)
		if e != nil {
			t.Fatal(e)
		}
	}
	definition, e := blight.CompileDefinition(blight.DefinitionInput{ResourceKey: blight.Key{3}, UVQualityCache: 1})
	if e != nil {
		t.Fatal(e)
	}
	bstate, e := compileBlight(blight.ColdInput{Definition: definition, Surface: surface, Ground: snapshot, Limits: blight.Limits{MaxPoints: 289, MaxQuads: 256, MaxOwnedBytes: 512 << 20, MaxExportBytes: 512 << 20}})
	if e != nil {
		t.Fatal(e)
	}
	if e = doc.BindPathingRules(editdoc.PathingRules{DocID: "doc-1", Revision: 1, ID: "mcp-pathing", Bounds: [4][2]float32{{-1024, -1024}, {1024, -1024}, {-1024, 1024}, {1024, 1024}}, Ground: []editdoc.GroundPathingRule{{ID: groundID, Buildable: 1, Walkable: 1, Flyable: 1}}, Water: editdoc.WaterPathingRule{Present: true, DeepLevelPathing: 64}}); e != nil {
		t.Fatal(e)
	}
	var materials *editdoc.MaterialUniverse
	if len(ramp) > 0 && ramp[0] {
		rows := []editdoc.GroundMaterialRule{}
		for _, id := range [][4]byte{groundID, {'L', 'd', 'r', 'o'}} {
			rows = append(rows, editdoc.GroundMaterialRule{ID: id, Buildable: 1, Walkable: 1, Flyable: 1, BlightPriority: 1, SourceKey: [32]byte{1}, ObjectKey: [32]byte{2}, TextureKey: [32]byte{3}, ProfileKey: [32]byte{4}})
		}
		materials, e = editdoc.NewMaterialUniverse(editdoc.MaterialUniverseInput{RulesID: rules.ID, SourceKey: [32]byte{5}, Rows: rows, MaxOwnedBytes: 1 << 20})
		if e != nil {
			t.Fatal(e)
		}
	}
	if e = doc.BindTerrainRuntime(editdoc.TerrainRuntimeBinding{Materials: materials, ScheduleEnabled: materials != nil, DocID: "doc-1", Revision: 1, Catalog: catalog, Surface: surface, Blight: bstate, CliffRules: editdoc.CliffBrushRules{CatalogKey: catalog.Info().Key, Height: height, SourceKey: [32]byte{2}}, Limits: editdoc.TerrainRuntimeLimits{MaxOwnedBytes: 512 << 20, MaxExportBytes: 512 << 20, MaxWorkSteps: 16777216, MaxTraceBytes: 32 << 20}}); e != nil {
		t.Fatal(e)
	}
	q := &r10MCPQueue{fakeController: newFakeController(), doc: doc, materials: materials, rules: rules.ID, cliff: cliffID, queue: make(chan r10MCPWork, 8), done: make(chan struct{}), jobs: map[string]app.Job{}}
	go q.run()
	t.Cleanup(func() { close(q.queue); <-q.done; _ = doc.Close() })
	s, e := Start(q, Options{ProjectDir: testProject(t)})
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s, q
}

func r10MCPCall(s *Server, body string, change ...func(*http.Request)) *httptest.ResponseRecorder {
	r := httptest.NewRequest(http.MethodPost, s.URL()+"/mcp", strings.NewReader(body))
	r.RemoteAddr = "127.0.0.1:1234"
	r.Header.Set("Authorization", "Bearer "+s.token)
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("Accept", "application/json, text/event-stream")
	r.Header.Set("MCP-Protocol-Version", mcpProtocolVersion)
	for _, f := range change {
		f(r)
	}
	w := httptest.NewRecorder()
	s.serve(w, r)
	return w
}
func r10Tool(t *testing.T, s *Server, name string, args any) json.RawMessage {
	t.Helper()
	body, e := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": "call", "method": "tools/call", "params": map[string]any{"name": name, "arguments": args}})
	if e != nil {
		t.Fatal(e)
	}
	w := r10MCPCall(s, string(body))
	var response struct {
		Error  *mcpError `json:"error"`
		Result struct {
			Structured json.RawMessage `json:"structuredContent"`
			IsError    bool            `json:"isError"`
		} `json:"result"`
	}
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &response) != nil || response.Error != nil || response.Result.IsError {
		t.Fatal("MCP工具失败", w.Code, w.Body.String())
	}
	return response.Result.Structured
}
func r10QueueJob(t *testing.T, s *Server, q *r10MCPQueue, cmd app.Command) app.Job {
	t.Helper()
	raw := r10Tool(t, s, "v3_command", cmd)
	var job app.Job
	if json.Unmarshal(raw, &job) != nil || job.ID == "" {
		t.Fatal("没有真实入队Job")
	}
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		j, _ := q.Job(job.ID)
		if j.Status != "queued" {
			if j.Status == "failed" {
				t.Fatal(j.Error)
			}
			var out app.Job
			if json.Unmarshal(r10Tool(t, s, "v3_job", map[string]any{"id": job.ID}), &out) != nil || out.Status != j.Status {
				t.Fatal("Job查询不沿真实执行")
			}
			return out
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("真实测试队列未完成")
	return app.Job{}
}

func TestR10MCPDiscoveryAndTerrainCommandsUseRealQueue(t *testing.T) {
	s, q := r10MCPServer(t)
	w := r10MCPCall(s, `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-11-25","capabilities":{},"clientInfo":{"name":"test","version":"1"}}}`)
	if w.Code != 200 || !bytes.Contains(w.Body.Bytes(), []byte(mcpProtocolVersion)) {
		t.Fatal(w.Body.String())
	}
	w = r10MCPCall(s, `{"jsonrpc":"2.0","method":"notifications/initialized"}`)
	if w.Code != 202 || w.Body.Len() != 0 {
		t.Fatal("initialized通知未202")
	}
	w = r10MCPCall(s, `{"jsonrpc":"2.0","id":"list","method":"tools/list","params":{}}`)
	var list struct {
		Result struct {
			Tools []mcpTool `json:"tools"`
		} `json:"result"`
	}
	if json.Unmarshal(w.Body.Bytes(), &list) != nil || len(list.Result.Tools) != 17 {
		t.Fatal(w.Body.String())
	}
	for n, name := range []string{"v3_regions", "v3_cameras", "v3_special_read", "v3_special_choices", "v3_state", "v3_cliff_choices", "v3_terrain_read", "v3_command", "v3_job", "v3_terrain_choices", "v3_object_catalog", "v3_units", "v3_placements", "v3_profiles", "v3_pathing", "v3_camera", "v3_capture"} {
		if list.Result.Tools[n].Name != name {
			t.Fatal("工具目录顺序/发现不符")
		}
	}
	validPrepare := `{"ID":"prepare-shape","Action":"profile.prepare","DocID":"doc-1","ExpectedRevision":1,"ProfilePrepare":{"TypeID":[83,48,48,48],"Variation":0}}`
	preparedCommand, err := decodeRawCommand(json.RawMessage(validPrepare))
	if err != nil || preparedCommand.ProfilePrepare == nil || preparedCommand.ProfilePrepare.TypeID != ([4]byte{'S', '0', '0', '0'}) || s.validateCommand(preparedCommand) != nil {
		t.Fatal("对象准备typed入口不可达", err)
	}
	for _, body := range []string{
		strings.Replace(validPrepare, `[83,48,48,48]`, `[83,48,48]`, 1),
		strings.Replace(validPrepare, `[83,48,48,48]`, `[83,48,48,48,49]`, 1),
		strings.Replace(validPrepare, `[83,48,48,48]`, `[83,48,null,48]`, 1),
		strings.Replace(validPrepare, `"Variation":0`, `"Variation":null`, 1),
		strings.Replace(validPrepare, `,"Variation":0`, ``, 1),
		strings.Replace(validPrepare, `"ProfilePrepare":{`, `"Edit":null,"ProfilePrepare":{`, 1),
		`{"ID":"wrong-arm","Action":"undo","DocID":"doc-1","ExpectedRevision":1,"ProfilePrepare":null}`,
	} {
		if _, err := decodeRawCommand(json.RawMessage(body)); err == nil {
			t.Fatal("对象准备固定数组或typed互斥未拒绝", body)
		}
	}
	state := r10Tool(t, s, "v3_state", map[string]any{})
	if !bytes.Contains(state, []byte(q.rules)) {
		t.Fatal("RulesID不能真实发现")
	}
	choices := r10Tool(t, s, "v3_cliff_choices", map[string]any{"docId": "doc-1", "expectedRevision": 1, "offset": 0, "limit": 1})
	if !bytes.Contains(choices, []byte(`"TopologyPrepared":true`)) {
		t.Fatal(string(choices))
	}
	read := func(rev uint64) editdoc.TerrainView {
		var v editdoc.TerrainView
		if json.Unmarshal(r10Tool(t, s, "v3_terrain_read", map[string]any{"docId": "doc-1", "expectedRevision": rev, "rect": []int{0, 0, 16, 16}}), &v) != nil {
			t.Fatal("真实ReadTerrain解码失败")
		}
		return v
	}
	before := read(1)
	r10QueueJob(t, s, q, app.Command{ID: "b", Action: "brush.begin", DocID: "doc-1", ExpectedRevision: 1, BrushBegin: &editdoc.BrushBegin{StrokeID: "stroke", Tool: editdoc.BrushCliff, RulesID: q.rules, Size: 1, Shape: editdoc.BrushSquare, Cliff: &editdoc.CliffBrush{CliffID: q.cliff, Operation: editdoc.CliffRaiseOne}}})
	j := r10QueueJob(t, s, q, app.Command{ID: "s1", Action: "brush.stamp", DocID: "doc-1", ExpectedRevision: 1, BrushStamp: &editdoc.BrushStamp{StrokeID: "stroke", Sequence: 1, World: [2]float64{32, 32}}})
	if j.Status != "author_committed" || j.Receipt != nil || j.Delta == nil || len(j.Delta.Points) != 9 {
		t.Fatal("接纳冒呈现或真实九点未贯通", j)
	}
	after := read(2)
	if len(before.Points) != 289 || after.Points[144][6] != 3 || before.Points[144][6] != 0xf2 {
		t.Fatal("读前/后未沿真实作者")
	}
	for n, v := range after.Points {
		x, y := n%17, n/17
		inside := x >= 7 && x <= 9 && y >= 7 && y <= 9
		if !inside && v != before.Points[n] {
			t.Fatal("独立九点允许域外变化")
		}
		if inside && (v[0] != 0 || v[1] != 32 || v[2] != 0 || v[3] != 0 || v[4] != 0 || v[5]&31 != 11) {
			t.Fatal("独立保留位失败")
		}
	}
	j = r10QueueJob(t, s, q, app.Command{ID: "s2", Action: "brush.stamp", DocID: "doc-1", ExpectedRevision: 2, BrushStamp: &editdoc.BrushStamp{StrokeID: "stroke", Sequence: 2, World: [2]float64{32, 32}}})
	if !j.Noop || j.Revision != 2 {
		t.Fatal("同world无hit仍必须实发且Noop")
	}
	r10QueueJob(t, s, q, app.Command{ID: "e", Action: "brush.end", DocID: "doc-1", ExpectedRevision: 2, BrushEnd: &editdoc.BrushEnd{StrokeID: "stroke", LastSequence: 2}})
	if q.accepted != 4 {
		t.Fatal("没有恰好四次真实入队", q.accepted)
	}
}

func TestR10MCPStrictEnvelopeSessionAndBoundedResults(t *testing.T) {
	s, q := r10MCPServer(t)
	initial := q.doc.State()
	// Token遍历有自己的64层门；不等待之后typed Decode的更大内部scanner上限。
	nested := strings.Repeat("[", commandJSONMaxDepth) + "0" + strings.Repeat("]", commandJSONMaxDepth)
	deepCommand := `{"ID":"deep","Action":"edit","Edit":` + nested + `}`
	if _, err := decodeRawCommand(json.RawMessage(deepCommand)); err == nil || !strings.Contains(err.Error(), "嵌套超过64层") {
		t.Fatal("共同Command遍历未在小型明确嵌套上限拒绝", err)
	}
	deepReply := r10MCPCall(s, `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"v3_command","arguments":`+deepCommand+`}}`)
	if deepReply.Code != 200 || !bytes.Contains(deepReply.Body.Bytes(), []byte(`"isError":true`)) || !bytes.Contains(deepReply.Body.Bytes(), []byte("嵌套超过64层")) {
		t.Fatal("实际MCP Command未保嵌套业务拒绝", deepReply.Code, deepReply.Body.String())
	}
	// 这些是原协议保留的任意RawMessage正文，不采用Go Command字段的折叠语义。
	metaInitialize := r10MCPCall(s, `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-11-25","capabilities":{"Mode":1,"mode":2},"clientInfo":{"name":"test"},"_meta":{"World":1,"world":2}}}`)
	if metaInitialize.Code != 200 || bytes.Contains(metaInitialize.Body.Bytes(), []byte(`"error"`)) {
		t.Fatal("Command唯一性误约束initialize RawMessage", metaInitialize.Body.String())
	}
	metaPing := r10MCPCall(s, `{"jsonrpc":"2.0","id":1,"method":"ping","params":{"_meta":{"World":1,"world":2,"nested":`+nested+`}}}`)
	if metaPing.Code != 200 || bytes.Contains(metaPing.Body.Bytes(), []byte(`"error"`)) {
		t.Fatal("Command唯一性或64层门泄入_meta", metaPing.Body.String())
	}
	for _, arguments := range []string{
		`{"ID":"bad-null","Action":"brush.stamp","DocID":"doc-1","ExpectedRevision":1,"BrushStamp":{"StrokeID":"x","Sequence":1,"World":[null,32]}}`,
		`{"ID":"bad-null-id","Action":"brush.begin","DocID":"doc-1","ExpectedRevision":1,"BrushBegin":{"StrokeID":"x","Tool":"cliff","Size":1,"Shape":"square","RulesID":"mcp-real-rules","Cliff":{"CliffID":[67,76,null,105],"Operation":3}}}`,
		`{"ID":"bad-duplicate","Action":"brush.stamp","DocID":"doc-1","ExpectedRevision":1,"BrushStamp":{"StrokeID":"x","Sequence":1,"World":[1,2],"world":[3,4,5]}}`,
		`{"ID":"bad-duplicate-id","Action":"brush.begin","DocID":"doc-1","ExpectedRevision":1,"BrushBegin":{"StrokeID":"x","Tool":"cliff","Size":1,"Shape":"square","RulesID":"mcp-real-rules","Cliff":{"CliffID":[67,76,100,105],"cliffid":[1,2,3,4,5],"Operation":3}}}`,
	} {
		w := r10MCPCall(s, `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"v3_command","arguments":`+arguments+`}}`)
		if w.Code != 200 || !bytes.Contains(w.Body.Bytes(), []byte(`"error"`)) && !bytes.Contains(w.Body.Bytes(), []byte(`"isError":true`)) {
			t.Fatal("共同解码未拒元素null/重复字段", w.Code, w.Body.String())
		}
	}
	for _, body := range []string{`[]`, `{"jsonrpc":"2.0","id":null,"method":"ping"}`, `{"jsonrpc":"1.0","id":1,"method":"ping"}`, `{"jsonrpc":"2.0","id":1,"method":"ping","unknown":1}`, `{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{"cursor":"more"}}`, `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"not_a_tool","arguments":{}}}`} {
		w := r10MCPCall(s, body)
		if w.Code != 200 || !bytes.Contains(w.Body.Bytes(), []byte(`"error"`)) {
			t.Fatal("坏包络未协议错误", w.Code, w.Body.String())
		}
	}
	for _, args := range []map[string]any{{"docId": "other", "expectedRevision": 1, "rect": []int{0, 0, 1, 1}}, {"docId": "doc-1", "expectedRevision": 2, "rect": []int{0, 0, 1, 1}}, {"docId": "doc-1", "expectedRevision": 1, "rect": []int{0, 0, 64, 64}}, {"docId": "doc-1", "expectedRevision": 1, "rect": []int{0, 0, 1}}} {
		b, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 1, "method": "tools/call", "params": map[string]any{"name": "v3_terrain_read", "arguments": args}})
		w := r10MCPCall(s, string(b))
		if !bytes.Contains(w.Body.Bytes(), []byte(`"isError":true`)) {
			t.Fatal("边界/CAS未工具错误", w.Body.String())
		}
	}
	for _, test := range []struct {
		change func(*http.Request)
		status int
	}{{func(r *http.Request) { r.Header.Del("Authorization") }, 401}, {func(r *http.Request) { r.Header.Set("Origin", "null") }, 403}, {func(r *http.Request) { r.Method = "GET" }, 405}, {func(r *http.Request) { r.Header.Del("Accept") }, 406}} {
		w := r10MCPCall(s, `{"jsonrpc":"2.0","id":1,"method":"ping"}`, test.change)
		if w.Code != test.status {
			t.Fatal(w.Code, test.status)
		}
	}
	w := r10MCPCall(s, `{"jsonrpc":"2.0","id":1,"method":"ping"}`, func(r *http.Request) { r.Header.Set("MCP-Protocol-Version", "wrong") })
	if !bytes.Contains(w.Body.Bytes(), []byte(`"error"`)) {
		t.Fatal("版本头未核")
	}
	// 无客户端session注册表；每次请求自行携带协商版本，可无状态处理正常生命周期。
	w = r10MCPCall(s, `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"future","capabilities":{},"clientInfo":{"name":"test"}}}`)
	if !bytes.Contains(w.Body.Bytes(), []byte(mcpProtocolVersion)) {
		t.Fatal("未返回唯一支持版本")
	}
	w = r10MCPCall(s, `{"jsonrpc":"2.0","id":1,"method":"ping"}`)
	if w.Code != 200 || bytes.Contains(w.Body.Bytes(), []byte(`"error"`)) {
		t.Fatal("无状态正常ping失败")
	}
	if q.doc.State() != initial || q.accepted != 0 {
		t.Fatal("只读/失败MCP改变作者或入队")
	}
	w = r10MCPCall(s, strings.Repeat(" ", limits.RequestBytes+1))
	if w.Code != http.StatusRequestEntityTooLarge {
		t.Fatal("MCP正文没有共用1MiB门", w.Code)
	}
	q.fakeController.mu.Lock()
	q.fakeController.state.LastError = strings.Repeat("界", limits.JSONBytes/2)
	q.fakeController.mu.Unlock()
	w = r10MCPCall(s, `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"v3_state","arguments":{}}}`)
	if w.Code != http.StatusRequestEntityTooLarge || w.Body.Len() > 4096 {
		t.Fatal("MCP结果没有共用2MiB门", w.Code, w.Body.Len())
	}
	for _, tool := range mcpTools() {
		b, _ := json.Marshal(tool)
		if len(b) > 64<<10 || bytes.Contains(b, []byte(s.token)) || bytes.Contains(b, []byte(`"required":null`)) {
			t.Fatal("schema越界/泄密/非法空required")
		}
	}
}

// MCP薄适配只核typed发现/CAS；完整生产分页所有权另由app主验证。
func (q *r10MCPQueue) ReadTerrainChoices(doc string, rev uint64, subject string, offset, limit int) (app.TerrainChoicesSnapshot, error) {
	snap, err := q.doc.ReadTerrainPalette(rev)
	if err != nil {
		return app.TerrainChoicesSnapshot{}, err
	}
	if doc != snap.DocID || offset < 0 || limit < 1 || limit > 256 {
		return app.TerrainChoicesSnapshot{}, editdoc.ErrRevisionConflict
	}
	out := app.TerrainChoicesSnapshot{DocID: doc, Revision: rev, RulesID: snap.RulesID, Subject: subject, Ready: true, MaterialUniverseKey: cliff.Key(snap.UniverseKey), CurrentPaletteKey: snap.CurrentPaletteKey, Offset: uint32(offset), Choices: []app.TerrainChoice{}}
	if subject == "ramp_entries" {
		values := []app.TerrainChoice{{Entry: editdoc.RampNative}, {Entry: editdoc.RampComposite, MaterialKinds: []editdoc.RampMaterialKind{editdoc.RampKeep, editdoc.RampGround, editdoc.RampBlight, editdoc.RampNothing, editdoc.RampUnnothing}}}
		out.Total = 2
		if offset > 2 {
			return out, editdoc.ErrInvalidEdit
		}
		out.Choices = values[offset:min(2, offset+limit)]
		return out, nil
	}
	if subject != "ramp_materials" {
		return out, editdoc.ErrInvalidEdit
	}
	rows := q.materials.Rows()
	out.Total = uint32(len(rows))
	if offset > len(rows) {
		return out, editdoc.ErrInvalidEdit
	}
	for _, row := range rows[offset:min(len(rows), offset+limit)] {
		id := row.ID
		out.Choices = append(out.Choices, app.TerrainChoice{GroundID: &id, GroundSelectable: !editdoc.RampGroundReserved(id), SourceKey: row.SourceKey, ObjectKey: row.ObjectKey, TextureKey: row.TextureKey, ProfileKey: row.ProfileKey})
	}
	return out, nil
}

func TestR11MCPRampDiscoveryAndCommandsUseRealQueue(t *testing.T) {
	s, q := r10MCPServer(t, true)
	raw := r10Tool(t, s, "v3_terrain_choices", map[string]any{"docId": "doc-1", "expectedRevision": 1, "subject": "ramp_entries", "offset": 0, "limit": 2})
	var entries app.TerrainChoicesSnapshot
	if json.Unmarshal(raw, &entries) != nil || len(entries.Choices) != 2 || len(entries.Choices[1].MaterialKinds) != 5 || entries.CurrentPaletteKey == (cliff.Key{}) {
		t.Fatal("真实Doc目录无法发现", string(raw))
	}
	if w := call(s, "GET", "/v1/terrain-choices?docId=doc-1&expectedRevision=1&subject=ramp_materials&offset=0&limit=2", nil); w.Code != 200 || !bytes.Contains(w.Body.Bytes(), []byte(`"Ready":true`)) {
		t.Fatal("REST/MCP未同typed来源", w.Body.String())
	}
	begin := app.Command{ID: "r11-b", Action: "brush.begin", DocID: "doc-1", ExpectedRevision: 1, BrushBegin: &editdoc.BrushBegin{StrokeID: "r11", Tool: editdoc.BrushRamp, RulesID: q.rules, Ramp: &editdoc.RampBrush{Entry: editdoc.RampNative}}}
	if j := r10QueueJob(t, s, q, begin); j.Status != "completed" || j.Receipt != nil {
		t.Fatal("Begin被冒真实帧", j)
	}
	cmd := app.Command{ID: "r11-s", Action: "brush.stamp", DocID: "doc-1", ExpectedRevision: 1, BrushStamp: &editdoc.BrushStamp{StrokeID: "r11", Sequence: 1, World: [2]float64{-480, -480}}}
	stamp := r10QueueJob(t, s, q, cmd)
	if stamp.Revision != 2 || stamp.Status != "author_committed" || stamp.Delta == nil || len(stamp.Delta.Points) != 3 || stamp.Receipt != nil {
		t.Fatal("真实作者队列未执行或冒Controller/GPU", stamp)
	}
	for _, point := range stamp.Delta.Points {
		if point.Y != 4 || point.X < 3 || point.X > 5 || point.After[4]&31 != 31 {
			t.Fatal("独立native0/F三点错误", point)
		}
	}
	replay := r10QueueJob(t, s, q, cmd)
	if !replay.Replayed || q.doc.State().Revision != 2 {
		t.Fatal("重放再抽/再执行", replay)
	}
	r10QueueJob(t, s, q, app.Command{ID: "r11-e", Action: "brush.end", DocID: "doc-1", ExpectedRevision: 2, BrushEnd: &editdoc.BrushEnd{StrokeID: "r11", LastSequence: 1}})
	for _, args := range []string{`{"docId":"doc-1","expectedRevision":1,"subject":"ramp_entries","offset":0,"limit":1}`, `{"docId":"doc-1","expectedRevision":2,"subject":"ramp_entries","limit":1}`, `{"docId":"doc-1","expectedRevision":2,"subject":"ramp_entries","offset":0,"limit":1,"resident":[1]}`} {
		w := r10MCPCall(s, `{"jsonrpc":"2.0","id":7,"method":"tools/call","params":{"name":"v3_terrain_choices","arguments":`+args+`}}`)
		if !bytes.Contains(w.Body.Bytes(), []byte(`"isError":true`)) {
			t.Fatal("CAS/完整参数/私有字段未拒", w.Body.String())
		}
	}
}

func TestR25MCPCompositeDiscoveryAndCommandsUseRealQueue(t *testing.T) {
	s, q := r10MCPServer(t, true, true)
	tools := mcpTools()
	if len(tools) != 17 {
		t.Fatal("组合错误增加工具数量", len(tools))
	}
	schema, e := json.Marshal(tools)
	if e != nil || !bytes.Contains(schema, []byte(`"const":"composite"`)) || !bytes.Contains(schema, []byte(`"Structure"`)) {
		t.Fatal("MCP缺第四Begin arm", e)
	}
	begin := app.Command{ID: "r25-b", Action: "brush.begin", DocID: "doc-1", ExpectedRevision: 1, BrushBegin: &editdoc.BrushBegin{StrokeID: "r25", Tool: editdoc.BrushComposite, RulesID: q.rules, Size: 1, Shape: editdoc.BrushSquare, Composite: &editdoc.CompositeBrush{Structure: editdoc.CompositeStructure{Kind: editdoc.CompositeNone}, Material: editdoc.RampMaterial{Kind: editdoc.RampNothing}}}}
	r10QueueJob(t, s, q, begin)
	stamp := app.Command{ID: "r25-s", Action: "brush.stamp", DocID: "doc-1", ExpectedRevision: 1, BrushStamp: &editdoc.BrushStamp{StrokeID: "r25", Sequence: 1, World: [2]float64{64, 64}}}
	job := r10QueueJob(t, s, q, stamp)
	if job.Revision != 2 || job.Noop {
		t.Fatal("共同队列没有真正作者提交", job)
	}
	memo := r10QueueJob(t, s, q, stamp)
	if !memo.Replayed || memo.Revision != 2 {
		t.Fatal("真实memo重新执行", memo)
	}
	r10QueueJob(t, s, q, app.Command{ID: "r25-e", Action: "brush.end", DocID: "doc-1", ExpectedRevision: 2, BrushEnd: &editdoc.BrushEnd{StrokeID: "r25", LastSequence: 1}})
	if !q.doc.State().CanUndo {
		t.Fatal("公网真实组合没有一项history")
	}
}
