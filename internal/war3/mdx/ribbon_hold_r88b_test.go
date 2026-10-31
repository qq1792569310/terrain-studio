package mdx

import (
	"strings"
	"testing"
)

// 源值与expected在首次执行前手算冻结：Stand[0,1000]、循环Death[3000,4000]；锚在Death末帧4000后推进250ms。
// 不锁：4000+250按时长1000回绕得3250；锁：仍为4000。两GLBS（1000／700）同样各推进到250。
func TestR88bRibbonHoldStopsLoopingDeath(t *testing.T) {
	source := strings.Replace(string(r16Source("", 0)), `Sequences 1 { Anim "Stand" { Interval {0,1000}, } }`, `Sequences 2 { Anim "Stand" { Interval {0,1000}, } Anim "Death" { Interval {3000,4000}, } }`, 1)
	d := r16Compile(t, []byte(source))
	if len(d.sequences) != 2 || d.sequences[1].Flags&1 != 0 {
		t.Fatal("循环Death夹具未编译", d.sequences)
	}
	for _, c := range []struct {
		hold  bool
		frame int32
	}{{false, 3250}, {true, 4000}} {
		s := r16New(t, d)
		candidate := r16Candidate(t, s, 1, 0)
		sequence, end, hold := int32(1), int32(4000), c.hold
		if err := candidate.SetPlayback(ModelPlaybackInput{Sequence: &sequence, FrameMS: &end, Hold: &hold}); err != nil {
			t.Fatal(err)
		}
		ms := uint32(250)
		if err := candidate.AdvanceAnimation(ModelAnimationInput{AnimationCurrentMS: &ms}); err != nil {
			t.Fatal(err)
		}
		next, publication, err := candidate.Freeze()
		if err != nil {
			t.Fatal(err)
		}
		info := publication.Info()
		if info.Sequence != 1 || info.FrameMS != c.frame || next.controller.globals[0] != 250 || next.controller.globals[1] != 250 || next.controller.previewGlobal != 250 {
			t.Fatal("锁帧／回绕或GLBS推进不符", c.hold, info.FrameMS, next.controller.globals, next.controller.previewGlobal)
		}
		if c.hold {
			// 下一帧沿用已提交锁位，不需每帧重设；解锁后按循环继续。
			candidate = r16Candidate(t, next, 2, 0)
			ms = 500
			if err = candidate.AdvanceAnimation(ModelAnimationInput{AnimationCurrentMS: &ms}); err != nil {
				t.Fatal(err)
			}
			held, p, err := candidate.Freeze()
			if err != nil || p.Info().FrameMS != 4000 || held.controller.globals[0] != 500 {
				t.Fatal("锁位未跨帧保持", err, p.Info().FrameMS)
			}
			candidate = r16Candidate(t, held, 3, 0)
			release := false
			if err = candidate.SetPlayback(ModelPlaybackInput{Hold: &release}); err != nil {
				t.Fatal(err)
			}
			ms = 600
			if err = candidate.AdvanceAnimation(ModelAnimationInput{AnimationCurrentMS: &ms}); err != nil {
				t.Fatal(err)
			}
			if _, p, err = candidate.Freeze(); err != nil || p.Info().FrameMS != 3100 || p.Info().ClockDigest == info.ClockDigest {
				t.Fatal("解锁后未按循环推进", err, p.Info().FrameMS)
			}
		}
	}
}
