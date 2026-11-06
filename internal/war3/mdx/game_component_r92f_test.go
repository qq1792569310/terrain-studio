package mdx

import (
	"errors"
	"reflect"
	"testing"
	"unsafe"
)

const r92fProviderHeader = `Version { FormatVersion 800, }
Sequences 2 { Anim "Idle" { Interval {0,100}, } Anim "Stand" { Interval {200,1200}, } }
GlobalSequences 1 { Duration 400, }
`

// 两源没有GEOS、材质、纹理或其它效果替身；位置与时钟expected均按下列源值事前固定。
const r92fEventProviderSource = r92fProviderHeader + `Helper "ancestor" { ObjectId 0, Translation 1 { DontInterp, 200:{10,0,0}, } }
EventObject "SPLTR92A" { ObjectId 1, Parent 0, Translation 1 { DontInterp, 200:{30,0,0}, } EventTrack 3 { 450, 950, 950, } }
EventObject "FPTXR92B" { ObjectId 2, Parent 0, EventTrack 1 { 200, } }
EventObject "UBRXR92C" { ObjectId 3, Parent 0, EventTrack 2 { 200, 1150, } }
EventObject "SPNXR92D" { ObjectId 4, Parent 0, EventTrack 1 { GlobalSeqId 0, 100, } }
PivotPoints 5 { {0,0,0}, {10,0,0}, {0,0,0}, {0,0,0}, {0,0,0}, }
`

const r92fLightProviderNodes = `Helper "ancestor" { ObjectId 0, Translation 1 { DontInterp, 200:{10,0,0}, } }
Light "torch" { ObjectId 1, Parent 0, Omnidirectional,
 Translation 1 { DontInterp, 200:{30,0,0}, }
 static AttenuationStart 80, static AttenuationEnd 200,
 static Color {1,1,1}, Intensity 2 { Linear, 200:2, 1200:6, },
 static AmbColor {0,0,0}, static AmbIntensity 0,
 Visibility 2 { DontInterp, GlobalSeqId 0, 0:0, 200:1, }
}
`

const r92fLightProviderSource = r92fProviderHeader + r92fLightProviderNodes + `PivotPoints 2 { {0,0,0}, {10,0,90}, }
`

func r92fProviderPose(t testing.TB, definition *NodePoseDefinition, time ClassicTime) *NodePoseResult {
	t.Helper()
	state, err := definition.NewState()
	if err != nil {
		t.Fatal("合法提供者未能创建节点状态", err)
	}
	in := r46Input(time.FrameMS, false, 1)
	in.Time = time
	in.InstanceWorld = [16]float32{0: 1, 5: 1, 10: 1, 15: 1, 12: 100, 13: 200}
	_, pose, err := definition.Prepare(state, in)
	if err != nil {
		t.Fatal("合法提供者共同pose未到目标断言", err)
	}
	return pose
}

func TestR92fPureVisualEventProvider(t *testing.T) {
	for _, format := range []struct {
		name string
		kind ClassicFormat
	}{{"mdl", ClassicTextMDL}, {"mdx", ClassicBinaryMDX}} {
		t.Run(format.name, func(t *testing.T) {
			source := []byte(r92fEventProviderSource)
			if format.kind == ClassicBinaryMDX {
				source = r30VersionBinary(t, source)
			}
			d, q := r77CompileAttachments(t, source, format.kind)
			if d.Classic != nil || d.PRE2 != nil || d.Ribbon != nil || d.Attachments != nil || d.PREM != nil || d.Lights != nil || d.Events == nil || d.NodePose == nil || d.Events.NodePoseDefinition() != d.NodePose {
				t.Fatal("纯可视EVTS丢根或伪造其它消费者")
			}
			info := d.Events.Info()
			if info.CompilerABI != EventCompilerABI || info.EventCount != 4 || info.VisualCount != 4 || info.SoundCount != 0 || info.UnsupportedCount != 0 || info.GlobalCount != 1 || info.KeyCount != 7 || info.DefaultSequence != 1 || info.RetainedBytes == 0 || info.RetainedBytes > q.RetainedUpper {
				t.Fatal("纯可视EVTS元数据或报价不符", info, q)
			}
			sequences := d.Events.Sequences()
			if len(sequences) != 2 || sequences[1].Name != "Stand" || sequences[1].Start != 200 || !sequences[1].Compiled || d.NodePose.Info().SampleNodeCount != 5 {
				t.Fatal("纯可视EVTS默认序列或祖先未入共同根", sequences, d.NodePose.Info())
			}
			sequences[1].Name = "changed"
			if d.Events.Sequences()[1].Name != "Stand" {
				t.Fatal("事件序列getter污染定义")
			}
			events := d.Events.Events()
			for ordinal, kind := range []EventKind{EventSplat, EventFootprint, EventUberSplat, EventSpawn} {
				if events[ordinal].Kind != kind || !d.NodePose.needed[ordinal+1] {
					t.Fatal("可视事件分类或真实节点根不符", ordinal, events)
				}
			}
			events[0].Frames[0] = 0
			globals := d.Events.GlobalSequences()
			if len(globals) != 1 || globals[0] != 400 {
				t.Fatal("事件全局序列目录不符", globals)
			}
			globals[0] = 1
			if d.Events.Events()[0].Frames[0] != 450 || d.Events.GlobalSequences()[0] != 400 {
				t.Fatal("事件键或全局序列getter污染定义")
			}
			pose := r92fProviderPose(t, d.NodePose, ClassicTime{Sequence: 1, FrameMS: 700, GlobalElapsedMS: 500})
			position, err := d.Events.Position(pose, 0)
			// WorldT100＋祖先T10＋事件T30＋pivot10＝150，轴保持War3 XYZ。
			if err != nil || position != [3]float32{150, 200, 0} {
				t.Fatal("纯可视EVTS未消费真实祖先／pivot世界位置", position, err)
			}
			if frame, err := pose.GlobalFrame(0); err != nil || frame != 100 {
				t.Fatal("纯可视EVTS共同pose未按GLBS400取帧", frame, err)
			}
			if d.Events.Crossed(0, EventWindow{Start: 200, Span: 1000, From: 600, To: 800, Looping: true}) != 2 || d.Events.Crossed(3, EventWindow{Span: 400, From: 350, To: 520, Looping: true}) != 1 {
				t.Fatal("纯可视EVTS局部重复键或全局越键不符")
			}
		})
	}
	t.Run("without_sequences", func(t *testing.T) {
		source := []byte(`Version { FormatVersion 800, } EventObject "SPLTR92A" { ObjectId 0, EventTrack 1 { 0, } } PivotPoints 1 { {0,0,0}, }`)
		d, _ := r77CompileAttachments(t, source, ClassicTextMDL)
		if d.Events.Info().DefaultSequence != -1 || len(d.Events.Sequences()) != 0 {
			t.Fatal("无SEQS事件被伪造默认序列", d.Events.Info())
		}
		pose := r92fProviderPose(t, d.NodePose, ClassicTime{Sequence: -1})
		position, err := d.Events.Position(pose, 0)
		if err != nil || position != [3]float32{100, 200, 0} || d.Events.Crossed(0, EventWindow{Inclusive: true}) != 1 {
			t.Fatal("无SEQS纯事件未能采静态pose或首键", position, err)
		}
	})
	t.Run("nonvisual_rejected", func(t *testing.T) {
		for _, source := range []string{
			`Version { FormatVersion 800, } EventObject "SNDXR92A" { ObjectId 0, EventTrack 1 { 0, } } PivotPoints 1 { {0,0,0}, }`,
			`Version { FormatVersion 800, } EventObject "MRFX" { ObjectId 0, EventTrack 1 { 0, } } PivotPoints 1 { {0,0,0}, }`,
			`Version { FormatVersion 800, } Helper "empty" { ObjectId 0, } PivotPoints 1 { {0,0,0}, }`,
		} {
			options := ClassicCompileOptions{Format: ClassicTextMDL, Target: ClassicKKWEEditorD3D8}
			q, err := QuoteGameNativeKRTX8Compile([]byte(source), options, 1<<30)
			if err != nil {
				t.Fatal("合法非可视负控预扫未到目标断言", err)
			}
			_, err = CompileGameModelNativeKRTX8([]byte(source), options, RibbonCompileBudget{MaxWorkspaceBytes: q.WorkspacePeakUpper, MaxRetainedBytes: q.RetainedUpper, MaxWorkSteps: q.WorkStepsUpper})
			if !errors.Is(err, ErrNoGeometry) {
				t.Fatal("无可视贡献源不应获得Game消费者资格", err)
			}
		}
	})
}

func TestR92fPureLocalLightProvider(t *testing.T) {
	var empty *LocalLightDefinition
	if empty.Sequences() != nil {
		t.Fatal("空局部灯定义序列getter不为nil")
	}
	for _, format := range []struct {
		name string
		kind ClassicFormat
	}{{"mdl", ClassicTextMDL}, {"mdx", ClassicBinaryMDX}} {
		t.Run(format.name, func(t *testing.T) {
			source := []byte(r92fLightProviderSource)
			if format.kind == ClassicBinaryMDX {
				source = r30VersionBinary(t, source)
			}
			d, q := r77CompileAttachments(t, source, format.kind)
			if d.Classic != nil || d.PRE2 != nil || d.Ribbon != nil || d.Attachments != nil || d.PREM != nil || d.Events != nil || d.Lights == nil || d.NodePose == nil || d.Lights.NodePoseDefinition() != d.NodePose {
				t.Fatal("纯LIGHT丢根或伪造其它消费者")
			}
			info := d.Lights.Info()
			// ac67b8d按LITE源类型修正点光门时LocalLightCompilerABI升为3；随常量比对。
			if info.CompilerABI != LocalLightCompilerABI || info.LightCount != 1 || info.DefaultSequence != 1 || d.NodePose.Info().SampleNodeCount != 2 {
				t.Fatal("纯LIGHT元数据或祖先共同根不符", info, d.NodePose.Info())
			}
			sequences := d.Lights.Sequences()
			if len(sequences) != 2 || sequences[1].Name != "Stand" || sequences[1].Start != 200 || !sequences[1].Compiled {
				t.Fatal("纯LIGHT序列目录或默认选择不符", sequences)
			}
			sequences[1].Start = 0
			if d.Lights.Sequences()[1].Start != 200 {
				t.Fatal("局部灯序列getter污染定义")
			}
			fullRetained := uint64(sourceAssetRetainedBytes(reflect.ValueOf(d.Lights), make(map[sourceAssetVisit]bool)))
			if info.RetainedBytes != fullRetained || info.RetainedBytes > q.RetainedUpper || info.RetainedBytes <= d.NodePose.Info().RetainedBytes {
				t.Fatal("纯LIGHT未计完整真实共同根或超报价", info.RetainedBytes, fullRetained, q.RetainedUpper)
			}
			pose := r92fProviderPose(t, d.NodePose, ClassicTime{Sequence: 1, FrameMS: 700, GlobalElapsedMS: 250})
			samples, err := d.Lights.Sample(pose)
			// Stand中点KLAI为4；WorldT100＋祖先T10＋灯T30＋pivot(10,0,90)＝(150,200,90)。
			if err != nil || len(samples) != 1 || samples[0].Ordinal != 0 || !samples[0].Point || samples[0].Vector != [3]float32{150, 200, 90} || samples[0].Intensity != 4 || samples[0].Diffuse != [3]float32{4, 4, 4} || samples[0].Ambient != [3]float32{} {
				t.Fatal("纯LIGHT未消费真实局部时钟／祖先／pivot", samples, err)
			}
			bytes, work, err := d.Lights.SampleQuote()
			if err != nil || bytes < uint64(unsafe.Sizeof(LocalLightSample{})) || work == 0 {
				t.Fatal("纯LIGHT采样报价不覆盖结果", bytes, work, err)
			}
			hidden := r92fProviderPose(t, d.NodePose, ClassicTime{Sequence: 1, FrameMS: 700, GlobalElapsedMS: 450})
			if samples, err := d.Lights.Sample(hidden); err != nil || len(samples) != 0 {
				t.Fatal("纯LIGHT未按独立GLBS可见性隐藏", samples, err)
			}
		})
	}
	t.Run("without_sequences", func(t *testing.T) {
		source := []byte(`Version { FormatVersion 800, } Light "static" { ObjectId 0, Omnidirectional, static Color {1,1,1}, static Intensity 3, static AmbColor {0,0,0}, static AmbIntensity 0, } PivotPoints 1 { {0,0,90}, }`)
		d, _ := r77CompileAttachments(t, source, ClassicTextMDL)
		if d.Lights.Info().DefaultSequence != -1 || len(d.Lights.Sequences()) != 0 {
			t.Fatal("无SEQS局部灯被伪造默认序列", d.Lights.Info())
		}
		pose := r92fProviderPose(t, d.NodePose, ClassicTime{Sequence: -1})
		samples, err := d.Lights.Sample(pose)
		if err != nil || len(samples) != 1 || samples[0].Vector != [3]float32{100, 200, 90} || samples[0].Intensity != 3 {
			t.Fatal("无SEQS纯LIGHT未能采静态值", samples, err)
		}
	})
	t.Run("event_owns_shared_root", func(t *testing.T) {
		source := []byte(r92fProviderHeader + r92fLightProviderNodes + `EventObject "SPLTR92A" { ObjectId 2, Parent 0, EventTrack 1 { 450, } } PivotPoints 3 { {0,0,0}, {10,0,90}, {0,0,0}, }`)
		d, q := r77CompileAttachments(t, source, ClassicTextMDL)
		if d.Lights == nil || d.Events == nil || d.Lights.NodePoseDefinition() != d.NodePose || d.Events.NodePoseDefinition() != d.NodePose {
			t.Fatal("LIGHT与EVTS并存未借唯一共同根")
		}
		seen := make(map[sourceAssetVisit]bool)
		eventRetained := uint64(sourceAssetRetainedBytes(reflect.ValueOf(d.Events), seen))
		lightRetained := uint64(sourceAssetRetainedBytes(reflect.ValueOf(d.Lights), seen))
		if d.Events.Info().RetainedBytes != eventRetained || d.Lights.Info().RetainedBytes != lightRetained || eventRetained+lightRetained > q.RetainedUpper {
			t.Fatal("EVTS未承担共同根或LIGHT重复补根", d.Events.Info().RetainedBytes, eventRetained, d.Lights.Info().RetainedBytes, lightRetained)
		}
	})
}
