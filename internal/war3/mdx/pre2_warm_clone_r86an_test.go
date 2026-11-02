package mdx

import (
	"errors"
	"reflect"
	"testing"

	"terrainstudiokaijuv3/internal/war3/kkwerand"
)

type r86anPRE2Fixture struct {
	system     *PRE2System
	definition *PRE2Definition
	process    *kkwerand.Process
	stamp      PRE2ClockStamp
	keys       []PRE2ModelKey
	snapshot   *PRE2RenderSnapshot
}

// 仅借已有合法文本和值输入；模拟、池和目录全部由原公开入口构造。
func r86anPRE2Setup(t testing.TB, modelCount int) r86anPRE2Fixture {
	t.Helper()
	definition, err := CompilePRE2(r13PRE2Source(2, "", "", nil), ClassicCompileOptions{Format: ClassicTextMDL, Target: ClassicKKWEEditorD3D8})
	if err != nil {
		t.Fatal(err)
	}
	system, err := NewPRE2System(PRE2SystemOptions{Density: 1, Budget: PRE2Budget{MaxEmitters: 65536, MaxParticles: 4194304, MaxRuntimeBytes: 128 << 20, MaxSnapshotBytes: 64 << 20}})
	if err != nil {
		t.Fatal(err)
	}
	stamp := r13Stamp("r86an")
	system, err = system.BeginStep(stamp)
	if err != nil {
		t.Fatal(err)
	}
	process, err := kkwerand.NewProcess(func() (uint32, error) { return 1, nil })
	if err != nil {
		t.Fatal(err)
	}
	tx, err := process.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Abort()
	if err = system.RegisterPrototype(1, definition, tx); err != nil {
		t.Fatal(err)
	}
	keys := make([]PRE2ModelKey, modelCount)
	for i := range keys {
		keys[i] = PRE2ModelKey{DocID: stamp.DocID, ModelInstanceID: uint64(i + 1), Generation: 1}
		if err = system.CloneInstance(keys[i], 1, tx); err != nil {
			t.Fatal(err)
		}
	}
	tx.Commit()
	for _, key := range keys[:len(keys)-1] {
		if err = system.PublishParams(key, r13Publish(2, .5)); err != nil {
			t.Fatal(err)
		}
	}
	if err = system.RetireInstance(keys[0]); err != nil {
		t.Fatal(err)
	}
	// 先由真实全局调用清除本次发布的 skip，下一步才能实际推进旧活粒子。
	if err = system.Step(0); err != nil {
		t.Fatal(err)
	}
	snapshot, err := system.Snapshot(PRE2SnapshotInput{Stamp: stamp})
	if err != nil {
		t.Fatal(err)
	}
	return r86anPRE2Fixture{system, definition, process, stamp, keys, snapshot}
}

func TestR86anPRE2WarmCloneImmutableDirectories(t *testing.T) {
	f := r86anPRE2Setup(t, 3)
	oldInfo := f.snapshot.Info()
	oldEmitter, err := f.snapshot.Emitter(0)
	if err != nil || len(oldEmitter.Live) == 0 || !oldEmitter.Retired {
		t.Fatal("夹具未包含真实出生的退休尾", err)
	}
	first, err := f.system.BeginStep(f.stamp)
	if err != nil {
		t.Fatal(err)
	}
	second, err := f.system.BeginStep(f.stamp)
	if err != nil {
		t.Fatal(err)
	}
	replacement, err := CompilePRE2(r13PRE2Source(2, "Unshaded,", "", nil), ClassicCompileOptions{Format: ClassicTextMDL, Target: ClassicKKWEEditorD3D8})
	if err != nil || replacement.Info().Key == f.definition.Info().Key {
		t.Fatal("替换源夹具未得到不同合法定义", err)
	}
	tx, err := f.process.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Abort()
	if err = first.RegisterPrototype(1, f.definition, tx); err != nil {
		t.Fatal("相同原型重复登记应保留原正文", err)
	}
	if err = first.RegisterPrototype(1, replacement, tx); !errors.Is(err, ErrPRE2Input) {
		t.Fatal("同原型ID接受了另一正文", err)
	}
	if err = first.CloneInstance(f.keys[1], 1, tx); !errors.Is(err, ErrPRE2Input) || tx.Draws() != 0 {
		t.Fatal("重复登记改变了原目录或消费CRT", err, tx.Draws())
	}
	if err = first.RetireInstance(f.keys[1]); err != nil {
		t.Fatal(err)
	}
	if err = first.ReleasePrototype(1); err != nil {
		t.Fatal(err)
	}
	if err = first.RegisterPrototype(1, replacement, tx); err != nil {
		t.Fatal("释放后重注册失败", err)
	}
	firstKey := PRE2ModelKey{DocID: f.stamp.DocID, ModelInstanceID: 100, Generation: 2}
	if err = first.CloneInstance(firstKey, 1, tx); err != nil || tx.Draws() != 8 {
		t.Fatal("重注册与新实例未保两次真实构造", err, tx.Draws())
	}
	tx.Commit()
	if err = first.PublishParams(firstKey, r13Publish(2, .5)); err != nil {
		t.Fatal(err)
	}
	if err = first.Step(.125); err != nil {
		t.Fatal(err)
	}
	otherTx, err := f.process.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer otherTx.Abort()
	secondKey := PRE2ModelKey{DocID: f.stamp.DocID, ModelInstanceID: 101, Generation: 2}
	if err = second.CloneInstance(secondKey, 1, otherTx); err != nil || otherTx.Draws() != 4 {
		t.Fatal("另一候选丢失原型或省略构造CRT", err, otherTx.Draws())
	}
	otherTx.Commit()
	if err = second.PublishParams(f.keys[1], r13Publish(2, .125)); err != nil {
		t.Fatal("候选退休污染了另一候选的可写模型头", err)
	}
	if err = second.RetireInstance(f.keys[2]); err != nil {
		t.Fatal(err)
	}
	if err = second.Step(.125); err != nil {
		t.Fatal(err)
	}
	for _, check := range []struct {
		system *PRE2System
		key    PRE2ModelKey
		want   ClassicDefinitionKey
	}{{first, firstKey, replacement.Info().Key}, {second, secondKey, f.definition.Info().Key}} {
		snapshot, err := check.system.Snapshot(PRE2SnapshotInput{Stamp: f.stamp})
		if err != nil {
			t.Fatal(err)
		}
		found := 0
		for i := 0; i < snapshot.EmitterCount(); i++ {
			emitter, err := snapshot.Emitter(i)
			if err != nil {
				t.Fatal(err)
			}
			if emitter.ModelInstanceID == check.key.ModelInstanceID {
				if emitter.DefinitionKey != check.want || emitter.Generation != check.key.Generation {
					t.Fatal("新实例借用了另一候选的原型目录", emitter)
				}
				found++
			}
		}
		if found != 2 {
			t.Fatal("新实例没有完整的两个源序槽", found)
		}
	}
	sourceSnapshot, err := f.system.Snapshot(PRE2SnapshotInput{Stamp: f.stamp})
	if err != nil || sourceSnapshot.Info() != oldInfo || f.system.ModelReferences(f.keys[1]) != 2 || f.system.ModelReferences(f.keys[2]) != 2 {
		t.Fatal("候选修改了原系统正文或模型目录", err)
	}
	if err = f.system.PublishParams(f.keys[1], r13Publish(2, .125)); err != nil {
		t.Fatal("原系统可写模型头被候选退休", err)
	}
	again, err := f.snapshot.Emitter(0)
	if err != nil || f.snapshot.Info() != oldInfo || !reflect.DeepEqual(again, oldEmitter) {
		t.Fatal("新候选或原系统后续发布改写了旧冻结消费者", err)
	}
}

var r86anPRE2BenchConsumer struct {
	info     PRE2SnapshotInfo
	particle PRE2LiveParticle
}

func BenchmarkR86anPRE2WarmCloneStepFrozenConsumer(b *testing.B) {
	f := r86anPRE2Setup(b, 389)
	oldInfo := f.snapshot.Info()
	oldEmitter, err := f.snapshot.Emitter(0)
	if err != nil || len(oldEmitter.Live) == 0 {
		b.Fatal("基准缺少真实旧活粒子", err)
	}
	nextStamp := f.stamp
	nextStamp.StepSerial++
	nextStamp.SampleSerial++
	probe, err := f.system.BeginStep(nextStamp)
	if err != nil {
		b.Fatal(err)
	}
	if err = probe.Step(.125); err != nil {
		b.Fatal(err)
	}
	probeSnapshot, err := probe.SnapshotForRender(PRE2SnapshotInput{Stamp: nextStamp})
	if err != nil {
		b.Fatal(err)
	}
	advanced, err := probeSnapshot.Emitter(0)
	if err != nil || len(advanced.Live) == 0 || advanced.Live[0].Particle.Age == oldEmitter.Live[0].Particle.Age {
		b.Fatal("基准只清除了skip而未实际推进旧粒子", err)
	}
	cost := f.system.Cost()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		candidate, err := f.system.BeginStep(nextStamp)
		if err != nil {
			b.Fatal(err)
		}
		if err = candidate.Step(.125); err != nil {
			b.Fatal(err)
		}
		snapshot, err := candidate.SnapshotForRender(PRE2SnapshotInput{Stamp: nextStamp})
		if err != nil {
			b.Fatal(err)
		}
		old, err := f.snapshot.Emitter(0)
		if err != nil || len(old.Live) == 0 {
			b.Fatal("旧冻结消费者失效", err)
		}
		r86anPRE2BenchConsumer.info = snapshot.Info()
		r86anPRE2BenchConsumer.particle = old.Live[0]
	}
	b.StopTimer()
	b.ReportMetric(float64(cost.ModelCount), "models")
	b.ReportMetric(float64(cost.EmitterCount), "emitters")
	b.ReportMetric(float64(cost.AllocatedParticles), "slots")
	b.ReportMetric(float64(cost.LiveParticles), "live")
	sourceSnapshot, err := f.system.Snapshot(PRE2SnapshotInput{Stamp: f.stamp})
	if err != nil || sourceSnapshot.Info() != oldInfo {
		b.Fatal("循环克隆推进改写了原系统", err)
	}
	again, err := f.snapshot.Emitter(0)
	if err != nil || f.snapshot.Info() != oldInfo || !reflect.DeepEqual(again, oldEmitter) {
		b.Fatal("循环克隆推进改写了旧冻结消费者", err)
	}
}
