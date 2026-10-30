package mdx

import (
	"math"
	"testing"
)

func TestR70GameDNCAnimatedColorNativeStores(t *testing.T) {
	checkRGB := func(t *testing.T, label string, got [3]float32, want [3]uint32) {
		t.Helper()
		for i, value := range got {
			if bits := math.Float32bits(value); bits != want[i] {
				t.Fatalf("%s分量%d got=%08x want=%08x", label, i, bits, want[i])
			}
		}
	}
	t.Run("native_rounding_boundary_words", func(t *testing.T) {
		// 三相邻原字的事前byte；Game中间乘法落点与旧KKWE一次store分域。
		for _, tc := range []struct {
			word         uint32
			game, legacy byte
		}{
			{0x3e82827d, 64, 64},
			{0x3e82827e, 65, 64},
			{0x3e82827f, 65, 65},
		} {
			value := math.Float32frombits(tc.word)
			if got := animatedGameLightColorByte(value); got != tc.game {
				t.Fatalf("Game原字%08x got=%d want=%d", tc.word, got, tc.game)
			}
			if got := animatedLightColorByte(value); got != tc.legacy {
				t.Fatalf("Legacy原字%08x got=%d want=%d", tc.word, got, tc.legacy)
			}
		}
	})
	t.Run("six_channels_and_bgr_publication", func(t *testing.T) {
		for _, tc := range []struct {
			name, source               string
			colorWords, ambientWords   [3]uint32
			gameColor, gameAmbient     [3]uint32
			legacyColor, legacyAmbient [3]uint32
		}{
			{
				name: "Terrain",
				source: `Version { FormatVersion 800, }
Sequences 1 { Anim "Stand" { Interval {0,60000}, } }
Light "r70-terrain" {
 ObjectId 0, Directional,
 Color 1 { DontInterp, 0:{0,0.25490182638168335,0.25490182638168335}, }
 static Intensity 1,
 AmbColor 1 { DontInterp, 0:{0,0,0.25490182638168335}, }
 static AmbIntensity 2,
}
PivotPoints 1 { {0,0,0}, }
`,
				colorWords:    [3]uint32{0x00000000, 0x3e82827e, 0x3e82827e},
				ambientWords:  [3]uint32{0x00000000, 0x00000000, 0x3e82827e},
				gameColor:     [3]uint32{0x3e828283, 0x3e828283, 0x00000000},
				gameAmbient:   [3]uint32{0x3f028283, 0x00000000, 0x00000000},
				legacyColor:   [3]uint32{0x3e808081, 0x3e808081, 0x00000000},
				legacyAmbient: [3]uint32{0x3f008081, 0x00000000, 0x00000000},
			},
			{
				name: "Unit",
				source: `Version { FormatVersion 800, }
Sequences 1 { Anim "Stand" { Interval {0,60000}, } }
Light "r70-unit" {
 ObjectId 0, Directional,
 Color 1 { DontInterp, 0:{0,0.25490182638168335,0}, }
 static Intensity 1,
 AmbColor 1 { DontInterp, 0:{0.25490182638168335,0.25490182638168335,0}, }
 static AmbIntensity 2,
}
PivotPoints 1 { {0,0,0}, }
`,
				colorWords:    [3]uint32{0x00000000, 0x3e82827e, 0x00000000},
				ambientWords:  [3]uint32{0x3e82827e, 0x3e82827e, 0x00000000},
				gameColor:     [3]uint32{0x00000000, 0x3e828283, 0x00000000},
				gameAmbient:   [3]uint32{0x00000000, 0x3f028283, 0x3f028283},
				legacyColor:   [3]uint32{0x00000000, 0x3e808081, 0x00000000},
				legacyAmbient: [3]uint32{0x00000000, 0x3f008081, 0x3f008081},
			},
		} {
			model, err := ParseMDLSource([]byte(tc.source))
			if err != nil {
				t.Fatal(tc.name, err)
			}
			if len(model.Sequences) != 1 || model.Sequences[0].Start != 0 || model.Sequences[0].End != 60000 || len(model.Lights) != 1 || len(model.Nodes) != 1 {
				t.Fatal("合法DNC未建立实际动作和方向灯", tc.name)
			}
			if rig, err := model.BuildSceneLightRig(); err != nil || rig.CameraDependent {
				t.Fatal("合法DNC未到可采样灯rig", tc.name, err)
			}
			pose, err := model.FixedDNCPose(12, 2, 24)
			if err != nil || pose.Sequence != 0 || pose.Frame != 1000 || pose.Start != 0 || pose.End != 60000 || pose.Elapsed != 0 {
				t.Fatal("合法DNC固定pose不符", tc.name, pose, err)
			}
			light := model.Lights[0]
			if light.Type != 1 || light.NodeIndex != 0 || light.Intensity != 1 || light.AmbientIntensity != 2 || light.ColorTrack == nil || light.AmbientColorTrack == nil {
				t.Fatal("DNC两真实色轨或原强度不符", tc.name)
			}
			for _, track := range []*Track{light.ColorTrack, light.AmbientColorTrack} {
				if track.Integer || track.Dimensions != 3 || track.Interpolation != 0 || track.GlobalSequence != -1 || len(track.Keys) != 1 || track.Keys[0].Frame != 0 {
					t.Fatal("DNC未保原单键BGR轨", tc.name, track)
				}
			}
			colorBefore, ambientBefore := light.ColorTrack.Keys[0], light.AmbientColorTrack.Keys[0]
			fallbackColor, fallbackAmbient := light.Color, light.AmbientColor
			for i := 0; i < 3; i++ {
				if math.Float32bits(colorBefore.Value[i]) != tc.colorWords[i] || math.Float32bits(ambientBefore.Value[i]) != tc.ambientWords[i] {
					t.Fatal("DNC源原字与事前值不符", tc.name, i)
				}
			}
			checkRGB(t, tc.name+" Game KLAC", SampleLightColorGame(light.ColorTrack, pose, model.GlobalSequences, light.Color, light.Intensity), tc.gameColor)
			checkRGB(t, tc.name+" Game KLBC", SampleLightColorGame(light.AmbientColorTrack, pose, model.GlobalSequences, light.AmbientColor, light.AmbientIntensity), tc.gameAmbient)
			checkRGB(t, tc.name+" Legacy KLAC", SampleLightColor(light.ColorTrack, pose, model.GlobalSequences, light.Color, light.Intensity), tc.legacyColor)
			checkRGB(t, tc.name+" Legacy KLBC", SampleLightColor(light.AmbientColorTrack, pose, model.GlobalSequences, light.AmbientColor, light.AmbientIntensity), tc.legacyAmbient)
			if light.ColorTrack.Keys[0] != colorBefore || light.AmbientColorTrack.Keys[0] != ambientBefore || light.Color != fallbackColor || light.AmbientColor != fallbackAmbient {
				t.Fatal("采样改写了源键或静态RGB", tc.name)
			}
		}
	})
	t.Run("native_comparisons_and_clamp", func(t *testing.T) {
		for _, tc := range []struct {
			word uint32
			want byte
		}{
			{0x00000000, 0},
			{0x80000000, 0},
			{0xbe82827e, 0},
			{0x3f800000, 255},
			{0x3f800001, 255},
			{0x7f800000, 255},
			{0xff800000, 0},
		} {
			if got := animatedGameLightColorByte(math.Float32frombits(tc.word)); got != tc.want {
				t.Fatalf("原比较夹取%08x got=%d want=%d", tc.word, got, tc.want)
			}
		}
		// unordered继续参加原乘加；本批不冻结NaN payload相关byte或扩外部源资格。
	})
	t.Run("legacy_static_and_other_pack_rules", func(t *testing.T) {
		s := math.Float32frombits(0x3e82827e)
		pose := PreviewPose{Sequence: 0, Name: "Stand", Frame: 1000, Start: 0, End: 60000}
		for _, sample := range []struct {
			name string
			fn   func(*Track, PreviewPose, []uint32, [3]float32, float32) [3]float32
		}{{"Legacy", SampleLightColor}, {"Game", SampleLightColorGame}} {
			for _, track := range []*Track{nil, {Dimensions: 3, GlobalSequence: -1}} {
				for _, tc := range []struct {
					fallback  [3]float32
					intensity float32
					want      [3]uint32
				}{
					{[3]float32{s, .5, 1}, 2, [3]uint32{0x3f008081, 0x3f7eff00, 0x40000000}},
					{[3]float32{.25, s, 0}, 1, [3]uint32{0x3e7cfcfe, 0x3e808081, 0x00000000}},
				} {
					checkRGB(t, sample.name+"原静态RGB", sample.fn(track, pose, nil, tc.fallback, tc.intensity), tc.want)
				}
			}
		}
		for _, tc := range []struct {
			value float32
			want  byte
		}{{s, 64}, {-s, 192}, {2, 254}} {
			if got := staticLightColorByte(tc.value); got != tc.want {
				t.Fatal("静态原截断低byte或不夹取规则改变", tc.value, got, tc.want)
			}
		}
		if got := classicPackMaterialUnit(s, false); got != 64 {
			t.Fatal("其它Legacy颜色packer改变", got)
		}
		if got := classicPackMaterialUnit(s, true); got != 65 {
			t.Fatal("其它Game颜色packer改变", got)
		}
	})
}
