package render

import (
	"bytes"
	"math"
	"reflect"
	"testing"

	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

func TestR6CliffStaticSourceLayersPrimitivesAndReplacement(t *testing.T) {
	s := r6Scene(t, r6FixtureOptions{layers: 2, mixed: true})
	r, f := r6Open(t, s)
	chunks, err := r.TerrainState().ExportChunks([]cliff.ChunkID{0})
	if err != nil {
		t.Fatal(err)
	}
	if len(chunks) != 1 || len(chunks[0].Slots) == 0 {
		t.Fatal("真实producer没有进入chunk0")
	}
	node := chunks[0].Slots[0].Nodes[0]
	if node.SourceGEOS != 0 || len(node.Materials) != 2 || node.Materials[0].TextureID != 0 || node.Materials[1].TextureID != 1 || node.Materials[1].CoordID != 1 || len(chunks[0].Slots[0].Nodes[2].Materials) != 0 {
		t.Fatal("原GEOS/全layer/0-layer源被筛选", node)
	}
	if node.Materials[0].UV[0] != (cliff.Vec2{.125, .125}) || node.Materials[1].UV[0] != (cliff.Vec2{.125, .875}) {
		t.Fatal("CoordID的V独立来源未消费", node.Materials)
	}
	for i, typ := range []uint32{3, 4, 0, 0} {
		if node.Primitives[i].NativeTopology != typ || node.Primitives[i].SourceType != []uint32{4, 5, 0, 6}[i] {
			t.Fatal("源PTYP被Classic拓扑替代", node.Primitives)
		}
	}
	if !reflect.DeepEqual(node.Primitives[1].Indices, []uint16{0, 1, 2, 3}) {
		t.Fatal("原strip被展开", node.Primitives[1])
	}
	// 原73E508先FST32(1-cos)使M10=3f7fffff；独立证书的原矩阵不是整数单位Z。
	z, nz := math.Float32frombits(0x41ffffff), math.Float32frombits(0x3fffffff)
	if node.Position[0] != (cliff.Vec3{-112, -496, z}) || node.Normal[0] != (cliff.Vec3{0, 0, nz}) {
		t.Fatal("冷最终几何与独立内点期望不同", node.Position[0], node.Normal[0])
	}
	p := r6Packet(t, r)
	defer p.Lease.Release()
	var first *fakeGeometry
	for _, run := range p.Passes[0].Runs {
		if run.PushBytes == 32 {
			v := f.geometry[run.Geometry]
			first = &v
			break
		}
	}
	if first == nil || [3]float32(first.vertices[0].Position) != ([3]float32{-112, z, -496}) || [3]float32(first.vertices[0].Normal) != ([3]float32{0, nz, 0}) || !reflect.DeepEqual(first.indices, []uint32{0, 1, 2, 2, 1, 3, 0, 1, 2, 3, 0, 3}) {
		t.Fatal("真实GPU登记输入没有保最终源序/一次换轴", first)
	}
	old := append([]byte(nil), p.Passes[0].Push...)
	node.Position[0][0] = 999
	node.Materials[0].UV[0][1] = 999
	if !bytes.Equal(old, p.Passes[0].Push) || f.geometry[p.Passes[0].Runs[0].Geometry].vertices == nil {
		t.Fatal("导出可变正文污染已冻结包")
	}
	definition, err := mdx.CompileTerrainSource(r6SourceBytes(2, true), mdx.TerrainSourceOptions{Format: mdx.ClassicBinaryMDX, Limits: mdx.TerrainSourceLimits{MaxSourceBytes: 1 << 20, MaxRetainedBytes: 16 << 20}})
	if err != nil {
		t.Fatal(err)
	}
	requirements := definition.TextureRequirements()
	if len(requirements) != 2 || requirements[1].Source.ReplaceableID != 11 {
		t.Fatal("真实源replaceable11元数据丢失", requirements)
	}
	if r.scene.cliffs.bindings[cliff.TextureObjectKey{51}].Texture != (AssetKey{101}) {
		t.Fatal("替换域没有进入独立对象绑定")
	}
}

func TestR6CliffBudgetAndDeclaredResources(t *testing.T) {
	for _, cost := range []cliff.Cost{{OwnedBytes: math.MaxUint64, ExportBytes: 1}, {LayerVertexCount: math.MaxUint64}, {ReceiverVertexCount: cliff.InstanceBudgetBytes/108 + 1}, {NormalLineIndexCount: math.MaxUint64}, {OwnedBytes: cliff.InstanceBudgetBytes, ExportBytes: 1}} {
		if _, err := cliffInstanceBytes(cost); err == nil {
			t.Fatal("完整联合账或溢出未拒", cost)
		}
	}
	s := r6Scene(t, r6FixtureOptions{layers: 2, debug: true})
	cost := s.Cliffs.State.Cost()
	want := cost.OwnedBytes + cost.ExportBytes + 108*(cost.LayerVertexCount+cost.ReceiverVertexCount+cost.NormalLineVertexCount) + 4*(cost.IndexCount+cost.ReceiverIndexCount+cost.NormalLineIndexCount)
	if got, err := cliffInstanceBytes(cost); err != nil || got != want || cost.ReceiverVertexCount == 0 || cost.NormalLineVertexCount == 0 {
		t.Fatal("receiver/normal漏计或重复", got, want, cost, err)
	}
	for _, bad := range []uint64{0, cliff.CatalogBudgetBytes + 1} {
		copySource := *s.Cliffs
		copySource.ColdCatalogBytes = bad
		candidate := s
		candidate.Cliffs = &copySource
		f := &r6FailureResources{fakeResources: newFakeResources()}
		r := newRenderer(f, 720)
		if err := r.SetView(testView()); err != nil {
			t.Fatal(err)
		}
		if err := r.Open(candidate); err == nil || f.textures != 0 || r.scene != nil {
			t.Fatal("目录超限在真实GPU分配前未整组拒", bad, f.textures, err)
		}
		_ = r.Close()
	}
	r, _ := r6Open(t, s)
	p := r6Packet(t, r)
	defer p.Lease.Release()
	if r.Status().Cliffs.ColdCatalogBytes != s.Cliffs.ColdCatalogBytes || r.Status().Cliffs.InstanceBytes != want {
		t.Fatal("预算回执冒实际heap或漏完整声明", r.Status().Cliffs, want)
	}
	bad := s
	source := *s.Cliffs
	source.Textures = append([]CliffTextureBinding(nil), source.Textures...)
	source.Textures[0].NativeSamplerFlags = 1
	bad.Cliffs = &source
	f := newFakeResources()
	rr := newRenderer(f, 721)
	if err := rr.SetView(testView()); err != nil {
		t.Fatal(err)
	}
	if err := rr.Open(bad); err == nil || rr.scene != nil {
		t.Fatal("完整sampler绑定坏值被接纳", err)
	}
	_ = rr.Close()
	wet := r6CompileFixture(t, r5Scene(9, true), r6FixtureOptions{size: 9, layers: 1})
	waterSource := *wet.Water
	waterSource.GroundRules.MaxHeight = 512
	wet.Water = &waterSource
	if _, _, _, err := prepareTerrainState(wet); err == nil {
		t.Fatal("cliff/ground与water不同规则语义被接成混合H7域")
	}
}
