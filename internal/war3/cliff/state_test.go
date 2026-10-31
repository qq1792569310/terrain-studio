package cliff

import (
	"errors"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"unsafe"

	"terrainstudiokaijuv3/internal/war3/mdx"
	"terrainstudiokaijuv3/internal/war3/special"
	"terrainstudiokaijuv3/internal/war3/water"
)

func TestR6CliffHeightCOWFailureAndCheckpoint(t *testing.T) {
	t.Run("真实大冻结根的作者信用不重计H且拒绝原子", func(t *testing.T) {
		cold, snap, cat := r76LargeAuthorCold(t)
		points := append([][7]byte(nil), snap.View.Points...)
		in := TopologyInput{UpdateInput: UpdateInput{Before: snap, Next: snap.Stamp, Limits: rlimits()}, Catalog: cat, Work: TopologyWork{TraceKey: Key{0x76, 9}, DirtyRebuildChunks: cold.Layout().ColdChunkOrder()}}
		in.Next.Revision++
		in.Before.View.Patch = map[uint32][7]byte{}
		for y := uint32(0); y < 65; y++ {
			for x := uint32(0); x < 65; x++ {
				q := y*65 + x
				b := points[q]
				a := b
				a[6] = a[6]&0xf0 | byte(2+(x+y)%2)
				points[q] = a
				if a != b {
					in.Changes = append(in.Changes, PointChange{Index: PointID(q), Before: b, After: a})
					in.Before.View.Patch[q] = a
				}
			}
		}
		layers, e := special.CompileLayerState(special.LayerInput{Width: 65, Height: 65, Point: func(q uint32) ([7]byte, error) { return points[q], nil }, Limits: special.LayerLimits{MaxValidationPoints: 1 << 20, MaxOwnedBytes: 32 << 20}})
		if e != nil {
			t.Fatal(e)
		}
		in.Layers = layers
		built, e := PrepareTopologyWithWorkspace(cold, in, func(addedUpper, workspace uint64) error {
			if !scheduleScratchFits(InstanceBudgetBytes, addedUpper, workspace) {
				return errors.New("真实模型夹具构造超出实例预留")
			}
			return nil
		})
		if e != nil {
			t.Fatal(e)
		}
		large := built.After()
		quote, e := OwnedUnionWorkspace([]*State{large})
		if e != nil || quote <= OwnedUnionWorkspaceBytes || large.Cost().OwnedBytes == ^uint64(0) {
			t.Fatal("真实MDL实例未形成有限大冻结根", e, quote, large.Cost())
		}
		snap.Stamp = large.Info().GroundStamp
		snap.View.Points, snap.View.Patch = points, nil
		author := TopologyInput{UpdateInput: rupdate(t, large, snap, []PointID{0}, 8), Catalog: cat, Layers: large.LayerState(), Work: TopologyWork{TraceKey: Key{0x76, 10}}}
		before := large.Info()
		if _, _, e := PrepareAuthor(large, author, 1); e == nil || large.Info() != before {
			t.Fatal("raw作者未保默认八MiB或改写前驱", e)
		}
		denied := errors.New("拒绝本次作者目录")
		if p, sp, e := PrepareAuthorWithWorkspace(large, author, 1, func(_, workspace uint64) error {
			if workspace != 0 {
				return denied
			}
			return nil
		}); !errors.Is(e, denied) || p != nil || sp.Next != nil || large.Info() != before {
			t.Fatal("作者目录拒绝未保原子", e)
		}
		var largeQuotes int
		p, sp, e := PrepareAuthorWithWorkspace(large, author, 1, func(addedUpper, workspace uint64) error {
			if workspace > OwnedUnionWorkspaceBytes {
				largeQuotes++
			}
			if !scheduleScratchFits(24<<20, addedUpper, workspace) {
				return denied
			}
			return nil
		})
		if e != nil || largeQuotes != 2 || p == nil || sp.Next != p.After() || sp.Next.Cost().OwnedBytes == ^uint64(0) || sp.After.Order != 1 || large.Info() != before {
			t.Fatal("已付作者未闭两次封存或重复收旧H", e, largeQuotes)
		}
		bad := author
		bad.Work.PrimaryDisplayChunks = []ChunkID{ChunkID(large.Layout().Info().ChunkWidth * large.Layout().Info().ChunkHeight)}
		if _, e := PrepareTopologyWithWorkspace(large, bad, func(uint64, uint64) error { t.Fatal("坏块在资格检查前报价"); return nil }); e == nil {
			t.Fatal("paid拓扑未保块资格门")
		}
	})
	t.Run("单根freeze先付票据再付真实目录且拒绝不改缓存", func(t *testing.T) {
		// 只测chunkMemory对真实base lane分配的冻结，不借地图规模或模型语义造上界。
		const count = 123000
		l, _ := rsnapshot(t, 9, 9, Vec2{})
		c := &chunkState{slots: []slotState{{base: make([][]Vec3, count+1)}}}
		for i := 0; i < count; i++ {
			c.slots[0].base[i] = []Vec3{{float32(i), 0, 0}}
		}
		c.slots[0].base[count] = c.slots[0].base[0]
		s := &State{layout: l, chunks: pageSet[*chunkState](nil, 0, c, chunkBytes)}
		s.freezeMemory()
		quote := memoryUnionWorkspace([]*State{s}, nil)
		if quote <= OwnedUnionWorkspaceBytes || quote > 24<<20 || s.Cost().OwnedBytes != ^uint64(0) {
			t.Fatal("单根夹具没有命中默认freeze哨兵", quote, s.Cost().OwnedBytes)
		}
		old := s.memory
		denied := errors.New("本子例拒绝未付单根目录")
		var calls []uint64
		check := func(limit uint64) func(uint64) error {
			return func(workspace uint64) error {
				calls = append(calls, workspace)
				if workspace > limit {
					return denied
				}
				return nil
			}
		}
		if e := s.freezeMemoryWithWorkspace(check(quote - 1)); !errors.Is(e, denied) || s.memory != old || s.Cost().OwnedBytes != ^uint64(0) || !reflect.DeepEqual(calls, []uint64{0, quote}) {
			t.Fatal("少付未拒绝、先make或改写原缓存", e, calls)
		}
		calls = nil
		if e := s.freezeMemoryWithWorkspace(func(workspace uint64) error { calls = append(calls, workspace); return denied }); !errors.Is(e, denied) || s.memory != old || !reflect.DeepEqual(calls, []uint64{0}) {
			t.Fatal("票据分配前拒绝未保持原缓存", e, calls)
		}
		calls = nil
		if e := s.freezeMemoryWithWorkspace(check(quote)); e != nil || s.Cost().OwnedBytes == ^uint64(0) || s.Cost().OwnedBytes == quote || !reflect.DeepEqual(calls, []uint64{0, quote}) {
			t.Fatal("足付没有测量并缓存真实owned", e, s.Cost().OwnedBytes, calls)
		}
		if got := NewOwnedBytesWithWorkspace(nil, s, quote); got != s.Cost().OwnedBytes {
			t.Fatal("单根缓存与真实alias并集不符", got, s.Cost().OwnedBytes)
		}
		checkpoint := s.Clone()
		s.freezeMemory()
		if s.Cost().OwnedBytes != ^uint64(0) || checkpoint.Cost().OwnedBytes == ^uint64(0) {
			t.Fatal("瞬时grant泄漏到默认freeze或改写旧根")
		}
		runtime.KeepAlive(c)
	})
	t.Run("已付并集工作区不改变默认八MiB及alias边界", func(t *testing.T) {
		// 只构造state.go的冻结分配票据；正文均为真实分配，不冒地图或模型夹具。
		const count, shared = 62000, 128
		beforeBody, afterBody := make([]*[8]byte, count), make([]*[8]byte, count)
		for i := range beforeBody {
			beforeBody[i] = new([8]byte)
			if i < shared {
				afterBody[i] = beforeBody[i]
			} else {
				afterBody[i] = new([8]byte)
			}
		}
		freeze := func(body []*[8]byte) *State {
			r := &memoryReceipt{allocations: make([]memoryAllocation, 0, len(body)+4)}
			m := &stateMemory{receipt: r}
			r.add(allocationOf(m))
			for _, p := range body {
				r.add(allocationOf(p))
			}
			r.finish()
			return &State{memory: m}
		}
		before, after := freeze(beforeBody), freeze(afterBody)
		for _, state := range []*State{before, after} {
			if NewOwnedWorkspaceBytes(nil, state) > OwnedUnionWorkspaceBytes || NewOwnedBytes(nil, state) == ^uint64(0) {
				t.Fatal("夹具单根不应越默认工作区")
			}
		}
		workspace := NewOwnedWorkspaceBytes(before, after)
		if workspace <= OwnedUnionWorkspaceBytes || workspace > 24<<20 || NewOwnedBytes(before, after) != ^uint64(0) {
			t.Fatal("未付并集没有保留八MiB门", workspace)
		}
		if _, err := OwnedUnionBytes([]*State{before, after}); err == nil {
			t.Fatal("默认held入口误取得额外工作区")
		}
		want := uint64(unsafe.Sizeof(*after))
		for _, a := range after.memory.receipt.allocations {
			want += a.bytes
		}
		want -= shared * uint64(unsafe.Sizeof([8]byte{}))
		if got := NewOwnedBytesWithWorkspace(before, after, workspace); got != want {
			t.Fatal("已付并集遗漏正文或alias重复收费", got, want)
		}
		held := []*State{before, after}
		heldWorkspace, e := OwnedUnionWorkspace(held)
		if e != nil || heldWorkspace != workspace || heldWorkspace <= OwnedUnionWorkspaceBytes {
			t.Fatal("held真实报价未覆盖八MiB外的目录", e, heldWorkspace, workspace)
		}
		wantHeld := want + uint64(unsafe.Sizeof(*before))
		for _, a := range before.memory.receipt.allocations {
			wantHeld += a.bytes
		}
		if got, e := OwnedUnionBytesWithWorkspace(held, heldWorkspace); e != nil || got != wantHeld {
			t.Fatal("held足付未按真实alias计量", e, got, wantHeld)
		}
		for _, grant := range []uint64{0, heldWorkspace - 1} {
			if got, e := OwnedUnionBytesWithWorkspace(held, grant); e == nil || got != 0 {
				t.Fatal("held少付仍分配并接纳正文", grant, got, e)
			}
		}
		var boundary [33]*State
		for i := range boundary {
			boundary[i] = held[i%len(held)]
		}
		quote32, e := OwnedUnionWorkspace(boundary[:32])
		if e != nil || quote32 != heldWorkspace+30*64 {
			t.Fatal("32根报价丢失真实State出现次数", quote32, e)
		}
		if got, e := OwnedUnionBytesWithWorkspace(boundary[:32], quote32); e != nil || got != wantHeld {
			t.Fatal("32根把共享正文按引用数收费", got, e)
		}
		if _, e := OwnedUnionWorkspace(boundary[:]); e == nil {
			t.Fatal("报价放宽32根边界")
		}
		if _, e := OwnedUnionBytesWithWorkspace(boundary[:], ^uint64(0)); e == nil {
			t.Fatal("已付量测放宽32根边界")
		}
		for _, invalid := range [][]*State{{nil}, {{}}} {
			if _, e := OwnedUnionWorkspace(invalid); e == nil {
				t.Fatal("报价接受未冻结票据")
			}
			if _, e := OwnedUnionBytesWithWorkspace(invalid, ^uint64(0)); e == nil {
				t.Fatal("已付量测接受未冻结票据")
			}
		}
		if NewOwnedBytesWithWorkspace(before, after, workspace-1) != ^uint64(0) || NewOwnedBytesWithWorkspace(before, after, 0) != ^uint64(0) {
			t.Fatal("少付或小于固定目录的信用未拒绝")
		}
		if NewOwnedWorkspaceBytes(before, nil) != 0 || NewOwnedBytesWithWorkspace(before, nil, 0) != 0 {
			t.Fatal("空后继错误制造并集分配")
		}
		overflow := &memoryReceipt{children: make([]*memoryReceipt, 32768)}
		for i := range overflow.children {
			overflow.children[i] = &memoryReceipt{}
		}
		full := &State{memory: &stateMemory{receipt: overflow}}
		if NewOwnedWorkspaceBytes(nil, full) != ^uint64(0) || NewOwnedBytesWithWorkspace(nil, full, ^uint64(0)) != ^uint64(0) {
			t.Fatal("票据表满被无限workspace参数绕过")
		}
		if _, e := OwnedUnionWorkspace([]*State{full}); e == nil {
			t.Fatal("held报价吞掉票据表满哨兵")
		}
		if _, e := OwnedUnionBytesWithWorkspace([]*State{full}, ^uint64(0)); e == nil {
			t.Fatal("held已付量测吞掉票据表满哨兵")
		}
		runtime.KeepAlive(beforeBody)
		runtime.KeepAlive(afterBody)
	})
	p := KKWEEditorPreviewProfile()
	p.ColdSeam = false
	state, s := rcliff(t, 65, 65, Vec2{}, p, []Vec3{{-64, 64, 0}}, []Vec3{{0, 1, 0}}, 1)
	checkpoint := state.Clone()
	beforeInfo := state.Info()
	before, e := state.ExportChunks([]ChunkID{0, 16})
	if e != nil {
		t.Fatal(e)
	}
	in := rupdate(t, state, s, []PointID{2*65 + 2}, 32)
	patch, e := HeightUpdate(state, in)
	if e != nil {
		t.Fatal(e)
	}
	if patch.Next == state || patch.Next.Info().Key == beforeInfo.Key || patch.CopiedBytes == 0 || patch.CopiedBytes >= patch.OwnedBytes {
		t.Fatal("没有局部COW成本/新状态", patch.CopiedBytes, patch.OwnedBytes)
	}
	if state.Info() != beforeInfo || checkpoint.Info() != beforeInfo {
		t.Fatal("旧状态身份被写")
	}
	after, e := checkpoint.ExportChunks([]ChunkID{0, 16})
	if e != nil || !reflect.DeepEqual(before, after) {
		t.Fatal("checkpoint被候选覆盖", e)
	}
	// 借用输入和公开副本在调用返回后都可改，不会回写任何旧/新状态。
	point, _ := patch.Next.Point(2*65 + 2)
	s.View.Points[2*65+2][0] = 0
	in.Before.View.Patch[2*65+2] = [7]byte{}
	after[0].Slots[0].Nodes[0].Position[0][2] = 999
	got, _ := patch.Next.Point(2*65 + 2)
	if !equalVec(got.Position, point.Position) {
		t.Fatal("retain作者slice")
	}
	restored := patch.Next.Clone()
	a, e := restored.ExportChunks(patch.Touched)
	if e != nil {
		t.Fatal(e)
	}
	b, e := patch.Next.ExportChunks(patch.Touched)
	if e != nil || !reflect.DeepEqual(a, b) {
		t.Fatal("热checkpoint需冷重建", e)
	}
	bad := rupdate(t, state, s, []PointID{10}, 4)
	bad.Changes[0].After[6]++
	bad.Before.View.Patch[10] = bad.Changes[0].After
	if out, e := HeightUpdate(state, bad); e == nil || out.Next != nil {
		t.Fatal("拓扑失败发布部分候选", e)
	}
	if state.Info() != beforeInfo {
		t.Fatal("失败修改旧state")
	}
	bad = rupdate(t, state, s, []PointID{10}, 4)
	bad.Limits.MaxOwnedBytes = 1
	if out, e := HeightUpdate(state, bad); e == nil || out.Next != nil {
		t.Fatal("预算失败不原子", e)
	}
	if _, e = state.ExportChunks([]ChunkID{0, 0}); e == nil {
		t.Fatal("重复导出未拒")
	}
}

func r76LargeAuthorCold(t *testing.T) (*State, GroundSnapshot, *TopologyCatalog) {
	t.Helper()
	template, snap, catalog := r10TopologyFixture(t, 65, 65, 14, false, 1, true)
	input, e := catalog.PrefixInput(catalog.CliffIDs())
	if e != nil {
		t.Fatal(e)
	}
	p, e := PlanTopologyCatalog(input)
	if e != nil {
		t.Fatal(e)
	}
	row := CliffTypeRow{PaletteIndex: 0, ID: FourCC{'C', 'L', 'd', 'i'}, ModelStem: "Cliffs\\Cliff0", RampStem: "CliffTrans\\CliffTrans", GroundTile: CliffTileField{Kind: CliffTileID, ID: FourCC{'L', 'd', 'r', 't'}}, UpperTile: CliffTileField{Kind: CliffTileNothing, Raw: "_"}}
	step, e := BeginTopologyCatalog(p, []CliffTypeRow{row})
	for e == nil && step.Selection == nil {
		q := step.Probes[0]
		step, e = AdvanceTopologyCatalog(step.Cursor, ModelPresence{ProbeID: q.ID, Path: q.Path, Present: strings.HasSuffix(q.Path, "0.mdl")})
	}
	if e != nil {
		t.Fatal(e)
	}
	// 复用R10真实MDL的完整GEOS两次，经公开编译器构造多节点源，不改模型运行字段。
	geos := r10WallSource[strings.Index(r10WallSource, "Geoset {"):]
	source, e := mdx.CompileTerrainSource([]byte(r10WallSource+geos), mdx.TerrainSourceOptions{Format: mdx.ClassicTextMDL, Limits: mdx.TerrainSourceLimits{MaxSourceBytes: 1 << 20, MaxRetainedBytes: 16 << 20}})
	if e != nil {
		t.Fatal(e)
	}
	resources := Resources{NormalLineTexture: TextureObjectKey{12}}
	for _, request := range step.Selection.ModelRequests() {
		resources.Models = append(resources.Models, ModelResource{request.ID, source})
		resources.Textures = append(resources.Textures, TextureBinding{request.ID, 0, TextureObjectKey{1}})
	}
	catalog, e = CompileTopologyCatalog(step.Selection, TopologyCatalogResources{Resources: resources, GroundIDs: template.GroundIDs(), SourceKey: Key{0x76, 9}, OwnedBytes: 4 << 20})
	if e != nil {
		t.Fatal(e)
	}
	cold, e := CompileCold(ColdInput{Layout: template.Layout(), Snapshot: snap, Selection: input.InitialSelection, Resources: Resources{NormalLineTexture: TextureObjectKey{12}}, Limits: rlimits()})
	if e == nil {
		cold, e = BindTopology(cold, TopologyBindInput{Catalog: catalog, Layers: template.LayerState(), Snapshot: snap, Limits: rlimits()})
	}
	if e == nil {
		var p *TopologyPlan
		p, e = PrepareTopologyWithWorkspace(cold, TopologyInput{UpdateInput: UpdateInput{Before: snap, Next: snap.Stamp, Limits: rlimits()}, Catalog: catalog, Layers: cold.LayerState()}, func(addedUpper, workspace uint64) error {
			if !scheduleScratchFits(24<<20, addedUpper, workspace) {
				return errors.New("非调度拓扑目录超出预留")
			}
			return nil
		})
		if e == nil {
			cold = p.After()
		}
	}
	if e == nil {
		cold, e = ColdSchedule(cold, rlimits())
	}
	if e != nil {
		t.Fatal(e)
	}
	return cold, snap, catalog
}
func TestR6CliffHeightMaterialAndStampCompatibility(t *testing.T) {
	l, s := rsnapshot(t, 9, 9, Vec2{})
	state, e := CompileSurface(SurfaceInput{l, s, []FourCC{{'L', 'd', 'r', 't'}, {'L', 'g', 'r', 's'}}, rlimits()})
	if e != nil {
		t.Fatal(e)
	}
	old, _ := state.Point(0)
	derived := state.Info().DerivedKey
	in := rupdate(t, state, s, nil, 0)
	in.Before.View.Patch = map[uint32][7]byte{}
	out, e := HeightUpdate(state, in)
	if e != nil || out.Next.Info().GroundStamp.Revision != 2 || out.Next.Info().DerivedKey != derived || out.Next.Info().Key == state.Info().Key || out.CopiedBytes != 0 {
		t.Fatal("对象事务版本对齐", e)
	}
	in.Next = in.Before.Stamp
	out, e = HeightUpdate(state, in)
	if e != nil || out.Next.Info().Key != state.Info().Key {
		t.Fatal("Noop产生新可观察身份", e)
	}
	b := s.View.Points[0]
	b[4] |= 32
	s.View.Points[0] = b
	state, e = CompileSurface(SurfaceInput{l, s, []FourCC{{'L', 'd', 'r', 't'}, {'L', 'g', 'r', 's'}}, rlimits()})
	if e != nil {
		t.Fatal(e)
	}
	a := b
	a[4] = a[4]&^byte(32) | 1
	a[5] = 17
	in = UpdateInput{Before: s, Next: s.Stamp, Changes: []PointChange{{0, b, a}}, Limits: rlimits()}
	in.Next.Revision++
	in.Before.View.Patch = map[uint32][7]byte{0: a}
	out, e = HeightUpdate(state, in)
	if e != nil || len(out.Touched) != 0 || len(out.PointNormals) != 0 || len(out.DisplayDelta) != 1 {
		t.Fatal("material误走height", e)
	}
	got, _ := out.Next.Point(0)
	if !equalVec(got.Position, old.Position) || !equalVec(got.Normal, old.Normal) || got.Display.RuntimeGroundIndex != 1 {
		t.Fatal(got)
	}
	if !reflect.DeepEqual(out.ChangedSurfaceCells, []CellID{0}) {
		t.Fatal("纯material实际发布格漏门", out.ChangedSurfaceCells)
	}
	wantPublication := GroundCellPublication{Cell: 0, Visible: true, CornerIndices: [4]uint8{1, 0, 0, 0}, Layers: []GroundLayer{
		{Ordinal: 0, RuntimeGroundIndex: 0, GroundID: FourCC{'L', 'd', 'r', 't'}, CornerMask: 15, Variation: 17, PackedMaterialByte: 0x00},
		{Ordinal: 1, RuntimeGroundIndex: 1, GroundID: FourCC{'L', 'g', 'r', 's'}, CornerMask: 2, Variation: 17, PackedMaterialByte: 0x01},
	}}
	publication, e := out.Next.GroundCell(0)
	if e != nil || !reflect.DeepEqual(publication, wantPublication) {
		t.Fatal("纯material实际有序层/variation不符", publication, e)
	}
	// 清兼容位会有DisplayDelta但不改实际发布；不能据该回执无条件发布incident格。
	clear := in
	clear.Changes = []PointChange{{0, b, b}}
	clear.Changes[0].After[4] &^= 32
	clear.Before.View.Patch = map[uint32][7]byte{0: clear.Changes[0].After}
	cleared, e := HeightUpdate(state, clear)
	if e != nil || len(cleared.DisplayDelta) != 1 || len(cleared.ChangedSurfaceCells) != 0 || len(cleared.Touched) != 0 || len(cleared.PointNormals) != 0 {
		t.Fatal("无实际发布变化的兼容位被当作地表变化", cleared, e)
	}
	// point1的variation只由cell1作起点消费，另一个incident cell0不能误发布。
	variation := in
	vb := s.View.Points[1]
	va := vb
	va[5] = 17
	variation.Changes = []PointChange{{1, vb, va}}
	variation.Before.View.Patch = map[uint32][7]byte{1: va}
	varied, e := HeightUpdate(state, variation)
	if e != nil || !reflect.DeepEqual(varied.ChangedSurfaceCells, []CellID{1}) || len(varied.Touched) != 0 || len(varied.PointNormals) != 0 {
		t.Fatal("variation未按实际GroundCell消费者分域", varied, e)
	}
	for _, mutate := range []func(*UpdateInput){func(x *UpdateInput) { x.Changes = append(x.Changes, x.Changes[0]) }, func(x *UpdateInput) { x.Changes[0].Before[0]++ }, func(x *UpdateInput) { x.Next.SourceSHA[0]++ }, func(x *UpdateInput) { x.Before.View.Patch = map[uint32][7]byte{} }, func(x *UpdateInput) { x.Changes[0].After[4] |= 0x10; x.Before.View.Patch[0] = x.Changes[0].After }} {
		bad := in
		bad.Changes = append([]PointChange(nil), in.Changes...)
		bad.Before.View.Patch = map[uint32][7]byte{0: a}
		mutate(&bad)
		if _, e = HeightUpdate(state, bad); e == nil {
			t.Fatal("完整净证预检漏门")
		}
	}
	// 空Changes也先核真实规则语义；等价min-layer规则可共享，非指针比较。
	empty := UpdateInput{Before: s, Next: s.Stamp, Limits: rlimits()}
	empty.Before.View.Patch = nil
	eq, _ := water.CompileGround(water.GroundRules{MaxHeight: 1536.25})
	empty.Before.Ground = eq
	if _, e = EstimateHeightUpdate(state, empty); e != nil {
		t.Fatal("等价规则被指针拒绝", e)
	}
	badRule, _ := water.CompileGround(water.GroundRules{MaxHeight: 1280})
	empty.Before.Ground = badRule
	if _, e = EstimateHeightUpdate(state, empty); e == nil {
		t.Fatal("空changes绕过规则身份")
	}

	// 同笔中心height和远端material必须并集，不能在height分支漏掉cell0。
	wideLayout, wide := rsnapshot(t, 17, 17, Vec2{})
	wideState, e := CompileSurface(SurfaceInput{wideLayout, wide, []FourCC{{'L', 'd', 'r', 't'}, {'L', 'g', 'r', 's'}}, rlimits()})
	if e != nil {
		t.Fatal(e)
	}
	combined := rupdate(t, wideState, wide, []PointID{144}, 512)
	mb := wide.View.Points[0]
	ma := mb
	ma[4], ma[5] = 1, 17
	combined.Changes = append(combined.Changes, PointChange{0, mb, ma})
	combined.Before.View.Patch[0] = ma
	mixed, e := HeightUpdate(wideState, combined)
	if e != nil {
		t.Fatal(e)
	}
	wantCombined := []CellID{0, 103, 104, 118, 119, 120, 121, 134, 135, 136, 137, 151, 152}
	if !reflect.DeepEqual(mixed.ChangedSurfaceCells, wantCombined) || !reflect.DeepEqual(mixed.NativeVisits, []ChunkID{5, 6, 9, 10}) || !reflect.DeepEqual(mixed.Touched, []ChunkID{5, 6, 9, 10}) || len(mixed.PointNormals) != 4 || len(mixed.DisplayDelta) != 1 {
		t.Fatal("height/material真实消费者并集不完整", mixed.ChangedSurfaceCells, mixed.Touched)
	}
	publication, e = mixed.Next.GroundCell(0)
	if e != nil || !reflect.DeepEqual(publication, wantPublication) {
		t.Fatal("混合事务漏实际material发布", publication, e)
	}
}
