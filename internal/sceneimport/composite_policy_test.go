package sceneimport

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"strings"
	"testing"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/water"
)

// 沿完整冷准备构造Native、Master、水和岸浪资格；不上传Plan或伪造私有seal。
func r25SceneCompositeFixture(t *testing.T, policy func(*Prepared, editdoc.TerrainIntent) error) (*Prepared, *editdoc.Document, *importer) {
	t.Helper()
	p, i, b, ground, files := r11LogicalInput(t, func(files resourceMap, p *Prepared) {
		for n := range p.Scene.Terrain.Points {
			point := [7]byte{0, 32, 0, 0, 0, 0, 2}
			p.Scene.Terrain.Points[n] = point
			copy(p.GroundBytes[n*7:], point[:])
		}
		p.Terrain.Points = bytes.Clone(p.GroundBytes)
		for k, v := range r5WaterFiles() {
			if strings.HasPrefix(k, `water\`) {
				files[k] = v
			}
		}
		row := r5WaterRow()
		row["height"] = "0"
		body := strings.TrimSuffix(string(r5WaterSLK(map[string]map[string]string{"LSha": row}, "")), "E\n")
		column := len(row) + 2
		files[`terrainart\water.slk`] = []byte(body + fmt.Sprintf("C;X%d;Y1;K\"impassable\"\nC;X%d;Y2;K\"0\"\nE\n", column, column))
		files[`ui\miscdata.txt`] = append(files[`ui\miscdata.txt`], []byte("\n[Water]\nMinDepth=0\nMaxDepth=128\nDeepLevel=64\n")...)
		native, err := water.CompileNativePoints(water.NativePointColdInput{SourceSHA: sha256.Sum256(r10TerrainBody(p)), Width: uint32(p.Terrain.Width), Height: uint32(p.Terrain.Height), GroundCount: uint32(len(p.Terrain.GroundIDs)), CenterX: p.Terrain.CenterX, CenterY: p.Terrain.CenterY, DiskPoints: p.Scene.Terrain.Points, Limits: water.NativePointLimits{MaxOwnedBytes: 512 << 20, MaxWorkSteps: 1 << 24}})
		if err != nil {
			t.Fatal(err)
		}
		p.Scene.NativePoints = native
	})
	if err := i.prepareWaterAndShore(p, nil); err != nil {
		t.Fatal(err)
	}
	if err := i.prepareTerrainCold(p, ground, b, nil); err != nil {
		t.Fatal(err)
	}
	if p.Special != nil {
		p.Special.freezeColdFacts(p.Cliffs)
	}
	var err error
	p.Manifest, err = i.newCapabilityManifest(r9Seed(p), nil, capabilityPreparation{Rules: p.Rules, Cliffs: p.Cliffs, Blight: p.Blight, Special: p.Special, Water: p.Water, Shore: p.Shore, Native: p.Scene.NativePoints})
	if err != nil || !p.RampReady() || p.Water == nil || p.Scene.WaterResources == nil || !p.Shore.RuntimeReady() {
		t.Fatal("真实完整冷资格未准备", err)
	}
	d := r9OpenColdDocument(t, files, p, func(in editdoc.TerrainIntent) error {
		if policy != nil {
			return policy(p, in)
		}
		return p.Manifest.CheckTerrain(in)
	})
	if err = d.BindNativePoints(p.Scene.DocID, 1, p.Scene.NativePoints); err != nil {
		t.Fatal(err)
	}
	if err = d.BindPathingRules(p.PathingRules); err != nil {
		t.Fatal(err)
	}
	topo, definition := p.Cliffs.Topology, p.Water.Source.Definitions[0]
	waterBinding := &editdoc.TerrainWaterBinding{CatalogKey: [32]byte(p.Scene.WaterResources.Info().CatalogHash), DefinitionKey: [32]byte(definition.Key), SourceKey: [32]byte{25, 5}, HeightOffset: definition.HeightOffset, DeepLevel: definition.DeepLevel, InitiallyCreated: p.Scene.Water != nil, NativePoints: p.Scene.NativePoints}
	if err = d.BindTerrainRuntime(editdoc.TerrainRuntimeBinding{DocID: p.Scene.DocID, Revision: 1, Catalog: topo.Catalog, Surface: p.Cliffs.State, Blight: p.Blight.State, Water: waterBinding, Materials: p.Ramp.Universe, ScheduleEnabled: true, CliffRules: editdoc.CliffBrushRules{CatalogKey: topo.Catalog.Info().Key, Height: topo.Height, SourceKey: [32]byte(topo.SourceKey)}, Limits: editdoc.TerrainRuntimeLimits{MaxOwnedBytes: 512 << 20, MaxExportBytes: 512 << 20, MaxWorkSteps: 1 << 24, MaxTraceBytes: 32 << 20}}); err != nil {
		t.Fatal(err)
	}
	return p, d, i
}

func r25SceneCompositeBegin(t *testing.T, p *Prepared, d *editdoc.Document, id string, body *editdoc.CompositeBrush) {
	t.Helper()
	begin := editdoc.BrushBegin{StrokeID: id, RulesID: p.Rules.ID, Tool: editdoc.BrushComposite, Shape: editdoc.BrushSquare, Size: 2, Composite: body}
	if body.Material.Kind == editdoc.RampGround {
		palette, err := d.ReadTerrainPalette(d.State().Revision)
		if err != nil {
			t.Fatal(err)
		}
		begin.MaterialGrant, err = p.Ramp.Universe.Grant(palette.DocID, palette.CurrentPaletteKey, *body.Material.GroundID)
		if err != nil {
			t.Fatal(err)
		}
	}
	if _, err := d.BeginBrush(editdoc.Meta{CommandID: id + "-begin", ExpectedRevision: d.State().Revision}, begin); err != nil {
		t.Fatal(err)
	}
}

func TestR25SceneImportCompositeEveryPrefixQualification(t *testing.T) {
	t.Run("Water三段材质高度的真实五前缀与Replay", func(t *testing.T) {
		calls, seenPrefixes, points, cells, chunks := 0, 0, 0, 0, 0
		p, d, i := r25SceneCompositeFixture(t, func(p *Prepared, in editdoc.TerrainIntent) error {
			if in.Terrain == nil {
				return p.Manifest.CheckTerrain(in)
			}
			calls++
			info, ok := in.Terrain.CompositeInfo()
			if !ok {
				t.Fatal("实际作者缺组合来源")
			}
			for n := 0; n < in.Terrain.StageCount(); n++ {
				stage, err := in.Terrain.Stage(n)
				if err != nil {
					return err
				}
				s, err := in.Terrain.CompositeStageInfo(n)
				if err != nil {
					return err
				}
				if s.ParentStagesKey != info.StagesKey || s.BeforeNativeKey != stage.NativeBefore().Info().Key || s.AfterNativeKey != stage.NativeAfter().Info().Key {
					t.Fatal("资格读到了root或别叶Native")
				}
				seenPrefixes++
				if err = stage.QualificationPoints(func(cliff.PointID) error { points++; return nil }); err != nil {
					return err
				}
				if err = stage.QualificationCells(func(cliff.CellID) error { cells++; return nil }); err != nil {
					return err
				}
				if err = stage.QualificationChunks(func(cliff.ChunkID) error { chunks++; return nil }); err != nil {
					return err
				}
			}
			return p.Manifest.CheckTerrain(in)
		})
		beforeSources := len(i.sourceList())
		id, ground, variation := p.Terrain.CliffIDs[0], p.Terrain.GroundIDs[0], int32(7)
		r25SceneCompositeBegin(t, p, d, "r25-qualified", &editdoc.CompositeBrush{Structure: editdoc.CompositeStructure{Kind: editdoc.CompositeShallow, CliffID: &id}, Material: editdoc.RampMaterial{Kind: editdoc.RampGround, GroundID: &ground, Variation: &variation}, Height: &editdoc.CompositeHeight{Tool: editdoc.BrushRaise}})
		r, err := d.StampBrush(editdoc.Meta{CommandID: "r25-qualified-stamp", ExpectedRevision: 1}, editdoc.BrushStamp{StrokeID: "r25-qualified", Sequence: 1, World: [2]float64{32, 32}})
		if err != nil || r.Change.Terrain == nil || r.Change.Terrain.StageCount() != 5 || calls != 1 || seenPrefixes != 5 || points == 0 || cells == 0 || chunks == 0 {
			t.Fatal("完整组合资格没有检查每个实际前缀", err, calls, seenPrefixes, points, cells, chunks)
		}
		if _, err = d.EndBrush(editdoc.Meta{CommandID: "r25-qualified-end", ExpectedRevision: d.State().Revision}, editdoc.BrushEnd{StrokeID: "r25-qualified", LastSequence: 1}); err != nil {
			t.Fatal(err)
		}
		for _, action := range []string{"undo", "redo"} {
			meta := editdoc.Meta{CommandID: "r25-qualified-" + action, ExpectedRevision: d.State().Revision}
			var change editdoc.ChangeSet
			if action == "undo" {
				change, err = d.Undo(meta)
			} else {
				change, err = d.Redo(meta)
			}
			if err != nil || change.Terrain == nil || change.Terrain.StageCount() != 1 {
				t.Fatal("历史资格重跑多叶或错用root水权", action, err)
			}
		}
		if calls != 3 || seenPrefixes != 7 || len(i.sourceList()) != beforeSources {
			t.Fatal("热资格补读资源或省略真实Replay", calls, seenPrefixes)
		}
	})

	t.Run("真实前缀拒绝保持全部作者和可原ID重试", func(t *testing.T) {
		reject := true
		checked := 0
		p, d, _ := r25SceneCompositeFixture(t, func(p *Prepared, in editdoc.TerrainIntent) error {
			if in.Terrain == nil {
				return p.Manifest.CheckTerrain(in)
			}
			if err := p.Manifest.CheckTerrain(in); err != nil {
				return err
			}
			checked++
			if !reject {
				return nil
			}
			bad := *p.Manifest
			bad.heightAllowed = append([]bool(nil), p.Manifest.heightAllowed...)
			bad.heightReasons = append([]string(nil), p.Manifest.heightReasons...)
			stage, err := in.Terrain.Stage(0)
			if err != nil {
				return err
			}
			selected := false
			err = stage.QualificationCells(func(id cliff.CellID) error {
				bad.heightAllowed[id] = false
				bad.heightReasons[id] = "R25受信未准备消费者"
				selected = true
				return nil
			})
			if err != nil {
				return err
			}
			if !selected {
				return editdoc.ErrInvalidEdit
			}
			if err = bad.CheckTerrain(in); !errors.Is(err, editdoc.ErrUnsupported) {
				t.Fatal("组合忽略实际叶资格cell", err)
			}
			wrong := *p.Manifest
			wrong.docID = "other"
			if err = wrong.CheckTerrain(in); !errors.Is(err, editdoc.ErrUnsupported) {
				t.Fatal("跨Doc清单借组合seal通过", err)
			}
			return editdoc.ErrUnsupported
		})
		ground, variation := p.Terrain.GroundIDs[0], int32(7)
		r25SceneCompositeBegin(t, p, d, "r25-denied", &editdoc.CompositeBrush{Structure: editdoc.CompositeStructure{Kind: editdoc.CompositeNone}, Material: editdoc.RampMaterial{Kind: editdoc.RampGround, GroundID: &ground, Variation: &variation}, Height: &editdoc.CompositeHeight{Tool: editdoc.BrushRaise}})
		state := d.State()
		before, err := d.ReadHistoryBudgetSnapshot(state.DocID)
		if err != nil {
			t.Fatal(err)
		}
		native, err := d.ReadNativePoints(state.DocID, state.Revision)
		if err != nil {
			t.Fatal(err)
		}
		meta := editdoc.Meta{CommandID: "r25-denied-stamp", ExpectedRevision: state.Revision}
		stamp := editdoc.BrushStamp{StrokeID: "r25-denied", Sequence: 1, World: [2]float64{32, 32}}
		if _, err = d.StampBrush(meta, stamp); !errors.Is(err, editdoc.ErrUnsupported) {
			t.Fatal("未准备真实消费者没有拒绝", err)
		}
		after, err := d.ReadHistoryBudgetSnapshot(state.DocID)
		if err != nil {
			t.Fatal(err)
		}
		afterNative, err := d.ReadNativePoints(state.DocID, state.Revision)
		if err != nil || d.State() != state || before != after || afterNative.Info().Key != native.Info().Key {
			t.Fatal("政策失败半提交7B/Native/历史/序号", err)
		}
		reject = false
		if got, err := d.StampBrush(meta, stamp); err != nil || got.Change.Replayed || checked != 2 {
			t.Fatal("失败ID不能重做完整资格", err, checked)
		}
	})

	t.Run("Mode1双角色独立于合法手工shade开关", func(t *testing.T) {
		for _, flags := range [][2]bool{{false, false}, {false, true}, {true, false}, {true, true}} {
			t.Run(fmt.Sprintf("Shadow%tBoundary%t", flags[0], flags[1]), func(t *testing.T) {
				p, d, _ := r25SceneCompositeFixture(t, nil)
				p.Scene.Shade.ShadowEnabled, p.Scene.Shade.BoundaryEnabled = flags[0], flags[1]
				q := p.Cliffs.State.NativeTileQueryInfo()
				if q.Representation != cliff.NativeTileQueryKnownUniform00 || q.EditorTerrainMode != 1 || !q.RulesAbsent || q.TargetValue != 0 || q.QueryValue != 0 || q.TargetRoleKey == q.QueryRoleKey || q.ValueBufferBytes != 0 {
					t.Fatal("真实Mode1逻辑P来源不完整", q)
				}
				r25SceneCompositeBegin(t, p, d, "r25-flags", &editdoc.CompositeBrush{Structure: editdoc.CompositeStructure{Kind: editdoc.CompositeNone}, Material: editdoc.RampMaterial{Kind: editdoc.RampNothing}})
				result, err := d.StampBrush(editdoc.Meta{CommandID: "r25-flags-stamp", ExpectedRevision: 1}, editdoc.BrushStamp{StrokeID: "r25-flags", Sequence: 1, World: [2]float64{32, 32}})
				if err != nil || result.Change.Terrain == nil || result.Change.Terrain.AfterSurface().NativeTileQueryInfo().Representation != cliff.NativeTileQueryKnownUniform00 {
					t.Fatal("为Uniform00新限制合法手工开关", flags, err)
				}
			})
		}
	})
}
