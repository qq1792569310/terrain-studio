package cliff

import (
	"crypto/sha256"
	"maps"
	"reflect"
	"strconv"
	"strings"
	"terrainstudiokaijuv3/internal/war3/special"
	"testing"
	"unsafe"
)

// 直接核opaque前缀验证，不把随机几何输出反推成独立作者金值。
func TestR14CliffPrefixStableUniverseAndFullNProjection(t *testing.T) {
	old, snapshot, source := r10TopologyFixture(t, 9, 9, 4, false, 1, true)
	for _, n := range []int{15, 16, 17} {
		b := *source
		b.info.UniverseKey = Key{0x14}
		b.cliff = make([]FourCC, n)
		for i := range b.cliff {
			b.cliff[i] = FourCC{'C', 'L', 'd', 'i'}
		}
		b.info.Key = sha256.Sum256([]byte{byte(n), 1})
		b.info.CliffPaletteKey = CliffPaletteKey(b.cliff)
		a := b
		a.cliff = append(append([]FourCC(nil), b.cliff...), FourCC{'C', 'L', 'g', 'r'})
		a.info.Key = sha256.Sum256([]byte{byte(n), 2})
		a.info.CliffPaletteKey = CliffPaletteKey(a.cliff)
		p, e := CompileCliffPrefix(CliffPrefixInput{UniverseKey: Key{0x14}, Before: &b, After: &a, BeforeIDs: b.cliff, AfterIDs: a.cliff, MaxOwnedBytes: 1 << 20, MaxExportBytes: 1 << 20})
		if e != nil || p.Info().BeforeCount != uint32(n) || p.Info().AfterCount != uint32(n+1) || p.AfterCatalog() != &a {
			t.Fatal("真实完整N前缀被截成16", n, e)
		}
		stored := uint8(uint32(n)<<4) >> 4
		want := []uint8{15, 0, 1}[n-15]
		if stored != want {
			t.Fatal("原byte投影错误")
		}
		if e = p.Validate(&b, b.cliff); e != nil {
			t.Fatal(e)
		}
		if !b.PrefixCompatible(&a) {
			t.Fatal("同universe旧CP根与新目录不能并存")
		}
		bad := append([]FourCC(nil), a.cliff...)
		bad[0] = FourCC{'X'}
		if _, e = CompileCliffPrefix(CliffPrefixInput{UniverseKey: Key{0x14}, Before: &b, After: &a, BeforeIDs: b.cliff, AfterIDs: bad, MaxOwnedBytes: 1 << 20, MaxExportBytes: 1 << 20}); e == nil {
			t.Fatal("旧头改义被接纳")
		}
		if _, e = CompileCliffPrefix(CliffPrefixInput{UniverseKey: Key{0x15}, Before: &b, After: &a, BeforeIDs: b.cliff, AfterIDs: a.cliff, MaxOwnedBytes: 1 << 20, MaxExportBytes: 1 << 20}); e == nil {
			t.Fatal("异资源universe被接纳")
		}
	}
	t.Run("真实连续目录保序和旧根", func(t *testing.T) {
		initial := SelectionInput{Layout: old.layout, Snapshot: snapshot, GroundIDs: source.ground, CliffIDs: source.cliff, Profile: source.profile, Limits: rlimits()}
		p, e := PlanLogicalSelection(initial)
		if e != nil {
			t.Fatal(e)
		}
		selected, e := BeginSelection(p, []CliffTypeRow{source.rows[0]})
		if e != nil || selected.Selection == nil {
			t.Fatal("独立平地初态不应请求当前实例", e)
		}
		input := TopologyCatalogInput{UniverseKey: Key{0x14}, Initial: initial, InitialSelection: selected.Selection, Height: source.height, SourceKey: Key{0x14, 2}}
		before := r14PrefixCatalogFixture(t, input, source)
		cold, e := CompileCold(ColdInput{Layout: old.layout, Snapshot: snapshot, Selection: selected.Selection, Resources: Resources{NormalLineTexture: source.line}, Limits: rlimits()})
		if e != nil {
			t.Fatal(e)
		}
		held, e := BindTopology(cold, TopologyBindInput{Catalog: before, Layers: old.layerState, Snapshot: snapshot, Limits: rlimits()})
		if e != nil {
			t.Fatal(e)
		}
		heldKey, heldCatalog := held.key, before
		current := held
		for _, id := range []FourCC{{'C', 'L', 'g', 'r'}, {'C', 'L', 'r', 'o'}} {
			ids := append(append([]FourCC(nil), before.cliff...), id)
			nextInput, e := before.PrefixInput(ids)
			if e != nil {
				t.Fatal(e)
			}
			after := r14PrefixCatalogFixture(t, nextInput, source)
			prior := before.prefixInput.prefixModels
			next := after.prefixInput.prefixModels
			if len(prior) == 0 || len(next) <= len(prior) || !reflect.DeepEqual(prior, next[:len(prior)]) {
				t.Fatal("完整旧ModelID请求未原序保留，新type插队")
			}
			for i, request := range next {
				if request.ID != ModelID(i) {
					t.Fatal("新请求未在完整旧域之后连续追加")
				}
			}
			prefix := CliffPrefixInput{UniverseKey: Key{0x14}, Before: before, After: after, BeforeIDs: before.cliff, AfterIDs: ids, MaxOwnedBytes: 1 << 20, MaxExportBytes: 1 << 20}
			transition, e := CompileCliffPrefix(prefix)
			if e != nil {
				t.Fatal(e)
			}
			current, e = current.RebindCliffPrefix(transition)
			if e != nil || current.catalog != after || held.key != heldKey || held.catalog != heldCatalog || !heldCatalog.PrefixCompatible(after) {
				t.Fatal("连续prefix改写旧CP根或断开旧尾来源", e)
			}
			// 请求目录真实保活成本须可单列，路径正文仍与原modelIDs共享。
			without := *after
			q := *after.prefixInput
			q.prefixModels, q.prefixSpecialModels = nil, nil
			without.prefixInput = &q
			requestBytes := uint64(len(next))*uint64(unsafe.Sizeof(ModelRequest{})) + uint64(len(after.prefixInput.prefixSpecialModels))*uint64(unsafe.Sizeof(ModelID(0)))
			if after.MetadataBytes() != without.MetadataBytes()+requestBytes {
				t.Fatal("完整请求目录未纳入候选存活成本")
			}
			for _, kind := range []string{"路径", "正文", "纹理"} {
				bad := *after
				switch kind {
				case "路径":
					bad.modelIDs = maps.Clone(after.modelIDs)
					for k, id := range before.modelIDs {
						bad.modelIDs[k] = id + 1
						break
					}
				case "正文":
					bad.models = maps.Clone(after.models)
					m := bad.models[0]
					m.Source = nil
					bad.models[0] = m
				case "纹理":
					bad.textures = maps.Clone(after.textures)
					for k := range before.textures {
						bad.textures[k] = TextureObjectKey{0xff}
						break
					}
				}
				invalid := prefix
				invalid.After = &bad
				if _, e := CompileCliffPrefix(invalid); e == nil {
					t.Fatal("旧资源改义门被放宽", kind)
				}
			}
			before = after
		}
	})
}

// 只沿实际公开cursor构造有限模型目录，模型正文共享；不从产品作者结果制造期望。
func r14PrefixCatalogFixture(t *testing.T, in TopologyCatalogInput, source *TopologyCatalog, tiles ...CliffTileField) *TopologyCatalog {
	t.Helper()
	plan, e := PlanTopologyCatalog(in)
	if e != nil {
		t.Fatal(e)
	}
	var rows []CliffTypeRow
	for _, q := range plan.RequiredCliffTypes() {
		row := source.rows[0]
		row.PaletteIndex, row.ID = q.PaletteIndex, q.ID
		if len(tiles) != 0 {
			row.GroundTile, row.UpperTile = tiles[0], tiles[0]
		}
		rows = append(rows, row)
	}
	step, e := BeginTopologyCatalog(plan, rows)
	if e != nil {
		t.Fatal(e)
	}
	for step.Selection == nil {
		p := step.Probes[0]
		n, _ := strconv.Atoi(p.Path[len(p.Path)-5 : len(p.Path)-4])
		step, e = AdvanceTopologyCatalog(step.Cursor, ModelPresence{ProbeID: p.ID, Path: p.Path, Present: strings.HasSuffix(p.Path, ".mdl") && n < 1})
		if e != nil {
			t.Fatal(e)
		}
	}
	resources := Resources{NormalLineTexture: source.line}
	for _, request := range step.Selection.ModelRequests() {
		resources.Models = append(resources.Models, ModelResource{ID: request.ID, Source: source.models[0].Source})
		resources.Textures = append(resources.Textures, TextureBinding{Model: request.ID, TextureID: 0, Object: TextureObjectKey{1}})
	}
	after, e := CompileTopologyCatalog(step.Selection, TopologyCatalogResources{UniverseKey: in.UniverseKey, Resources: resources, GroundIDs: source.ground, SourceKey: Key{0x14, 3}, OwnedBytes: 4 << 20})
	if e != nil {
		t.Fatal(e)
	}
	return after
}

func TestR14CliffZeroNothingAndRealIndex15(t *testing.T) {
	old, snapshot, source := r10TopologyFixture(t, 9, 9, 4, false, 1, true)
	for i := range snapshot.View.Points {
		snapshot.View.Points[i][6] = 2
		if i%9 >= 4 {
			snapshot.View.Points[i][6] = 3
		}
	}
	layers, e := special.CompileLayerState(special.LayerInput{Width: 9, Height: 9, Point: func(q uint32) ([7]byte, error) { return snapshot.View.Points[q], nil }, Limits: special.LayerLimits{MaxValidationPoints: 81, MaxOwnedBytes: 32 << 20}})
	if e != nil {
		t.Fatal(e)
	}
	for _, count := range []int{1, 16} {
		ground := make([]FourCC, count)
		for i := range ground {
			ground[i] = FourCC{'G', '0', '0', byte('A' + i)}
		}
		for _, kind := range []string{"getter零值", "字面NOTH", "真实index15"} {
			if kind == "真实index15" && count < 16 {
				continue
			}
			t.Run(kind+"/N"+strconv.Itoa(count), func(t *testing.T) {
				tile := CliffTileField{Kind: CliffTileID, Raw: "_"}
				wantKind, allocation := DisplayRuntimeGround, false
				if kind == "字面NOTH" {
					tile = CliffTileField{Kind: CliffTileNothing, Raw: "NOTH"}
					wantKind = DisplayNothing
				} else if kind == "真实index15" {
					tile = CliffTileField{Kind: CliffTileID, ID: ground[15], Raw: string(ground[15][:])}
					allocation = true
				}
				row := source.rows[0]
				row.GroundTile, row.UpperTile = tile, tile
				initial := SelectionInput{Layout: old.layout, Snapshot: snapshot, GroundIDs: ground, CliffIDs: source.cliff, Profile: source.profile, Limits: rlimits()}
				plan, e := PlanSelection(initial)
				if e != nil {
					t.Fatal(e)
				}
				selected, e := BeginSelection(plan, []CliffTypeRow{row})
				if e != nil {
					t.Fatal(e)
				}
				for selected.Selection == nil {
					probe := selected.Probes[0]
					selected, e = AdvanceSelection(selected.Cursor, []ModelPresence{{ProbeID: probe.ID, Path: probe.Path, Present: strings.HasSuffix(probe.Path, "0.mdl")}})
					if e != nil {
						t.Fatal(e)
					}
				}
				resources := Resources{NormalLineTexture: source.line}
				for _, request := range selected.Selection.ModelRequests() {
					resources.Models = append(resources.Models, ModelResource{ID: request.ID, Source: source.models[0].Source})
					resources.Textures = append(resources.Textures, TextureBinding{Model: request.ID, TextureID: 0, Object: TextureObjectKey{1}})
				}
				cold, e := CompileCold(ColdInput{Layout: old.layout, Snapshot: snapshot, Selection: selected.Selection, Resources: resources, Limits: rlimits()})
				if e != nil {
					t.Fatal(e)
				}
				input := TopologyCatalogInput{Initial: initial, InitialSelection: selected.Selection, Height: source.height, SourceKey: Key{0x14, 4}}
				template := *source
				template.ground = ground
				catalog := r14PrefixCatalogFixture(t, input, &template, tile)
				if catalog.groundSet[FourCC{}] {
					t.Fatal("Cliff getter零值被收为零纹理依赖")
				}
				bound, e := BindTopology(cold, TopologyBindInput{Catalog: catalog, Layers: layers, Snapshot: snapshot, Limits: rlimits()})
				if e != nil {
					t.Fatal(e)
				}
				check := func(state *State) {
					t.Helper()
					if state.RuntimeGroundCount() != uint32(count) || !reflect.DeepEqual(state.GroundIDs(), ground) {
						t.Fatal("零值/NOTH追加或重解释真实完整头")
					}
					point, e := state.Point(2*9 + 4)
					if e != nil || point.Display.Code != 15 || point.Display.Kind != wantKind || point.Display.HasAllocation != allocation || point.Display.RuntimeGroundIndex != 15 || point.Display.UsesStock0 != (count < 16) {
						t.Fatal("零值/NOTH/真实index15分域错误", point.Display, e)
					}
					if allocation && (point.Display.AllocatedRuntimeGroundIndex != 15 || point.Display.RequestedGroundID != ground[15]) {
						t.Fatal("真实index15分配身份丢失")
					}
					// x=4的平整上岸格真实可见；F材质不等于NoSurface。
					cell, e := state.GroundCell(1*8 + 4)
					if e != nil || !cell.Visible {
						t.Fatal("F被误当跳格门", cell, e)
					}
					found := false
					for _, layer := range cell.Layers {
						if layer.RuntimeGroundIndex == 15 {
							found = true
							if layer.UsesStock0 != (count < 16) || count < 16 && layer.PackedMaterialByte != 0xff || count == 16 && (layer.GroundID != ground[15] || layer.PackedMaterialByte != 15) {
								t.Fatal("62D9A0真实stock0/entry15消费错误", layer)
							}
						}
					}
					if !found {
						t.Fatal("真实可见F层未发布")
					}
				}
				check(bound)
				next := snapshot.Stamp
				next.Revision++
				hot, e := PrepareTopology(bound, TopologyInput{UpdateInput: UpdateInput{Before: snapshot, Next: next, Limits: rlimits()}, Catalog: catalog, Layers: bound.layerState, Work: TopologyWork{PrimaryDisplayChunks: old.layout.ColdChunkOrder(), TraceKey: Key{0x14, 5}}})
				if e != nil {
					t.Fatal(e)
				}
				check(hot.After())
				bad := row
				bad.GroundTile, bad.UpperTile = CliffTileField{}, CliffTileField{}
				if _, e := BeginSelection(plan, []CliffTypeRow{bad}); e == nil {
					t.Fatal("未证字段被当已知getter零值")
				}
			})
		}
	}
}
