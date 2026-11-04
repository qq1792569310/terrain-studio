package render

import (
	"bytes"
	"errors"
	"math"
	"reflect"
	"testing"
	"unsafe"

	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

func TestR107PRE2FrameStorageReuse(t *testing.T) {
	t.Run("整帧固定段和独立原窗字面", func(t *testing.T) {
		var s pre2GeometryStorage
		if err := s.reserve(24, 36, 2, 6, 0, 0); err != nil {
			t.Fatal(err)
		}
		d, e := r13RawEmitter()
		first, indices, err := pre2QuadGeometryInto(d, e, matrixIdentity48(), s.vertices[:0:8], s.indices[:0:12], s.order, s.depth)
		if err != nil {
			t.Fatal(err)
		}
		want := [8][3]float32{{8, 22, 30}, {8, 18, 30}, {12, 22, 30}, {12, 18, 30}, {11.6, 18.8, 30}, {8.4, 21.2, 30}, {5.6, 10.8, 20}, {2.4, 13.2, 20}}
		if len(first) != 8 || cap(first) != 8 || cap(indices) != 12 || &first[0] != &s.vertices[0] || !reflect.DeepEqual(indices, []uint32{0, 1, 2, 3, 2, 1, 4, 5, 6, 7, 6, 5}) {
			t.Fatal("第一draw没有固定段／原局部WORD", len(first), indices)
		}
		for i, p := range want {
			if first[i].Position != p || first[i].Normal != ([3]float32{0, 0, 1}) {
				t.Fatal("原head/tail几何字面改变", i, first[i])
			}
		}
		old := append([]rendering.Vertex(nil), first...)
		e.Live = append(e.Live, e.Live[0])
		e.Live[1].Particle.Position[0] += 100
		second, local, err := pre2QuadGeometryInto(d, e, matrixIdentity48(), s.vertices[8:8:24], s.indices[12:12:36], s.order, s.depth)
		if err != nil || len(second) != 16 || cap(second) != 16 || len(local) != 24 || cap(local) != 24 || &second[0] != &s.vertices[8] || !reflect.DeepEqual(old, first) || !reflect.DeepEqual(local[:6], []uint32{0, 1, 2, 3, 2, 1}) || !reflect.DeepEqual(local[18:], []uint32{12, 13, 14, 15, 14, 13}) {
			t.Fatal("后段串写前段或误用整帧WORD基址", err, local)
		}
		live := make([]mdx.PRE2LiveParticle, 5)
		for i, z := range []float32{2, 5, 5, 1, 3} {
			live[i].Particle.Position[2] = z
		}
		order := make([]int, 5)
		if got := pre2ParticleOrderInto(live, matrixIdentity48(), true, order, s.depth); !reflect.DeepEqual(got, []int{2, 1, 4, 0, 3}) {
			t.Fatal("复用堆改变相等深度原序", got)
		}
		if got := pre2ParticleOrderInto(live, matrixIdentity48(), false, order, s.depth); !reflect.DeepEqual(got, []int{0, 1, 2, 3, 4}) {
			t.Fatal("无排序时没有覆盖旧order", got)
		}
	})

	t.Run("缩规模计cap和全增长峰值", func(t *testing.T) {
		var s pre2GeometryStorage
		if err := s.reserve(8, 12, 1, 0, 0, 0); err != nil {
			t.Fatal(err)
		}
		v, i := &s.vertices[0], &s.indices[0]
		want := uint64(8)*uint64(unsafe.Sizeof(rendering.Vertex{})) + 12*4 + uint64(unsafe.Sizeof(int(0)))
		if err := s.reserve(4, 6, 1, 0, 0, 0); err != nil || s.bytes() != want || &s.vertices[0] != v || &s.indices[0] != i {
			t.Fatal("缩len冒释放或未复用实际cap", err, s.bytes(), want)
		}
		growth := uint64(16)*uint64(unsafe.Sizeof(rendering.Vertex{})) + 24*4 + 2*uint64(unsafe.Sizeof(int(0))) + 3*uint64(unsafe.Sizeof(pre2Depth{}))
		// 沿R86f／R104虚拟held：只付差额恰过，旧cap＋完整新数组同时在场必须拒。
		if err := s.reserve(16, 24, 2, 3, math.MaxUint64-growth, 0); !errors.Is(err, ErrUnsupported) || &s.vertices[0] != v || &s.indices[0] != i || s.bytes() != want {
			t.Fatal("完整增长峰值漏记旧cap或拒绝后改了正文", err)
		}
		if err := s.reserve(16, 24, 2, 3, 0, 0); err != nil || s.bytes() != growth {
			t.Fatal("正常增长未按真实新cap记账", err, s.bytes(), growth)
		}
		s.reset()
		if len(s.vertices) != 0 || len(s.indices) != 0 || s.bytes() != growth {
			t.Fatal("归还缩len改变了实际容量账")
		}
	})

	t.Run("真实Prepare轮换下游失败旧capture和View", func(t *testing.T) {
		s, rt := r13Fixture(t, true)
		r, resources := r13Open(t, s)
		r13Prepare(t, r, rt)
		a := r.modelFrame.pre2.storage
		if a == nil || len(a.vertices) == 0 || r.pre2Spare != nil {
			t.Fatal("首帧未独占实际arena")
		}
		baseV, baseI := &a.vertices[0], &a.indices[0]
		firstDraw := r.modelFrame.pre2.draws[0]
		first := r13Freeze(t, r)
		defer first.Lease.Release()
		ref := first.Lease.(*modelPageLease).page.pre2Geometry[firstDraw.hash].ref
		body := resources.geometry[ref]
		oldBody := fakeGeometry{append([]rendering.Vertex(nil), body.vertices...), append([]uint32(nil), body.indices...)}
		oldPush := append([]byte(nil), first.Passes[0].Push...)
		world := identity()
		world[12] = 64
		rt.Publish(t, 101, world, 0, 0)
		r13Prepare(t, r, rt)
		b := r.modelFrame.pre2.storage
		if b == nil || b == a || r.pre2Spare != a || firstDraw.vertices != nil || firstDraw.indices != nil {
			t.Fatal("成功发布前后所有权未分离")
		}
		world[12] = 128
		rt.Publish(t, 101, world, 0, 0)
		r13Prepare(t, r, rt)
		if r.modelFrame.pre2.storage != a || r.pre2Spare != b || &a.vertices[0] != baseV || &a.indices[0] != baseI {
			t.Fatal("三次同规模没有A/B/A复用")
		}
		current := r.modelFrame
		liveBytes := uint64(0)
		for _, d := range current.pre2.draws {
			liveBytes += uint64(len(d.emitter.Live)) * uint64(unsafe.Sizeof(mdx.PRE2LiveParticle{}))
		}
		if current.pre2.stats.OwnedBytes != current.pre2.directory+liveBytes+a.bytes() {
			t.Fatal("当前OwnedBytes未按实际arena cap记或重复计排序", current.pre2.stats.OwnedBytes)
		}
		held := current.pre2.stats.OwnedBytes - current.pre2.directory + b.bytes() + uint64(cap(r.pre2VertexScratch))*uint64(unsafe.Sizeof(rendering.Vertex{})) + uint64(cap(r.pre2IndexScratch))*4
		for _, p := range r.modelPages {
			held += p.pre2Bytes
		}
		if r.pre2HeldBytes() != held {
			t.Fatal("current／spare／GPU页／R104工作区不在同账", r.pre2HeldBytes(), held)
		}
		// spare是可写候选数值体；哨兵确认真实PRE2已覆盖它，随后既有GEOS时基口才返回错误。
		b.vertices[:cap(b.vertices)][0].Position[0] = 123456
		world[12] = 192
		rt.Publish(t, 101, world, 0, 0)
		bad := rt.Input(t, r)
		bad.Times = classicTestTime{fail: s.Objects[0].ID, error: true}
		if err := r.PrepareModelFrame(bad); err == nil || r.modelFrame != current || r.pre2Spare != b || b.vertices[:cap(b.vertices)][0].Position[0] == 123456 || len(b.vertices) != 0 {
			t.Fatal("未到PRE2后真实失败／未归还candidate或改变旧frame", err)
		}
		retry := r13Freeze(t, r)
		defer retry.Lease.Release()
		if r.modelFrame != current || r.progress[retry.Identity.Token].receipt.PRE2SampleHash != current.pre2.hash || !reflect.DeepEqual(resources.geometry[ref], oldBody) || !bytes.Equal(first.Passes[0].Push, oldPush) {
			t.Fatal("失败后旧capture／旧GPU副本或摘要失效")
		}
		if _, retired := resources.retired[ref]; retired {
			t.Fatal("CPU arena归还提前退休在途GPU页")
		}
		r13Prepare(t, r, rt)
		if r.modelFrame.pre2.storage != b || r.pre2Spare != a {
			t.Fatal("失败重送没有复用归还的candidate")
		}
		before := r.modelFrame
		v := r.view
		v.Revision++
		v.Width = 0
		if err := r.SetView(v); err == nil || r.modelFrame != before || r.pre2Spare != a {
			t.Fatal("SetView失败借走旧体", err)
		}
		v = r.view
		v.Revision++
		v.View[12] += 16
		if err := r.SetView(v); err != nil || r.modelFrame != before || before.pre2.storage != b {
			t.Fatal("SetView成功提前清／写旧体", err)
		}
		r13Prepare(t, r, rt)
		if r.modelFrame.pre2.storage != a || r.pre2Spare != b {
			t.Fatal("新相机Prepare未重新生成并轮换")
		}
		// 公开删除普通对象后，合法无PRE2新帧必须真丢弃current与spare，而不是缩len。
		if err := r.Apply(ChangeSet{DocID: s.DocID, BaseRevision: r.scene.revision, Revision: r.scene.revision + 1, Remove: []ObjectID{s.Objects[0].ID}}); err != nil {
			t.Fatal(err)
		}
		if err := rt.System.RetireInstance(rt.Keys[101]); err != nil {
			t.Fatal(err)
		}
		empty := rt.Input(t, r)
		empty.PRE2ObjectInstances = map[ObjectID]uint64{}
		empty.PRE2DrawModels = []PRE2ModelIdentity{}
		if err := r.PrepareModelFrame(empty); err != nil || r.modelFrame.pre2 == nil || r.modelFrame.pre2.stats.Emitters != 1 || r.modelFrame.pre2.stats.RetiredEmitters != 1 || r.modelFrame.pre2.stats.Vertices != 0 || r.modelFrame.pre2.storage != nil || r.pre2Spare != nil {
			t.Fatal("真实退休目录零quad仍持整帧存储", err)
		}
		if err := r.PrepareModelFrame(ModelFrameInput{DocID: s.DocID, SimulationRevision: r.modelState.SimulationRevision, SampleSerial: r.lastSampleSerial + 1, Times: classicTestTime{}}); err != nil || r.modelFrame.pre2 != nil || r.pre2Spare != nil {
			t.Fatal("无PRE2新帧仍持旧arena", err)
		}
	})

	for _, exit := range []string{"暂停", "呈现pending", "关闭"} {
		t.Run(exit+"真清退数值体", func(t *testing.T) {
			s, rt := r13Fixture(t, false)
			r, _ := r13Open(t, s)
			r13Prepare(t, r, rt)
			first := r.modelFrame
			r13Prepare(t, r, rt)
			current := r.modelFrame
			if r.pre2Spare == nil {
				t.Fatal("清退夹具没有双体")
			}
			switch exit {
			case "暂停":
				if err := r.SetSuspended(true); err != nil {
					t.Fatal(err)
				}
			case "呈现pending":
				r.setPresentationPending(true)
			case "关闭":
				if err := r.Close(); err != nil {
					t.Fatal(err)
				}
			}
			if r.modelFrame != nil || r.pre2Spare != nil || current.pre2.storage != nil || first.pre2.storage != nil {
				t.Fatal("显式退场只缩len或仍持arena")
			}
		})
	}
}
