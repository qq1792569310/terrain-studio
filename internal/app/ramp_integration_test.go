package app

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"reflect"
	"testing"
	"time"

	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/sceneimport"
	"terrainstudiokaijuv3/internal/war3/blight"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/water"
)

// 只有作者／纹理／有界目录，不借旧fixture先跑全图PN或旧冷几何。
func r11UnbuiltFixture(sizes ...int) *sceneimport.Prepared {
	width := 17
	if len(sizes) != 0 {
		width = sizes[0]
	}
	origin := -float32(width-1) * 64
	id := [4]byte{'T', 'E', 'S', 'T'}
	p := &sceneimport.Prepared{Terrain: editdoc.TerrainSeed{Width: width, Height: width, CenterX: origin, CenterY: origin, GroundIDs: [][4]byte{id}}, GroundBytes: make([]byte, width*width*7), Placements: map[editdoc.Handle]editdoc.Placement{}, Rules: editdoc.BrushRules{ID: "fixture-rules", MaxHeight: 1234}}
	p.Scene = render.InitialScene{DocID: "doc", Revision: 1, ModelState: render.ModelState{DocID: "doc", SimulationRevision: 1}, GroundProfile: render.DefaultGroundProfile(), Terrain: render.TerrainSource{Width: uint32(width), Height: uint32(width), Center: [2]float32{origin, origin}, GroundTiles: []uint32{binary.LittleEndian.Uint32(id[:])}, Points: make([][7]byte, width*width)}}
	for n := range p.Scene.Terrain.Points {
		p.Scene.Terrain.Points[n] = [7]byte{0, 0x20, 0, 0, 0, 0, 2}
		copy(p.GroundBytes[n*7:], p.Scene.Terrain.Points[n][:])
	}
	p.Terrain.Points = bytes.Clone(p.GroundBytes)
	texture := render.AssetKey{1}
	p.Scene.Textures = []render.TextureAsset{{Key: texture, Sampling: render.SamplingNativeGroundSingleLevel, Levels: []rendering.TextureMipRGBA{{Width: 4, Height: 4, Pixels: bytes.Repeat([]byte{255, 255, 255, 255}, 16)}}}}
	p.Scene.Ground = []render.GroundTexture{{TileID: binary.LittleEndian.Uint32(id[:]), Texture: texture, Columns: 4}}
	cells := uint64((width - 1) * (width - 1))
	nodes := cells*4 - 1
	surfaceBytes := nodes*80 + cells*8 + 128
	catalogBytes := surfaceBytes + 64 + 256
	key := render.AssetKey{91}
	p.Cliffs = &sceneimport.PreparedCliffs{CatalogHash: key, CatalogBytes: catalogBytes, SurfaceIndexBytes: surfaceBytes, SurfaceNodeCapacity: uint32(nodes)}
	p.Scene.Cliffs = &render.CliffSource{Key: key, ColdCatalogBytes: catalogBytes, Profile: render.DefaultCliffProfile(), RuntimeGround: append([]render.GroundTexture(nil), p.Scene.Ground...), RuntimeGroundObjects: []cliff.TextureObjectKey{{2}}}
	return p
}

// 明示人工资源身份的紧凑荒芜；R11 fixture不先生成全图几何再转调度根。
func r11LogicalBlight(t *testing.T, p *sceneimport.Prepared) {
	t.Helper()
	profile := render.DefaultBlightProfile(p.Scene.GroundProfile)
	binding := render.BlightTextureBinding{Texture: render.AssetKey{97}, SourceKey: render.LogicalSourceKey{98}, NativeSamplerFlags: 14}
	key, err := render.BlightResourceKey(binding, render.BlightOrdinary, false, profile)
	if err != nil {
		t.Fatal(err)
	}
	definition, err := blight.CompileDefinition(blight.DefinitionInput{ResourceKey: key, UVQualityCache: p.Scene.GroundProfile.UVQualityCache})
	if err != nil {
		t.Fatal(err)
	}
	layout := p.Cliffs.State.Layout().Info()
	state, err := blight.CompileLogicalCold(blight.ColdInput{Definition: definition, Surface: p.Cliffs.State, Ground: cliff.GroundSnapshot{Stamp: p.Cliffs.State.Info().GroundStamp, Ground: p.Cliffs.Ground, View: water.GroundView{Width: p.Scene.Terrain.Width, Height: p.Scene.Terrain.Height, Points: p.Scene.Terrain.Points, Native: p.Scene.NativePoints, Deformation: water.GroundDeformationInactive}}, Limits: blight.Limits{MaxPoints: uint64(layout.Width) * uint64(layout.Height), MaxQuads: uint64(layout.CellWidth) * uint64(layout.CellHeight), MaxOwnedBytes: 1 << 24, MaxExportBytes: 1 << 24}})
	if err != nil {
		t.Fatal(err)
	}
	p.Scene.Blight = &render.BlightSource{Definition: definition, State: state, Texture: binding, Outcome: render.BlightOrdinary, Profile: profile}
	p.Scene.Environment = render.EnvironmentState{Revision: 7, ShowBlight: false}
	p.Blight = &sceneimport.PreparedBlight{CatalogHash: render.AssetKey{99}, Definition: definition, State: state, Manifest: sceneimport.BlightManifest{Binding: binding, Outcome: render.BlightOrdinary, Profile: profile}}
	p.Scene.Textures = append(p.Scene.Textures, render.TextureAsset{Key: binding.Texture, Sampling: render.SamplingNativeBlight, NativeSamplerFlags: 14, RepeatU: true, RepeatV: true, Levels: []rendering.TextureMipRGBA{{Width: 1, Height: 1, Pixels: []byte{255, 255, 255, 255}}}})
}

// 有界受信CPU夹具；人工源键明确不承担真实客户端资产/GPU证据。
func r11InstallFixtureMaterials(t *testing.T, p *sceneimport.Prepared) {
	t.Helper()
	asset := p.Scene.Textures[0]
	h := sha256.New()
	_ = binary.Write(h, binary.LittleEndian, uint32(0))
	_ = binary.Write(h, binary.LittleEndian, uint32(len(asset.Levels)))
	for _, level := range asset.Levels {
		_ = binary.Write(h, binary.LittleEndian, level.Width)
		_ = binary.Write(h, binary.LittleEndian, level.Height)
		h.Write(level.Pixels)
	}
	pixels := h.Sum(nil)
	h.Reset()
	h.Write(pixels)
	_ = binary.Write(h, binary.LittleEndian, p.Scene.Ground[0].SourceMip)
	profile := p.Scene.GroundProfile
	h.Write([]byte{byte(render.SamplingNativeGroundSingleLevel), byte(profile.Target), profile.TextureQuality, profile.UVQualityCache})
	_ = binary.Write(h, binary.LittleEndian, profile.LegacyMaxDimension)
	var texture render.AssetKey
	copy(texture[:], h.Sum(nil))
	p.Scene.Textures[0].Key = texture
	p.Scene.Ground[0].Texture = texture
	base := p.Terrain.GroundIDs[0]
	ids := [][4]byte{base, {'L', 'd', 'r', 'o'}}
	rows := make([]editdoc.GroundMaterialRule, 2)
	bindings := make([]render.TopologyGroundBinding, 2)
	for j, id := range ids {
		rows[j] = editdoc.GroundMaterialRule{ID: id, Buildable: 1, Walkable: 1, Flyable: 1, BlightPriority: 2 - int32(j), SourceKey: [32]byte{3}, ObjectKey: [32]byte{2}, TextureKey: [32]byte(p.Scene.Ground[0].Texture), ProfileKey: [32]byte{4}}
		g := p.Scene.Ground[0]
		g.TileID = binary.LittleEndian.Uint32(id[:])
		bindings[j] = render.TopologyGroundBinding{Ground: g, ObjectKey: cliff.TextureObjectKey{2}, SourceKey: render.LogicalSourceKey{3}, ProfileKey: render.LogicalSourceKey{4}}
	}
	u, err := editdoc.NewMaterialUniverse(editdoc.MaterialUniverseInput{RulesID: p.Rules.ID, SourceKey: [32]byte{7}, Rows: rows, MaxOwnedBytes: 1 << 20})
	if err != nil {
		t.Fatal(err)
	}
	p.Ramp = &sceneimport.PreparedRamp{Universe: u, Bindings: bindings}
	p.Scene.TerrainMaterials = &render.TerrainMaterialState{Universe: u, PaletteKey: editdoc.TerrainPaletteKey(p.Terrain.GroundIDs), GroundIDs: append([][4]byte(nil), p.Terrain.GroundIDs...), Bindings: bindings}
	p.Cliffs.Topology.Materials = u
	p.Cliffs.Topology.WaterReady = true
	p.Cliffs.Topology.GroundPool = bindings
	p.Scene.Cliffs.TopologyGroundPool = bindings
	p.Scene.Cliffs.RuntimeGround = make([]render.GroundTexture, len(p.Terrain.GroundIDs))
	p.Scene.Cliffs.RuntimeGroundObjects = make([]cliff.TextureObjectKey, len(p.Terrain.GroundIDs))
	for j := range p.Terrain.GroundIDs {
		p.Scene.Cliffs.RuntimeGround[j] = p.Scene.Ground[0]
		p.Scene.Cliffs.RuntimeGroundObjects[j] = cliff.TextureObjectKey{2}
	}
}

func r11Request(state *cliff.State, cycle, revision uint64) cliff.ScheduleRequest {
	camera := cliff.ScheduleCamera{ProfileKey: cliff.Key{11}, SourceKey: cliff.Key{12}, ViewRevision: revision, CameraRevision: revision, ViewEpoch: revision, Width: 1280, Height: 780, Rect: [4]float32{-4096, -4096, 4096, 4096}, Eye: [3]float32{0, -2000, 2000}, Target: [3]float32{0, 0, 0}, Direction: [3]float32{0, 1, -1}}
	camera.View = [16]float32{1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1}
	camera.Projection = camera.View
	camera.Planes = [6][4]float32{{1, 0, 0, -4096}, {-1, 0, 0, -4096}, {0, 1, 0, -4096}, {0, -1, 0, -4096}, {0, 0, 1, -4096}, {0, 0, -1, -4096}}
	for i, p := range camera.Planes {
		for a := 0; a < 3; a++ {
			if p[a] < 0 {
				camera.CornerSelection[i][a] = 1
			}
		}
	}
	bootstrap := state.ScheduleInfo().BootstrapKey
	h := sha256.New()
	h.Write([]byte("v3/terrain-editor-policy/1\x00"))
	h.Write(bootstrap[:])
	h.Write([]byte{1, 1})
	var key cliff.Key
	copy(key[:], h.Sum(nil))
	return cliff.ScheduleRequest{CycleSerial: cycle, Camera: camera, Policy: cliff.SchedulePolicy{Key: key, BootstrapKey: bootstrap, EditorPathingEnabled: true, EvictInactiveEnabled: true}}
}
func r11Maintain(t *testing.T, p *sceneimport.Prepared, d *editdoc.Document, id string, cycle uint64) editdoc.ChangeSet {
	t.Helper()
	snapshot, err := d.TerrainRuntime(d.State().DocID, d.State().Revision)
	if err != nil {
		t.Fatal(err)
	}
	input, err := scheduleWorkerInput(snapshot, r11Request(snapshot.Surface, cycle, 1))
	if err != nil {
		t.Fatal(err)
	}
	delta, err := d.PlanMaintenance(editdoc.Meta{CommandID: id, ExpectedRevision: snapshot.Revision, TerrainOrder: input.AfterOrder}, input)
	if err != nil {
		t.Fatal(err)
	}
	return delta
}
func r11Publish(t *testing.T, p *sceneimport.Prepared, d editdoc.ChangeSet) {
	t.Helper()
	surface, err := newTerrainSurface(p)
	if err != nil {
		t.Fatal(err)
	}
	r10PublishAccepted(t, p, surface, d)
}
func r11Fixture(t *testing.T, palette16 ...bool) (*sceneimport.Prepared, *editdoc.Document) {
	t.Helper()
	full := len(palette16) > 0 && palette16[0]
	p, d := r10AppFixtureKind(t, false, true, full)
	r11Publish(t, p, r11Maintain(t, p, d, "initial-maintenance", 1))
	return p, d
}
func r11Brush(t *testing.T, p *sceneimport.Prepared, d *editdoc.Document, id string, material *editdoc.RampMaterial, shift bool) editdoc.ChangeSet {
	t.Helper()
	begin := editdoc.BrushBegin{StrokeID: id, Tool: editdoc.BrushRamp, RulesID: p.Rules.ID, Ramp: &editdoc.RampBrush{Entry: editdoc.RampComposite, Material: material}}
	if err := prepareRampBegin(d, p, &begin, d.State().Revision); err != nil {
		t.Fatal(err)
	}
	if _, err := d.BeginBrush(editdoc.Meta{CommandID: id + "-begin", ExpectedRevision: d.State().Revision}, begin); err != nil {
		t.Fatal(err)
	}
	value, err := d.StampBrush(editdoc.Meta{CommandID: id + "-stamp", ExpectedRevision: d.State().Revision}, editdoc.BrushStamp{StrokeID: id, Sequence: 1, World: [2]float64{-480, -480}, Shift: shift})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = d.EndBrush(editdoc.Meta{CommandID: id + "-end", ExpectedRevision: d.State().Revision}, editdoc.BrushEnd{StrokeID: id, LastSequence: 1}); err != nil {
		t.Fatal(err)
	}
	return value.Change
}

func TestR11ControllerRampQueueBridgeAndAcceptedPublication(t *testing.T) {
	p, d := r11Fixture(t)
	before := p.Cliffs.State
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	c := &Controller{ctx: ctx, doc: d, prepared: p, generation: 1, queue: make(chan work, 64), events: make(chan event, 64), done: make(chan struct{}), jobs: map[string]Job{}, goals: map[string]frameGoal{}, renderWake: make(chan struct{}), terrainQueuedOrder: before.ScheduleInfo().Order, terrainAcceptedOrder: before.ScheduleInfo().Order}
	go c.worker()
	t.Cleanup(func() { cancel(); <-c.done })
	wait := func(id string) Job {
		for end := time.Now().Add(5 * time.Second); time.Now().Before(end); {
			j, _ := c.Job(id)
			if j.Status == "failed" {
				t.Fatal(j.Error)
			}
			if j.Status != "queued" && j.Status != "running" {
				return j
			}
			time.Sleep(time.Millisecond)
		}
		t.Fatal("worker未到提交点")
		return Job{}
	}
	mat := &editdoc.RampMaterial{Kind: editdoc.RampKeep}
	body := &editdoc.BrushBegin{StrokeID: "ramp", RulesID: p.Rules.ID, Tool: editdoc.BrushRamp, Ramp: &editdoc.RampBrush{Entry: editdoc.RampComposite, Material: mat}}
	job, err := c.Submit(Command{ID: "ramp-b", Action: "brush.begin", DocID: "doc", ExpectedRevision: 1, BrushBegin: body})
	if err != nil {
		t.Fatal(err)
	}
	mat.Kind = editdoc.RampNothing
	wait(job.ID)
	job, err = c.Submit(Command{ID: "ramp-s", Action: "brush.stamp", DocID: "doc", ExpectedRevision: 1, BrushStamp: &editdoc.BrushStamp{StrokeID: "ramp", Sequence: 1, World: [2]float64{-480, -480}}})
	if err != nil {
		t.Fatal(err)
	}
	j := wait(job.ID)
	if j.Status != "author_committed" || j.Receipt != nil || j.TerrainRuntime == nil || !j.TerrainRuntime.Ramp {
		t.Fatal("接纳冒呈现", j)
	}
	var e event
	select {
	case e = <-c.events:
	case <-time.After(5 * time.Second):
		t.Fatal("缺完整tail")
	}
	if e.delta == nil || len(e.delta.Points) != 3 || p.Cliffs.State != before {
		t.Fatal("三点净证或提前发布错误")
	}
	for _, point := range e.delta.Points {
		if point.Y != 4 || point.X < 3 || point.X > 5 || point.After[4] != 0x10 {
			t.Fatal("独立三点/深拷贝错误", point)
		}
	}
	workspace, err := terrainBridgeWorkspace(*e.delta, p)
	if err != nil || workspace < 2*e.delta.Terrain.Info().ExportBytes {
		t.Fatal("规范E/真实发布表未在getter前计入", err)
	}
	if _, err = c.acquireTerrainWorkspace(cliff.InstanceBudgetBytes); !errors.Is(err, editdoc.ErrHistoryBudget) || p.Cliffs.State != before || len(c.renderTail) != 1 {
		t.Fatal("超额桥接先构造或截断canonical尾", err)
	}
	credit, err := c.acquireTerrainWorkspace(workspace, terrainPreparedRoot(p))
	if err != nil {
		t.Fatal(err)
	}
	defer credit.release()
	if err = c.retainTerrainPrefix(credit, c.renderTail); err != nil {
		t.Fatal(err)
	}
	converted, err := bridgeDelta(*e.delta, p, 1)
	if err != nil {
		t.Fatal(err)
	}
	if converted.TerrainChanges&render.TerrainChangeRamp == 0 || converted.TerrainMaterials == nil || converted.TerrainPlan != e.delta.Terrain {
		t.Fatal("双桥缺R位/同表证")
	}
	c.mu.RLock()
	tail := c.renderTail[0]
	c.mu.RUnlock()
	if tail.afterOrder != e.delta.Terrain.Info().AfterOrder || tail.beforeOrder != before.ScheduleInfo().Order || tail.binding == nil {
		t.Fatal("UI job序冒真实Order")
	}
	if _, err = attachQueuedPlan(converted, tail.binding); err != nil {
		t.Fatal(err)
	}
	second, err := c.acquireTerrainWorkspace(workspace)
	if err != nil {
		t.Fatal(err)
	}
	defer second.release()
	copy, err := bridgeDelta(*e.delta, p, 1)
	if err != nil || copy.TerrainPlan != converted.TerrainPlan || copy.TerrainMaterials == converted.TerrainMaterials {
		t.Fatal("第二并存bundle未自有/借同体Plan", err)
	}
	c.mu.Lock()
	withBoth, err := c.terrainInstanceBytesLocked(0, 0)
	c.mu.Unlock()
	if err != nil || withBoth < workspace*2 {
		t.Fatal("只扣一次E许可重复并存", err)
	}
	r11Publish(t, p, *e.delta)
	if p.Cliffs.State != e.delta.Terrain.AfterSurface() || p.Scene.TerrainMaterials.PaletteKey != p.Cliffs.State.PaletteKey() {
		t.Fatal("成功边界未发布同一State/表")
	}
	c.mu.Lock()
	c.mirrorRevision = e.delta.Revision
	c.renderAppliedLocked(*e.delta)
	if c.terrainBudget.baseRoot.Surface != before || len(c.renderTail) != 0 {
		c.mu.Unlock()
		t.Fatal("出队早于handler最后使用就重基")
	}
	c.mu.Unlock()
	c.commitTerrainCredit(credit, p, render.TerrainRecoveryQuote{})
}

func TestR11ControllerRampPaletteOnlyKeepsExecutedCaches(t *testing.T) {
	p, d := r11Fixture(t, true)
	first := r11Brush(t, p, d, "keep", &editdoc.RampMaterial{Kind: editdoc.RampKeep}, false)
	r11Publish(t, p, first)
	r11Publish(t, p, r11Maintain(t, p, d, "keep-maintenance", 2))
	before := d.State()
	chunks := p.Cliffs.State.ScheduleChunks()
	oldPalette := p.Cliffs.State.PaletteKey()
	id := [4]byte{'L', 'd', 'r', 'o'}
	variation := int32(0)
	change := r11Brush(t, p, d, "append-only", &editdoc.RampMaterial{Kind: editdoc.RampGround, GroundID: &id, Variation: &variation}, false)
	if change.Noop || len(change.Points) != 0 || change.Revision != before.Revision+1 || change.Terrain == nil || !change.Terrain.Info().AuthorChanged || !terrainNeedsRender(change) {
		t.Fatal("N16→17纯表事件被吞", change)
	}
	palette, err := d.ReadTerrainPalette(change.Revision)
	if err != nil || len(palette.GroundIDs) != 17 || palette.GroundIDs[16] != id || palette.CurrentPaletteKey == oldPalette {
		t.Fatal("完整sticky头错误", palette, err)
	}
	after := change.Terrain.AfterSurface().ScheduleChunks()
	for j := range chunks {
		if chunks[j].BuiltPaletteKey != after[j].BuiltPaletteKey || chunks[j].ExecutedWPMKey != after[j].ExecutedWPMKey || chunks[j].CacheKey != after[j].CacheKey {
			t.Fatal("纯append eager改远块执行缓存", j)
		}
	}
	if d.State().CanUndo != before.CanUndo || d.State().CanRedo != before.CanRedo {
		t.Fatal("空点stroke制造历史")
	}
	if _, err = bridgeDelta(change, p, p.Scene.Revision); err != nil {
		t.Fatal("空点同表Plan未过桥", err)
	}
	r11Publish(t, p, change)
	undo, err := d.Undo(editdoc.Meta{CommandID: "undo-existing", ExpectedRevision: d.State().Revision})
	if err != nil || undo.Noop || len(undo.Points) != 3 {
		t.Fatal("Undo消费空历史而非原三点", err, undo)
	}
	sticky, err := d.ReadTerrainPalette(d.State().Revision)
	if err != nil || !reflect.DeepEqual(sticky.GroundIDs, palette.GroundIDs) {
		t.Fatal("Undo删除sticky表", err)
	}
}
