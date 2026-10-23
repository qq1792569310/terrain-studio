package cliff

import "testing"

func TestR6CliffCapacityBeforeAllocation(t *testing.T) {
	if _, e := checkedAdd(^uint64(0), 1); e == nil {
		t.Fatal("加法溢出")
	}
	if _, e := checkedMul(^uint64(0), 2); e == nil {
		t.Fatal("乘法溢出")
	}
	for _, c := range []Cost{{OwnedBytes: InstanceBudgetBytes, ExportBytes: 1}, {OwnedBytes: 1, ExportBytes: 1, ReceiverVertexCount: InstanceBudgetBytes/108 + 1}, {OwnedBytes: 1, ExportBytes: 1, NormalLineVertexCount: InstanceBudgetBytes/108 + 1}, {OwnedBytes: 1, ExportBytes: 1, ReceiverIndexCount: InstanceBudgetBytes/4 + 1}, {OwnedBytes: 1, ExportBytes: 1, LayerVertexCount: ^uint64(0)}} {
		if e := costWithin(c, rlimits()); e == nil {
			t.Fatal("联合三类预算漏计", c)
		}
	}
	l, s := rsnapshot(t, 9, 9, Vec2{})
	if st, e := CompileSurface(SurfaceInput{l, s, nil, Limits{1, 1}}); e == nil || st != nil {
		t.Fatal("点页分配前预算漏门")
	}
	p := KKWEEditorPreviewProfile()
	p.ColdSeam = false
	p.DebugNormals = true
	state, _ := rcliff(t, 9, 5, Vec2{}, p, []Vec3{{-16, 16, 0}}, []Vec3{{0, 0, 1}}, 2)
	c := state.Cost()
	if c.LayerVertexCount != 8 || c.ReceiverVertexCount != 4 || c.NormalLineVertexCount != 8 || c.IndexCount != 8 || c.ReceiverIndexCount != 4 || c.NormalLineIndexCount != 8 {
		t.Fatal(c)
	}
	bad := state.Clone()
	bad.exportLimit = 1
	if out, e := bad.ExportChunks([]ChunkID{0}); e == nil || out != nil {
		t.Fatal("导出前预算未拒")
	}
	if got := state.Cost(); got != c {
		t.Fatal("Cost getter修改缓存")
	}
	// 每源合法，完整单chunk合批超过u16；Estimate须在实例克隆/合并目录前拒绝。
	grid, snap := rsnapshot(t, 5, 5, Vec2{})
	for y := 0; y < 5; y++ {
		for x := 0; x < 5; x++ {
			snap.View.Points[y*5+x][6] = byte(2 + (x+y)%2)
		}
	}
	profile := KKWEEditorPreviewProfile()
	profile.EditorTerrainMode = 0
	profile.MergeFlag5 = OptionalBool{true, true}
	sel, _ := rselection(t, grid, snap, profile, nil)
	verts := make([]Vec3, 5000)
	normals := make([]Vec3, 5000)
	for i := range verts {
		verts[i] = Vec3{-16, 16, 0}
		normals[i] = Vec3{0, 0, 1}
	}
	source := rsource(t, verts, normals, 1, 4)
	resources := Resources{}
	for _, m := range sel.ModelRequests() {
		resources.Models = append(resources.Models, ModelResource{m.ID, source})
		resources.Textures = append(resources.Textures, TextureBinding{m.ID, 0, TextureObjectKey{1}})
	}
	if _, e := EstimateCold(ColdInput{grid, snap, sel, resources, rlimits()}); e == nil {
		t.Fatal("完整合批u16预检漏门")
	}
}
