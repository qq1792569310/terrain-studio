package render

import (
	"bytes"
	"errors"
	"math"
	"reflect"
	"strings"
	"testing"
	"unsafe"

	"terrainstudiokaijuv3/internal/war3/mdx"
)

// 只复制测试候选目录；旧frame数值体与页不借给被测后段写入。
func r116Candidate(f *classicFrame) *classicFrame {
	out, p := *f, *f.pre2
	out.pre2 = &p
	if p.storage != nil {
		p.stats.OwnedBytes -= p.storage.bytes()
	}
	p.storage = nil
	p.draws = nil
	p.byModel = map[uint64][]*pre2Draw{}
	mapping := map[*pre2Draw]*pre2Draw{}
	for _, old := range f.pre2.draws {
		d := *old
		d.vertices, d.indices = nil, nil
		d.hash = AssetKey{}
		d.accepted = false
		p.draws = append(p.draws, &d)
		mapping[old] = &d
		if !d.emitter.Retired {
			p.byModel[d.emitter.ModelInstanceID] = append(p.byModel[d.emitter.ModelInstanceID], &d)
		}
	}
	out.q24 = append([]modelRecord24(nil), f.q24...)
	for i := range out.q24 {
		if out.q24[i].pre2 != nil {
			out.q24[i].pre2 = mapping[out.q24[i].pre2]
		}
	}
	return &out
}

func TestR116PRE2FinalDrawQualification(t *testing.T) {
	t.Run("完整校验保原Stage与Atlas首错", func(t *testing.T) {
		for _, tc := range []struct {
			name   string
			flags  uint32
			rows   uint32
			stages [2]uint32
			depths [2]float32
			empty  bool
		}{
			{"正常", 4, 1, [2]uint32{0, 1}, [2]float32{1, 2}, false},
			{"空Live仍无headtail", 0, 1, [2]uint32{}, [2]float32{}, true},
			{"正常图集坏Stage", 4, 1, [2]uint32{0, 3}, [2]float32{1, 2}, false},
			{"零Atlas首Stage坏", 4 | 0x10, 0, [2]uint32{0, 3}, [2]float32{1, 2}, false},
			{"零Atlas首Stage好", 4 | 0x10, 0, [2]uint32{0, 3}, [2]float32{2, 1}, false},
			{"零Atlas空Live可过", 4, 0, [2]uint32{}, [2]float32{}, true},
		} {
			t.Run(tc.name, func(t *testing.T) {
				d, e := r13RawEmitter()
				d.Rows, d.Columns = tc.rows, 1
				e.RuntimeFlags = tc.flags
				if tc.empty {
					e.Live = nil
				} else {
					e.Live = append(append([]mdx.PRE2LiveParticle(nil), e.Live[:1]...), e.Live[0])
					for i := range e.Live {
						e.Live[i].Particle.Stage = tc.stages[i]
						e.Live[i].Particle.Position[2] = tc.depths[i]
					}
				}
				_, _, oldErr := pre2QuadGeometry(d, e, matrixIdentity48())
				err := validatePRE2QuadInput(d, e, matrixIdentity48(), 0, 0)
				if (oldErr == nil) != (err == nil) || oldErr != nil && oldErr.Error() != err.Error() {
					t.Fatal("原真实quad错误次序变化", oldErr, err)
				}
			})
		}
	})

	t.Run("拒绘仍报坏绑定年龄Stage并保旧包", func(t *testing.T) {
		s, rt := r13Fixture(t, true)
		s.Objects[0].DoodadVisibility = true
		s.Models[0].HasRootExtent = true
		s.Models[0].RootExtent = mdx.ModelExtent{Minimum: [3]float32{1024, -1, -1}, Maximum: [3]float32{1026, 1, 1}}
		r, _ := r13Open(t, s)
		r13Prepare(t, r, rt)
		oldFrame := r.modelFrame
		if oldFrame.pre2.storage != nil || oldFrame.pre2.stats.LiveParticles == 0 || oldFrame.pre2.stats.Collected != 1 || oldFrame.pre2.stats.Accepted != 0 {
			t.Fatal("拒绘跳逻辑目录或仍物化", oldFrame.pre2.stats)
		}
		old := r13Freeze(t, r)
		defer old.Lease.Release()
		push := append([]byte(nil), old.Passes[0].Push...)
		for _, kind := range []string{"binding", "age", "stage"} {
			bad := rt.Input(t, r)
			bad.Times = classicTestTime{fail: s.Objects[0].ID, error: true}
			var restore func()
			if kind == "binding" {
				bad.PRE2Bindings = nil
			} else {
				e, err := bad.PRE2.BorrowEmitter(0)
				if err != nil || len(e.Live) == 0 {
					t.Fatal(err)
				}
				saved := e.Live[0]
				if kind == "age" {
					e.Live[0].Particle.Age = float32(math.Inf(1))
				} else {
					e.Live[0].Particle.Stage = 3
				}
				restore = func() { e.Live[0] = saved }
			}
			err := r.PrepareModelFrame(bad)
			if restore != nil {
				restore()
			}
			if err == nil || r.modelFrame != oldFrame || kind == "stage" && !strings.Contains(err.Error(), "stage越界") || kind == "binding" && !errors.Is(err, ErrConflict) || kind == "age" && !errors.Is(err, ErrInvalidInput) {
				t.Fatal("拒绘绕错误或后续Times抢先", kind, err)
			}
		}
		retry := r13Freeze(t, r)
		defer retry.Lease.Release()
		if !bytes.Equal(push, old.Passes[0].Push) || r.modelFrame != oldFrame {
			t.Fatal("失败改旧包或不能重新capture")
		}
	})

	t.Run("只分配最终几何且不撤光源与其他域", func(t *testing.T) {
		extent := mdx.ModelExtent{Minimum: [3]float32{1024, -1, -1}, Maximum: [3]float32{1026, 1, 1}}
		s, rt := r108MixedSource(t, extent, true, false)
		r, _ := r108Open(t, s, testView())
		in := rt.Input(t, r)
		in.LocalLights = []LocalLight{{Point: true, Vector: [3]float32{32, 128, 0}, Diffuse: [3]float32{1, 0, 0}, Intensity: 1}}
		if err := r.PrepareModelFrame(in); err != nil {
			t.Fatal(err)
		}
		f := r.modelFrame
		if len(f.pre2.draws) != 2 || f.pre2.stats.Collected != 2 || f.pre2.stats.Accepted != 1 || f.pre2.stats.Draws != 1 {
			t.Fatal("完整目录／前缀消费变化", f.pre2.stats)
		}
		var accepted *pre2Draw
		for _, d := range f.pre2.draws {
			if d.emitter.ModelInstanceID == 101 {
				if d.accepted || d.vertices != nil || d.indices != nil || d.hash != (AssetKey{}) {
					t.Fatal("拒绘仍有几何或伪造hash")
				}
			} else {
				accepted = d
			}
		}
		if accepted == nil || !accepted.accepted {
			t.Fatal("同源非普通被误删")
		}
		v, i, err := pre2QuadGeometry(accepted.definition, accepted.emitter, pre2View(r.view.View))
		if err != nil || !reflect.DeepEqual(v, r117Expanded(accepted.vertices)) || !reflect.DeepEqual(i, accepted.indices) {
			t.Fatal("accepted算术／WORD变化", err)
		}
		if len(f.pre2.storage.vertices) != len(v) || len(f.pre2.storage.indices) != len(i) {
			t.Fatal("仍为拒绘预留V/I", len(f.pre2.storage.vertices), len(v))
		}
		liveBytes := uint64(0)
		for _, d := range f.pre2.draws {
			liveBytes += uint64(len(d.emitter.Live)) * uint64(unsafe.Sizeof(mdx.PRE2LiveParticle{}))
		}
		if f.pre2.stats.OwnedBytes != f.pre2.directory+liveBytes+f.pre2.storage.bytes() {
			t.Fatal("不是实际cap完整计账")
		}
		if f.lights == nil || len(f.lights.lights) != 1 {
			t.Fatal("剔receiver误撤producer")
		}
		for o := range f.lights.objects {
			if o.object.DoodadVisibility && o.object.ID == s.Objects[0].ID {
				t.Fatal("拒绘自身仍选灯")
			}
		}
		baseHash := f.pre2.hash
		work, p := *f, *f.pre2
		work.pre2 = &p
		p.draws = append([]*pre2Draw(nil), p.draws...)
		first := *p.draws[0]
		p.draws[0] = &first
		first.binding.NativeSamplerFlags ^= 1
		if err := r.finishPRE2Frame(&work); err != nil || p.hash == baseHash {
			t.Fatal("拒绘来源绑定未纳v2", err)
		}
		first.binding = f.pre2.draws[0].binding
		p.info.Digest[0] ^= 1
		if err := r.finishPRE2Frame(&work); err != nil || p.hash == baseHash {
			t.Fatal("完整逻辑snapshot未纳v2", err)
		}

		// 沿现R107的溢出测试口模拟完整旧held，不申请海量数组；失败仍归还真实spare。
		if err := r.PrepareModelFrame(rt.Input(t, r)); err != nil {
			t.Fatal(err)
		}
		oldFrame, spare := r.modelFrame, r.pre2Spare
		old := r13Freeze(t, r)
		defer old.Lease.Release()
		page := old.Lease.(*modelPageLease).page
		previous := page.pre2Bytes
		candidate := r116Candidate(oldFrame)
		page.pre2Bytes = math.MaxUint64
		err = r.materializePRE2Frame(candidate)
		page.pre2Bytes = previous
		if !errors.Is(err, ErrUnsupported) || r.modelFrame != oldFrame || r.pre2Spare != spare || candidate.pre2.storage != nil {
			t.Fatal("后段峰值拒绝未保旧frame／归还candidate", err)
		}
		retry := r13Freeze(t, r)
		defer retry.Lease.Release()
	})

	t.Run("晚门不回填原10000前缀", func(t *testing.T) {
		extent := mdx.ModelExtent{Minimum: [3]float32{1024, -1, -1}, Maximum: [3]float32{1026, 1, 1}}
		s, rt := r108MixedSource(t, extent, true, false)
		r, _ := r108Open(t, s, testView())
		in := rt.Input(t, r)
		if err := r.PrepareModelFrame(in); err != nil {
			t.Fatal(err)
		}
		f := r116Candidate(r.modelFrame)
		var filler modelRecord24
		for _, q := range f.q24 {
			if q.geo != nil {
				filler = q
				break
			}
		}
		if filler.geo == nil {
			t.Fatal("真实混合样本没有合法GEOS记录")
		}
		// 重复既有合法记录模拟已占用前缀；不提交伪造packet或加产品注入口。
		f.q24 = make([]modelRecord24, nativeQueueLimit-1)
		for i := range f.q24 {
			f.q24[i] = filler
		}
		f.pre2.stats.Collected, f.pre2.stats.Accepted = 0, 0
		for _, d := range f.pre2.draws {
			d.collected = false
		}
		source := modelSourceID{s.Models[0].Key, s.Models[0].SourceKey}
		if err := r.appendPRE2Model(f, 101, 1, source); err != nil {
			t.Fatal(err)
		}
		if err := r.appendPRE2Model(f, 102, 1, source); err != nil {
			t.Fatal(err)
		}
		r.filterDoodadDraws(in, f, newModelFrameDigest(r, f), r.doodadCulled())
		if len(f.q24) != nativeQueueLimit-1 || f.pre2.stats.Accepted != 0 || f.pre2.stats.Collected != 2 {
			t.Fatal("拒绘回填了前缀空位", len(f.q24), f.pre2.stats)
		}
		if err := r.materializePRE2Frame(f); err != nil || f.pre2.storage != nil {
			t.Fatal("被前缀截掉者仍物化", err)
		}
		for _, d := range f.pre2.draws {
			if d.accepted || len(d.vertices) != 0 {
				t.Fatal("后来PRE2被回填")
			}
		}
	})
}
