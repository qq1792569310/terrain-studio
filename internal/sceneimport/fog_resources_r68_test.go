package sceneimport

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/kkwerand"
	"terrainstudiokaijuv3/internal/war3/w3i"
)

const r68FogProfile = "[TerrainZFog]\nStyle=0\nStart=3000\nEnd=5000\nDensity=0.5\nColor=255,0,0,0\n"

func r68FogInfo(flags uint32, style int32, start, end, density float32) []byte {
	var out bytes.Buffer
	write := func(value any) { _ = binary.Write(&out, binary.LittleEndian, value) }
	write(int32(25))
	write([2]int32{1, 52240})
	out.Write([]byte{'R', '6', '8', 0, 0, 0, 0})
	write([8]float32{0, 0, 512, 512, 0, 512, 512, 0})
	write([4]int32{})
	write([2]int32{4, 4})
	write(flags)
	out.WriteByte('L')
	write(int32(-1))
	out.Write(make([]byte, 4))
	write(int32(0))
	out.Write(make([]byte, 4))
	write(style)
	write([3]float32{start, end, density})
	out.Write([]byte{9, 80, 160, 255})
	out.Write(make([]byte, 4))
	out.WriteByte(0)
	out.WriteByte('L')
	out.Write([]byte{255, 255, 255, 255})
	return out.Bytes()
}

func TestR68SceneImportTerrainFogSource(t *testing.T) {
	t.Run("per_key_sources_and_base_merge_policy", func(t *testing.T) {
		i, game := r3Importer(resourceMap{
			"war3mapmisc.txt":      []byte("[TerrainZFog]\nStyle=7\n"),
			"war3campaignmisc.txt": []byte("[TerrainZFog]\nEnd=2400\nDensity=0.5\n"),
		})
		game.files = resourceMap{
			`units\miscdata.txt`:        []byte("[TerrainZFog]\nStyle=0\nStart=100\nEnd=900\nDensity=0.125\nColor=255,10,20,30\n"),
			`ui\miscdata.txt`:           []byte("[TerrainZFog]\nStart=200\n"),
			`ui\miscui.txt`:             []byte("[TerrainZFog]\nDensity=0.25\n"),
			`ui\soundinfo\miscdata.txt`: []byte("[TerrainZFog]\nEnd=1600\n"),
			`units\miscgame.txt`:        []byte("[TerrainZFog]\nStart=300\nColor=128,40,80,120\n"),
		}
		want := render.EnvironmentFog{Mode: render.FogExp, Evaluation: render.FogEvaluationTable, Start: 300, End: 2400, Density: .5, Color: [3]float32{40.0 / 255, 80.0 / 255, 120.0 / 255}}
		got, err := i.terrainFog()
		if err != nil || got != want {
			t.Fatalf("四层没有逐键选源，或Color跨层拼接：got=%+v want=%+v err=%v", got, want, err)
		}
		if len(i.sourceList()) != 7 || i.source(`UI\MiscData.txt`).Source != "client/patch.mpq" || i.source("war3mapMisc.txt").Source != "map" {
			t.Fatal("实际七候选的正文／来源没有沿原资源身份记录")
		}
		base, baseGame := r3Importer(resourceMap{})
		for name, body := range game.files {
			if name != `units\miscgame.txt` {
				baseGame.files[name] = body
			}
		}
		want = render.EnvironmentFog{Mode: render.FogLinear, Evaluation: render.FogEvaluationTable, Start: 100, End: 900, Density: .125, Color: [3]float32{10.0 / 255, 20.0 / 255, 30.0 / 255}}
		if got, err = base.terrainFog(); err != nil || got != want {
			t.Fatalf("基础四文件同链首值／前文件胜出错误：%+v / %v", got, err)
		}
	})
	t.Run("style_argb_and_invalid_winner", func(t *testing.T) {
		for _, tc := range []struct {
			style int32
			mode  render.FogMode
		}{{0, render.FogLinear}, {1, render.FogExp}, {2, render.FogExp2}, {7, render.FogExp}, {-3, render.FogLinear}} {
			i, _ := r3Importer(resourceMap{"war3mapmisc.txt": []byte(fmt.Sprintf("[TerrainZFog]\nStyle=%d\nStart=0\nEnd=1000\nDensity=0.25\nColor=-1,256,258,-2\n", tc.style))})
			want := render.EnvironmentFog{Mode: tc.mode, Evaluation: render.FogEvaluationTable, End: 1000, Density: .25, Color: [3]float32{0, 2.0 / 255, 254.0 / 255}}
			if got, err := i.terrainFog(); err != nil || got != want {
				t.Fatalf("Style=%d或四int32低byte错误：%+v / %v", tc.style, got, err)
			}
		}
		for _, bad := range []string{"[TerrainZFog]\nStyle=-1\n", "[TerrainZFog]\nColor=255,1,2\n", "[TerrainZFog]\nDensity=bad\n"} {
			i, game := r3Importer(resourceMap{"war3mapmisc.txt": []byte(bad)})
			game.files[`ui\miscdata.txt`] = []byte(r68FogProfile)
			if _, err := i.terrainFog(); err == nil {
				t.Fatal("高层坏值被正归一／补alpha／回退低层", bad)
			}
		}
	})
	t.Run("missing_bad_read_and_source_identity", func(t *testing.T) {
		i, game := r3Importer(resourceMap{})
		game.files[`ui\miscdata.txt`] = []byte(r68FogProfile)
		want := render.EnvironmentFog{Mode: render.FogLinear, Evaluation: render.FogEvaluationTable, Start: 3000, End: 5000, Density: .5}
		if got, err := i.terrainFog(); err != nil || got != want || len(i.sourceList()) != 1 {
			t.Fatalf("明确缺失的其它候选被误作必需文件：%+v / %v", got, err)
		}
		original := i.source(`UI\MiscData.txt`)
		fresh, changed := r3Importer(resourceMap{})
		changed.files[`ui\miscdata.txt`] = []byte(r68FogProfile + "; 来源正文改变，五键值保持\n")
		if got, err := fresh.terrainFog(); err != nil || got != want || fresh.source(`UI\MiscData.txt`) == original {
			t.Fatal("资源正文身份被五值相同掩盖", err)
		}
		missing, missingGame := r3Importer(resourceMap{})
		missingGame.files[`ui\miscdata.txt`] = []byte(strings.Replace(r68FogProfile, "Density=0.5\n", "", 1))
		if _, err := missing.terrainFog(); err == nil {
			t.Fatal("最终缺键被None／DefaultZFog／样本值填充")
		}
		broken, brokenGame := r3Importer(resourceMap{"war3mapmisc.txt": []byte(r68FogProfile)})
		brokenGame.files[`ui\miscdata.txt`] = []byte(r68FogProfile)
		brokenGame.bad = errors.New("R68指定客户端坏读")
		if _, err := broken.terrainFog(); err == nil || errors.Is(err, ErrMissing) || brokenGame.reads != 1 {
			t.Fatal("坏读被降格缺失或继续覆盖", err)
		}
	})
	t.Run("public_prepare_and_w3i_independence", func(t *testing.T) {
		mapFiles, gameFiles := r8FullColdFiles()
		mapFiles["war3mapmisc.txt"] = []byte(r68FogProfile)
		gameDir := t.TempDir()
		r8Archive(t, filepath.Join(gameDir, "war3.mpq"), gameFiles)
		want := render.EnvironmentFog{Mode: render.FogLinear, Evaluation: render.FogEvaluationTable, Start: 3000, End: 5000, Density: .5}
		for n, flags := range []uint32{0x400, 0x400 | w3i.HasTerrainFog} {
			info := r68FogInfo(flags, int32(2-n), float32(10+n), float32(20+n), float32(n)/4)
			parsed, err := w3i.ParseEnvironment(info)
			if err != nil || !parsed.HasEnvironment || parsed.Flags != flags {
				t.Fatal("公开入口前W3I合法前置不同", err)
			}
			mapFiles["war3map.w3i"] = info
			mapPath := filepath.Join(t.TempDir(), fmt.Sprintf("r68-%d.w3x", n))
			r8Archive(t, mapPath, mapFiles)
			rules, err := ReadOpenRules(context.Background(), mapPath, gameDir, t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			random, err := kkwerand.NewProcess(func() (uint32, error) { return 1, nil })
			if err != nil {
				t.Fatal(err)
			}
			holder := &PolicyHolder{}
			doc, err := editdoc.Open(mapPath, editdoc.OpenOptions{WorkDir: t.TempDir(), BrushRules: &rules, Random: random, TerrainPolicy: holder.Terrain, PlacementPolicy: holder.Placement})
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = doc.Close() })
			prepared, err := Prepare(context.Background(), doc, gameDir, nil)
			if err != nil {
				t.Fatal("实际公开Prepare失败", err)
			}
			// R85c用户裁决：开图环境默认无雾。R85d根裁决（V3政策，待原生证）：W3I未勾地形雾时MapFog取TerrainZFog链（含初始Table），
			// 勾了时取W3I五值，即WE在main生成的SetTerrainFogEx；颜色是BGRA的B、G、R字节÷255。
			expected, origin := want, MapFogTerrainZFog
			if flags&w3i.HasTerrainFog != 0 {
				expected, origin = render.EnvironmentFog{Mode: render.FogExp, Evaluation: render.FogEvaluationTable, Start: 11, End: 21, Density: .25, Color: [3]float32{160.0 / 255, 80.0 / 255, 9.0 / 255}}, MapFogW3I
			}
			if prepared.Scene.Environment.Revision != 1 || prepared.MapFog != expected || prepared.MapFogOrigin != origin || prepared.Scene.Environment.Fog != (render.EnvironmentFog{}) {
				t.Fatalf("地图雾来源不对或开图仍应用地图雾：%+v %q %+v", prepared.MapFog, prepared.MapFogOrigin, prepared.Scene.Environment)
			}
			for _, unsupported := range prepared.Scene.Unsupported {
				if unsupported.Feature == "游戏TerrainFog未在编辑器目标启用" {
					t.Fatal("正确忽略W3I后仍保旧自动来源Unsupported")
				}
			}
			original, err := doc.ReadOriginalMember("war3map.w3i")
			if err != nil || !bytes.Equal(original, info) {
				t.Fatal("冷准备改写W3I原作者字节", err)
			}
		}
	})
}
