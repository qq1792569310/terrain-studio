package mdx

import (
	"math"
	"testing"
)

func r3TextureTRS(t testing.TB, m *Model, trs TextureAnimation) *ClassicDefinition {
	t.Helper()
	m.TextureAnimations = []TextureAnimation{trs}
	m.Materials[0].Layers[0].TextureAnimationID = 0
	return r3Compile(t, m)
}

func TestR3ClassicTextureMatrixCenteredOrderReference(t *testing.T) {
	d := r3TextureTRS(t, r3ClassicModel(), TextureAnimation{Rotation: r3Track(4, []int32{0}, [][4]float32{{0, 0, 1, 0}}), Scaling: r3Track(3, []int32{0}, [][4]float32{{2, 3, 1}}), Translation: r3Track(3, []int32{0}, [][4]float32{{.25, .5, .75}})})
	s, e := d.NewSampler().Sample(r3Input(0))
	if e != nil {
		t.Fatal(e)
	}
	// 独立实数手算点均可二进制精确表示：两次中心平移、180度旋转、三轴scale、最后变换t。
	want := ClassicMatrix48{-2, 0, 0, 0, -3, 0, 0, 0, 1, 1, .5, .75}
	for i, v := range want {
		if s.TextureMatrices[0].Matrix[i] != v {
			t.Fatalf("分量%d got=%v want=%v", i, s.TextureMatrices[0].Matrix, want)
		}
	}
}

func TestR3ClassicTextureMatrixNonUnitQuaternionReference(t *testing.T) {
	d := r3TextureTRS(t, r3ClassicModel(), TextureAnimation{Rotation: r3Track(4, []int32{0}, [][4]float32{{.5, .25, -.5, 1}})})
	s, e := d.NewSampler().Sample(r3Input(0))
	if e != nil {
		t.Fatal(e)
	}
	want := ClassicMatrix48{.375, -.75, -1, 1.25, 0, .75, 0, -1.25, .375, -.3125, .875, .125}
	for i, v := range want {
		if s.TextureMatrices[0].Matrix[i] != v {
			t.Fatalf("原非单位四元数分量%d got=%v want=%v", i, s.TextureMatrices[0].Matrix, want)
		}
	}
}

func TestR3ClassicTextureMatrixType3CallerIdentityAndDefaults(t *testing.T) {
	rotation := r3Track(4, []int32{0, 100}, [][4]float32{{1, 0, 0, 0}, {0, 1, 0, 0}})
	rotation.Interpolation = 3
	d := r3TextureTRS(t, r3ClassicModel(), TextureAnimation{Rotation: rotation})
	sampler := d.NewSampler()
	s, e := sampler.Sample(r3Input(50))
	if e != nil {
		t.Fatal(e)
	}
	// 4AC460→4B89F0只retn；只核4AB9E0已经预置identity的这个caller，不外推KGRT。
	want := ClassicMatrix48{0: 1, 4: 1, 8: 1}
	for i, v := range want {
		if s.TextureMatrices[0].Matrix[i] != v {
			t.Fatal(s.TextureMatrices)
		}
	}
	m := r3ClassicModel()
	m.TextureAnimations = []TextureAnimation{{}}
	m.Materials[0].Layers[0].TextureAnimationID = 0
	d = r3Compile(t, m)
	s, e = d.NewSampler().Sample(r3Input(20))
	if e != nil || s.TextureMatrices[0].Matrix != want {
		t.Fatal(s, e)
	}
}

func TestR3ClassicTextureMatrixOverflowIsError(t *testing.T) {
	d := r3TextureTRS(t, r3ClassicModel(), TextureAnimation{Scaling: r3Track(3, []int32{0}, [][4]float32{{math.MaxFloat32, math.MaxFloat32, 1}}), Translation: r3Track(3, []int32{0}, [][4]float32{{math.MaxFloat32, 1}})})
	if s, e := d.NewSampler().Sample(r3Input(0)); e == nil || len(s.Groups) != 0 {
		t.Fatal("溢出返回半成功输出", s, e)
	}
}
