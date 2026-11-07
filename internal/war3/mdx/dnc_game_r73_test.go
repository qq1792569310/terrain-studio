package mdx

import (
	"crypto/sha256"
	"testing"
)

const r73DNCSource = `Version { FormatVersion 800, }
Sequences 2 {
 Anim "Birth" { Interval {0,50}, }
 Anim "Stand" { Interval {100,60100}, }
}
GlobalSequences 1 { Duration 2000, }
Helper "ancestor" { ObjectId 0,
 Translation 2 { DontInterp, 100:{1,0,0}, 1100:{1,0,0}, }
}
Light "native-light" { ObjectId 1, Parent 0, Directional,
 Translation 2 { DontInterp, 100:{2,0,-3}, 1100:{-1,0,0}, }
 Color 2 { DontInterp, 100:{0,0,1}, 1100:{0,1,0}, }
 static Intensity 1, static AmbIntensity 0,
 Visibility 2 { DontInterp, GlobalSeqId 0, 0:0, 1000:1, }
}
PivotPoints 2 { {0,0,0}, {0,0,0}, }
`

func TestR73DNCGame(t *testing.T) {
	data := []byte(r73DNCSource)
	model, err := ParseMDLSource(data)
	if err != nil {
		t.Fatal(err)
	}
	options := ClassicCompileOptions{Format: ClassicTextMDL, Target: ClassicKKWEEditorD3D8}
	source := ClassicDefinitionKey(sha256.Sum256(data))
	d, err := CompileDNCGame(model, source, options, DNCCompileConfig{ScaledAnimTime: 2, DayHours: 24})
	if err != nil {
		t.Fatal(err)
	}
	if d.Info().DefaultSequence != 1 || d.Info().LightCount != 1 || d.Info().NodeDomain != ClassicNodeGameArithmetic || d.nodes.Info().SampleNodeCount != 2 {
		t.Fatal("真实LITE与祖先／源Stand索引未编入定义", d.Info(), d.nodes.Info())
	}
	// 同真实源的普通根编译是既有私有入口；只核cache隔离，不伪造GEOS/PRE2。
	ordinary, err := compileNodePoseDefinition(model, source, options, d.sequences, d.globals, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	if ordinary.Info().Key == d.nodes.Info().Key || ordinary.Info().SampleNodeCount != 0 {
		t.Fatal("DNC根命中了旧普通定义")
	}
	structural, err := QuoteRibbonCompile(data, options, 1<<26)
	if err != nil {
		t.Fatal(err)
	}
	_, err = QuoteDNCGameCompile(structural, 1<<26)
	if err != nil {
		t.Fatal(err)
	}

	state, err := d.NewState()
	if err != nil {
		t.Fatal(err)
	}
	in := DNCPrepareInput{Stamp: RibbonFrameStamp{DocID: "r73-dnc", Revision: 7, SimulationRevision: 2}, EnvironmentRevision: 9, Hour: 12}
	state, noonCold, err := d.Prepare(state, in)
	if err != nil {
		t.Fatal(err)
	}
	if noonCold.Info().Time.Sequence != 1 || noonCold.Info().Time.FrameMS != 1100 || len(noonCold.Lighting().Directional) != 0 {
		t.Fatal("非零Start或独立冷global错误", noonCold.Info(), noonCold.Lighting())
	}
	in.Hour, in.GlobalElapsedMS = 0, 1500
	next, midnight, err := d.Prepare(state, in)
	if err != nil {
		t.Fatal(err)
	}
	// 第十二批仅普通hint银行延迟分离，DNC的LIGHT银行仍由外层候选独占。
	if next.nodes == state.nodes || &next.nodes.type0[0] == &state.nodes.type0[0] || next.nodes.type0[0].left[0] != 0 || state.nodes.type0[0].left[0] != 1 || &next.lightNodes[0] == &state.lightNodes[0] || next.lightNodes[0].left[0] != 0 || state.lightNodes[0].left[0] != 1 {
		t.Fatal("DNC节点或LIGHT候选未隔离旧根")
	}
	r := midnight.Record(0)
	// R89b：方向只取节点线性部分，本夹具只有平移轨，故两时刻方向都为(0,0,-1)。
	if !r.Enabled || r.Positioned || r.SourceType != 1 || r.Vector != ([3]float32{0, 0, -1}) || r.DiffuseRGB != ([3]byte{255, 0, 0}) || r.Diffuse != ([3]float32{1, 0, 0}) {
		t.Fatal("原Game节点／方向／动画BGR发布错误", r)
	}
	if midnight.Info().Time.FrameMS != 100 || midnight.Info().Time.GlobalElapsedMS != 1500 || midnight.Info().Stamp.SampleSerial != 0 {
		t.Fatal("构造身份／独立global未保留", midnight.Info())
	}
	if len(noonCold.Lighting().Directional) != 0 {
		t.Fatal("新候选覆盖了旧snapshot")
	}
	clone := next.Clone()
	if clone.nodes == next.nodes || &clone.nodes.type0[0] == &next.nodes.type0[0] || clone.nodes.type0[0] != next.nodes.type0[0] || &clone.lightNodes[0] == &next.lightNodes[0] || clone.lightNodes[0] != next.lightNodes[0] {
		t.Fatal("DNC显式Clone未深克隆节点和LIGHT银行")
	}
	in.Hour = 12
	warm, noon, err := d.Prepare(clone, in)
	if err != nil {
		t.Fatal(err)
	}
	if warm.nodes.type0[0].left[0] != 1 || warm.lightNodes[0].left[0] != 1 || clone.nodes.type0[0].left[0] != 0 || clone.lightNodes[0].left[0] != 0 || next.nodes.type0[0].left[0] != 0 || next.lightNodes[0].left[0] != 0 {
		t.Fatal("DNC暖seek修改了Clone来源或旧银行")
	}
	if noon.Record(0).Vector != ([3]float32{0, 0, -1}) || noon.Record(0).DiffuseRGB != ([3]byte{0, 255, 0}) {
		t.Fatal("暖hint seek或祖先抵消错误", noon.Record(0))
	}
	copyLight := noon.Lighting()
	copyLight.Directional[0].Direction[0] = 99
	if noon.Lighting().Directional[0].Direction[0] != 0 {
		t.Fatal("Lighting泄露可写snapshot正文")
	}
	bad := in
	bad.Stamp.DocID = "other"
	if _, _, err = d.Prepare(warm, bad); err == nil {
		t.Fatal("跨Doc候选被接纳")
	}
	if noon.Record(0).Vector != ([3]float32{0, 0, -1}) {
		t.Fatal("失败候选覆盖了旧snapshot")
	}
	stamp := in.Stamp
	stamp.SampleSerial = 4
	stamp.PosePublishSerial = 5
	stamp.CameraRevision = 6
	reframed := noon.Reframe(stamp)
	if reframed == nil || reframed.Info().Stamp != stamp || reframed.Info().Time != noon.Info().Time || reframed.body != noon.body {
		t.Fatal("Reframe重新采样或未保不可变body")
	}
}
