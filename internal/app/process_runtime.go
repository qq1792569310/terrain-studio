package app

import (
	"context"
	"errors"
	"math"
	"sync"
	"sync/atomic"
	"time"

	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/kkwerand"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

// ProcessRuntime把作者事务与FX构造放在同一FIFO；队列事件不执行I/O或等待GPU。
// 当前调用线程借用唯一owner，等待者只持票号，不另开一条可写模拟线程。
type ProcessRuntime struct {
	mu                       sync.Mutex
	wake                     *sync.Cond
	next, serving            uint64
	random                   *kkwerand.Process
	system                   *mdx.PRE2System
	ticks                    *ribbonTickSource
	animationNow             uint32
	animationCached          bool
	hostWall                 time.Time
	hostIncrementMS          int32
	weatherDelta             float32
	weatherDeltaPresent      bool
	ownerWorkspace           uint64
	prototypes               map[render.LogicalSourceKey]effectPrototype
	nextPrototype, nextModel uint64
	stepSerial, poseSerial   uint64
	lastNow                  time.Time
	documents                map[string]*effectDocument
	retained                 map[mdx.PRE2ModelKey]effectColdRecord
	coldCredits              map[*modelColdCredit]bool
	sceneCold                map[*modelColdCredit][]modelColdAllocation
	closed                   atomic.Bool
}

type effectPrototype struct {
	ID               mdx.PRE2PrototypeID
	Definition       *mdx.PRE2Definition
	Ribbon           *mdx.RibbonModelState
	RibbonDefinition *mdx.RibbonDefinition
}

var processRuntimes struct {
	sync.Mutex
	byRandom map[*kkwerand.Process]*ProcessRuntime
}

// 一个Process身份只建一次系统，多个Doc共享CRT、aux和原生membership目录。
func NewProcessRuntime(random *kkwerand.Process) (*ProcessRuntime, error) {
	return newProcessRuntimeWithTicks(random, processRibbonTicks)
}
func newProcessRuntimeWithTicks(random *kkwerand.Process, ticks *ribbonTickSource) (*ProcessRuntime, error) {
	if ticks == nil || ticks.read == nil {
		return nil, errors.New("进程Ribbon DWORD来源无效")
	}
	if random == nil || !random.Ready() {
		return nil, kkwerand.ErrUninitialized
	}
	processRuntimes.Lock()
	defer processRuntimes.Unlock()
	if previous := processRuntimes.byRandom[random]; previous != nil {
		if previous.ticks != ticks {
			return nil, errors.New("同Process不能更换受信时钟来源")
		}
		if previous.closed.Load() {
			return nil, errors.New("进程逻辑owner已结束，不能借旧Process重置aux")
		}
		return previous, nil
	}
	system, err := mdx.NewPRE2System(mdx.PRE2SystemOptions{Density: 1, Budget: mdx.PRE2Budget{MaxEmitters: 65536, MaxParticles: 4194304, MaxRuntimeBytes: 128 << 20, MaxSnapshotBytes: 64 << 20}})
	if err != nil {
		return nil, err
	}
	r := &ProcessRuntime{ticks: ticks, random: random, system: system, prototypes: map[render.LogicalSourceKey]effectPrototype{}, documents: map[string]*effectDocument{}, retained: map[mdx.PRE2ModelKey]effectColdRecord{}}
	r.wake = sync.NewCond(&r.mu)
	if processRuntimes.byRandom == nil {
		processRuntimes.byRandom = map[*kkwerand.Process]*ProcessRuntime{}
	}
	processRuntimes.byRandom[random] = r
	return r, nil
}

func (r *ProcessRuntime) run(ctx context.Context, event func() error) error {
	if r == nil {
		return event()
	}
	if ctx == nil {
		ctx = context.Background()
	}
	r.mu.Lock()
	if r.next == math.MaxUint64 {
		r.mu.Unlock()
		return errors.New("进程逻辑FIFO票号已用尽")
	}
	ticket := r.next
	r.next++
	for ticket != r.serving {
		r.wake.Wait()
	}
	r.mu.Unlock()
	defer func() { r.mu.Lock(); r.serving++; r.wake.Broadcast(); r.mu.Unlock() }()
	if err := ctx.Err(); err != nil {
		return err
	}
	if r.closed.Load() {
		return errors.New("进程逻辑owner已结束")
	}
	return event()
}

// 全局FX先于本轮dirty和pose；暂停跳过Step，仍重设wall基点。
func (r *ProcessRuntime) globalStep(ctx context.Context, now time.Time, frozen bool, stamp mdx.PRE2ClockStamp) error {
	return r.run(ctx, func() error {
		if !r.lastNow.IsZero() && now.Before(r.lastNow) {
			return errors.New("进程FX单调时钟倒退")
		}
		if r.lastNow.IsZero() || frozen {
			r.lastNow = now
			if frozen {
				if doc := r.documents[stamp.DocID]; doc != nil {
					doc.poseSuspended = true
				}
			}
			return nil
		}
		if r.stepSerial == math.MaxUint64 {
			return errors.New("进程FX步进序号已用尽")
		}
		seconds := float32(float64(now.Sub(r.lastNow)) / float64(time.Second))
		stamp.StepSerial = r.stepSerial + 1
		candidate, err := r.beginEffects(stamp, 0, 0)
		if err != nil {
			return err
		}
		if err = candidate.Step(seconds); err != nil {
			return err
		}
		r.system = candidate
		r.pruneCold(candidate)
		r.stepSerial++
		r.lastNow = now
		return nil
	})
}

func (r *ProcessRuntime) nextModelID() (uint64, error) {
	if r.nextModel == math.MaxUint64 {
		return 0, errors.New("真实模型实例ID已用尽")
	}
	r.nextModel++
	return r.nextModel, nil
}

// 仅宿主进程退出调用；Doc关闭不能清掉全局aux或另一个Doc的运行状态。
func (r *ProcessRuntime) Close() error {
	if r == nil || r.closed.Load() {
		return nil
	}
	return r.run(context.Background(), func() error {
		if len(r.documents) != 0 || len(r.coldCredits) != 0 || len(r.sceneCold) != 0 {
			return errors.New("仍有Doc资源owner，不能结束进程FX系统")
		}
		r.system = nil
		r.prototypes = nil
		r.retained = nil
		r.closed.Store(true)
		return nil
	})
}

// 候选目录与系统一同提交；Abort时不把新prototype索引写进活目录。
func clonePrototypes(source map[render.LogicalSourceKey]effectPrototype) map[render.LogicalSourceKey]effectPrototype {
	next := make(map[render.LogicalSourceKey]effectPrototype, len(source))
	for k, v := range source {
		next[k] = v
	}
	return next
}

func (r *ProcessRuntime) prototype(system *mdx.PRE2System, directory map[render.LogicalSourceKey]effectPrototype, model render.ModelAsset, random *kkwerand.Transaction, nextID *uint64) (mdx.PRE2PrototypeID, error) {
	if model.PRE2 == nil || model.RuntimeSourceKey == (render.LogicalSourceKey{}) {
		return 0, errors.New("PRE2原型缺少可信独立实际源身份")
	}
	key := model.PRE2.Info().Key
	if old, ok := directory[model.RuntimeSourceKey]; ok && old.Definition != nil {
		if old.Definition.Info().Key != key {
			return 0, errors.New("同RuntimeSourceKey的PRE2定义改变")
		}
		return old.ID, nil
	}
	if *nextID == math.MaxUint64 {
		return 0, errors.New("PRE2原型ID已用尽")
	}
	*nextID++
	id := mdx.PRE2PrototypeID(*nextID)
	if err := system.RegisterPrototype(id, model.PRE2, random); err != nil {
		return 0, err
	}
	value := directory[model.RuntimeSourceKey]
	value.ID, value.Definition = id, model.PRE2
	directory[model.RuntimeSourceKey] = value
	return id, nil
}
