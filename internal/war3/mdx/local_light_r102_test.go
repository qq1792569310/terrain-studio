package mdx

import (
	"strings"
	"testing"
)

// 事前固定：祖先T10，实例列基(0,2,0)/(0,0,3)/(4,0,0)，三灯各有非零pivot。
// Omni=T+基·(祖先位移+pivot)；其余两灯只取负第三列，长度4用于拒绝额外归一化。
func TestR102LocalLightTypeDirectionAndIdentity(t *testing.T) {
	const source = r80Head + `Light "omni" { ObjectId 2, Parent 1, Omnidirectional,
 static Color {1,1,1}, static Intensity 1, static AmbColor {0,0,0}, static AmbIntensity 0, }
Light "directional" { ObjectId 3, Parent 1, Directional,
 static Color {1,1,1}, static Intensity 1, static AmbColor {0,0,0}, static AmbIntensity 0, }
Light "ambient" { ObjectId 4, Parent 1, Ambient,
 static Color {1,1,1}, static Intensity 1, static AmbColor {0,0,0}, static AmbIntensity 0, }
PivotPoints 5 {{0,0,0},{0,0,0},{3,5,7},{11,13,17},{19,23,29},}
` + r80Geoset
	d := r80Compile(t, source)
	if d.Lights == nil || d.NodePose == nil {
		t.Fatal("合法三Type源未进入共同灯定义")
	}
	info := d.Lights.Info()
	if info.CompilerABI != 3 || info.Key == (ClassicDefinitionKey{}) || info.SourceSHA == (ClassicDefinitionKey{}) || info.LightCount != 3 {
		t.Fatal("Type语义未升ABI3或编译身份缺失", info)
	}
	same := r80Compile(t, source)
	if same.Lights.Info().Key != info.Key || same.Lights.Info().SourceSHA != info.SourceSHA {
		t.Fatal("同源同ABI的灯定义身份不稳定")
	}
	changed := r80Compile(t, strings.Replace(source, "Omnidirectional,", "Directional,", 1))
	if changed.Lights.Info().Key == info.Key || changed.Lights.Info().SourceSHA == info.SourceSHA {
		t.Fatal("Type来源变化没有进入编译身份")
	}
	state, err := d.NodePose.NewState()
	if err != nil {
		t.Fatal(err)
	}
	for phase, translation := range [][3]float32{{100, 200, 300}, {117, 219, 323}} {
		input := r46Input(500, false, uint64(phase+1))
		input.InstanceWorld = [16]float32{1: 2, 6: 3, 8: 4, 12: translation[0], 13: translation[1], 14: translation[2], 15: 1}
		next, pose, err := d.NodePose.Prepare(state, input)
		if err != nil {
			t.Fatal("合法旋转／非均匀scale／非零pivot与平移未到采样", phase, err)
		}
		state = next
		samples, err := d.Lights.Sample(pose)
		if err != nil || len(samples) != 3 {
			t.Fatal("三种Type未按原源序发布", phase, samples, err)
		}
		want := [3][3]float32{{128, 226, 315}, {-4, 0, 0}, {-4, 0, 0}}
		if phase == 1 {
			want[0] = [3]float32{145, 245, 338}
		}
		for i, sample := range samples {
			if sample.Ordinal != uint32(i) || sample.Point != (i == 0) || sample.Vector != want[i] {
				t.Fatal("Type门或向量混入pivot／平移／归一化", phase, i, sample, want[i])
			}
			if sample.Intensity != 1 || sample.AmbientIntensity != 0 || sample.Diffuse != ([3]float32{1, 1, 1}) || sample.Ambient != ([3]float32{}) {
				t.Fatal("Type分流改变原色或强度", phase, i, sample)
			}
		}
	}
}
