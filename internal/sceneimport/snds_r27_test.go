package sceneimport

import (
	"bytes"
	"context"
	"encoding/binary"
	"maps"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/doo"
	"terrainstudiokaijuv3/internal/war3/mdx"
	"terrainstudiokaijuv3/internal/war3/slk"
)

// 声音块外层保持完整，仅以正文长度区分合法与结构错误。
func r27AppendSNDS(source []byte, size int) []byte {
	out := bytes.Clone(source)
	out = append(out, []byte("SNDS")...)
	out = binary.LittleEndian.AppendUint32(out, uint32(size))
	return append(out, make([]byte, size)...)
}

type r27TrackedMap struct {
	files resourceMap
	sizes []string
	reads []string
}

func (m *r27TrackedMap) OriginalMemberSize(name string) (uint64, error) {
	m.sizes = append(m.sizes, normalizedResource(name))
	return m.files.OriginalMemberSize(name)
}

func (m *r27TrackedMap) ReadOriginalMember(name string) ([]byte, error) {
	m.reads = append(m.reads, normalizedResource(name))
	return m.files.ReadOriginalMember(name)
}

const r27DirectionalMDL = `Version { FormatVersion 800, }
Sequences 1 { Anim "Stand" { Interval {0,60000}, } }
Light "r27-sun" { ObjectId 0, Directional, static Color {1,0.5,0.25}, static Intensity 2, static AmbColor {0.2,0.4,0.6}, static AmbIntensity 1, }
PivotPoints 1 { {0,0,0}, }`

func r27DirectionalBinary(t *testing.T) []byte {
	t.Helper()
	encoded, err := mdx.CompileMDL([]byte(r27DirectionalMDL))
	if err != nil {
		t.Fatal("合法方向灯文本无法转为完整输入：", err)
	}
	light, err := mdx.ParseLighting(encoded.Binary)
	if err != nil || light == nil || len(light.Lights) != 1 || light.Lights[0].Type != 1 {
		t.Fatal("方向灯输入未到达真实灯资格：", light, err)
	}
	if _, err = light.Model.BuildSceneLightRig(); err != nil {
		t.Fatal("合法方向灯rig不可达：", err)
	}
	return encoded.Binary
}

// 复用R9完整冷地图，仅给两条普通DOO补真实资源与受控SNDS正文。
func r27ColdDocument(t *testing.T, light []byte) (*editdoc.Document, string, resourceMap) {
	t.Helper()
	files, initial := r9ColdFiles(t, r9DefaultRaw())
	// R9的BAD!用于故意缺行的测试；此处只保留已有完整元数据的CLIF。
	if len(initial.Terrain.CliffIDs) != 2 || initial.Terrain.CliffIDs[0] != ([4]byte{'C', 'L', 'I', 'F'}) || initial.Terrain.CliffIDs[1] != ([4]byte{'B', 'A', 'D', '!'}) {
		t.Fatal("R9冷地形的原崖坡前置与预期不同")
	}
	initial.Terrain.CliffIDs = initial.Terrain.CliffIDs[:1]
	files["war3map.w3e"] = r10TerrainBody(initial)
	table := bytes.Clone(files[`doodads\doodads.slk`])
	originalTable, err := slk.Parse(table)
	if err != nil || !tableHasColumn(originalTable, "pathTex") || tableHasColumn(originalTable, "shadow") {
		t.Fatal("R9原定义没有预期列：", err)
	}
	// SLK记录按Y坐标寻址；原表头的Y1由前项继承，不依赖原始行文本拼写。
	table = append(table, []byte("C;X5;Y1;K\"shadow\"\n")...)
	table = append(table, []byte("C;X1;Y4;K\"B027\"\nC;X2;K\"models\\bad\"\nC;X3;K1\nC;X4;K\"_\"\nC;X5;K0\n")...)
	table = append(table, []byte("C;X1;Y5;K\"G027\"\nC;X2;K\"models\\good\"\nC;X3;K1\nC;X4;K\"_\"\nC;X5;K0\n")...)
	completeTable, err := slk.Parse(table)
	if err != nil || !tableHasColumn(completeTable, "pathTex") || !tableHasColumn(completeTable, "shadow") {
		t.Fatal("扩展后的冷地图定义列不可达：", err)
	}
	for _, id := range []string{"SP01", "NONE"} {
		if originalTable.Row(id) == nil || completeTable.Row(id) == nil {
			t.Fatal("扩展定义丢失原特殊对象：", id)
		}
		for _, column := range []string{"file", "numVar", "pathTex"} {
			if originalTable.Get(id, column) != completeTable.Get(id, column) {
				t.Fatal("扩展定义改写原特殊对象字段：", id, column)
			}
		}
	}
	for _, item := range []struct {
		id   [4]byte
		path string
	}{{[4]byte{'B', '0', '2', '7'}, `models\bad`}, {[4]byte{'G', '0', '2', '7'}, `models\good`}} {
		profile := resolveProfile(item.id, 0, completeTable, nil, nil, nil)
		if profile.Error != "" || profile.Kind != "doodad" || profile.Path != item.path || !profile.PathingKnown || profile.PathingAlive != "_" || !profile.ShadowKnown || !profile.WalkableKnown {
			t.Fatal("两模型的正式profile输入不可达：", profile)
		}
	}
	files[`doodads\doodads.slk`] = table
	file, err := doo.Parse(files["war3map.doo"])
	if err != nil {
		t.Fatal(err)
	}
	file.Entries = []doo.Entry{
		{TypeID: [4]byte{'B', '0', '2', '7'}, X: -256, Y: 0, Z: 0, ScaleX: 1, ScaleY: 1, ScaleZ: 1, Flags: 6, Life: 255, ItemTable: -1, UniqueID: 101},
		{TypeID: [4]byte{'G', '0', '2', '7'}, X: 256, Y: 0, Z: 0, ScaleX: 1, ScaleY: 1, ScaleZ: 1, Flags: 6, Life: 255, ItemTable: -1, UniqueID: 102},
	}
	files["war3map.doo"], err = file.Build()
	if err != nil {
		t.Fatal(err)
	}
	files[`models\bad0.mdx`] = r27AppendSNDS(r3SourceModel(), 271)
	files[`models\bad.mdx`] = r3SourceModel()
	files[`models\good0.mdx`] = r27AppendSNDS(r3SourceModel(), 272)
	for _, name := range []string{"a.blp", "b.blp", "c.blp"} {
		files[name] = fixtureMips()
	}
	files["light.mdx"] = bytes.Clone(light)
	files["light.mdl"] = []byte(r27DirectionalMDL)
	gameDir := t.TempDir()
	r8Archive(t, filepath.Join(gameDir, "war3.mpq"), resourceMap{})
	doc := r9OpenColdDocument(t, files, initial, nil)
	return doc, gameDir, files
}

func TestR27SceneImportSNDSRejectsCorruptSourceWithoutFallback(t *testing.T) {
	t.Run("候选失败归还资源并保后续合法模型", func(t *testing.T) {
		files := r3ModelFiles()
		files[`models\seed.mdx`] = r3SourceModel()
		files[`models\bad0.mdx`] = r27AppendSNDS(r3SourceModel(), 271)
		files[`models\bad.mdx`] = r3SourceModel()
		files[`models\good0.mdx`] = r27AppendSNDS(r3SourceModel(), 272)
		tracked := &r27TrackedMap{files: files}
		i, client := r3Importer(files)
		i.doc = tracked
		client.files[`models\bad0.mdx`] = r3SourceModel()
		client.files[`models\bad.mdx`] = r3SourceModel()
		seedProfile := Profile{Path: `models\seed.mdx`}
		seed, err := i.model(&seedProfile)
		if err != nil || seed.Definition == nil {
			t.Fatal("合法前驱模型不可达：", err)
		}
		i.registerModel(seed)
		bank := i.modelBank()
		cost, billed, directories := bank.cost, maps.Clone(bank.billed), maps.Clone(bank.directories)
		models, modelOrder, modelCache := maps.Clone(i.models), slices.Clone(i.modelOrder), maps.Clone(i.modelCache)
		textures, textureCache := maps.Clone(i.textures), maps.Clone(i.textureCache)
		sources, consumers := maps.Clone(i.sources), maps.Clone(i.modelConsumer)
		clientReads := client.reads
		tracked.sizes, tracked.reads = nil, nil
		profile := Profile{Path: `models\bad.mdx`}
		beforeProfile := profile
		bad := files[`models\bad0.mdx`]
		options := mdx.ClassicCompileOptions{Format: mdx.ClassicBinaryMDX, Target: mdx.ClassicKKWEEditorD3D8}
		if _, err = mdx.QuoteRibbonCompile(bad, options, ModelCompileMaxWorkSteps); err != nil {
			t.Fatal("坏SNDS外层未通过真实报价前置：", err)
		}
		if _, err = i.model(&profile); err == nil || !strings.Contains(err.Error(), "SNDS") || !strings.Contains(strings.ToLower(err.Error()), "bad0.mdx") {
			t.Fatal("已选坏模型未传播具体SNDS错误：", err)
		}
		if profile != beforeProfile || client.reads != clientReads || !reflect.DeepEqual(tracked.sizes, []string{`models\bad0.mdx`}) || !reflect.DeepEqual(tracked.reads, []string{`models\bad0.mdx`}) {
			t.Fatal("失败改变profile或继续尝试地图／客户端其他候选：", profile, tracked.sizes, tracked.reads, client.reads)
		}
		if bank.cost != cost || !reflect.DeepEqual(bank.billed, billed) || !reflect.DeepEqual(bank.directories, directories) || !reflect.DeepEqual(i.models, models) || !reflect.DeepEqual(i.modelOrder, modelOrder) || !reflect.DeepEqual(i.modelCache, modelCache) || !reflect.DeepEqual(i.textures, textures) || !reflect.DeepEqual(i.textureCache, textureCache) || !reflect.DeepEqual(i.sources, sources) || !reflect.DeepEqual(i.modelConsumer, consumers) {
			t.Fatal("坏SNDS候选污染原目录或预算")
		}
		goodProfile := Profile{Path: `models\good.mdx`}
		good, err := i.model(&goodProfile)
		if err != nil || good.Definition == nil || !good.Definition.Info().Dependencies.Sounds || !strings.EqualFold(goodProfile.Path, "models/good0.mdx") {
			t.Fatal("失败后合法SNDS模型未准备或丢失实际源：", goodProfile, err)
		}
		if len(good.Unsupported) != 1 || good.Unsupported[0].Feature != modelSoundFeature || !strings.Contains(good.Unsupported[0].Detail, "声音=true") || !strings.Contains(good.Unsupported[0].Detail, "不播放") || i.modelConsumer[modelConsumerKey(goodProfile)] != "" {
			t.Fatal("合法SNDS的非视觉诊断丢失或误阻模型消费者资格：", good.Unsupported)
		}
		if !attachmentOnlyUnsupported(good) {
			t.Fatal("非视觉声音诊断误阻已有附件／岸浪资格")
		}
	})

	t.Run("普通冷准备保作者并隔离坏模型", func(t *testing.T) {
		light := r27AppendSNDS(r27DirectionalBinary(t), 272)
		doc, gameDir, files := r27ColdDocument(t, light)
		beforeState := doc.State()
		before := doc.QueryPlacements([4]float32{-2048, -2048, 2048, 2048})
		if len(before) != 2 {
			t.Fatal("测试未建立两条作者记录：", before)
		}
		reachedModels := false
		prepared, err := Prepare(context.Background(), doc, gameDir, func(stage string) {
			if stage == "解析普通模型定义" {
				reachedModels = true
			}
		})
		if !reachedModels {
			t.Fatal("真实Prepare未到普通模型定义阶段：", err)
		}
		if err != nil || prepared == nil {
			t.Fatal("普通模型坏SNDS不应拒绝整个地图：", err)
		}
		badID := [4]byte{'B', '0', '2', '7'}
		bad, badReady := prepared.FindProfile(badID, 0)
		good, goodReady := prepared.FindProfile([4]byte{'G', '0', '2', '7'}, 0)
		if bad.TypeID != badID || badReady || bad.Ready || !strings.Contains(bad.Error, "SNDS") || !strings.Contains(strings.ToLower(bad.Error), "bad0.mdx") {
			t.Fatal("坏profile未保已选源及SNDS错误：", bad)
		}
		if !goodReady || !good.Ready || !good.Editable || good.ConsumerReason != "" || good.Error != "" || good.Asset == (render.AssetKey{}) || good.ModelSourceKey == (render.LogicalSourceKey{}) || !strings.EqualFold(good.Path, "models/good0.mdx") {
			t.Fatal("合法SNDS主网格应Ready且可编辑：", good)
		}
		named := false
		for _, model := range prepared.Scene.Models {
			if model.Key == good.Asset && model.SourceKey == good.ModelSourceKey {
				for _, feature := range model.Unsupported {
					named = named || feature.Feature == modelSoundFeature && strings.Contains(feature.Detail, "声音=true") && strings.Contains(feature.Detail, "不播放")
				}
			}
		}
		if !named {
			t.Fatal("可编辑合法模型丢失声音未播放诊断")
		}
		if len(prepared.Scene.Environment.Terrain.Directional) != 1 || len(prepared.Scene.Environment.Unit.Directional) != 1 {
			t.Fatal("合法SNDS的一灯DNC未实际到达两环境槽")
		}
		if doc.State() != beforeState || !reflect.DeepEqual(before, doc.QueryPlacements([4]float32{-2048, -2048, 2048, 2048})) || len(prepared.Placements) != 2 {
			t.Fatal("冷准备改写或丢失作者状态")
		}
		for _, row := range before {
			if prepared.Placements[row.Handle] != row {
				t.Fatal("准备体作者记录不匹配：", row)
			}
			id := render.ObjectID{Slot: row.Handle.Slot, Generation: row.Handle.Generation}
			count := 0
			for _, object := range prepared.Scene.Objects {
				if object.ID == id {
					count++
					if row.TypeID == good.TypeID && (object.Asset != good.Asset || object.ModelSourceKey != good.ModelSourceKey) {
						t.Fatal("合法Scene实例没有引用其真实源")
					}
				}
			}
			if row.TypeID == bad.TypeID && count != 0 || row.TypeID == good.TypeID && count != 1 {
				t.Fatal("坏／好作者对应的Scene实例不符：", row.TypeID, count)
			}
		}
		for _, name := range []string{"war3map.doo", `models\bad0.mdx`, `models\bad.mdx`, `models\good0.mdx`} {
			body, readErr := doc.ReadOriginalMember(name)
			if readErr != nil || !bytes.Equal(body, files[name]) {
				t.Fatal("冷准备更改或丢失原成员：", name, readErr)
			}
		}
	})

	t.Run("坏DNC拒绝整个准备且不回退文本", func(t *testing.T) {
		binary := r27DirectionalBinary(t)
		fallback := resourceMap{`lights\dnc.mdl`: []byte(r27DirectionalMDL)}
		i, _ := r3Importer(fallback)
		validFallback, err := i.lightModel(`lights\dnc.mdx`)
		if err != nil || len(validFallback.Lights) != 1 || validFallback.Lights[0].Type != 1 {
			t.Fatal("合法同名MDL后备不可达：", err)
		}
		fallback[`lights\dnc.mdx`] = r27AppendSNDS(binary, 271)
		tracked := &r27TrackedMap{files: fallback}
		i, client := r3Importer(fallback)
		i.doc = tracked
		client.files[`lights\dnc.mdx`] = binary
		if _, err = i.lightModel(`lights\dnc.mdx`); err == nil || !strings.Contains(err.Error(), "SNDS") || client.reads != 0 || !reflect.DeepEqual(tracked.reads, []string{`lights\dnc.mdx`}) {
			t.Fatal("坏DNC被合法MDL或客户端掩盖：", err, tracked.reads, client.reads)
		}
		doc, gameDir, _ := r27ColdDocument(t, r27AppendSNDS(binary, 271))
		before := doc.State()
		reachedEnvironment := false
		prepared, prepareErr := Prepare(context.Background(), doc, gameDir, func(stage string) {
			if stage == "准备原生地表环境与保存阴影" {
				reachedEnvironment = true
			}
		})
		if !reachedEnvironment {
			t.Fatal("真实Prepare未到DNC环境阶段：", prepareErr)
		}
		if prepared != nil || prepareErr == nil || !strings.Contains(prepareErr.Error(), "DNC") || !strings.Contains(prepareErr.Error(), "SNDS") {
			t.Fatal("坏DNC没有在整个正式准备边界报错：", prepared, prepareErr)
		}
		if doc.State() != before || len(doc.QueryPlacements([4]float32{-2048, -2048, 2048, 2048})) != 2 {
			t.Fatal("坏DNC准备改变了原作者状态")
		}
	})
}
