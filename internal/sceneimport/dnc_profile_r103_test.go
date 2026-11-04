package sceneimport

import (
	"bytes"
	"context"
	"path/filepath"
	"strings"
	"testing"

	"terrainstudiokaijuv3/internal/war3/mdx"
)

func TestR103DNCProfileLayeringAndDuplicatePolicy(t *testing.T) {
	// 根事前独立输入8/32、4/16、6/24；后两基础源只追加不同值，不能覆盖首值。
	base := resourceMap{
		`units\miscdata.txt`:        []byte("[Misc]\nScaledAnimTime=8\nDayHours=32\n"),
		`ui\miscdata.txt`:           []byte("[Misc]\nScaledAnimTime=16\nDayHours=48\n"),
		`ui\miscui.txt`:             []byte("[Misc]\nScaledAnimTime=24\nDayHours=64\n"),
		`ui\soundinfo\miscdata.txt`: []byte("[Misc]\nScaledAnimTime=32\nDayHours=96\n"),
	}
	for _, tc := range []struct {
		name      string
		mapFiles  resourceMap
		gameLayer string
		want      [2]float32
	}{
		{"基础四文件首值", resourceMap{}, "", [2]float32{8, 32}},
		{"七源逐键覆盖", resourceMap{
			"war3campaignmisc.txt": []byte("[Misc]\nDayHours=16\n"),
			"war3mapmisc.txt":      []byte("[Misc]\nScaledAnimTime=4\n"),
		}, "[Misc]\nScaledAnimTime=12\n", [2]float32{4, 16}},
		{"重复节与引号逗号首token", resourceMap{
			"war3mapmisc.txt": []byte("\ufeff[MiSc]\nScaledAnimTime=\"6\",9\nScaledAnimTime=12\n[mIsC]\nDAYHOURS=24,48\nDayHours=48\n"),
		}, "", [2]float32{6, 24}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			i, game := r3Importer(tc.mapFiles)
			for name, body := range base {
				game.files[name] = body
			}
			if tc.gameLayer != "" {
				game.files[`units\miscgame.txt`] = []byte(tc.gameLayer)
			}
			got, err := i.dncConfig()
			if err != nil || got != tc.want {
				t.Fatal("DNC两键没有按独立层级／首token取值", got, tc.want, err)
			}
			if tc.gameLayer != "" && (i.source("war3campaignMisc.txt").Source != "map" || i.source("war3mapMisc.txt").Source != "map") {
				t.Fatal("campaign／map真实来源未进入现目录")
			}
		})
	}
	t.Run("坏首值不回落或补后项", func(t *testing.T) {
		for _, first := range []string{"bad", ""} {
			i, game := r3Importer(resourceMap{"war3mapmisc.txt": []byte("[Misc]\nScaledAnimTime=" + first + ",6\nScaledAnimTime=12\nDayHours=24\n")})
			game.files[`units\miscdata.txt`] = base[`units\miscdata.txt`]
			if _, err := i.dncConfig(); err == nil {
				t.Fatal("坏或显式空首值错误地取了后项／低层", first)
			}
		}
	})
	t.Run("非目标重复冲突不变", func(t *testing.T) {
		for _, body := range []string{
			"[Misc]\nScaledAnimTime=8\nDayHours=32\nOtherKey=1\nOtherKey=2\n",
			"[Misc]\nScaledAnimTime=8\nDayHours=32\n[Terrain]\nMaxHeight=1\nMAXHEIGHT=2\n",
		} {
			if _, err := parseINI([]byte(body)); err == nil {
				t.Fatal("非目标键／节冲突被全局放宽")
			}
		}
	})
}

func TestR103DNCProfilePrepareRecoveryAndColdReopen(t *testing.T) {
	// 与R73相同的合法LITE文法；两独立序列时刻跨2500颜色键，不从Prepare结果计算预期。
	const lightSource = `Version { FormatVersion 800, }
Sequences 1 { Anim "Stand" { Interval {0,10000}, } }
Light "profile-clock" { ObjectId 0, Directional,
 Color 2 { DontInterp, 0:{0,0,0}, 2500:{1,1,1}, }
 static Intensity 1, static AmbIntensity 0,
}
PivotPoints 1 { {0,0,0}, }
`
	var baseline *Prepared
	for _, tc := range []struct {
		name    string
		mapMisc string
		config  mdx.DNCCompileConfig
		frame   int32
		rgb     [3]byte
	}{
		{"基础首值真实冷暖", "", mdx.DNCCompileConfig{ScaledAnimTime: 8, DayHours: 32}, 3000, [3]byte{255, 255, 255}},
		{"地图缺键回落真实冷暖", "[Misc]\nScaledAnimTime=\"4\",9\nScaledAnimTime=12\n", mdx.DNCCompileConfig{ScaledAnimTime: 4, DayHours: 32}, 1500, [3]byte{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			mapFiles, gameFiles := r8FullColdFiles()
			originalUI := string(gameFiles[`ui\miscdata.txt`])
			gameFiles[`ui\miscdata.txt`] = []byte(strings.Replace(originalUI, "ScaledAnimTime=60\nDayHours=24\n", "ScaledAnimTime=16,99\nScaledAnimTime=64\n[Misc]\nDayHours=48\nDayHours=96\n", 1))
			if bytes.Equal(gameFiles[`ui\miscdata.txt`], []byte(originalUI)) {
				t.Fatal("夹具没有实际加入先行profile重复键")
			}
			gameFiles[`units\miscdata.txt`] = []byte("[Misc]\nScaledAnimTime=8\nDayHours=32\n")
			gameFiles[`ui\miscui.txt`] = []byte("[Misc]\nScaledAnimTime=24\nDayHours=64\n")
			gameFiles[`ui\soundinfo\miscdata.txt`] = []byte("[Misc]\nScaledAnimTime=32\nDayHours=96\n")
			delete(gameFiles, "dnc.mdx")
			gameFiles["dnc.mdl"] = []byte(lightSource)
			if tc.mapMisc != "" {
				mapFiles["war3mapmisc.txt"] = []byte(tc.mapMisc)
			}
			mapPath := filepath.Join(t.TempDir(), "r103.w3x")
			gameDir := t.TempDir()
			r8Archive(t, mapPath, mapFiles)
			r8Archive(t, filepath.Join(gameDir, "war3.mpq"), gameFiles)
			doc, prepared, holder := r70SceneOpen(t, mapPath, gameDir)
			check := func(p *Prepared) {
				t.Helper()
				if p.DNC == nil || p.Scene.Environment.TimeOfDayHours != 12 {
					t.Fatal("公开Prepare未接纳真实双DNC源")
				}
				for slot, source := range p.DNC.Sources {
					info := source.Definition.Info()
					snapshot := p.DNC.InitialSnapshots[slot]
					sample := snapshot.Info()
					if info.Config != tc.config || info.LightCount != 1 || sample.Time.FrameMS != tc.frame || sample.RecordCount != 1 || snapshot.Record(0).DiffuseRGB != tc.rgb {
						t.Fatal("真实配置／首帧置钟／LIGHT颜色未消费独立预期", slot, info, sample, snapshot.Record(0))
					}
					if source.Resource.Path != "dnc.mdl" || info.Key != p.Scene.DNCBindings[slot].DefinitionKey || info.SourceSHA != p.Scene.DNCBindings[slot].SourceSHA || sample.Stamp.DocID != p.Scene.DocID {
						t.Fatal("真实冷来源或当前Doc身份未绑定", slot)
					}
				}
			}
			check(prepared)
			// 沿R73公开恢复前提发布政策并绑定已接纳Native／Pathing，不伪造恢复根。
			if err := holder.Publish(prepared.Manifest); err != nil {
				t.Fatal(err)
			}
			if err := doc.BindNativePoints(prepared.Scene.DocID, prepared.Scene.Revision, prepared.Scene.NativePoints); err != nil {
				t.Fatal(err)
			}
			if err := doc.BindPathingRules(prepared.PathingRules); err != nil {
				t.Fatal(err)
			}
			warm, err := PrepareRecovery(context.Background(), doc, prepared)
			if err != nil || !SameResources(prepared, warm) {
				t.Fatal("同Doc恢复丢失完整PROFILE来源", err)
			}
			check(warm)
			for slot := range prepared.DNC.Sources {
				if prepared.DNC.Sources[slot].Definition != warm.DNC.Sources[slot].Definition || prepared.DNC.InitialSnapshots[slot] != warm.DNC.InitialSnapshots[slot] || prepared.DNC.InitialStates[slot] != warm.DNC.InitialStates[slot] {
					t.Fatal("同源同Config恢复重新编译或重生DNC", slot)
				}
			}
			_, cold, _ := r70SceneOpen(t, mapPath, gameDir)
			if cold.Scene.DocID == prepared.Scene.DocID || !SameResources(prepared, cold) {
				t.Fatal("新Doc冷建混入旧Doc或丢完整来源")
			}
			check(cold)
			if baseline == nil {
				baseline = prepared
			} else if baseline.DNC.Sources[0].Definition.Info().Key == prepared.DNC.Sources[0].Definition.Info().Key || baseline.DNC.InitialSnapshots[0].Info().Time.FrameMS != 3000 || baseline.DNC.InitialSnapshots[0].Record(0).DiffuseRGB != ([3]byte{255, 255, 255}) {
				t.Fatal("不同Config复用旧定义或改写持有的旧快照")
			}
			for name, original := range mapFiles {
				body, err := doc.ReadOriginalMember(name)
				if err != nil || !bytes.Equal(body, original) {
					t.Fatal("DNC冷暖准备改变原成员", name, err)
				}
			}
		})
	}
}
