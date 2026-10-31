package sceneimport

import (
	"context"
	"encoding/base64"
	"path/filepath"
	"strings"
	"testing"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/doo"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

// R82独立夹具：一棵有Stand/Death Alternate/Death的“树”与一个只有Stand的“遮挡物”（仿LOSBlocker）。
const r82TreeMDL = `Version { FormatVersion 800, }
Sequences 3 { Anim "Stand" { Interval {0,1000}, } Anim "Death Alternate" { Interval {1500,2000}, NonLooping, } Anim "Death" { Interval {2500,4000}, NonLooping, } }
Textures 1 { Bitmap { Image "R82/white.tga", } }
Materials 1 { Material { Layer { FilterMode None, static TextureID 0, static Alpha 1, } } }
Bone "Root" { ObjectId 0, GeosetId Multiple, GeosetAnimId None, }
PivotPoints 1 { {0,0,0}, }
Geoset {
 Vertices 3 { {-32,-32,0}, {32,-32,0}, {0,32,0}, }
 Normals 3 { {0,0,1}, {0,0,1}, {0,0,1}, }
 TVertices 3 { {0,0}, {1,0}, {0,1}, }
 VertexGroup {0,0,0,}
 Faces 1 3 { Triangles { {0,1,2}, } }
 Groups 1 1 { Matrices {0}, }
 MaterialID 0,
}
`

func r82BlockerMDL() string {
	return strings.Replace(r82TreeMDL, `Sequences 3 { Anim "Stand" { Interval {0,1000}, } Anim "Death Alternate" { Interval {1500,2000}, NonLooping, } Anim "Death" { Interval {2500,4000}, NonLooping, } }`, `Sequences 1 { Anim "stand" { Interval {0,1000}, } }`, 1)
}

func TestR82DeathSequenceSelection(t *testing.T) {
	seq := func(index uint32, name string, compiled bool) mdx.ClassicSequenceInfo {
		return mdx.ClassicSequenceInfo{Index: index, Name: name, Compiled: compiled}
	}
	for _, c := range []struct {
		name string
		in   []mdx.ClassicSequenceInfo
		want int32
	}{
		{"整名优先于首词", []mdx.ClassicSequenceInfo{seq(0, "Stand", true), seq(1, "Death Alternate", true), seq(2, "death", true)}, 2},
		{"大小写与空白", []mdx.ClassicSequenceInfo{seq(0, " DEATH ", true)}, 0},
		{"首词回退取首个", []mdx.ClassicSequenceInfo{seq(0, "Death Alternate", true), seq(1, "Death-Two", true)}, 0},
		{"连字符截断", []mdx.ClassicSequenceInfo{seq(0, "Stand", true), seq(1, "Death-Two", true)}, 1},
		{"未编译不选", []mdx.ClassicSequenceInfo{seq(0, "Death", false), seq(1, "Stand", true)}, -1},
		{"非死亡名", []mdx.ClassicSequenceInfo{seq(0, "Deathly", true), seq(1, "Decay Flesh", true), seq(2, "Stand Death", true)}, -1},
		{"空", nil, -1},
	} {
		if got := DeathSequence(c.in); got != c.want {
			t.Fatal(c.name, got, c.want)
		}
	}
}

// 公开Prepare：Life0且有Death进入对象目录并带死亡外观标记；无Death保持不绘制并具名；活对象不受影响。
func TestR82SceneImportPreplacedDeadAppearance(t *testing.T) {
	mapFiles, gameFiles := r8FullColdFiles()
	texture, err := base64.StdEncoding.DecodeString("AAACAAAAAAAAAAAAAQABACAo/////w==")
	if err != nil {
		t.Fatal(err)
	}
	mapFiles[`r82\white.tga`] = texture
	mapFiles[`r82\tree.mdl`] = []byte(r82TreeMDL)
	mapFiles[`r82\blocker.mdl`] = []byte(r82BlockerMDL())
	tree, blocker := [4]byte{'R', '8', '2', 'T'}, [4]byte{'R', '8', '2', 'B'}
	mapFiles[`units\destructabledata.slk`] = r2SLK([]string{"ID", "file", "pathtex", "pathtexdeath", "shadow", "walkable"}, []string{"R82T", "R82/tree.mdl", "_", "_", "_", "0"})
	mapFiles[`doodads\doodads.slk`] = r2SLK([]string{"ID", "file", "pathtex", "shadow"}, []string{"R82B", "R82/blocker.mdl", "_", "0"})
	file, err := doo.Parse(mapFiles["war3map.doo"])
	if err != nil {
		t.Fatal(err)
	}
	file.Entries = []doo.Entry{
		{TypeID: tree, X: 128, Y: 128, ScaleX: 1, ScaleY: 1, ScaleZ: 1, Flags: 2, Life: 0, ItemTable: -1, UniqueID: 820},
		{TypeID: tree, X: 256, Y: 128, ScaleX: 1, ScaleY: 1, ScaleZ: 1, Flags: 2, Life: 100, ItemTable: -1, UniqueID: 821},
		{TypeID: blocker, X: 128, Y: 256, ScaleX: 1, ScaleY: 1, ScaleZ: 1, Flags: 2, Life: 0, ItemTable: -1, UniqueID: 822},
	}
	mapFiles["war3map.doo"], err = file.Build()
	if err != nil {
		t.Fatal(err)
	}
	mapPath, gameDir := filepath.Join(t.TempDir(), "r82-dead.w3x"), t.TempDir()
	r8Archive(t, mapPath, mapFiles)
	r8Archive(t, filepath.Join(gameDir, "war3.mpq"), gameFiles)
	doc, p, _ := r70SceneOpen(t, mapPath, gameDir)
	check := func(p *Prepared) {
		t.Helper()
		treeProfile, ok := p.FindProfile(tree, 0)
		blockerProfile, okBlocker := p.FindProfile(blocker, 0)
		if !ok || !okBlocker || treeProfile.Kind != "destructible" || !treeProfile.HasDeath || blockerProfile.Kind != "doodad" || blockerProfile.HasDeath {
			t.Fatal("两类profile的Ready／Death资格不符", treeProfile, blockerProfile)
		}
		dead, alive := 0, 0
		for _, object := range p.Scene.Objects {
			placement := p.Placements[editdoc.Handle{Slot: object.ID.Slot, Generation: object.ID.Generation}]
			switch {
			case placement.TypeID == blocker:
				t.Fatal("无Death的Life0被推成可画对象", object)
			case placement.TypeID == tree && placement.Life == 0:
				dead++
				if !object.DeathAppearance || object.ShadowOnly || object.ShadowMask != (render.AssetKey{}) || object.Asset != treeProfile.Asset {
					t.Fatal("Life0树未以死亡外观进入正常目录", object)
				}
			case placement.TypeID == tree:
				alive++
				if object.DeathAppearance {
					t.Fatal("活对象被标死亡外观", object)
				}
			}
		}
		if dead != 1 || alive != 1 {
			t.Fatal("对象目录计数不符", dead, alive)
		}
		if len(p.Unsupported) != 1 || p.Unsupported[0].TypeID != "R82B" || p.Unsupported[0].Reason != DeadAppearanceMissingReason || p.Unsupported[0].Count != 1 || p.Unsupported[0].MainMeshDisplayed {
			t.Fatal("无Death诊断缺失或误报有Death对象", p.Unsupported)
		}
		for _, v := range p.Placements {
			if v.TypeID == tree && v.Position[0] == 128 && v.Life != 0 {
				t.Fatal("作者Life字节被改写", v)
			}
		}
	}
	check(p)
	// 同Doc暖恢复沿原profile重建，死亡外观目录与诊断不变；同源冷开再得同一结果。
	if err = doc.BindNativePoints(p.Scene.DocID, p.Scene.Revision, p.Scene.NativePoints); err != nil {
		t.Fatal(err)
	}
	if err = doc.BindPathingRules(p.PathingRules); err != nil {
		t.Fatal(err)
	}
	recovered, err := PrepareRecovery(context.Background(), doc, p)
	if err != nil {
		t.Fatal("同Doc恢复：", err)
	}
	check(recovered)
	if !SameResources(p, recovered) {
		t.Fatal("恢复profile（含HasDeath）与冷准备不相等")
	}
	_, cold, _ := r70SceneOpen(t, mapPath, gameDir)
	check(cold)
}
