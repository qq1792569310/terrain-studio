package mdx

import (
	"strings"
	"testing"
)

// 源值与expected在首次执行前固定：事件节点pivot(10,0,0)＋T(30,0,0)、实例T(100,200,0)⇒事件位置(140,200,0)。
const r84EventSource = `Version { FormatVersion 800, }
Sequences 2 { Anim "Stand" { Interval {0,1000}, } Anim "Death" { Interval {2000,3000}, NonLooping, } }
GlobalSequences 1 { Duration 400, }
Helper "root" { ObjectId 0, }
EventObject "SPLTBLD1" { ObjectId 1, Parent 0, Translation 1 { DontInterp, 0:{30,0,0}, } EventTrack 3 { 250, 750, 750, } }
EventObject "SNDXFOOT" { ObjectId 2, Parent 0, EventTrack 1 { 100, } }
EventObject "UBRLUBR1" { ObjectId 3, Parent 0, EventTrack 2 { 0, 2500, } }
EventObject "SPNXCHD1" { ObjectId 4, Parent 0, EventTrack 1 { GlobalSeqId 0, 100, } }
EventObject "MRFX" { ObjectId 5, Parent 0, EventTrack 1 { 10, } }
Attachment "hook" { ObjectId 6, Parent 0, Path "", AttachmentID 0, }
PivotPoints 7 { {0,0,0},{10,0,0},{0,0,0},{0,0,0},{0,0,0},{0,0,0},{0,0,0}, }
`

func TestR84EventNameDispatch(t *testing.T) {
	for _, c := range []struct {
		name string
		kind EventKind
		id   string
	}{{"SPLTBLD1", EventSplat, "BLD1"}, {"FPTXFBL1", EventFootprint, "FBL1"}, {"UBRLDNCS", EventUberSplat, "DNCS"}, {"SPNXDNAM", EventSpawn, "DNAM"}, {"SNDXFOOT", EventSound, "FOOT"}, {"splTBLD1", EventUnsupported, "BLD1"}, {"MRFX", EventUnsupported, ""}, {"SP", EventUnsupported, ""}, {"SPL", EventSplat, ""}} {
		kind, id := ClassifyEventName(c.name)
		if kind != c.kind || id != c.id {
			t.Fatal("原765130前三字节分派／name[4:]资源ID不符", c.name, kind, id)
		}
	}
}

func TestR84EventDefinitionCompilePositionAndRoots(t *testing.T) {
	d, _ := r77CompileAttachments(t, []byte(r84EventSource), ClassicTextMDL)
	if d.Events == nil || d.Events.NodePoseDefinition() != d.NodePose {
		t.Fatal("EVTS未编或未借共同根")
	}
	info := d.Events.Info()
	if info.CompilerABI != EventCompilerABI || info.EventCount != 5 || info.VisualCount != 3 || info.SoundCount != 1 || info.UnsupportedCount != 1 || info.GlobalCount != 1 || info.KeyCount != 8 || info.RetainedBytes == 0 {
		t.Fatal("模型来源、数值或目录不符")
	}
	events := d.Events.Events()
	if events[0].Kind != EventSplat || events[0].ID != "BLD1" || len(events[0].Frames) != 3 || events[3].GlobalSequence != 0 || events[1].Kind != EventSound {
		t.Fatal("源对象分类／原键序不符", events)
	}
	if globalSequence, duration := d.Events.EventGlobalClock(0); globalSequence != -1 || duration != 0 {
		t.Fatal("非全局事件时钟不符", globalSequence, duration)
	}
	if globalSequence, duration := d.Events.EventGlobalClock(3); globalSequence != 0 || duration != 400 {
		t.Fatal("全局事件时钟不符", globalSequence, duration)
	}
	events[0].Frames[0] = 9
	events[0].GlobalSequence = 0
	events[3].GlobalSequence = -1
	globals := d.Events.GlobalSequences()
	globals[0] = 9
	if d.Events.Events()[0].Frames[0] != 250 || d.Events.GlobalSequences()[0] != 400 {
		t.Fatal("getter副本污染不可变定义")
	}
	if globalSequence, duration := d.Events.EventGlobalClock(0); globalSequence != -1 || duration != 0 {
		t.Fatal("事件getter副本污染非全局时钟", globalSequence, duration)
	}
	if globalSequence, duration := d.Events.EventGlobalClock(3); globalSequence != 0 || duration != 400 {
		t.Fatal("事件／全局getter副本污染全局时钟", globalSequence, duration)
	}
	// 只有可视类节点入needed；纯声音／MRF节点不入。
	pose := d.NodePose
	if !pose.needed[1] || !pose.needed[3] || !pose.needed[4] || pose.needed[2] || pose.needed[5] {
		t.Fatal("事件needed域不符", pose.needed)
	}
	sound := strings.NewReplacer(`"SPLTBLD1"`, `"SNDXBLD1"`, `"UBRLUBR1"`, `"SNDXUBR1"`, `"SPNXCHD1"`, `"SNDXCHD1"`).Replace(r84EventSource)
	plain, _ := r77CompileAttachments(t, []byte(sound), ClassicTextMDL)
	if plain.Events == nil || plain.Events.Info().VisualCount != 0 || plain.NodePose.Info().Key == d.NodePose.Info().Key || plain.NodePose.needed[1] {
		t.Fatal("纯声音源不应带事件根，可视源须改共同key")
	}
	result := r79PREMPose(t, d.NodePose, 0, 250, 1)
	at, err := d.Events.Position(result, 0)
	if err != nil || at != [3]float32{140, 200, 0} {
		t.Fatal("事件位置不是节点世界平移列", at, err)
	}
	if _, err = d.Events.Position(result, 1); err == nil {
		t.Fatal("声音源对象不应有可视位置")
	}
}

func TestR84EventCrossingKernel(t *testing.T) {
	d, _ := r77CompileAttachments(t, []byte(r84EventSource), ClassicTextMDL)
	stand := func(from, to int64, inclusive bool) EventWindow {
		return EventWindow{Start: 0, Span: 1000, From: from, To: to, Looping: true, Inclusive: inclusive}
	}
	death := func(from, to int64, inclusive bool) EventWindow {
		return EventWindow{Start: 2000, Span: 1000, From: from, To: to, Inclusive: inclusive}
	}
	for _, c := range []struct {
		name    string
		ordinal uint32
		w       EventWindow
		want    uint32
	}{
		{"首帧锚点含端：0键触发", 2, stand(0, 0, true), 1},
		{"非首帧不含From端", 2, stand(0, 0, false), 0},
		{"(0,300]含250", 0, stand(0, 300, false), 1},
		{"重复键各算一次", 0, stand(600, 800, false), 2},
		{"跨循环接缝取下圈0键", 2, stand(600, 1100, false), 1},
		{"跨满一圈每键至多一次", 0, stand(100, 5000, false), 3},
		{"暂停空窗口", 0, stand(300, 300, false), 0},
		{"seek锚点含端不补发前键", 0, stand(700, 800, true), 2},
		{"NonLooping钳End后不再触发", 2, death(1000, 1000, false), 0},
		{"NonLooping区间(400,600]含2500", 2, death(400, 600, false), 1},
		{"Stand窗口不看Death段键", 2, stand(400, 600, false), 0},
		{"倒窗口不触发", 0, stand(800, 300, false), 0},
	} {
		if got := d.Events.Crossed(c.ordinal, c.w); got != c.want {
			t.Fatal(c.name, got, c.want)
		}
	}
	// GLBS域：Duration400，键100；展开窗口跨接缝取下圈键。
	global := EventWindow{Span: 400, From: 350, To: 520, Looping: true}
	if d.Events.Crossed(3, global) != 1 || d.Events.Crossed(3, EventWindow{Span: 400, From: 150, To: 450, Looping: true}) != 0 {
		t.Fatal("GLBS展开窗口越键不符")
	}
}
