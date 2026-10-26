package render

import (
	"math"
	"strings"
	"testing"

	"terrainstudiokaijuv3/internal/war3/mdx"
)

func TestR16RibbonWorldStripWORDAndConstantColor(t *testing.T) {
	s, rt := r16Fixture(t, false, false)
	s.Objects[0].Appearance.Opacity = 0
	s.Objects[0].Appearance.DefinitionRGB = [3]byte{}
	r, _ := r13Open(t, s)
	in := rt.Input(t, r)
	if e := r.PrepareModelFrame(in); e != nil {
		t.Fatal(e)
	}
	d := r.modelFrame.ribbon.models[derivedModelKey{101, 1}].draws[0]
	// 原3次tick：reset，500ms两点，再500ms两点；全cap10/20槽，WORD0..9。
	if len(d.vertices) != 20 || len(d.indices) != 10 || d.emitter.PackedARGB != 0x80ff8040 {
		t.Fatal("原全slot/颜色/片段", len(d.vertices), d.indices, d.emitter)
	}
	wantX := []float32{-64, -64, -32, -32, 0, 0, 32, 32, 32, 32}
	for i := 0; i < 10; i++ {
		if d.indices[i] != uint32(i) || d.vertices[i].Position[0] != wantX[i] || d.vertices[i].Position[1] != 0 || d.vertices[i].Position[2] != []float32{-12, 12}[i%2] || d.vertices[i].Normal[2] != 1 {
			t.Fatal("原slot/一次换轴/默认normal", i, d.vertices[i])
		}
	}
	for i := 10; i < 20; i++ {
		for _, v := range d.vertices[i].Position {
			if math.Float32bits(v) != 0 {
				t.Fatal("原未出生槽未保真初始化+0", i)
			}
		}
	}
	if d.vertices[0].UV0[1] != .125 || d.vertices[2].UV0[1] != math.Float32frombits(0x3daaaaab) || d.vertices[1].UV0[0] != .5 {
		t.Fatal("原非方形atlas/age V", d.vertices[0].UV0, d.vertices[2].UV0)
	}
	t.Run("高cap原low16地址alias", func(t *testing.T) {
		body := strings.Replace(r16Source(false, false, 1), "LifeSpan 2,", "LifeSpan 10000,", 1)
		a := R16TestAsset(t, []byte(body), mdx.ClassicTextMDL, 161, false, false)
		large := R16TestNewRuntime(t, s.DocID, []ModelAsset{a}, []uint64{201})
		w := identity()
		large.Publish(t, 201, w, classicFixtureCamera(), 1, 0, 10000001)
		w[12] = 64
		large.Publish(t, 201, w, classicFixtureCamera(), 1, 500, 18192001)
		state := large.States[201]
		stamp := large.Publications[201].Info().RibbonFrameStamp
		q, e := mdx.QuoteRibbonSnapshot(mdx.RibbonSnapshotInput{Stamp: stamp}, []*mdx.RibbonModelState{state})
		if e != nil {
			t.Fatal(e)
		}
		snap, e := mdx.SnapshotRibbon(mdx.RibbonSnapshotInput{Stamp: stamp}, []*mdx.RibbonModelState{state}, q, r16Budget())
		if e != nil {
			t.Fatal(e)
		}
		em, e := snap.Emitter(0)
		if e != nil {
			t.Fatal(e)
		}
		v, indices, e := ribbonGeometry(snap, 0, em)
		if e != nil {
			t.Fatal(e)
		}
		if em.Capacity != 40002 || len(v) != 80004 || len(indices) != 65538 || indices[len(indices)-2] != 0 || indices[len(indices)-1] != 1 {
			t.Fatal("高cap被拒或WORD恢复未截断索引", em, len(v), len(indices))
		}
		original, e := snap.Vertex(0, 0)
		if e != nil || v[0].Position[0] != original.Position[0] || v[0].Position[2] != original.Position[1] {
			t.Fatal("零扩值指向另一个压紧槽", e)
		}
	})
}

func TestR16RibbonCommonQueueAcceptanceAndSourceOrdinals(t *testing.T) {
	// 直接队列输入保留每个源ordinal。四种不draw状态都不能让late记录挤进前缀。
	s, rt := r16Fixture(t, false, false)
	r, _ := r13Open(t, s)
	if e := r.PrepareModelFrame(rt.Input(t, r)); e != nil {
		t.Fatal(e)
	}
	// 生产每次Prepare创建新候选，直接队列台架也不能继承已完成strip的统计。
	original := r.modelFrame
	key := derivedModelKey{101, 1}
	prepared := original.ribbon.models[key]
	m := &ribbonModelFrame{value: prepared.value, source: prepared.source}
	p := &ribbonFrame{info: original.ribbon.info, models: map[derivedModelKey]*ribbonModelFrame{key: m}, order: []derivedModelKey{key}, eligible: map[derivedModelKey]bool{key: true}, stats: RibbonFrameStats{Models: 1, Emitters: 10001}}
	f := &classicFrame{uniform: append([]byte(nil), original.uniform...), ribbon: p}
	for i := 0; i < 10001; i++ {
		e := mdx.RibbonEmitterSnapshot{ModelInstanceID: 101, Generation: 1, SourceOrdinal: uint32(i), PackedARGB: 0, RuntimeFlags: 0, Head: 0, Tail: 0}
		m.draws = append(m.draws, &ribbonDraw{emitter: e, source: m.source, token: uint32(i + 1)})
	}
	if e := r.appendRibbonModel(f, derivedModelKey{101, 1}, sourceID(s.Objects[0])); e != nil {
		t.Fatal(e)
	}
	if len(f.q24) != 10000 || f.stats.Queue24Collected != 10001 || p.stats.Accepted != 10000 {
		t.Fatal("空/隐藏/alpha0/0层提前过滤", len(f.q24), p.stats)
	}
	for i, q := range f.q24 {
		if q.words[0] != 3 || q.words[1] != 0 || q.ribbon.emitter.SourceOrdinal != uint32(i) {
			t.Fatal("源ordinal/priority/共同前缀", i, q.words)
		}
	}
	// late GEOS/PRE2和Ribbon用同一个限额，不能sort后补入可见项。
	late := modelRecord24{words: [6]uint32{2, 0, 0, 0, 0, 0}}
	if len(f.q24) < nativeQueueLimit {
		f.q24 = append(f.q24, late)
	}
	if e := r.finishRibbonFrame(f, r.scene.modelTokens); e != nil {
		t.Fatal(e)
	}
	if p.stats.Truncated != 1 || p.stats.NonEmptyStrips != 0 || p.stats.LayerRuns != 0 || p.stats.Vertices != 0 || p.stats.WordIndices != 0 {
		t.Fatal("accepted与draw混淆", p.stats)
	}
	if r.modelFrame != original || original.ribbon.stats.NonEmptyStrips != 1 || original.ribbon.stats.LayerRuns != 2 {
		t.Fatal("直接队列候选改写已完成全层frame")
	}
	q := sorted24(f.q24)
	if len(q) != 10000 {
		t.Fatal("sort改变接受前缀")
	}
	for _, x := range q {
		if x.words[0] != 3 {
			t.Fatal("late FX挤入")
		}
	}
	if compare24(modelRecord24{words: [6]uint32{3, 0, math.Float32bits(2)}}, modelRecord24{words: [6]uint32{2, 0, math.Float32bits(2)}}) != -1 {
		t.Fatal("原CRT平手被稳定化")
	}
}
