package mdx

import (
	"encoding/binary"
	"math"
	"strings"
	"testing"
)

// R81：层TextureID正越界不再拒整件；冷需求标明OutsideTEXS，采样照常发布该越界值。
// 形状取自真实LampPillar2.mdx（TEXS 1条、第二材质层TextureID=1）。
func TestR81ClassicLayerTextureOutsideTEXSStillCompilesAndSamples(t *testing.T) {
	m := r3ClassicModel()
	m.Textures = m.Textures[:1]
	m.Materials[0].Layers[1].TextureID = 1
	m.Materials[0].Layers[0].TextureTrack = &Track{Dimensions: 1, Integer: true, GlobalSequence: -1, Keys: []TrackKey{{Frame: 0, TextureID: 0}, {Frame: 50, TextureID: 5}}}
	d := r3Compile(t, m)
	got := map[uint32]ClassicTextureRequirement{}
	for _, r := range d.TextureRequirements() {
		got[r.TextureID] = r
	}
	if len(got) != 3 || got[0].OutsideTEXS || got[0].Source.Path != "a.blp" || !got[1].OutsideTEXS || !got[5].OutsideTEXS || got[1].Source != (Texture{}) {
		t.Fatal("越界层未进冷需求或误借TEXS来源", got)
	}
	s, err := d.NewSampler().Sample(r3Input(60))
	if err != nil {
		t.Fatal("登记过的越界TextureID被采样拒绝", err)
	}
	if s.Layers[0].TextureID != 5 || s.Layers[1].TextureID != 1 {
		t.Fatal("越界层未按原值发布", s.Layers)
	}
	m = r3ClassicModel()
	m.Materials[0].Layers[1].TextureID = -1
	if _, err = compileClassicModel(m, [32]byte{1}, 32, ClassicCompileOptions{Format: ClassicBinaryMDX, Target: ClassicKKWEEditorD3D8}); err == nil {
		t.Fatal("负TextureID不在本轮放宽范围内，仍应拒绝")
	}
}

// R81：NRMS为空（原版PillarsRuined形状）时按三角形重建并照画，Info标明修复，旧/Game两条编译路径一致。
func TestR81ClassicEmptyNormalsRepairedAndMarked(t *testing.T) {
	raw := r3BinaryMesh()
	at := strings.Index(string(raw), "NRMS")
	if at < 0 {
		t.Fatal("夹具缺NRMS")
	}
	geos := strings.Index(string(raw), "GEOS")
	empty := append(append(append([]byte(nil), raw[:at+4]...), 0, 0, 0, 0), raw[at+8+36:]...)
	binary.LittleEndian.PutUint32(empty[geos+4:], binary.LittleEndian.Uint32(raw[geos+4:])-36)
	binary.LittleEndian.PutUint32(empty[geos+8:], binary.LittleEndian.Uint32(raw[geos+8:])-36)
	options := ClassicCompileOptions{Format: ClassicBinaryMDX, Target: ClassicKKWEEditorD3D8}
	d, err := CompileClassic(empty, options)
	if err != nil {
		t.Fatal("空NRMS仍拒整件", err)
	}
	normals := d.ExportGeometry().Geosets[0].Normals
	if !d.Info().SourceNormalsRepaired || len(normals) != 9 || normals[2] != 1 || normals[5] != 1 || normals[8] != 1 {
		t.Fatal("空NRMS未按三角形重建或未标明修复", d.Info().SourceNormalsRepaired, normals)
	}
	game, err := CompileGameModelNativeKRTX8(empty, options, RibbonCompileBudget{MaxWorkspaceBytes: 1 << 26, MaxRetainedBytes: 1 << 26, MaxWorkSteps: 1 << 26})
	if err != nil || game.Classic == nil || !game.Classic.Info().SourceNormalsRepaired {
		t.Fatal("Game聚合路径仍拒或未标明法线修复", err)
	}
	clean, err := CompileClassic(r3BinaryMesh(), options)
	if err != nil || clean.Info().SourceNormalsRepaired {
		t.Fatal("合法NRMS被误标修复", err)
	}
}

// R81：原13E0F0不钳Time；Time>1只让后段不可达，编译与运行均照原式进行。
func TestR81PRE2TimeMiddleAboveOneCompilesWithNativeStages(t *testing.T) {
	source := strings.Replace(string(r13PRE2Source(1, "", "", nil)), "Time 0.5", "Time 3", 1)
	d, err := CompilePRE2([]byte(source), ClassicCompileOptions{Format: ClassicTextMDL, Target: ClassicKKWEEditorD3D8})
	if err != nil {
		t.Fatal("Time>1仍拒整个PRE2", err)
	}
	stages := d.PRE2Emitters()[0].Stages
	if math.Float32frombits(stages[0].Words[11]) != 6 || math.Float32frombits(stages[1].Words[10]) != 6 || math.Float32frombits(stages[1].Words[11]) != 2 {
		t.Fatal("两段切点未按LifeSpan×Time原式", stages[0].Words[10:12], stages[1].Words[10:12])
	}
	s := r13System(t)
	key := PRE2ModelKey{"doc", 1, 1}
	r13Construct(t, s, d, key)
	if err = s.PublishParams(key, r13Publish(1, .5)); err != nil || s.Cost().LiveParticles == 0 {
		t.Fatal("Time>1发射器运行失败或无粒子", err, s.Cost())
	}
}

// R81：HeadOrTail>2按原13E0F0跳过19F010，保留基类默认仅头部；R81b起FilterMode>4按原清零材质编译。
func TestR81PRE2HeadOrTailBeyondTwoUsesNativeDefault(t *testing.T) {
	m, err := ParseMDLSource(r13PRE2Source(1, "", "", nil))
	if err != nil {
		t.Fatal(err)
	}
	m.ParticleEmitters2[0].HeadOrTail = 1698164 // 真实tx_NEWABG (27).mdx的PRE2#0原值
	d, err := compilePRE2Model(m, [32]byte{2}, 1, ClassicCompileOptions{Format: ClassicTextMDL, Target: ClassicKKWEEditorD3D8}, false, nil)
	if err != nil {
		t.Fatal("HeadOrTail>2仍拒整个模型", err)
	}
	e := d.PRE2Emitters()[0]
	if !e.Head || e.Tail || e.TailLength != 1 || e.NativeFlags&0xc != 4 {
		t.Fatal("未保原基类默认仅头部/TailLength=1", e.Head, e.Tail, e.TailLength, e.NativeFlags)
	}
	m.ParticleEmitters2[0].FilterMode = 5
	if d, err = compilePRE2Model(m, [32]byte{2}, 1, ClassicCompileOptions{Format: ClassicTextMDL, Target: ClassicKKWEEditorD3D8}, false, nil); err != nil || d.PRE2Emitters()[0].Material != (PRE2Material{}) {
		t.Fatal("FilterMode>4未按原清零材质（Gx模式0）编译", err)
	}
}
