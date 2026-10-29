package mdx

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"reflect"
	"strings"
	"testing"
	"unsafe"
)

// 两种真实文件输入均带完整UVAS/UVBS；预期只取原字段字面，不用被测输出造gold。
func r29MaterialSource(t testing.TB, format ClassicFormat, shading, coord uint32, txan int32) []byte {
	t.Helper()
	if format == ClassicTextMDL {
		flag := ""
		if shading&2 != 0 {
			flag = "SphereEnvMap,"
		}
		return []byte(fmt.Sprintf(`Version { FormatVersion 800, }
Textures 1 { Bitmap { Image "a.blp", } }
Materials 1 { Material { Layer { FilterMode None, Unshaded, %s static TextureID 0, TVertexAnimId %d, CoordId %d, static Alpha 1, } } }
Geoset {
 Vertices 3 { {0,0,0}, {1,0,0}, {0,1,0}, }
 Normals 3 { {0,0,1}, {0,0,1}, {0,0,1}, }
 TVertices 3 { {0,0}, {1,0}, {0,1}, }
 VertexGroup { 0, 0, 0, }
 Faces 1 3 { Triangles { {0,1,2}, } }
 Groups 1 1 { Matrices { 0 }, }
 MaterialID 0,
}
`, flag, txan, coord))
	}
	source := r3BinaryMesh()
	at := bytes.Index(source, []byte("LAYS"))
	if at < 0 || at+36 > len(source) || binary.LittleEndian.Uint32(source[at+4:]) != 1 || binary.LittleEndian.Uint32(source[at+8:]) != 28 {
		t.Fatal("原二进制夹具没有声明的单层记录")
	}
	binary.LittleEndian.PutUint32(source[at+16:], shading)
	binary.LittleEndian.PutUint32(source[at+24:], uint32(txan))
	binary.LittleEndian.PutUint32(source[at+28:], coord)
	return source
}

func r29MaterialReject(t testing.TB, source []byte, options ClassicCompileOptions, domain ClassicMaterialDomain, marker string) {
	t.Helper()
	d, err := CompileClassic(source, options, domain)
	if d != nil || err == nil || errors.Is(err, ErrNoGeometry) || errors.Is(err, ErrClassicUnsupported) || marker != "" && !strings.Contains(err.Error(), marker) {
		t.Fatalf("坏引用或正文未明确拒绝：definition=%v error=%v marker=%s", d, err, marker)
	}
}

func r29MaterialSample(t testing.TB, d *ClassicDefinition, source []byte, shading, coord uint32, txan int32) {
	t.Helper()
	before := append([]byte(nil), source...)
	g := d.ExportGeometry()
	if len(g.Geosets) != 1 || len(g.Geosets[0].UVSets) != 1 || !reflect.DeepEqual(g.Geosets[0].UVSets[0], []float32{0, 0, 1, 0, 0, 1}) || !reflect.DeepEqual(g.Geosets[0].Draws[0].Indices, []uint16{0, 1, 2}) {
		t.Fatal("合法文件没有保完整原UV和非零索引")
	}
	l := g.Materials[0].Layers[0]
	if l.Shading != shading || l.CoordID != coord || l.TextureAnimationID != txan || d.Info().DefaultUVBytes != 24 || d.Info().MaterialDomain != ClassicMaterialGameD3D9 {
		t.Fatal("域元数据或原未消费引用被改写", l, d.Info())
	}
	input := r3Input(0)
	input.Time.Sequence = -1
	s, err := d.NewSampler().Sample(input)
	if err != nil || len(s.Geosets) != 1 || !s.Geosets[0].Visible || len(s.Layers) != 1 || s.Layers[0].Visibility != 255 || s.Layers[0].TextureAnimationID != txan {
		t.Fatal("合法null输入未达完整采样消费者", s, err)
	}
	if !bytes.Equal(source, before) {
		t.Fatal("冷编译改写调用者源")
	}
}

func TestR29ClassicMaterialDomainNullUVReferences(t *testing.T) {
	for _, format := range []ClassicFormat{ClassicBinaryMDX, ClassicTextMDL} {
		prefix := "mdx_"
		if format == ClassicTextMDL {
			prefix = "mdl_"
		}
		options := ClassicCompileOptions{format, ClassicKKWEEditorD3D8}
		for _, tc := range []struct {
			name           string
			shading, coord uint32
			txan           int32
		}{
			{"sphere_unused_positive_txan", 3, 17, 17},
			{"sphere_fmt0_unused_negative_txan", 3, math.MaxUint32, -2},
			{"normal_fmt0_unused_positive_txan", 1, math.MaxUint32, 17},
			{"normal_fmt0_unused_negative_txan", 1, math.MaxUint32, -2},
		} {
			t.Run(prefix+tc.name, func(t *testing.T) {
				source := r29MaterialSource(t, format, tc.shading, tc.coord, tc.txan)
				frozen := append([]byte(nil), source...)
				d, err := CompileClassic(source, options, ClassicMaterialGameD3D9)
				if err != nil {
					t.Fatal("Game未消费引用不应阻断完整源", err)
				}
				r29MaterialSample(t, d, source, tc.shading, tc.coord, tc.txan)
				if !bytes.Equal(source, frozen) {
					t.Fatal("Game编译改写了源正文")
				}
				r29MaterialReject(t, source, options, ClassicMaterialLegacy, "TXAN")
			})
		}
		t.Run(prefix+"real_uv_bad_coord", func(t *testing.T) {
			good := r29MaterialSource(t, format, 1, 0, -1)
			if _, err := CompileClassic(good, options, ClassicMaterialGameD3D9); err != nil {
				t.Fatal("坏坐标对照未先证合法文件", err)
			}
			for _, domain := range []ClassicMaterialDomain{ClassicMaterialLegacy, ClassicMaterialGameD3D9} {
				r29MaterialReject(t, r29MaterialSource(t, format, 1, 17, -1), options, domain, "UV")
			}
			// 缺源UV与消费零UV是两回事；不能为了Game正例放松共享reader。
			missing := r29MaterialSource(t, format, 3, 17, -1)
			if format == ClassicBinaryMDX {
				geoAt, uvAt := bytes.Index(missing, []byte("GEOS")), bytes.Index(missing, []byte("UVAS"))
				if geoAt < 0 || uvAt < geoAt || uvAt >= len(missing) {
					t.Fatal("冻结UV尾边界不符")
				}
				removed := uint32(len(missing) - uvAt)
				binary.LittleEndian.PutUint32(missing[geoAt+4:], binary.LittleEndian.Uint32(missing[geoAt+4:])-removed)
				binary.LittleEndian.PutUint32(missing[geoAt+8:], binary.LittleEndian.Uint32(missing[geoAt+8:])-removed)
				missing = missing[:uvAt]
			} else {
				missing = bytes.Replace(missing, []byte(" TVertices 3 { {0,0}, {1,0}, {0,1}, }\n"), nil, 1)
			}
			for _, domain := range []ClassicMaterialDomain{ClassicMaterialLegacy, ClassicMaterialGameD3D9} {
				r29MaterialReject(t, missing, options, domain, "")
			}
		})
		t.Run(prefix+"real_uv_bad_txan", func(t *testing.T) {
			if _, err := CompileClassic(r29MaterialSource(t, format, 1, 0, -1), options); err != nil {
				t.Fatal("坏TXAN引用对照未先证合法文件", err)
			}
			for _, domain := range []ClassicMaterialDomain{ClassicMaterialLegacy, ClassicMaterialGameD3D9} {
				for _, txan := range []int32{17, -2} {
					r29MaterialReject(t, r29MaterialSource(t, format, 1, 0, txan), options, domain, "TXAN")
				}
			}
		})
		t.Run(prefix+"bad_txan_record_or_track", func(t *testing.T) {
			source := r29MaterialSource(t, format, 3, math.MaxUint32, -2)
			if _, err := CompileClassic(source, options, ClassicMaterialGameD3D9); err != nil {
				t.Fatal("null夹具自身尚不合法", err)
			}
			var bad [][]byte
			if format == ClassicBinaryMDX {
				bad = append(bad, append(append([]byte(nil), source...), r27SNDSChunk("TXAN", []byte{3, 0, 0, 0})...))
				// 有界TXAN槽中的KTAT轨道截断；错误不能因自身引用未消费而消失。
				bad = append(bad, append(append([]byte(nil), source...), r27SNDSChunk("TXAN", []byte{8, 0, 0, 0, 'K', 'T', 'A', 'T'})...))
			} else {
				bad = append(bad, append(append([]byte(nil), source...), []byte(`TextureAnims 1 { TVertexAnim { Translation 1 { Linear, 0: {0,0}, } } }`)...))
				bad = append(bad, append(append([]byte(nil), source...), []byte(`TextureAnims 1 { TVertexAnim { Translation 1 { Linear, GlobalSeqId 99, 0: {0,0,0}, } } }`)...))
			}
			for _, b := range bad {
				for _, domain := range []ClassicMaterialDomain{ClassicMaterialLegacy, ClassicMaterialGameD3D9} {
					r29MaterialReject(t, b, options, domain, "")
				}
			}
		})
	}
	t.Run("domain_arguments", func(t *testing.T) {
		source := r3BinaryMesh()
		options := ClassicCompileOptions{ClassicBinaryMDX, ClassicKKWEEditorD3D8}
		implicit, err := CompileClassic(source, options)
		if err != nil {
			t.Fatal(err)
		}
		explicit, err := CompileClassic(source, options, ClassicMaterialLegacy)
		if err != nil || implicit.Info() != explicit.Info() || implicit.Info().MaterialDomain != ClassicMaterialLegacy {
			t.Fatal("默认Legacy与显式Legacy不等", err)
		}
		for _, domains := range [][]ClassicMaterialDomain{{2}, {255}, {0, 1}, {1, 1}} {
			if d, err := CompileClassic(source, options, domains...); d != nil || err == nil || !strings.Contains(err.Error(), "材质域") {
				t.Fatal("接受未知或多材质域", domains, err)
			}
		}
	})
	t.Run("legacy_and_shared_identity", func(t *testing.T) {
		source := r3BinaryMesh()
		options := ClassicCompileOptions{ClassicBinaryMDX, ClassicKKWEEditorD3D8}
		legacy, err := CompileClassic(source, options)
		if err != nil {
			t.Fatal(err)
		}
		game, err := CompileClassic(source, options, ClassicMaterialGameD3D9)
		if err != nil {
			t.Fatal(err)
		}
		// 旧38B完整输入由协议字段独立拼出；不是文件来源核对hash。
		body := sha256.Sum256(source)
		var keyInput [39]byte
		copy(keyInput[:32], body[:])
		binary.LittleEndian.PutUint32(keyInput[32:], 1)
		keyInput[36], keyInput[37], keyInput[38] = 1, 1, 1
		oldKey := ClassicDefinitionKey(sha256.Sum256(keyInput[:38]))
		previousGameKey := sha256.Sum256(keyInput[:])
		gameHash := sha256.New()
		gameHash.Write([]byte("classic-game-material-definition-v2\x00\x01"))
		gameHash.Write(previousGameKey[:])
		materialV2 := gameHash.Sum(nil)
		gameHash.Reset()
		gameHash.Write([]byte("classic-game-material-definition-v3\x00\x01"))
		gameHash.Write(materialV2)
		var gameKey ClassicDefinitionKey
		copy(gameKey[:], gameHash.Sum(nil))
		if legacy.Info().Key != oldKey || legacy.Info().SharedKey != oldKey || game.Info().SharedKey != oldKey || game.Info().Key != gameKey || gameKey == oldKey || legacy.Info().CompilerABI != 1 {
			t.Fatal("完整域键或旧共同38B身份不兼容")
		}
		if legacy.Info().DefaultUVBytes != 0 || game.Info().DefaultUVBytes != 0 {
			t.Fatal("无null消费者也报默认输入")
		}
		changed := append([]byte(nil), source...)
		changed[bytes.Index(changed, []byte("a.blp"))] = 'b'
		other, err := CompileClassic(changed, options, ClassicMaterialGameD3D9)
		if err != nil || other.Info().SharedKey == oldKey {
			t.Fatal("异源误共享", err)
		}
		text, err := CompileClassic(r29MaterialSource(t, ClassicTextMDL, 1, 0, -1), ClassicCompileOptions{ClassicTextMDL, ClassicKKWEEditorD3D8})
		if err != nil || text.Info().SharedKey == oldKey {
			t.Fatal("异格式误共享", err)
		}
		if !reflect.DeepEqual(legacy.ExportGeometry(), game.ExportGeometry()) || !reflect.DeepEqual(legacy.TextureRequirements(), game.TextureRequirements()) {
			t.Fatal("材质域改变了共同源正文")
		}
	})
	t.Run("shared_pose_and_retained_layout", func(t *testing.T) {
		m := r3ClassicModel()
		m.TextureAnimations = []TextureAnimation{{Translation: r3Track(3, []int32{0, 100}, [][4]float32{{}, {.75}})}}
		for i := range m.Materials[0].Layers {
			m.Materials[0].Layers[i].Shading = 3
		}
		options := ClassicCompileOptions{ClassicBinaryMDX, ClassicKKWEEditorD3D8}
		legacy, err := compileClassicModel(m, [32]byte{1}, 32, options)
		if err != nil {
			t.Fatal(err)
		}
		game, err := compileClassicModel(m, [32]byte{1}, 32, options, ClassicMaterialGameD3D9)
		if err != nil {
			t.Fatal(err)
		}
		if legacy.Info().DefaultUVBytes != 0 || game.Info().DefaultUVBytes != 24 || legacy.Info().RetainedBytes != game.Info().RetainedBytes || len(game.txans) != 1 || len(game.txans[0].translation.keys) == 0 {
			t.Fatal("默认输入被双计／完整TXAN被剪掉", legacy.Info(), game.Info())
		}
		if unsafe.Sizeof(ClassicDefinitionInfo{}) != 184 || unsafe.Sizeof(ClassicDefinition{}) != 560 {
			t.Fatal("实际amd64 owned结构与事前布局不符", unsafe.Sizeof(ClassicDefinitionInfo{}), unsafe.Sizeof(ClassicDefinition{}))
		}
		owned := uint64(sourceAssetRetainedBytes(reflect.ValueOf(game), make(map[sourceAssetVisit]bool)))
		if owned+32 != game.Info().RetainedBytes || owned < uint64(unsafe.Sizeof(ClassicDefinition{})) {
			t.Fatal("owned Visitor漏计新字段或结构头")
		}
		for _, frame := range []int32{0, 50, 100} {
			a, e := legacy.NewSampler().Sample(r3Input(frame))
			if e != nil {
				t.Fatal(e)
			}
			b, e := game.NewSampler().Sample(r3Input(frame))
			if e != nil {
				t.Fatal(e)
			}
			b.Definition = a.Definition
			if !reflect.DeepEqual(a, b) {
				t.Fatal("跨域共同采样正文不同", frame)
			}
		}
		ka, _ := legacy.PrepareSampleKey(r3Input(0))
		kb, _ := game.PrepareSampleKey(r3Input(0))
		if ka.Equivalent(kb) {
			t.Fatal("完整采样key误跨域复用")
		}
		// 多null同geo只计一次；隐藏也必须预留，未绑定材质不计，两个geo各计。
		m.GeosetAnimations = []GeosetAnimation{{GeosetID: 5, Alpha: 0}}
		m.Materials = append(m.Materials, Material{Layers: []Layer{{Shading: 2, TextureID: 0, TextureAnimationID: -2, Alpha: 0}}})
		hidden, e := compileClassicModel(m, [32]byte{1}, 32, options, ClassicMaterialGameD3D9)
		if e != nil || hidden.Info().DefaultUVBytes != 24 {
			t.Fatal("隐藏或未绑定材质计数不符", e)
		}
		unboundOnly := r3ClassicModel()
		unboundOnly.Materials = append(unboundOnly.Materials, Material{Layers: []Layer{{Shading: 2, TextureID: 0, TextureAnimationID: -2, Alpha: 0}}})
		unbound, e := compileClassicModel(unboundOnly, [32]byte{1}, 32, options, ClassicMaterialGameD3D9)
		if e != nil || unbound.Info().DefaultUVBytes != 0 {
			t.Fatal("未绑定null材质错误计费", e)
		}
		second := m.Geosets[0]
		second.ID = 6
		m.Geosets = append(m.Geosets, second)
		two, e := compileClassicModel(m, [32]byte{1}, 32, options, ClassicMaterialGameD3D9)
		if e != nil || two.Info().DefaultUVBytes != 48 {
			t.Fatal("多GEOS默认输入计数不符", e)
		}
		for _, pair := range [][2]uint64{{0, 0}, {math.MaxUint64 - 24, 3}} {
			got, e := classicDefaultUVBytes(pair[0], pair[1])
			if e != nil || got != pair[0]+pair[1]*8 {
				t.Fatal("零／恰界默认输入计数", got, e)
			}
		}
		for _, pair := range [][2]uint64{{0, math.MaxUint64/8 + 1}, {math.MaxUint64 - 23, 3}} {
			if _, e := classicDefaultUVBytes(pair[0], pair[1]); e == nil {
				t.Fatal("乘／加溢出未拒绝")
			}
		}
		// 真实公开源和效果发布校验共同来源；不以SharedKey放松pose或整源。
		source := r16MixedSource(false)
		opts := ClassicCompileOptions{ClassicTextMDL, ClassicKKWEEditorD3D8}
		ld, e := CompileClassic(source, opts)
		if e != nil {
			t.Fatal(e)
		}
		gd, e := CompileClassic(source, opts, ClassicMaterialGameD3D9)
		if e != nil {
			t.Fatal(e)
		}
		q, e := QuoteRibbonCompile(source, opts, 1<<30)
		if e != nil || ld.Info().RetainedBytes+gd.Info().RetainedBytes > q.TypedDefinitionsUpper {
			t.Fatal("真实typed报价没有覆盖两域owned大小", q, e)
		}
		state := r16New(t, r16Compile(t, source))
		candidate := r16Candidate(t, state, 1, 1)
		if e = candidate.Publish(r16Pose(8), ModelPublishHooks{ReadRibbonTick: func() (uint32, error) { return 0, nil }}); e != nil {
			t.Fatal(e)
		}
		_, publication, e := candidate.Freeze()
		if e != nil {
			t.Fatal(e)
		}
		for _, d := range []*ClassicDefinition{ld, gd} {
			input := publication.ClassicInput(255)
			if _, e = d.NewSampler().Sample(input); e != nil {
				t.Fatal("同源双域不能消费真实发布", e)
			}
			input.Time.FrameMS++
			if _, e = d.NewSampler().Sample(input); e == nil {
				t.Fatal("材质域放松了发布pose门")
			}
			wrong := *publication
			wrong.info.SourceSHA[0] ^= 1
			if _, e = d.NewSampler().Sample(wrong.ClassicInput(255)); e == nil {
				t.Fatal("材质域放松了真实来源门")
			}
		}
	})
}
