package mdx

import "testing"

// R89c：Lordaeron 0D736B6F的英雄H008（war3mapImported\remilia.mdx）带Type 2 Ambient LITE，I=10、aI=0。
// R80按无衰减方向光发布时整图地表与屋顶全天夹到1；现与Omni同按点光，位置取NodeWorld·pivot。
// 源值在首次执行前固定：实例T(100,200,0)，祖先T(10,0,0)，pivot(0,0,50)；静态RGB(1,1,1)×10。
func TestR89cAmbientLiteIsPointLight(t *testing.T) {
	source := r80Head + `Light "remilia" { ObjectId 2, Parent 1, Ambient, static AttenuationStart 80, static AttenuationEnd 200,
 static Color {1,1,1}, static Intensity 10, static AmbColor {1,1,1}, static AmbIntensity 0, }
PivotPoints 3 { {0,0,0}, {0,0,0}, {0,0,50}, }
` + r80Geoset
	d := r80Compile(t, source)
	if d.Lights == nil || d.Lights.Info().CompilerABI != 2 {
		t.Fatal("Ambient源LITE未进局部灯定义或ABI未升", d.Lights.Info())
	}
	state, err := d.NodePose.NewState()
	if err != nil {
		t.Fatal(err)
	}
	in := r46Input(500, false, 1)
	in.InstanceWorld = [16]float32{0: 1, 5: 1, 10: 1, 15: 1, 12: 100, 13: 200}
	_, pose, err := d.NodePose.Prepare(state, in)
	if err != nil {
		t.Fatal("合法LITE pose未到断言", err)
	}
	samples, err := d.Lights.Sample(pose)
	if err != nil {
		t.Fatal(err)
	}
	if len(samples) != 1 {
		t.Fatal("Ambient源灯未发布", samples)
	}
	s := samples[0]
	if !s.Point || s.Vector != [3]float32{110, 200, 50} || s.Intensity != 10 || s.Diffuse != [3]float32{10, 10, 10} || s.Ambient != ([3]float32{}) {
		t.Fatal("Ambient源未按点光：应为NodeWorld·pivot位置与字节色×强度", s)
	}
}
