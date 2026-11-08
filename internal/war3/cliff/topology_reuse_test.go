package cliff

import (
	"errors"
	"reflect"
	"slices"
	"testing"
	"unsafe"
)

func topologyReuseRect[T ~uint32](stride, left, top, right, bottom int) []T {
	out := make([]T, 0, (right-left)*(bottom-top))
	for y := top; y < bottom; y++ {
		for x := left; x < right; x++ {
			out = append(out, T(y*stride+x))
		}
	}
	return out
}

func TestTopologyUnchangedRootsReuse(t *testing.T) {
	t.Run("冷编译槽依赖转页", func(t *testing.T) {
		profile := KKWEEditorPreviewProfile()
		profile.ColdSeam = false
		cold, _ := rcliff(t, 9, 5, Vec2{}, profile, []Vec3{{-64, 64, 0}}, []Vec3{{0, 0, 1}}, 1)
		old := cold.HeightDependencies()
		oldInfo, oldBytes := cold.Info(), old.bytes
		if old.paged || oldInfo.SlotCount == 0 || len(old.reads) == 0 || len(old.raw) == 0 {
			t.Fatal("冷编译夹具须有真实槽和非分页反向依赖")
		}
		seed := []PointID{20}
		want, err := old.Query(seed)
		if err != nil {
			t.Fatal(err)
		}
		// CompileCold 的 buildDependencies 封存每项48字节和实际ID正文。
		// 本网格各非空索引只有一张256项正文页及三级目录。
		payload := oldBytes - 48*uint64(len(old.raw)+len(old.normal)+len(old.reads))
		treeBytes := uint64(4*unsafe.Sizeof(pageNode[[]ChunkID]{}) + 3*unsafe.Sizeof(pageBranch[[]ChunkID]{}) + unsafe.Sizeof([256][]ChunkID{}))
		wantBytes := 128 + payload + 2*treeBytes
		if len(old.normal) != 0 {
			wantBytes += treeBytes
		}
		paged := old.updateChunks(cold.chunks, nil)
		got, err := paged.Query(seed)
		if err != nil || !reflect.DeepEqual(got, want) || paged == old || !paged.paged ||
			payload == 0 || paged.payloadBytes != payload || paged.bytes != wantBytes {
			t.Fatal("空块变更未保留冷依赖查询或真实分页账", err, paged.bytes, wantBytes)
		}
		held, err := old.Query(seed)
		if err != nil || !reflect.DeepEqual(held, want) || old.paged || old.bytes != oldBytes || cold.Info() != oldInfo {
			t.Fatal("转页改写了冷编译根", err)
		}
	})

	cold, snap, catalog := r11ScheduledFixture(t)
	rect := [4]float32{-4096, -4096, 8192, 8192}
	before := r11ScheduleMaintain(t, cold, snap, rect).Next
	snap.Stamp = before.Info().GroundStamp
	const center PointID = 144
	const wallCell CellID = 119
	// 平坦17×17网格的中心四块覆盖点[4,12]²，地表格向外接一圈。
	// 完整资格再扩四点，覆盖整张点、格和块网格。
	want := HeightClosure{
		NativeVisits:        []ChunkID{5, 6, 9, 10},
		Execution:           []ChunkID{5, 6, 9, 10},
		PointNormalWrites:   topologyReuseRect[PointID](17, 4, 4, 13, 13),
		SurfaceCells:        topologyReuseRect[CellID](16, 3, 3, 13, 13),
		QualificationPoints: topologyReuseRect[PointID](17, 0, 0, 17, 17),
		QualificationCells:  topologyReuseRect[CellID](16, 0, 0, 16, 16),
		QualificationChunks: topologyReuseRect[ChunkID](4, 0, 0, 4, 4),
	}

	t.Run("纯高度作者与维护", func(t *testing.T) {
		beforeInfo := before.Info()
		point, err := before.Point(center)
		if err != nil || point.Position[2] != 0 {
			t.Fatal("夹具中心须为已维护的平地", point, err)
		}
		ground, err := before.GroundCell(wallCell)
		if err != nil || !ground.Visible {
			t.Fatal("夹具须有可见的地表发布", ground, err)
		}
		order := before.ScheduleInfo().Order + 1
		input := TopologyInput{
			UpdateInput: rupdate(t, before, snap, []PointID{center}, 1),
			Catalog:     catalog,
			Layers:      before.LayerState(),
			Work:        TopologyWork{TraceKey: Key{0x42}},
		}
		fullInput := input
		fullInput.Work.Deferred = true
		full, err := PrepareTopology(before, fullInput)
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(full.qualification, want) || full.Patch().ChangedSurfaceCells != nil {
			t.Fatal("完整入口丢失原资格或意外发布了地表变更")
		}
		author, scheduled, err := PrepareAuthor(before, input, order)
		if err != nil {
			t.Fatal(err)
		}
		after := author.After()
		// BindTopology 封存依赖页，State.Clone 保留 State 的点页和地表发布页。
		if !before.deps.paged || full.After().deps != before.deps || after.deps != before.deps ||
			after.points != before.points || after.groundPublications != before.groundPublications {
			t.Fatal("无块变更的纯高度作者须保留三棵不可变根")
		}
		if scheduled.Next != after || author.Patch().ChangedSurfaceCells != nil ||
			!reflect.DeepEqual(author.qualification, HeightClosure{}) {
			t.Fatal("纯高度作者发布了地表变更或持有私有资格")
		}
		// PlanBytes 只计三项资格列，保留元数据还计其余查询列。
		if full.Info().PlanBytes != author.Info().PlanBytes+4*(289+256+16) ||
			full.RetainedMetadataBytes() < author.RetainedMetadataBytes()+4*(289+256+16+4+4+81+100) {
			t.Fatal("作者计划的元数据未按移除的实际资格正文减账")
		}
		mask := [7]byte{255, 255, 255, 255, 255, 255, 255}
		raw, err := after.ProjectAuthorPoint(center, mask)
		if err != nil || raw != input.Changes[0].After {
			t.Fatal("纯高度作者值未提交到候选", raw, err)
		}
		bad := input
		bad.Work.QualificationPoints = []PointID{289}
		var fault *Error
		if _, _, err := PrepareAuthor(before, bad, order); !errors.As(err, &fault) || fault.Code != InvalidInput || fault.Stage != "dependencies" {
			t.Fatal("作者越界资格点未保留原错误", err)
		}

		heldInfo := after.Info()
		snapshot := snap
		snapshot.View.Points = slices.Clone(snap.View.Points)
		snapshot.View.Points[center] = input.Changes[0].After
		maintenance := r11ScheduleMaintain(t, after, snapshot, rect)
		got, err := maintenance.Next.Point(center)
		if err != nil || got.Position[2] != 0.25 || maintenance.Next.deps == after.deps {
			t.Fatal("实际高度维护未更新点或块依赖", got, err)
		}
		for _, cell := range []CellID{119, 120, 135, 136} {
			if !slices.Contains(maintenance.Surface.ChangedSurfaceCells, cell) {
				t.Fatal("维护遗漏相邻地表格", cell)
			}
		}
		heldPoint, err := after.Point(center)
		if err != nil || heldPoint != point || after.Info() != heldInfo {
			t.Fatal("维护写穿旧作者状态", heldPoint, err)
		}
		heldGround, err := before.GroundCell(wallCell)
		if err != nil || !reflect.DeepEqual(heldGround, ground) || before.Info() != beforeInfo {
			t.Fatal("作者或维护写穿旧地表发布", heldGround, err)
		}
		raw, err = before.ProjectAuthorPoint(center, mask)
		if err != nil || raw != input.Changes[0].Before {
			t.Fatal("作者写穿前驱作者值", raw, err)
		}
	})

	t.Run("真实崖墙拓扑", func(t *testing.T) {
		oldInfo := before.Info()
		p, err := PrepareTopology(before, r10WallInput(before, snap, catalog))
		if err != nil {
			t.Fatal(err)
		}
		after := p.After()
		if after.deps == before.deps || after.groundPublications == before.groundPublications ||
			!slices.Equal(p.qualification.QualificationPoints, want.QualificationPoints) ||
			!slices.Equal(p.qualification.QualificationCells, want.QualificationCells) ||
			!slices.Equal(p.qualification.QualificationChunks, want.QualificationChunks) {
			t.Fatal("真实拓扑更新丢失依赖根、发布根或前后资格")
		}
		changed := p.Patch().ChangedSurfaceCells
		for _, cell := range []CellID{119, 120, 135, 136} {
			ground, err := after.GroundCell(cell)
			if err != nil || ground.Visible || ground.Reason != GroundCliffCovered || !slices.Contains(changed, cell) {
				t.Fatal("崖墙未发布被遮挡格", cell, ground, err)
			}
			held, err := before.GroundCell(cell)
			if err != nil || !held.Visible || before.Info() != oldInfo {
				t.Fatal("崖墙发布写穿旧根", cell, held, err)
			}
		}
	})
}
