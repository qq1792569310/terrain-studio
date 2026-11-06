package render

import (
	"math"
	"reflect"
	"testing"

	"terrainstudiokaijuv3/internal/war3/mdx"
)

// 54B来自事前固定的原语义：常色FF804020、常半径2、cell0，不从产品采样回填。
func r13ConstantStage(scale float32) mdx.PRE2Stage {
	return mdx.PRE2Stage{Words: [21]uint32{9: math.Float32bits(1), 11: math.Float32bits(1), 12: 0xff804020, 18: math.Float32bits(scale), 19: math.Float32bits(scale), 20: math.Float32bits(1)}}
}
func r13RawEmitter() (mdx.PRE2EmitterDefinition, mdx.PRE2EmitterSnapshot) {
	d := mdx.PRE2EmitterDefinition{Rows: 1, Columns: 1, Head: true, Tail: true, TailLength: 2, Stages: [2]mdx.PRE2Stage{r13ConstantStage(2), r13ConstantStage(2)}}
	e := mdx.PRE2EmitterSnapshot{NodeWorld: matrixIdentity48(), RuntimeFlags: 12, Live: []mdx.PRE2LiveParticle{{PoolSlot: 17, Particle: mdx.PRE2Particle{Position: [3]float32{10, 20, 30}, Velocity: [3]float32{3, 4, 5}}}}}
	return d, e
}

func TestR13PRE2QuadNativeReference(t *testing.T) {
	d, e := r13RawEmitter()
	v, i, err := pre2QuadGeometry(d, e, matrixIdentity48())
	if err != nil {
		t.Fatal(err)
	}
	want := [8][3]float32{{8, 22, 30}, {8, 18, 30}, {12, 22, 30}, {12, 18, 30}, {11.6, 18.8, 30}, {8.4, 21.2, 30}, {5.6, 10.8, 20}, {2.4, 13.2, 20}}
	if len(v) != 8 || !reflect.DeepEqual(i, []uint32{0, 1, 2, 3, 2, 1, 4, 5, 6, 7, 6, 5}) {
		t.Fatal("原head+tail数量/WORD索引", len(v), i)
	}
	for at, p := range want {
		for a, n := range p {
			if math.Float32bits(v[at].Position[a]) != math.Float32bits(n) {
				t.Fatalf("原70A240顶点%d/%d got=%08x want=%08x", at, a, math.Float32bits(v[at].Position[a]), math.Float32bits(n))
			}
		}
		if v[at].Normal != ([3]float32{0, 0, 1}) {
			t.Fatal("原VIEW正常量", at, v[at].Normal)
		}
	}
	for at, uv := range [4][2]float32{{0, 0}, {0, 1}, {1, 0}, {1, 1}} {
		if v[at].UV0 != uv || v[at+4].UV0 != uv {
			t.Fatal("原图集四角", at)
		}
	}
	// 相同中心、不同PoolSlot不改变原alive输入；ModelSpace只变换中心/速度，不把head半径乘WORLD。
	e.RuntimeFlags = 4 | 0x200
	e.NodeWorld = mdx.ClassicMatrix48{0: 2, 4: 3, 8: 4, 9: 5, 10: 7, 11: 11}
	v, _, err = pre2QuadGeometry(d, e, matrixIdentity48())
	if err != nil {
		t.Fatal(err)
	}
	for at, p := range [4][3]float32{{23, 69, 131}, {23, 65, 131}, {27, 69, 131}, {27, 65, 131}} {
		if v[at].Position != p {
			t.Fatal("原ModelSpace/非单位WORLD消费", at, v[at].Position, p)
		}
	}
	uv, err := pre2Atlas(7, 2, 3)
	if err != nil || uv != ([4][2]float32{{2.0 / 3, 1.5}, {2.0 / 3, 2}, {1, 1.5}, {1, 2}}) {
		t.Fatal("原非二幂mask/SAR被整除替换", uv, err)
	}
	if _, err = pre2Atlas(0, 0, 1); err == nil {
		t.Fatal("零图集未拒绝")
	}
	// 原WORD在第65536个顶点后回绕，不能借实现安全性静默截粒子。
	e.RuntimeFlags = 4
	e.NodeWorld = matrixIdentity48()
	e.Live = make([]mdx.PRE2LiveParticle, 16385)
	v, i, err = pre2QuadGeometry(d, e, matrixIdentity48())
	if err != nil || len(v) != 65540 || !reflect.DeepEqual(i[len(i)-6:], []uint32{0, 1, 2, 3, 2, 1}) {
		t.Fatal("原WORD回绕未保全", len(v), err)
	}
}

func TestR13PRE2XYQuadAndZeroStageReference(t *testing.T) {
	d, e := r13RawEmitter()
	e.RuntimeFlags = 4 | 0x400
	v, _, err := pre2QuadGeometry(d, e, matrixIdentity48())
	if err != nil {
		t.Fatal(err)
	}
	// x=(f32(.8),f32(-.6),0)，y=(f32(.6),f32(.8),0)；X基先落f32，Y保ST再加。
	want := [4][3]uint32{{0x41199999, 0x41b66666, 0x41f00000}, {0x40e66667, 0x419ccccd, 0x41f00000}, {0x414ccccd, 0x41a33333, 0x41f00000}, {0x41266667, 0x4189999a, 0x41f00000}}
	for at, p := range want {
		for a, n := range p {
			if math.Float32bits(v[at].Position[a]) != n {
				t.Fatalf("XY原落点%d/%d got%08x want%08x", at, a, math.Float32bits(v[at].Position[a]), n)
			}
		}
	}
	e.Live[0].Particle.Velocity = [3]float32{}
	v, _, err = pre2QuadGeometry(d, e, matrixIdentity48())
	if err != nil {
		t.Fatal(err)
	}
	for _, q := range v {
		if q.Position != e.Live[0].Particle.Position {
			t.Fatal("原近零XY门额外归一化/替成billboard")
		}
	}
	// strict age>stageEnd保合法age0在零段；原masked NaN继续进入quad，不能升级整帧错误。
	d.Stages[0].Words[9] = 0x7f800000
	d.Stages[0].Words[11] = 0
	e.RuntimeFlags = 4
	v, i, err := pre2QuadGeometry(d, e, matrixIdentity48())
	if err != nil || len(v) != 4 || len(i) != 6 {
		t.Fatal("合法零段拒绝完整frame", err)
	}
	for _, q := range v {
		if !math.IsNaN(float64(q.Position[0])) || !math.IsNaN(float64(q.Position[1])) || q.Position[2] != 30 {
			t.Fatal("零段原NaN/有限Z被改", q.Position)
		}
	}
}

func TestR13PRE2LocalDepthHeapAndCommonQueue(t *testing.T) {
	live := make([]mdx.PRE2LiveParticle, 5)
	for i, z := range []float32{2, 5, 5, 1, 3} {
		live[i].PoolSlot = uint32(100 - i)
		live[i].Particle.Position[2] = z
	}
	if got := pre2ParticleOrder(live, matrixIdentity48(), true); !reflect.DeepEqual(got, []int{2, 1, 4, 0, 3}) {
		t.Fatal("原1基深度堆相等插入/子节点次序", got)
	}
	if got := pre2ParticleOrder(live, matrixIdentity48(), false); !reflect.DeepEqual(got, []int{0, 1, 2, 3, 4}) {
		t.Fatal("原alive序被PoolSlot排序", got)
	}
	r := &Renderer{view: testView()}
	f := &classicFrame{pre2: &pre2Frame{byModel: make(map[uint64][]*pre2Draw), eligible: map[derivedModelKey]bool{{77, 2}: true}}}
	s := &modelSourceGPU{asset: ModelAsset{Key: AssetKey{3}, SourceKey: LogicalSourceKey{4}}}
	for n := 0; n < 3; n++ {
		d := &pre2Draw{source: s, token: uint32(n + 1), definition: &mdx.PRE2EmitterDefinition{PriorityPlane: -9}, emitter: mdx.PRE2EmitterSnapshot{ModelInstanceID: 77, EmitterInstanceID: uint64(n + 1), Generation: 2, SourceOrdinal: uint32(n), SortCenter: [3]float32{1, 2, 3}}}
		f.pre2.byModel[77] = append(f.pre2.byModel[77], d)
	}
	// 水/mesh/PRE2在同一原10000前缀内竞争，不能每种各截10000后合并。
	f.q24 = make([]modelRecord24, nativeQueueLimit-1)
	for i := range f.q24 {
		f.q24[i].words[0] = 5
	}
	if err := r.appendPRE2Model(f, 77, 2, modelSourceID{AssetKey{3}, LogicalSourceKey{4}}); err != nil {
		t.Fatal(err)
	}
	if len(f.q24) != nativeQueueLimit || f.pre2.stats.Collected != 3 || f.pre2.stats.Accepted != 1 || f.q24[len(f.q24)-1].pre2.emitter.SourceOrdinal != 0 {
		t.Fatal("共同前缀未按源数组接入")
	}
	q := sorted24([]modelRecord24{{words: [6]uint32{5, 0, math.Float32bits(3)}}, {words: [6]uint32{2, 0, math.Float32bits(8)}}, {words: [6]uint32{0, 0xffffffff, math.Float32bits(1)}}})
	if q[0].words[0] != 0 || q[1].words[0] != 2 || q[2].words[0] != 5 {
		t.Fatal("PRE2绕过原有signed priority/far common24B", q)
	}
}
