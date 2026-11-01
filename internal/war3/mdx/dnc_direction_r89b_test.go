package mdx

import (
	"crypto/sha256"
	"math"
	"testing"
)

// 客户端DNCLordaeronTerrain的太阳节点原值（pivot与单键旋转同实文件），另加一条平移轨，
// 用于核对平移与pivot都不进入方向。
const r89bSunSource = `Version { FormatVersion 800, }
Sequences 1 { Anim "Stand" { Interval {333,60333}, } }
Light "FDirectSun" { ObjectId 0, Directional,
 Translation 1 { DontInterp, 333:{500,-700,900}, }
 Rotation 1 { Linear, 333:{0.3815389,-0.21586396,-0.4425869,0.78227085}, }
 static Intensity 1.3, static AmbIntensity 0.2,
}
PivotPoints 1 { {30.4879,-24.1937,444.411}, }
`

func TestR89bDNCSunDirectionMatchesKKWE(t *testing.T) {
	data := []byte(r89bSunSource)
	model, err := ParseMDLSource(data)
	if err != nil {
		t.Fatal(err)
	}
	d, err := CompileDNCGame(model, ClassicDefinitionKey(sha256.Sum256(data)), ClassicCompileOptions{Format: ClassicTextMDL, Target: ClassicKKWEEditorD3D8}, DNCCompileConfig{ScaledAnimTime: 60, DayHours: 24})
	if err != nil {
		t.Fatal(err)
	}
	state, err := d.NewState()
	if err != nil {
		t.Fatal(err)
	}
	_, noon, err := d.Prepare(state, DNCPrepareInput{Stamp: RibbonFrameStamp{DocID: "r89b"}, EnvironmentRevision: 1, Hour: 12})
	if err != nil {
		t.Fatal(err)
	}
	// work18 dnc-current-light-snapshot.json：KKWE传给SetLight的terrain槽方向（同模型同节点）。
	want := [3]float64{0.675456, 0.405856, -0.615662}
	got := noon.Lighting().Directional
	if len(got) != 1 {
		t.Fatal("太阳方向灯缺失", got)
	}
	for i := range want {
		if math.Abs(float64(got[0].Direction[i])-want[i]) > 1e-5 {
			t.Fatal("DNC方向与KKWE实测不同（平移或pivot混入）", got[0].Direction, want)
		}
	}
}
