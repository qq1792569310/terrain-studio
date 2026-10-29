package mdx

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"unsafe"
)

type r39SourceCase struct {
	ID, SourceBase64                         string
	SourceBytes                              int
	GameCenterBits                           [3]uint32
	LegacyHasCenter                          bool
	ExpectedFullKeyHex, ExpectedSharedKeyHex string
	Raw                                      struct {
		Chunks []struct {
			Tag               string
			BodyOffset, Bytes int
		}
		Geosets []struct {
			RecordOffset, RecordBytes, ExtentOffset, ExtraExtentCount int
			MinimumBits, MaximumBits                                  [3]uint32
		}
	}
}

func r39SourceCases(t testing.TB) []r39SourceCase {
	t.Helper()
	path := os.Getenv("TERRAIN_V3_R39_CPU_ORACLE_PATH")
	if path == "" {
		_, source, _, ok := runtime.Caller(0)
		if !ok || !filepath.IsAbs(source) {
			t.Fatal("R39缺独立CPU oracle绝对来源")
		}
		path = filepath.Join(filepath.Dir(source), "..", "..", "..", "tmp", "r39-game-geos-sort-key-20261029", "a", "cpu-expected-r0.json")
	}
	if !filepath.IsAbs(path) || strings.EqualFold(filepath.Base(path), "config.json") {
		t.Fatal("R39 oracle路径非法")
	}
	raw, err := os.ReadFile(path)
	var oracle struct {
		SchemaVersion int
		Frozen        bool
		Cases         []r39SourceCase
	}
	if err != nil || json.Unmarshal(raw, &oracle) != nil || oracle.SchemaVersion != 1 || !oracle.Frozen || len(oracle.Cases) != 6 {
		t.Fatal("R39事前独立CPU oracle缺失或结构不符", err)
	}
	return oracle.Cases
}

func r39SourceRaw(t testing.TB, c r39SourceCase) []byte {
	t.Helper()
	raw, err := base64.StdEncoding.Strict().DecodeString(c.SourceBase64)
	if err != nil || len(raw) != c.SourceBytes || len(raw) < 4 || len(c.Raw.Geosets) != 1 || string(raw[:4]) != "MDLX" {
		t.Fatal("R39独立raw目录不符", c.ID, err)
	}
	g := c.Raw.Geosets[0]
	if g.RecordOffset < 12 || g.RecordBytes < 128 || g.RecordOffset+g.RecordBytes > len(raw) || int(binary.LittleEndian.Uint32(raw[g.RecordOffset:])) != g.RecordBytes || g.ExtentOffset+32 > g.RecordOffset+g.RecordBytes {
		t.Fatal("R39独立raw主extent跨度不符", c.ID)
	}
	for a := 0; a < 3; a++ {
		if binary.LittleEndian.Uint32(raw[g.ExtentOffset+4+a*4:]) != g.MinimumBits[a] || binary.LittleEndian.Uint32(raw[g.ExtentOffset+16+a*4:]) != g.MaximumBits[a] {
			t.Fatal("R39事前六raw字不符", c.ID)
		}
	}
	return raw
}

func r39CenterBits(c [3]float32) [3]uint32 {
	return [3]uint32{math.Float32bits(c[0]), math.Float32bits(c[1]), math.Float32bits(c[2])}
}

func TestR39GameGEOSSortCenterSourceAndIdentity(t *testing.T) {
	cases := r39SourceCases(t)
	byID := map[string]r39SourceCase{}
	for _, c := range cases {
		if _, exists := byID[c.ID]; exists {
			t.Fatal("R39 oracle重复ID")
		}
		byID[c.ID] = c
	}
	options := ClassicCompileOptions{ClassicBinaryMDX, ClassicKKWEEditorD3D8}
	compile := func(raw []byte, game bool) *ClassicDefinition {
		t.Helper()
		var d *ClassicDefinition
		var err error
		if game {
			d, err = CompileClassicGameNodeArithmetic(raw, options)
		} else {
			d, err = CompileClassic(raw, options)
		}
		if err != nil {
			t.Fatal("R39合法源未达实际Classic定义", err)
		}
		return d
	}
	t.Run("main_extent_raw_and_authored_center", func(t *testing.T) {
		c := byID["finite_cancel"]
		raw := r39SourceRaw(t, c)
		at := c.Raw.Geosets[0].ExtentOffset
		for _, words := range [][6]uint32{{0, 0, 0, 0, 0, 0}, {0x40800000, 0x80000000, 0x41000000, 0xc0000000, 0x80000000, 0xc0800000}} {
			b := bytes.Clone(raw)
			for i, w := range words {
				binary.LittleEndian.PutUint32(b[at+4+i*4:], w)
			}
			m, err := ParseSource(b)
			want := [3]uint32{}
			if words[0] != 0 {
				want = [3]uint32{0x3f800000, 0x80000000, 0x40000000}
			}
			if err != nil || m.Geosets[0].SortCenter == nil || !m.Geosets[0].gameSortCenter.present || r39CenterBits(*m.Geosets[0].SortCenter) != want || r39CenterBits(m.Geosets[0].gameSortCenter.center) != want {
				t.Fatal("零/反向/负零作者中点改变", err)
			}
		}
		// 独立在主尾插入一个全NaN额外extent，不能用它替换主中心；radius也不参加六值资格。
		extra := bytes.Repeat([]byte{0, 0, 0xc0, 0x7f}, 7)
		uv := at + 32
		b := append(append(append([]byte(nil), raw[:uv]...), extra...), raw[uv:]...)
		binary.LittleEndian.PutUint32(b[at:], 0x7fc00000)
		binary.LittleEndian.PutUint32(b[at+28:], 1)
		g := c.Raw.Geosets[0]
		binary.LittleEndian.PutUint32(b[g.RecordOffset:], uint32(g.RecordBytes+28))
		for _, ch := range c.Raw.Chunks {
			if ch.Tag == "GEOS" {
				binary.LittleEndian.PutUint32(b[ch.BodyOffset-4:], uint32(ch.Bytes+28))
			}
		}
		m, err := ParseSource(b)
		if err != nil || !m.Geosets[0].gameSortCenter.present || r39CenterBits(m.Geosets[0].gameSortCenter.center) != c.GameCenterBits {
			t.Fatal("主/额外extent或radius资格串域", err)
		}
		if got := compile(b, true).ExportGeometry().Geosets[0]; !got.HasSortCenter || r39CenterBits(got.SortCenter) != c.GameCenterBits {
			t.Fatal("真实Classic没有消费主中心")
		}
	})
	t.Run("finite_midpoint_overflow_and_legacy", func(t *testing.T) {
		for _, id := range []string{"source_midpoint_overflow", "source_negative_midpoint_overflow"} {
			c := byID[id]
			raw := r39SourceRaw(t, c)
			m, err := ParseSource(raw)
			if err != nil || m.Geosets[0].SortCenter != nil || !m.Geosets[0].gameSortCenter.present || r39CenterBits(m.Geosets[0].gameSortCenter.center) != c.GameCenterBits {
				t.Fatal("有限源溢出资格或Legacy中心改变", id, err)
			}
			if len(m.Warnings) != 1 || strings.Contains(m.Warnings[0], "近似") || !strings.Contains(m.Warnings[0], "源包围中心非有限") {
				t.Fatal("共享parser诊断预测了不存在的fallback", m.Warnings)
			}
			legacy, game := compile(raw, false), compile(raw, true)
			if legacy.ExportGeometry().Geosets[0].HasSortCenter || !game.ExportGeometry().Geosets[0].HasSortCenter || r39CenterBits(game.ExportGeometry().Geosets[0].SortCenter) != c.GameCenterBits {
				t.Fatal("真实定义没有分别消费旧/私有中心", id)
			}
			material, err := CompileClassic(raw, options, ClassicMaterialGameD3D9)
			if err != nil || material.Info().NodeDomain != 0 || !material.ExportGeometry().Geosets[0].HasSortCenter {
				t.Fatal("材质1/node0错误依赖Game节点域", err)
			}
			out := game.ExportGeometry()
			out.Geosets[0].SortCenter[0] = 0
			if r39CenterBits(game.ExportGeometry().Geosets[0].SortCenter) != c.GameCenterBits {
				t.Fatal("导出值写回不可变Game中心")
			}
		}
	})
	t.Run("raw_nonfinite_consumption_eligibility", func(t *testing.T) {
		c := byID["finite_cancel"]
		raw := r39SourceRaw(t, c)
		at := c.Raw.Geosets[0].ExtentOffset
		for _, word := range []uint32{0x7fc12345, 0x7f800000, 0xff800000} {
			for axis := 0; axis < 6; axis++ {
				b := bytes.Clone(raw)
				binary.LittleEndian.PutUint32(b[at+4+axis*4:], word)
				m, err := ParseSource(b)
				if err != nil || m.Geosets[0].SortCenter != nil || m.Geosets[0].gameSortCenter.present {
					t.Fatal("raw坏值被内部中心授信或全局拒绝", axis, word, err)
				}
				for _, game := range []bool{false, true} {
					if compile(b, game).ExportGeometry().Geosets[0].HasSortCenter {
						t.Fatal("raw非有限源伪造透明中心")
					}
				}
				// opaque同源编译仍合法；透明实际消费拒绝由renderer固定门承证。
				for _, ch := range c.Raw.Chunks {
					if ch.Tag == "MTLS" {
						binary.LittleEndian.PutUint32(b[ch.BodyOffset+24:], 0)
					}
				}
				if compile(b, true).ExportGeometry().Geosets[0].HasSortCenter {
					t.Fatal("opaque资格新增了假中心")
				}
			}
		}
	})
	t.Run("mdl_and_source_asset_private_copy", func(t *testing.T) {
		const mdl = `Version { FormatVersion 800, } Textures 1 { Bitmap { Image "r39.tga", } } Materials 1 { Material { Layer { FilterMode Blend, Unshaded, static TextureID 0, static Alpha 1, } } } Geoset { Vertices 3 {{-1,0,-1},{1,0,-1},{0,0,1},} Normals 3 {{0,-1,0},{0,-1,0},{0,-1,0},} TVertices 3 {{0,0},{1,0},{0,1},} Faces 1 3 { Triangles {{0,1,2},} } Groups 1 1 { Matrices {0}, } MaterialID 0, MinimumExtent {340282346638528859811704183484516925440,0,0}, MaximumExtent {340282346638528859811704183484516925440,0,0}, }`
		m, err := ParseMDLSource([]byte(mdl))
		if err != nil || m.Geosets[0].SortCenter != nil || !m.Geosets[0].gameSortCenter.present || math.Float32bits(m.Geosets[0].gameSortCenter.center[0]) != 0x7f800000 {
			t.Fatal("MDL同reader没有保有限源中点溢出", err)
		}
		d, err := CompileClassicGameNodeArithmetic([]byte(mdl), ClassicCompileOptions{ClassicTextMDL, ClassicKKWEEditorD3D8})
		if err != nil || !d.ExportGeometry().Geosets[0].HasSortCenter {
			t.Fatal("文本真实编译未承接Game中心", err)
		}
		c := byID["finite_cancel"]
		raw := r39SourceRaw(t, c)
		asset, err := ParseSourceAsset(raw, "MDX")
		if err != nil {
			t.Fatal(err)
		}
		first, held := asset.Snapshot()
		second, _ := asset.Snapshot()
		if SourceAssetParseABI != 2 || held <= 0 || !first.Geosets[0].gameSortCenter.present || r39CenterBits(first.Geosets[0].gameSortCenter.center) != c.GameCenterBits {
			t.Fatal("私有中心快照/ABI丢失")
		}
		first.Geosets[0].gameSortCenter.center[0] = 0
		first.Geosets[0].gameSortCenter.present = false
		first.Geosets[0].SortCenter[0] = 7
		third, _ := asset.Snapshot()
		if !second.Geosets[0].gameSortCenter.present || !third.Geosets[0].gameSortCenter.present || r39CenterBits(second.Geosets[0].gameSortCenter.center) != c.GameCenterBits || r39CenterBits(*third.Geosets[0].SortCenter) != c.GameCenterBits {
			t.Fatal("快照或公开中心写回不可变来源")
		}
		second.Geosets[0].SortCenter[0] = 9
		if r39CenterBits(second.Geosets[0].gameSortCenter.center) != c.GameCenterBits {
			t.Fatal("公开可写中心与可信私有值别名")
		}
	})
	t.Run("material_v2_identity_closure", func(t *testing.T) {
		for _, c := range cases {
			raw := r39SourceRaw(t, c)
			saved := bytes.Clone(raw)
			source := sha256.Sum256(raw)
			input := append(append(append([]byte(nil), source[:]...), 1, 0, 0, 0), 1, 1, 1)
			legacyExpected := sha256.Sum256(input[:38])
			previous := sha256.Sum256(input)
			wrap := func(tag string, value [32]byte) [32]byte {
				return sha256.Sum256(append(append([]byte(tag), 0, 1), value[:]...))
			}
			materialV2 := wrap("classic-game-material-definition-v2", previous)
			historicalScalar := wrap("classic-game-scalar-definition-v1", materialV2)
			historicalNode := wrap("classic-game-node-arithmetic-definition-v2", historicalScalar)
			if hex.EncodeToString(historicalNode[:]) != c.ExpectedFullKeyHex {
				t.Fatal("冻结R39历史M2协议不符", c.ID)
			}
			materialExpected := wrap("classic-game-material-definition-v3", materialV2)
			scalarExpected := wrap("classic-game-scalar-definition-v1", materialExpected)
			nodeExpected := wrap("classic-game-node-arithmetic-definition-v2", scalarExpected)
			legacy := compile(raw, false)
			node := compile(raw, true)
			material, e := CompileClassic(raw, options, ClassicMaterialGameD3D9)
			scalar, se := CompileClassicGameScalar(raw, options)
			gameLegacy, le := CompileClassicGame(raw, options, ClassicMaterialLegacy)
			if e != nil || se != nil || le != nil || legacy.Info().Key != ClassicDefinitionKey(legacyExpected) || gameLegacy.Info().Key != legacy.Info().Key || material.Info().Key != ClassicDefinitionKey(materialExpected) || scalar.Info().Key != ClassicDefinitionKey(scalarExpected) || node.Info().Key != ClassicDefinitionKey(nodeExpected) || hex.EncodeToString(legacyExpected[:]) != c.ExpectedSharedKeyHex {
				t.Fatal("M1/M2/S1/N2独立协议期望不闭合", c.ID, e, se, le)
			}
			for _, d := range []*ClassicDefinition{legacy, material, scalar, node} {
				if d.Info().SharedKey != legacy.Info().Key || d.Info().CompilerABI != 1 || d.Info().SourceSHA != ClassicDefinitionKey(source) {
					t.Fatal("旧共同身份/ABI/source改变", c.ID)
				}
			}
			if !bytes.Equal(raw, saved) || node.Info().Key == ClassicDefinitionKey(previous) {
				t.Fatal("改写源或仍复用旧M1", c.ID)
			}
		}
	})
	t.Run("metadata_layout_retained_and_quote", func(t *testing.T) {
		if unsafe.Sizeof(Geoset{}) != 256 || unsafe.Offsetof(Geoset{}.SortCenter) != 232 || unsafe.Offsetof(Geoset{}.gameSortCenter) != 240 || unsafe.Sizeof(ClassicGeoset{}) != 224 || unsafe.Sizeof(ClassicDefinitionInfo{}) != 184 || unsafe.Sizeof(ClassicDefinition{}) != 560 || unsafe.Sizeof(Model{}) != 728 || unsafe.Sizeof(SourceAsset{}) != 24 {
			t.Fatal("AMD64真实布局不等事前字段合同", unsafe.Sizeof(Geoset{}), unsafe.Sizeof(ClassicGeoset{}))
		}
		// 固定capacity夹具仅核真实visitor，不用其输出反填旧240B或泛化fresh容量相等。
		m := &Model{Geosets: make([]Geoset, 2, 3)}
		m.Geosets[0].gameSortCenter.present = true
		held := sourceAssetRetainedBytes(reflect.ValueOf(m), make(map[sourceAssetVisit]bool))
		if held != 728+3*256 {
			t.Fatal("私有flat元数据漏账或双收", held)
		}
		center := [3]float32{1, 2, 3}
		m.Geosets[0].SortCenter = &center
		if got := sourceAssetRetainedBytes(reflect.ValueOf(m), make(map[sourceAssetVisit]bool)); got != held+12 {
			t.Fatal("原Legacy指针计账变化", got)
		}
		for _, c := range cases {
			raw := r39SourceRaw(t, c)
			n := uint64(len(raw))
			asset, assetErr := ParseSourceAsset(raw, "MDX")
			if assetErr != nil {
				t.Fatal("真实raw源图未达容量计费门", c.ID, assetErr)
			}
			// 同一256B布局以真实fresh容量为起点，只增三槽，不能假定跨布局cap相等。
			wider := *asset.model
			wider.Geosets = make([]Geoset, len(asset.model.Geosets), cap(asset.model.Geosets)+3)
			copy(wider.Geosets, asset.model.Geosets)
			widerBytes := int64(len(raw)) + sourceAssetRetainedBytes(reflect.ValueOf(&wider), make(map[sourceAssetVisit]bool))
			if widerBytes != asset.RetainedBytes()+3*256 {
				t.Fatal("真实源图capacity没有按元素尺寸收费", c.ID, widerBytes, asset.RetainedBytes())
			}
			q, err := QuoteRibbonCompile(raw, options, 1<<30)
			parse, retained := n*7+128+65536, n*8+256+65536
			if err != nil || q.ParseWorkspaceUpper != parse || q.RetainedUpper != retained || q.TypedDefinitionsUpper != retained || q.WorkspacePeakUpper != parse+2*retained || q.WorkStepsUpper != n*8 || q.LayerUpper != 1 {
				t.Fatal("独立count/7n报价不符", c.ID, err, q)
			}
			legacy, game := compile(raw, false), compile(raw, true)
			if legacy.Info().RetainedBytes != game.Info().RetainedBytes || legacy.Info().RetainedBytes+game.Info().RetainedBytes > q.WorkspacePeakUpper {
				t.Fatal("typed零增量或已有峰值覆盖不符", c.ID)
			}
		}
	})
}
