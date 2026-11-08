package app

import (
	"context"
	"errors"
	"time"

	"terrainstudiokaijuv3/internal/render"
)

var errEffectsCandidateAborted = errors.New("宿主放弃尚未接纳的效果候选")

// ready只发布冻结输入；done才表示活状态交换或回收完成且已退出FIFO。
// owner独占决定权，ready之后取消只能由owner送出abort，不能与GPU准备争抢。
type effectsFrameCandidate struct {
	ready, done chan struct{}
	decision    chan bool
	offered     bool
	input       render.ModelFrameInput
	status      EffectSnapshot
	err         error
}

func newEffectsFrameCandidate() effectsFrameCandidate {
	return effectsFrameCandidate{ready: make(chan struct{}), done: make(chan struct{}), decision: make(chan bool)}
}

func (f *effectsFrameCandidate) offer(input render.ModelFrameInput, status EffectSnapshot) bool {
	f.input, f.status, f.offered = input, status, true
	close(f.ready)
	return <-f.decision
}

func (f *effectsFrameCandidate) finish() {
	if !f.offered {
		close(f.ready)
	}
	close(f.done)
}

func (f *effectsFrameCandidate) prepare(ctx context.Context, runtime *ProcessRuntime, fx *effectDocument, clock *playbackClock, view render.ViewState, now time.Time, culled doodadCullSelection, dnc dncFrameWork) {
	_, _, _, f.err = runtime.prepareEffectsForScope(ctx, fx, clock, view, now, true, culled, f.offer, dnc)
}

// 只能由宿主owner调用一次；不能持Controller.mu等待准备或FIFO退场。
func (f *effectsFrameCandidate) resolve(accept bool) {
	<-f.ready
	if f.offered {
		f.decision <- accept
	}
	<-f.done
}
