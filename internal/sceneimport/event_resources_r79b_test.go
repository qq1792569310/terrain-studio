package sceneimport

import (
	"reflect"
	"strings"
	"testing"

	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

// R79b合成夹具：主网格父SPN→PRE2子（自带UBR与再一层SPN）→PRE2孙（自带UBR）。
// 子模型仿真实NeutralBuildingExplosion：无GEOS、出生序列里自带UBR键。
const r79bSceneParent = `Version { FormatVersion 800, }
Sequences 1 { Anim "Death" { Interval {0,1000}, NonLooping, } }
Textures 1 { Bitmap { Image "R84/Body.blp", } }
Materials 1 { Material { Layer { FilterMode Blend, static TextureID 0, } } }
Geoset { Vertices 3 { {0,0,0},{8,0,0},{0,8,0}, } Normals 3 { {0,0,1},{0,0,1},{0,0,1}, } TVertices 3 { {0,0},{1,0},{0,1}, }
 VertexGroup { 255,255,255, } Faces 1 3 { Triangles { {0,1,2}, } } Groups 1 1 { Matrices {0}, } MaterialID 0, }
EventObject "SPNXKID1" { ObjectId 0, EventTrack 1 { 100, } }
PivotPoints 1 { {0,0,0}, }`

const r79bScenePRE2 = `ParticleEmitter2 "spark" { ObjectId 0, static Speed 0, static Variation 0, static Latitude 0, static Gravity 0, LifeSpan 1, static EmissionRate 1, static Width 1, static Length 1,
Blend, Rows 1, Columns 1, Head, Time 0.5, SegmentColor { Color {1,1,1}, Color {1,1,1}, Color {1,1,1}, } Alpha {255,255,0}, ParticleScaling {1,1,1}, LifeSpanUVAnim {0,0,1}, DecayUVAnim {0,0,1}, TailUVAnim {0,0,1}, TailDecayUVAnim {0,0,1}, TextureID 0, ReplaceableId 0, }`

const r79bSceneKid = `Version { FormatVersion 800, }
Sequences 1 { Anim "Birth" { Interval {0,400}, NonLooping, } }
Textures 1 { Bitmap { Image "a.blp", } }
` + r79bScenePRE2 + `
EventObject "UBRLUBR1" { ObjectId 1, EventTrack 1 { 0, } }
EventObject "SPNXGRD1" { ObjectId 2, EventTrack 1 { 200, } }
PivotPoints 3 { {0,0,0},{0,0,0},{0,0,0}, }`

const r79bSceneGrand = `Version { FormatVersion 800, }
Sequences 1 { Anim "Birth" { Interval {0,300}, NonLooping, } }
Textures 1 { Bitmap { Image "a.blp", } }
` + r79bScenePRE2 + `
EventObject "UBRLUBR1" { ObjectId 1, EventTrack 1 { 0, } }
PivotPoints 2 { {0,0,0},{0,0,0}, }`

func r79bSceneFiles() resourceMap {
	files := r84SceneFiles()
	files[`r79b\parent.mdl`] = []byte(r79bSceneParent)
	files[`r79b\kid.mdl`] = []byte(r79bSceneKid)
	files[`r79b\grand.mdl`] = []byte(r79bSceneGrand)
	files[`splats\spawndata.slk`] = r2SLK([]string{"Name", "Model"}, []string{"KID1", "R79b/Kid.mdl"}, []string{"GRD1", "R79b/Grand.mdl"})
	return files
}

// 非循环SPN树完整绑定到孙层UBR，同路径同域的顶层请求共享完整资产与来源。
func TestSceneImportSpawnEventTree(t *testing.T) {
	i, _ := r3Importer(r79bSceneFiles())
	parent, err := i.model(&Profile{Path: `R79b\Parent.mdl`})
	if err != nil {
		t.Fatal("合法SPN父未到断言", err)
	}
	if len(parent.EventResources) != 1 || parent.EventResources[0].Kind != mdx.EventSpawn {
		t.Fatal("父只应绑定一项SPN", parent.EventResources)
	}
	spn := parent.EventResources[0]
	kid, ok := i.models[modelIdentity{spn.Asset, spn.SourceKey}]
	if !ok || kid.PRE2 == nil || kid.Definition != nil || kid.Events == nil {
		t.Fatal("第1层SPN子未按PRE2-only登记", ok)
	}
	if len(kid.EventResources) != 2 || kid.EventResources[0].SourceOrdinal != 0 || kid.EventResources[0].Kind != mdx.EventUberSplat || kid.EventResources[1].SourceOrdinal != 1 || kid.EventResources[1].Kind != mdx.EventSpawn {
		t.Fatal("第1层SPN子应展开自身UBR与SPN", kid.EventResources)
	}
	if ubr := kid.EventResources[0]; ubr.Uber.Scale != 190 || i.textures[ubr.Texture].Key != ubr.Texture {
		t.Fatal("第1层SPN子UBR行参数或贴图未解析", ubr)
	}
	deep := kid.EventResources[1]
	grand, ok := i.models[modelIdentity{deep.Asset, deep.SourceKey}]
	if !ok || grand.PRE2 == nil || grand.Events == nil || len(grand.EventResources) != 1 {
		t.Fatal("第2层SPN孙未完整登记自身事件资源", ok, grand.EventResources)
	}
	if ubr := grand.EventResources[0]; ubr.SourceOrdinal != 0 || ubr.Kind != mdx.EventUberSplat || ubr.Uber.Scale != 190 || i.textures[ubr.Texture].Key != ubr.Texture {
		t.Fatal("最末孙层UBR源、参数或纹理未绑定", ubr)
	}
	for _, asset := range []render.ModelAsset{parent, kid, grand} {
		if len(asset.Unsupported) != 0 {
			t.Fatal("合法非循环事件树不应留下缺失项", asset.Unsupported)
		}
	}
	// 使用与SPN行相同的请求、域和纹理声明，顶层复用子层完整内容及来源。
	top, _, err := i.modelRequestDomain(&Profile{Path: "R79b/Kid.mdl", DefinitionScale: 1, DefinitionRGB: [3]byte{255, 255, 255}}, true, mdx.ClassicMaterialGameD3D9, true, modelDispatchSelectedExtension)
	if err != nil {
		t.Fatal("顶层同路径请求未到断言", err)
	}
	if !reflect.DeepEqual(top, kid) {
		t.Fatal("顶层与SPN子请求未共用完整资产及逻辑来源", top.Key, kid.Key, top.SourceKey, kid.SourceKey)
	}
	// 顶层模型由prepare登记（import.go），此处同样登记父与顶层子。
	i.registerModel(parent)
	i.registerModel(top)
	contents := map[render.LogicalSourceKey]render.AssetKey{}
	for _, id := range i.modelOrder {
		if old, ok := contents[id.Source]; ok && old != id.Asset {
			t.Fatal("同一模型逻辑来源对应不同内容")
		}
		contents[id.Source] = id.Asset
	}
	if len(contents) != 3 || len(i.modelOrder) != 3 {
		t.Fatal("目录应只含父、子、孙三份完整来源", len(contents), len(i.modelOrder))
	}
	t.Run("真实循环边具名且保留后续有效兄弟", func(t *testing.T) {
		files := r79bSceneFiles()
		files[`r79b\kid.mdl`] = []byte(strings.Replace(r79bSceneKid, `EventObject "UBRLUBR1" { ObjectId 1, EventTrack 1 { 0, } }
EventObject "SPNXGRD1" { ObjectId 2, EventTrack 1 { 200, } }`, `EventObject "SPNXKID1" { ObjectId 1, EventTrack 1 { 0, } }
EventObject "UBRLUBR1" { ObjectId 2, EventTrack 1 { 200, } }`, 1))
		i, _ := r3Importer(files)
		parent, err := i.model(&Profile{Path: `R79b\Parent.mdl`})
		if err != nil || len(parent.EventResources) != 1 {
			t.Fatal("循环子边不应取消合法父绑定", err, parent.EventResources)
		}
		spawn := parent.EventResources[0]
		kid, ok := i.models[modelIdentity{spawn.Asset, spawn.SourceKey}]
		if !ok || len(kid.EventResources) != 1 || kid.EventResources[0].SourceOrdinal != 1 || kid.EventResources[0].Kind != mdx.EventUberSplat || kid.EventResources[0].Uber.Scale != 190 {
			t.Fatal("切循环边后丢失后续有效UBR兄弟", ok, kid.EventResources)
		}
		if len(kid.Unsupported) != 1 || kid.Unsupported[0].Feature != eventResourceFeature || !strings.Contains(kid.Unsupported[0].Detail, "SPNXKID1") || !strings.Contains(kid.Unsupported[0].Detail, "事件资源循环") || !strings.Contains(kid.Unsupported[0].Detail, `r79b\kid.mdl`) {
			t.Fatal("真实循环边未具名", kid.Unsupported)
		}
		if len(i.attachmentLoadStack) != 0 {
			t.Fatal("完成后实际加载栈未退出", i.attachmentLoadStack)
		}
	})
}
