package mdx

import (
	"errors"
	"math"
	"strings"
	"testing"
	"unsafe"
)

// 源值与expected在首次执行前固定：祖先T(4,0,0)，发射节点T(10,0,5)，实例T(100,200,0)⇒发射点(114,200,5)。
// KPEE为GLBS线性0:10→1000:30，GLBS帧250⇒15；KPEV在Stand窗为1、Birth窗为0。
const r79PREMSource = `Version { FormatVersion 800, }
Sequences 2 { Anim "Stand" { Interval {0,1000}, } Anim "Birth" { Interval {2000,3000}, NonLooping, } }
GlobalSequences 1 { Duration 1000, }
Helper "ancestor" { ObjectId 0, Translation 1 { DontInterp, 0:{4,0,0}, } }
ParticleEmitter "feathers" { ObjectId 1, Parent 0, EmitterUsesMDL,
 Translation 1 { DontInterp, 0:{10,0,5}, }
 EmissionRate 2 { Linear, GlobalSeqId 0, 0:10, 1000:30, }
 static Gravity 360, static Longitude 2, static Latitude 0.5,
 Visibility 2 { DontInterp, 0:1, 2000:0, }
 Particle { static LifeSpan 1.5, static InitVelocity 120, Path "SharedModels/Feather1.MDL", }
}
ParticleEmitter "texture" { ObjectId 2, Parent 0, EmitterUsesTGA,
 static EmissionRate 5, static Gravity 0, static Longitude 0, static Latitude 0,
 Particle { static LifeSpan 1, static InitVelocity 0, Path "Textures/Spark.blp", }
}
PivotPoints 3 { {0,0,0},{0,0,0},{0,0,0}, }
`

func r79PREMPose(t testing.TB, d *NodePoseDefinition, sequence, frame int32, sample uint64) *NodePoseResult {
	t.Helper()
	state, err := d.NewState()
	if err != nil {
		t.Fatal(err)
	}
	in := r46Input(frame, false, sample)
	in.Time.Sequence, in.Time.GlobalElapsedMS = sequence, 250
	in.GlobalFrames = []uint32{250}
	in.InstanceWorld = [16]float32{0: 1, 5: 1, 10: 1, 15: 1, 12: 100, 13: 200}
	_, pose, err := d.Prepare(state, in)
	if err != nil {
		t.Fatal("合法PREM父pose未到断言", err)
	}
	return pose
}

func TestR79PREMDefinitionCompileAndSample(t *testing.T) {
	d, q := r77CompileAttachments(t, []byte(r79PREMSource), ClassicTextMDL)
	if d.PREM == nil || d.Classic != nil || d.PRE2 != nil || d.Ribbon != nil || d.Attachments != nil || d.NodePose == nil || d.PREM.NodePoseDefinition() != d.NodePose {
		t.Fatal("纯PREM父伪造了消费者或未借共同根")
	}
	info := d.PREM.Info()
	if info.CompilerABI != PREMCompilerABI || info.EmitterCount != 2 || info.SequenceCount != 2 || info.DefaultSequence != 0 || !info.Dependencies.PREM || info.RetainedBytes > q.RetainedUpper || d.NodePose.Info().SampleNodeCount != 3 {
		t.Fatal("PREM metadata／祖先needed／报价不符", info, d.NodePose.Info(), q.RetainedUpper)
	}
	emitters := d.PREM.Emitters()
	if emitters[0].Ordinal != 0 || emitters[0].NodeIndex != 1 || emitters[0].Flags != 0x9000 || emitters[0].Path != "SharedModels/Feather1.MDL" || emitters[0].LifeSpan != 1.5 || emitters[0].Speed != 120 || emitters[0].Gravity != 360 || emitters[0].Longitude != 2 || emitters[0].Latitude != 0.5 {
		t.Fatal("模型路径发射器源值不符", emitters[0])
	}
	if emitters[1].Flags != 0x11000 || emitters[1].Path != "Textures/Spark.blp" || emitters[1].EmissionRate != 5 {
		t.Fatal("TGA发射器源值不符", emitters[1])
	}
	emitters[0].Path = "changed"
	if d.PREM.Emitters()[0].Path != "SharedModels/Feather1.MDL" {
		t.Fatal("getter副本污染不可变定义")
	}
	stand, err := d.PREM.Sample(r79PREMPose(t, d.NodePose, 0, 250, 1))
	if err != nil || len(stand) != 2 {
		t.Fatal("真实PREM采样未到断言", err)
	}
	s := stand[0]
	if s.World != (ClassicMatrix48{1, 0, 0, 0, 1, 0, 0, 0, 1, 114, 200, 5}) || s.EmissionRate != 15 || !s.Visible || s.LifeSpan != 1.5 || s.Speed != 120 || s.Gravity != 360 {
		t.Fatal("发射节点world／GLBS轨／静态值不符", s)
	}
	if stand[1].EmissionRate != 5 || !stand[1].Visible || stand[1].Ordinal != 1 {
		t.Fatal("缺轨默认值不符", stand[1])
	}
	birth, err := d.PREM.Sample(r79PREMPose(t, d.NodePose, 1, 2500, 2))
	if err != nil || birth[0].Visible || !birth[1].Visible {
		t.Fatal("KPEV当前序列门不符", err, birth)
	}
	result, workspace, steps, err := d.PREM.SampleQuote()
	if err != nil || result < uint64(unsafe.Sizeof(PREMSample{}))*2 || workspace == 0 || steps == 0 {
		t.Fatal("Sample报价缺失", err)
	}
	pose := r79PREMPose(t, d.NodePose, 0, 250, 3)
	if allocs := testing.AllocsPerRun(3, func() { _, _ = d.PREM.Sample(pose) }); allocs != 1 {
		t.Fatal("采样增加未报价分配", allocs)
	}
	other, _ := r77CompileAttachments(t, r77PureAttachmentSource(), ClassicTextMDL)
	if _, err = d.PREM.Sample(r77PrepareAttachments(t, other.NodePose, 0, 250, 1)); err == nil {
		t.Fatal("外源pose被接纳")
	}
	if _, err = d.PREM.Sample(nil); err == nil {
		t.Fatal("未发布pose被接纳")
	}
	// 无PREM同结构源的共同节点计划不含PREM tag，发射节点不再是needed根。
	plain := strings.Replace(strings.Replace(r79PREMSource, `ParticleEmitter "texture"`, `Helper "texture"`, 1), `ParticleEmitter "feathers"`, `Helper "feathers"`, 1)
	plain = strings.NewReplacer("EmitterUsesMDL,", "", "EmitterUsesTGA,", "").Replace(plain)
	plain = plain[:strings.Index(plain, "EmissionRate 2")] + "}\n" + plain[strings.Index(plain, `Helper "texture"`):]
	plain = plain[:strings.Index(plain, `Helper "texture"`)] + `Helper "texture" { ObjectId 2, Parent 0, }` + "\nPivotPoints 3 { {0,0,0},{0,0,0},{0,0,0}, }\n"
	parsed, err := ParseMDLSource([]byte(plain))
	if err != nil || len(parsed.ParticleEmitters) != 0 {
		t.Fatal("无PREM对照源构造失败", err)
	}
	if roots, err := compileGameNodePoseDefinition(parsed, ClassicDefinitionKey{}, ClassicCompileOptions{ClassicTextMDL, ClassicKKWEEditorD3D8}, nil, nil, nil, false); err != nil || roots.needed[1] || roots.needed[2] {
		t.Fatal("无PREM源被加了PREM needed根", err)
	}
	if !d.NodePose.needed[1] || !d.NodePose.needed[2] {
		t.Fatal("PREM发射节点未进入共同needed域")
	}
}

func TestR79PREMCapacitySpawnAndStep(t *testing.T) {
	for _, c := range []struct {
		rate, life float32
		want       uint64
	}{{20, 2, 46}, {21, 1.33333, 32}, {0.5, 1, 0}, {0, 3, 0}, {-5, 1, 0}, {float32(math.NaN()), 1, 0}} {
		if got := PREMCapacity(c.rate, c.life); got != c.want {
			t.Fatal("原1990B0容量式不符", c, got)
		}
	}
	p := PREMParticle{Position: [3]float32{1, 2, 3}, Velocity: [3]float32{4, 5, 6}}
	PREMStep(&p, -8, 0.5)
	if p.Position != [3]float32{3, 4.5, 7} || p.Velocity != [3]float32{4, 5, 10} {
		t.Fatal("原198980重力单轴积分不符", p)
	}
	values := []float32{0.5, 0.5, 0.5}
	calls := 0
	unit := func() (float32, error) { v := values[calls]; calls++; return v, nil }
	sample := PREMSample{World: ClassicMatrix48{1, 0, 0, 0, 1, 0, 0, 0, 1, 10, 20, 30}, LifeSpan: 1, Speed: 100, Gravity: 20, Latitude: 1, Longitude: 2}
	spawned, err := PREMSpawn(sample, 0.25, unit)
	if err != nil || calls != 3 {
		t.Fatal("出生随机词数不符", err, calls)
	}
	// 起始龄0.125、寿命0.875；纬/经角均为0⇒本地初速(0,0,100)，预积分0.125s。
	if spawned.StartAge != 0.125 || spawned.Life != 0.875 || spawned.Position != [3]float32{10, 20, 42.34375} || spawned.Velocity != [3]float32{0, 0, 97.5} {
		t.Fatal("原1985F0出生次序／预积分不符", spawned)
	}
	values, calls = []float32{0.9, 1, 0.5}, 0
	sample = PREMSample{World: ClassicMatrix48{0, 1, 0, -1, 0, 0, 0, 0, 1, 0, 0, 0}, LifeSpan: 1, Speed: 100, Latitude: math.Pi / 2, Longitude: 0}
	rotated, err := PREMSpawn(sample, 4, unit)
	if err != nil || rotated.StartAge != 0 || rotated.Life != 1 {
		t.Fatal("起始龄≥寿命未归0", err, rotated)
	}
	// 纬角π/2（极角）、经角0⇒本地+X；节点基把本地X转到世界+Y。
	if math.Abs(float64(rotated.Velocity[0])) > 1e-3 || math.Abs(float64(rotated.Velocity[1]-100)) > 1e-3 || math.Abs(float64(rotated.Velocity[2])) > 1e-3 {
		t.Fatal("节点基/经纬角未作用于世界初速", rotated.Velocity)
	}
	stop := errors.New("随机来源失败")
	if _, err = PREMSpawn(sample, 1, func() (float32, error) { return 0, stop }); !errors.Is(err, stop) {
		t.Fatal("随机失败被吞", err)
	}
}

func TestR79PREMMalformedIsNotAbsence(t *testing.T) {
	bad := []byte(strings.Replace(r79PREMSource, "GlobalSeqId 0", "GlobalSeqId 9", 1))
	options := ClassicCompileOptions{ClassicTextMDL, ClassicKKWEEditorD3D8}
	if _, err := CompileGameModelNativeKRTX8(bad, options, RibbonCompileBudget{1 << 30, 1 << 30, 1 << 30}); err == nil || errors.Is(err, ErrNoGeometry) {
		t.Fatal("坏PREM被降格为无消费者", err)
	}
}
