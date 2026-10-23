package mdx

import (
	"fmt"
	"math"
	"math/rand"
	"testing"
)

// 下列Sample和validateTime全文冻结自cfb61165d285a1e22562575edc1dbec41632f34a。
// 原classic_sample.go的SHA256为617a9ccafa2d21cf0093f0fdff906122ccc9cc1ee563197a0d47c8e9ddefa8df。
// 除测试方法名外保留原输入验证和求值，不调用新proof或共享验证helper。
func (s *ClassicSampler) sampleR3Reference(input ClassicSampleInput) (ClassicSample, error) {
	if s == nil || s.definition == nil {
		return ClassicSample{}, fmt.Errorf("经典采样器未初始化")
	}
	s.valid = false
	d := s.definition
	if err := d.validateTimeR3Reference(input.Time); err != nil {
		return ClassicSample{}, err
	}
	var instance [16]float64
	for i, v := range input.InstanceWorld {
		instance[i] = float64(v)
	}
	root, err := nativeNodePrepareRoot(instance)
	if err != nil {
		return ClassicSample{}, err
	}
	if d.info.CameraDependent && !input.Camera.Present {
		return ClassicSample{}, fmt.Errorf("相机依赖节点缺少原War3相机")
	}
	context := NativeNodeContext{Root: NativeNodeRootState{Scale: root.scale, Translation: root.translation}}
	if input.Camera.Present {
		if !classicFinite(input.Camera.Eye[:]...) || !classicFinite(input.Camera.Target[:]...) || !classicFinite(input.Camera.Direction[:]...) {
			return ClassicSample{}, fmt.Errorf("相机输入非有限")
		}
		eye, target := [3]float64{}, [3]float64{}
		for i := 0; i < 3; i++ {
			eye[i] = float64(input.Camera.Eye[i])
			target[i] = float64(input.Camera.Target[i])
			context.CameraDirection[i] = float64(input.Camera.Direction[i])
		}
		context.CameraPosition = &eye
		context.CameraTarget = &target
	}
	for _, i := range d.order {
		n := d.nodes[i]
		parent, parentPivot := root.world, [3]float32{}
		if n.parent >= 0 {
			parent, parentPivot = s.stacks[n.parent], d.nodes[n.parent].pivot
		}
		t := n.trs.translation.vector(input.Time, d.sequences, d.globals, [3]float32{})
		scale := n.trs.scaling.vector(input.Time, d.sequences, d.globals, [3]float32{1, 1, 1})
		q := n.trs.rotation.rotation(input.Time, d.sequences, d.globals, [4]float32{0, 0, 0, 1})
		rotation := classicMatrix16(classicQuaternion48(q))
		stack, world, e := nativeNodeTransformPrepared(parent, n.pivot, parentPivot, t, scale, q, n.flags, context, &root.basis, &rotation)
		if e != nil {
			return ClassicSample{}, fmt.Errorf("视觉节点%d：%w", i, e)
		}
		s.stacks[i], s.worlds[i] = stack, world
	}
	for i, visual := range d.geometry.BoneSlotToVisualNode {
		s.bones[i] = classicMatrix48(s.worlds[visual])
	}
	opacity := float32(float64(input.Opacity) * float64(math.Float32frombits(0x3b808081)))
	first := 0
	for i, state := range d.geos {
		geo := d.geometry.Geosets[i]
		raw := state.staticAlpha
		color := state.staticColor
		if state.alpha != nil && state.alpha.compiledCount > 0 {
			raw = state.alpha.vector(input.Time, d.sequences, d.globals, [3]float32{1})[0]
			raw = classicClamp(raw)
		}
		if !state.colorEnabled {
			color = [3]float32{1, 1, 1}
		} else if state.color != nil && state.color.compiledCount > 0 {
			color = state.color.vector(input.Time, d.sequences, d.globals, [3]float32{})
			for c := range color {
				color[c] = classicClamp(color[c])
			}
		}
		if !classicFinite(raw) || !classicFinite(color[:]...) {
			return ClassicSample{}, fmt.Errorf("GEOS%d appearance非有限", geo.ID)
		}
		alpha := classicPackAlpha(raw, opacity)
		packed := uint32(classicPackUnit(color[0])) | uint32(classicPackUnit(color[1]))<<8 | uint32(classicPackUnit(color[2]))<<16 | uint32(alpha)<<24
		count := len(geo.GroupBindBounds)
		if geo.SkinMode == ClassicNoAnimationTree {
			s.groups[first] = classicMatrix48(root.world)
		} else {
			for j, members := range state.groups {
				matrix, e := classicGroup(s.bones, members)
				if e != nil {
					return ClassicSample{}, fmt.Errorf("GEOS%d组%d：%w", geo.ID, j, e)
				}
				s.groups[first+j] = matrix
			}
		}
		s.geos[i] = ClassicGeosetSample{GeosetID: geo.ID, SkinMode: geo.SkinMode, FirstGroup: uint32(first), GroupCount: uint32(count), PackedBGRA: packed, RawAlpha: raw, Visible: alpha != 0}
		first += count
	}
	for _, mat := range d.geometry.Materials {
		for _, layer := range mat.Layers {
			state := d.layers[layer.ID]
			alpha := layer.StaticAlpha
			if state.alpha != nil && state.alpha.compiledCount > 0 {
				alpha = classicClamp(state.alpha.vector(input.Time, d.sequences, d.globals, [3]float32{1})[0])
			}
			texture := state.texture.texture(input.Time, d.sequences, d.globals, layer.TextureID)
			if !classicFinite(alpha) || texture < 0 || int64(texture) >= int64(len(d.geometry.Textures)) {
				return ClassicSample{}, fmt.Errorf("层%d采样alpha/贴图无效", layer.ID)
			}
			s.layers[layer.ID] = ClassicLayerSample{LayerID: layer.ID, TextureID: texture, RawAlpha: alpha, Visibility: classicPackUnit(alpha), TextureAnimationID: layer.TextureAnimationID}
		}
	}
	for i, trs := range d.txans {
		matrix := d.sampleTextureMatrix(trs, input.Time)
		if !classicFinite(matrix[:]...) {
			return ClassicSample{}, fmt.Errorf("TXAN%d矩阵非有限", i)
		}
		s.textures[i] = ClassicTextureMatrixSample{TextureAnimationID: uint32(i), Matrix: matrix}
	}
	s.valid = true
	return ClassicSample{Definition: d.info.Key, Time: input.Time, Groups: s.groups, Geosets: s.geos, Layers: s.layers, TextureMatrices: s.textures}, nil
}

func (d *ClassicDefinition) validateTimeR3Reference(t ClassicTime) error {
	if d.info.CompiledSequenceCount == 0 {
		if t.Sequence != -1 {
			return fmt.Errorf("无有效SEQS只能使用Sequence=-1")
		}
		return nil
	}
	if t.Sequence < 0 || uint64(t.Sequence) >= uint64(d.info.CompiledSequenceCount) {
		return fmt.Errorf("序列%d超出有效%d", t.Sequence, d.info.CompiledSequenceCount)
	}
	s := d.sequences[t.Sequence]
	if t.FrameMS < s.Start || t.FrameMS > s.End {
		return fmt.Errorf("序列%d帧%d不在%d..%d", t.Sequence, t.FrameMS, s.Start, s.End)
	}
	return nil
}

// 独立比较所有公开正文位，不调用产品proof的浮点比较helper，也不把Time算入正文。
func r4BodyDifference(a, b ClassicSample) string {
	if a.Definition != b.Definition || len(a.Groups) != len(b.Groups) || len(a.Geosets) != len(b.Geosets) || len(a.Layers) != len(b.Layers) || len(a.TextureMatrices) != len(b.TextureMatrices) {
		return "定义或正文长度不同"
	}
	for i := range a.Groups {
		for c := range a.Groups[i] {
			if math.Float32bits(a.Groups[i][c]) != math.Float32bits(b.Groups[i][c]) {
				return fmt.Sprintf("组%d分量%d：%08x / %08x", i, c, math.Float32bits(a.Groups[i][c]), math.Float32bits(b.Groups[i][c]))
			}
		}
	}
	for i, x := range a.Geosets {
		y := b.Geosets[i]
		if x.GeosetID != y.GeosetID || x.SkinMode != y.SkinMode || x.FirstGroup != y.FirstGroup || x.GroupCount != y.GroupCount || x.PackedBGRA != y.PackedBGRA || x.Visible != y.Visible || math.Float32bits(x.RawAlpha) != math.Float32bits(y.RawAlpha) {
			return fmt.Sprintf("GEOS%d：%+v / %+v", i, x, y)
		}
	}
	for i, x := range a.Layers {
		y := b.Layers[i]
		if x.LayerID != y.LayerID || x.TextureID != y.TextureID || x.Visibility != y.Visibility || x.TextureAnimationID != y.TextureAnimationID || math.Float32bits(x.RawAlpha) != math.Float32bits(y.RawAlpha) {
			return fmt.Sprintf("层%d：%+v / %+v", i, x, y)
		}
	}
	for i, x := range a.TextureMatrices {
		y := b.TextureMatrices[i]
		if x.TextureAnimationID != y.TextureAnimationID {
			return fmt.Sprintf("TXAN%d身份不同", i)
		}
		for c := range x.Matrix {
			if math.Float32bits(x.Matrix[c]) != math.Float32bits(y.Matrix[c]) {
				return fmt.Sprintf("TXAN%d分量%d：%08x / %08x", i, c, math.Float32bits(x.Matrix[c]), math.Float32bits(y.Matrix[c]))
			}
		}
	}
	return ""
}

func r4SameBody(a, b ClassicSample) bool { return r4BodyDifference(a, b) == "" }

func r4AssertBody(t testing.TB, a, b ClassicSample) {
	t.Helper()
	if difference := r4BodyDifference(a, b); difference != "" {
		t.Fatal(difference)
	}
}

func r4AllConsumersModel() *Model {
	m := r4StaticModel()
	m.GlobalSequences = []uint32{101}
	m.Nodes[0].Translation = r3Track(3, []int32{0, 100, 200, 300}, [][4]float32{{}, {10, 2}, {20, -1}, {30, 3}})
	m.Nodes[1].Scaling = r3Track(3, []int32{0, 50, 100}, [][4]float32{{1, 1, 1}, {2, 1, 1}, {1, 2, 1}})
	m.Nodes[1].Scaling.Interpolation = 0
	alpha := r3Track(1, []int32{0, 100, 200, 300}, [][4]float32{{}, {1}, {.5}, {1}})
	color := r3Track(3, []int32{0, 100}, [][4]float32{{.25, .5, 1}, {1, .5, .25}})
	m.GeosetAnimations = []GeosetAnimation{{GeosetID: 5, Alpha: 1, Flags: 2, AlphaTrack: alpha, ColorTrack: color}}
	m.Materials[0].Layers[0].AlphaTrack = r3Track(1, []int32{0, 100}, [][4]float32{{.25}, {1}})
	m.Materials[0].Layers[0].AlphaTrack.GlobalSequence = 0
	m.Materials[0].Layers[1].TextureTrack = &Track{GlobalSequence: -1, Integer: true, Dimensions: 1, Keys: []TrackKey{{Frame: 0, TextureID: 0}, {Frame: 50, TextureID: 2}, {Frame: 200, TextureID: 1}}}
	rotation := r3Track(4, []int32{0, 100}, [][4]float32{{0, 0, 0, 1}, {0, 0, 1, 0}})
	rotation.Interpolation = 3
	translation := r3Track(3, []int32{0, 100}, [][4]float32{{}, {.5, .25}})
	translation.Interpolation = 2
	translation.Keys[0].OutTan, translation.Keys[1].InTan = [4]float32{.2, -.3}, [4]float32{.7, .1}
	m.TextureAnimations = []TextureAnimation{{Rotation: rotation, Scaling: r3Track(3, []int32{0, 100}, [][4]float32{{1, 1, 1}, {2, .5, 1}}), Translation: translation}, {Translation: r3Track(3, []int32{0, 100}, [][4]float32{{}, {1}})}}
	m.TextureAnimations[1].Translation.GlobalSequence = 0
	m.Materials[0].Layers[0].TextureAnimationID = 0
	return m
}

func TestR4ClassicKeySoundnessAgainstForcedR3(t *testing.T) {
	cases := []struct {
		name  string
		model *Model
	}{
		{"static", r4StaticModel()},
		{"all-consumers", r4AllConsumersModel()},
	}
	for mode := uint32(0); mode <= 3; mode++ {
		m := r4StaticModel()
		track := r3Track(3, []int32{0, 50, 100, 200, 300}, [][4]float32{{1, 2, 3}, {7, 8, 9}, {11, 13, 17}, {19, 23, 29}, {31, 37, 41}})
		track.Interpolation = mode
		for i := range track.Keys {
			track.Keys[i].InTan = [4]float32{float32(i + 1), 3, 5}
			track.Keys[i].OutTan = [4]float32{float32(i + 2), 7, 11}
		}
		m.Nodes[0].Translation = track
		cases = append(cases, struct {
			name  string
			model *Model
		}{fmt.Sprintf("vector-mode%d", mode), m})
	}
	for _, mode := range []uint32{2, 3} {
		m := r4StaticModel()
		track := r3Track(4, []int32{0, 100, 200, 300}, [][4]float32{{0, 0, 0, 2}, {0, 0, 0, 4}, {0, 0, .5, 1}, {.5, 0, 0, 1}})
		track.Interpolation = mode
		for i := range track.Keys {
			track.Keys[i].InTan, track.Keys[i].OutTan = [4]float32{0, 0, 0, 1}, [4]float32{0, 0, 0, 2}
		}
		m.Nodes[0].Rotation = track
		m.TextureAnimations = []TextureAnimation{{Rotation: track}}
		cases = append(cases, struct {
			name  string
			model *Model
		}{fmt.Sprintf("rotation-mode%d", mode), m})
	}
	for _, flags := range []uint32{8, 0x80, 0x88} {
		m := r4StaticModel()
		m.Nodes[0].Flags = flags
		cases = append(cases, struct {
			name  string
			model *Model
		}{fmt.Sprintf("camera-%x", flags), m})
	}
	global := r4StaticModel()
	global.GlobalSequences = []uint32{math.MaxUint32}
	global.Nodes[0].Translation = r3Track(3, []int32{50, 60}, [][4]float32{{1}, {2}})
	global.Nodes[0].Translation.GlobalSequence = 0
	cases = append(cases, struct {
		name  string
		model *Model
	}{"global-signed", global})
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			d := r3Compile(t, tc.model)
			sampler, reference := d.NewSampler(), d.NewSampler()
			rng := rand.New(rand.NewSource(0x52a4))
			globals := []uint32{0, 1, 5, 19, 20, 25, 0x80000000, math.MaxUint32}
			equivalent := 0
			for i := 0; i < 64; i++ {
				inputs := [2]ClassicSampleInput{r4Input(0), r4Input(0)}
				for j := range inputs {
					seq := rng.Intn(2)
					inputs[j].Time.Sequence = int32(seq)
					inputs[j].Time.FrameMS = int32(seq*200 + rng.Intn(101))
					inputs[j].Time.GlobalElapsedMS = globals[rng.Intn(len(globals))]
				}
				if i%4 == 0 {
					inputs[1] = inputs[0]
				}
				if i%8 == 1 {
					inputs[1].InstanceWorld[12] = 32
				}
				if i%8 == 2 {
					inputs[1].Opacity = 128
				}
				if i%8 == 3 {
					inputs[1].Camera.Direction = [3]float32{0, 1, 0}
					inputs[1].Camera.Eye[0] = 200
				}
				var keys [2]ClassicSampleKey
				var bodies [2]ClassicSample
				for j, in := range inputs {
					var err error
					keys[j], err = d.PrepareSampleKey(in)
					if err != nil {
						t.Fatal(err)
					}
					old, oldErr := reference.sampleR3Reference(in)
					out, sampleErr := sampler.Sample(in)
					if oldErr != nil || sampleErr != nil {
						t.Fatalf("固定合法域发生错误：%v / %v", oldErr, sampleErr)
					}
					if out.Time != in.Time || old.Time != in.Time {
						t.Fatal("强制路径丢失本次Time")
					}
					r4AssertBody(t, old, out)
					bodies[j] = r4FreezeSample(old)
				}
				if keys[0].Equivalent(keys[1]) {
					equivalent++
					r4AssertBody(t, bodies[0], bodies[1])
				}
			}
			if equivalent < 16 {
				t.Fatal("相同输入也未形成充分证明", equivalent)
			}
		})
	}
	t.Run("overflow-after-success-is-not-proof-success", func(t *testing.T) {
		m := r4StaticModel()
		m.Nodes[0].Translation = r3Track(3, []int32{0, 100}, [][4]float32{{}, {math.MaxFloat32}})
		d := r3Compile(t, m)
		a, b := r4Input(0), r4Input(100)
		a.InstanceWorld[0], b.InstanceWorld[0] = 4, 4
		keys := [2]ClassicSampleKey{r4Key(t, d, a), r4Key(t, d, b)}
		if keys[0].Equivalent(keys[1]) {
			t.Fatal("新溢出依赖命中旧成功body")
		}
		sampler := d.NewSampler()
		first, err := sampler.Sample(a)
		if err != nil {
			t.Fatal(err)
		}
		frozen := r4FreezeSample(first)
		_, actual := sampler.Sample(b)
		_, old := d.NewSampler().sampleR3Reference(b)
		if actual == nil || old == nil || actual.Error() != old.Error() || sampler.valid {
			t.Fatal("finite输入被误当完整数学成功", actual, old)
		}
		original, err := d.NewSampler().sampleR3Reference(a)
		if err != nil {
			t.Fatal(err)
		}
		r4AssertBody(t, frozen, original)
	})
}
