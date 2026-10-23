package mdx

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"math"
	"testing"
)

func ts32(v ...uint32) []byte {
	var b []byte
	for _, x := range v {
		b = binary.LittleEndian.AppendUint32(b, x)
	}
	return b
}
func tsfloat(v ...float32) []byte {
	var b []byte
	for _, x := range v {
		b = append(b, ts32(math.Float32bits(x))...)
	}
	return b
}
func tssection(s string, count uint32, b []byte) []byte {
	out := append([]byte(s), ts32(count)...)
	return append(out, b...)
}
func tstop(s string, b []byte) []byte { return tssection(s, uint32(len(b)), b) }
func tsfixture(normal bool, nan bool) []byte {
	geo := func(empty bool) []byte {
		n := uint32(3)
		if empty {
			n = 0
		}
		g := tssection("VRTX", n, nil)
		if !empty {
			g = append(g, tsfloat(0, 0, 0, 1, 0, 0, 0, 1, 0)...)
		}
		if normal {
			values := []float32{2, 0, 0, 0, 0, 0, 0, 0, -3}
			if nan {
				values[0] = float32(math.NaN())
			}
			g = append(g, tssection("NRMS", n, nil)...)
			if !empty {
				g = append(g, tsfloat(values...)...)
			}
		}
		if empty {
			g = append(g, tssection("PTYP", 0, nil)...)
			g = append(g, tssection("PCNT", 0, nil)...)
			g = append(g, tssection("PVTX", 0, nil)...)
		} else {
			g = append(g, tssection("PTYP", 2, ts32(2, 5))...)
			g = append(g, tssection("PCNT", 2, ts32(1, 3))...)
			g = append(g, tssection("PVTX", 4, []byte{0, 0, 0, 0, 1, 0, 2, 0})...)
		}
		g = append(g, tssection("GNDX", n, bytes.Repeat([]byte{255}, int(n)))...)
		g = append(g, tssection("MTGC", 0, nil)...)
		g = append(g, tssection("MATS", 0, nil)...)
		g = append(g, make([]byte, 44)...)
		g = append(g, tssection("UVAS", 2, nil)...)
		for i := 0; i < 2; i++ {
			g = append(g, tssection("UVBS", n, nil)...)
			if !empty {
				g = append(g, tsfloat(float32(i), .25, float32(i)+1, .5, float32(i)+2, .75)...)
			}
		}
		return append(ts32(uint32(len(g)+4)), g...)
	}
	tex := make([]byte, 536)
	binary.LittleEndian.PutUint32(tex, 11)
	copy(tex[272:], "source.blp")
	m := ts32(76, 0, 0)
	m = append(m, []byte("LAYS")...)
	m = append(m, ts32(2)...)
	m = append(m, ts32(28, 2, 0, 0, 0xffffffff, 1, math.Float32bits(1))...)
	m = append(m, ts32(28, 0, 0, 1, 0xffffffff, 0, math.Float32bits(.5))...)
	b := []byte("MDLX")
	b = append(b, tstop("VERS", ts32(800))...)
	b = append(b, tstop("TEXS", tex)...)
	b = append(b, tstop("MTLS", m)...)
	g := append(geo(true), geo(false)...)
	return append(b, tstop("GEOS", g)...)
}
func tsopts(format ClassicFormat) TerrainSourceOptions {
	return TerrainSourceOptions{format, TerrainSourceLimits{1 << 20, 32 << 20}}
}

func TestR6TerrainSourceKeepsRawGeosetsAndLayers(t *testing.T) {
	b := tsfixture(true, false)
	d, e := CompileTerrainSource(b, tsopts(ClassicBinaryMDX))
	if e != nil {
		t.Fatal(e)
	}
	s := d.Export()
	if len(s.Geosets) != 2 || s.Geosets[0].ID != 0 || len(s.Geosets[0].Position) != 0 || s.Geosets[1].ID != 1 {
		t.Fatal(s.Geosets)
	}
	g := s.Geosets[1]
	if g.Normal[0] != ([3]float32{2, 0, 0}) || g.Normal[1] != ([3]float32{}) || g.Normal[2] != ([3]float32{0, 0, -3}) {
		t.Fatal("源NRMS被修复", g.Normal)
	}
	if len(g.Primitives) != 2 || g.Primitives[0].Type != 2 || g.Primitives[0].Count != 1 || g.Primitives[1].Type != 5 || !bytes.Equal([]byte{byte(g.Primitives[1].Indices[0]), byte(g.Primitives[1].Indices[1]), byte(g.Primitives[1].Indices[2])}, []byte{0, 1, 2}) {
		t.Fatal(g.Primitives)
	}
	l := s.Materials[0].Layers
	if len(l) != 2 || l[0].TextureID != 0 || l[0].CoordID != 1 || l[1].TextureID != 1 || l[1].CoordID != 0 || g.UVSets[1][2] != ([2]float32{3, .75}) {
		t.Fatal(l, g.UVSets)
	}
	req := d.TextureRequirements()
	if len(req) != 2 || len(req[0].ReferencedBy) != 2 || req[0].ReferencedBy[1] != (TerrainLayerID{1, 0, 0}) || req[1].Source.Path != "source.blp" {
		t.Fatal(req)
	}
	// Export与需求目录都给自有slice；改调用方字节不能覆盖源定义。
	for i := range b {
		b[i] = 0
	}
	s.Geosets[1].Normal[0][0] = 77
	s.Materials[0].Layers[0].CoordID = 99
	req[0].ReferencedBy[0].LayerID = 99
	if got := d.Export(); got.Geosets[1].Normal[0][0] != 2 || got.Materials[0].Layers[0].CoordID != 1 || d.TextureRequirements()[0].ReferencedBy[0].LayerID != 0 {
		t.Fatal("源定义可变别名")
	}
}
func TestR6TerrainSourceNormalFaultAndClassicIsolation(t *testing.T) {
	for _, tc := range []struct{ missing, nan bool }{{true, false}, {false, true}} {
		_, e := CompileTerrainSource(tsfixture(!tc.missing, tc.nan), tsopts(ClassicBinaryMDX))
		var f *TerrainNormalFault
		if !errors.As(e, &f) || f.Missing != tc.missing || f.NonFinite != tc.nan {
			t.Fatalf("NRMS typed fault %v", e)
		}
	}
	b := tsfixture(true, false)
	at := bytes.Index(b, []byte("PVTX"))
	if at < 0 {
		t.Fatal("夹具")
	}
	at = bytes.Index(b[at+4:], []byte("PVTX")) + at + 4
	binary.LittleEndian.PutUint16(b[at+8:], 99)
	if _, e := CompileTerrainSource(b, tsopts(ClassicBinaryMDX)); e == nil {
		t.Fatal("源PVTX越界未拒")
	}
	// 普通Classic仍走既有发布/骨组门，不因专用出口接受零normal而放宽。
	classicBody := tsfixture(true, false)
	ga := bytes.Index(classicBody, []byte("GEOS"))
	emptyBytes := int(binary.LittleEndian.Uint32(classicBody[ga+8:]))
	bodySize := binary.LittleEndian.Uint32(classicBody[ga+4:])
	classicBody = append(append([]byte(nil), classicBody[:ga+8]...), classicBody[ga+8+emptyBytes:]...)
	binary.LittleEndian.PutUint32(classicBody[ga+4:], bodySize-uint32(emptyBytes))
	parsed, e := ParseSource(classicBody)
	if e != nil || len(parsed.Geosets) != 0 {
		t.Fatal("Classic原发布门被专用入口放宽", e)
	}
	classic, e := CompileClassic(r3BinaryMesh(), ClassicCompileOptions{Format: ClassicBinaryMDX, Target: ClassicKKWEEditorD3D8})
	if e != nil || len(classic.ExportGeometry().Geosets) != 1 {
		t.Fatal(e)
	}
}
func TestR6TerrainSourceFormatAndBudget(t *testing.T) {
	text := []byte(`Version { FormatVersion 800, }
Textures 1 { Bitmap { Image "a.blp", } }
Materials 1 { Material { Layer { FilterMode None, static TextureID 0, static Alpha 1, } } }
Geoset { Vertices 3 { {0,0,0},{1,0,0},{0,1,0}, } Normals 3 { {0,0,1},{0,0,1},{0,0,1}, }
TVertices 3 { {0,0},{1,0},{0,1}, } VertexGroup { 0,0,0, } Faces 1 3 { Triangles { {0,1,2}, } }
Groups 1 1 { Matrices { 0 }, } MaterialID 0, }`)
	d, e := CompileTerrainSource(text, tsopts(ClassicTextMDL))
	if e != nil {
		t.Fatal(e)
	}
	if d.Info().SourceSHA != sha256.Sum256(text) || d.Info().Format != ClassicTextMDL || d.Info().SourceVersion != 800 {
		t.Fatal(d.Info())
	}
	if _, e = CompileTerrainSource(text, tsopts(ClassicBinaryMDX)); e == nil {
		t.Fatal("错误格式自动换parser")
	}
	if _, e = CompileTerrainSource(tsfixture(true, false), tsopts(ClassicTextMDL)); e == nil {
		t.Fatal("MDLX自动换parser")
	}
	b := tsfixture(true, false)
	o := tsopts(ClassicBinaryMDX)
	o.Limits.MaxSourceBytes = uint64(len(b) - 1)
	if _, e = CompileTerrainSource(b, o); e == nil {
		t.Fatal("源预算未预检")
	}
	o = tsopts(ClassicBinaryMDX)
	o.Limits.MaxRetainedBytes = uint64(len(b))*16 + 4095
	if _, e = CompileTerrainSource(b, o); e == nil {
		t.Fatal("复制预留边界未预检")
	}
	o.Limits.MaxRetainedBytes++
	if _, e = CompileTerrainSource(b, o); e != nil {
		t.Fatal(e)
	}
	o = tsopts(ClassicTextMDL)
	o.Limits.MaxRetainedBytes = 4096
	if _, e = CompileTerrainSource(text, o); e == nil {
		t.Fatal("MDL词法上界未在bridge前拒绝")
	}
}
