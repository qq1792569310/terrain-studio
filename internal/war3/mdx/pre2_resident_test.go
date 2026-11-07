package mdx

import (
	"errors"
	"strings"
	"testing"
)

func TestPRE2ResidentPublication(t *testing.T) {
	compile := func(body string) *PRE2Definition {
		t.Helper()
		d, err := CompilePRE2([]byte(body), ClassicCompileOptions{Format: ClassicTextMDL, Target: ClassicKKWEEditorD3D8})
		if err != nil {
			t.Fatal(err)
		}
		return d
	}
	squirt := strings.Replace(string(r13PRE2Source(1, "Squirt,", "", nil)), "static EmissionRate 8,", "EmissionRate 2 { DontInterp, 0: 0, 1000: 8, }", 1)
	d := compile(squirt)
	fallback := compile(strings.Replace(string(r13PRE2Source(1, "", "", nil)), "Time 0.5", "Time 0", 1))
	if !d.ResidentSupported() || fallback.ResidentSupported() {
		t.Fatal("合法爆发和零跨度阶段的驻留资格不符")
	}
	source, stamp := r13System(t), r13Stamp("doc")
	key, cpu := PRE2ModelKey{"doc", 1, 1}, PRE2ModelKey{"doc", 2, 1}
	process := r13Construct(t, source, d, key)
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	tx, err := process.Begin()
	check(err)
	defer tx.Abort()
	check(source.RegisterPrototype(2, fallback, tx))
	check(source.CloneInstance(cpu, 2, tx))
	tx.Commit()
	check(source.EnableResidentInstance(key))
	if err = source.EnableResidentInstance(cpu); !errors.Is(err, ErrPRE2Unsupported) {
		t.Fatal("零跨度阶段未保留CPU模式", err)
	}
	frame := func(s *PRE2System, at PRE2ClockStamp) *PRE2ResidentFrame {
		t.Helper()
		out, e := s.SnapshotResident(PRE2SnapshotInput{Stamp: at})
		check(e)
		return out
	}
	begin := func(s *PRE2System, at PRE2ClockStamp) *PRE2System {
		t.Helper()
		out, e := s.BeginStep(at)
		check(e)
		return out
	}
	update := func(f *PRE2ResidentFrame) PRE2ResidentUpdate {
		t.Helper()
		if f.UpdateCount() != 1 {
			t.Fatal("实际单发射器发布未冻结一条命令", f.UpdateCount())
		}
		u, e := f.BorrowUpdate(0)
		check(e)
		return u
	}
	cold := frame(source, stamp)
	identity, err := cold.BorrowEmitter(0)
	check(err)
	if cold.EmitterCount() != 1 || cold.UpdateCount() != 0 || identity.ModelInstanceID != 1 ||
		identity.EmitterInstanceID != 2 || identity.Generation != 1 || identity.DefinitionKey != d.Info().Key || identity.InitialSeed == 0 {
		t.Fatal("冷目录未保真实构造身份", identity)
	}
	paused := r13Publish(1, 0)
	paused.Time.FrameMS, paused.ModelWorld[12] = 1000, 10
	check(source.PublishParams(key, paused))
	check(source.PublishParams(cpu, r13Publish(1, .5)))
	first := frame(source, stamp)
	oldUpdate := update(first)
	if first.Catalog() != cold.Catalog() || oldUpdate.EmitterInstanceID != 2 || oldUpdate.Serial != 1 ||
		oldUpdate.RuntimeFlags&0xe0 != 0xa0 || oldUpdate.Rate != 8 || oldUpdate.Seconds != 0 || oldUpdate.Capacity != 0 ||
		oldUpdate.SortCenter != ([3]float32{10}) {
		t.Fatal("首次仅参数更新未保留爆发、真实矩阵或推进序号", oldUpdate)
	}
	projected, err := source.SnapshotForRender(PRE2SnapshotInput{Stamp: stamp})
	check(err)
	residentView, err := projected.BorrowEmitter(0)
	check(err)
	cpuView, err := projected.BorrowEmitter(1)
	check(err)
	if !residentView.Resident || len(residentView.Live) != 0 || cpuView.Resident || len(cpuView.Live) != 4 {
		t.Fatal("驻留投影或退化定义的CPU模拟错误", residentView, cpuView)
	}
	if err = source.EnableResidentInstance(cpu); !errors.Is(err, ErrPRE2Input) {
		t.Fatal("发布并持有CPU池后仍能切换模式", err)
	}

	retryStamp := stamp
	retryStamp.SampleSerial, retryStamp.StepSerial = 2, 2
	retry, err := first.Reframe(retryStamp)
	check(err)
	if retry.Info().SampleSerial != 2 || retry.Info().StepSerial != 2 || retry.Info().Digest == first.Info().Digest ||
		retry.Catalog() != first.Catalog() || update(retry) != oldUpdate || frame(source, stamp) != first {
		t.Fatal("重送重做了更新或覆盖了旧冻结帧")
	}
	nextStamp := retryStamp
	nextStamp.PosePublishSerial = 2
	next, sibling := begin(source, nextStamp), begin(source, nextStamp)
	check(sibling.Step(.5))
	check(sibling.DeferModelUpdate(key))
	if deferred := frame(sibling, nextStamp); deferred.Catalog() != first.Catalog() || deferred.UpdateCount() != 0 {
		t.Fatal("全局步进或屏外延期产生了驻留命令")
	}
	paused.ModelWorld[12] = 20
	check(next.PublishParamsUniformDelta(key, paused, .75))
	normalFrame := frame(next, nextStamp)
	normal := update(normalFrame)
	if normalFrame.Catalog() != first.Catalog() || normal.Serial != 2 || normal.RuntimeFlags&0xe0 != 0x60 ||
		normal.Capacity != 18 || normal.Seconds != .5 || normal.SortCenter != ([3]float32{20}) ||
		next.Cost().ResidentEmitters != 1 || next.Cost().ResidentCapacity != 18 ||
		next.Cost().AllocatedParticles != 18 || next.Cost().LiveParticles != 4 || sibling.Cost().ResidentCapacity != 0 {
		t.Fatal("继续播放未消费保留的爆发，或与CPU池和兄弟状态混用", normal, next.Cost())
	}
	resumeStamp := nextStamp
	resumeStamp.SampleSerial, resumeStamp.PosePublishSerial = 3, 3
	resumed := begin(next, resumeStamp)
	check(resumed.PublishParams(key, paused))
	if u := update(frame(resumed, resumeStamp)); u.RuntimeFlags&0xe0 != 0x80 || u.Capacity != 18 {
		t.Fatal("暂停重复了已消费的爆发或丢失高水位", u)
	}
	resumeStamp.SampleSerial, resumeStamp.PosePublishSerial = 4, 4
	resumed = begin(resumed, resumeStamp)
	check(resumed.PublishParamsUniformDelta(key, paused, .125))
	if u := update(frame(resumed, resumeStamp)); u.RuntimeFlags&0xe0 != 0x40 || u.Seconds != .125 {
		t.Fatal("恢复真实推进仍保留参数专用标记", u)
	}
	check(resumed.RetireInstance(key))
	if resumed.ModelReferences(key) != 0 || frame(resumed, resumeStamp) != nil || resumed.Cost().ResidentCapacity != 0 {
		t.Fatal("已退休的驻留实例仍占逻辑目录或容量")
	}
	replacement := PRE2ModelKey{"doc", 1, 2}
	newTX, err := process.Begin()
	check(err)
	defer newTX.Abort()
	check(resumed.CloneInstance(replacement, 1, newTX))
	newTX.Commit()
	check(resumed.EnableResidentInstance(replacement))
	replaced := frame(resumed, resumeStamp)
	newIdentity, err := replaced.BorrowEmitter(0)
	check(err)
	if replaced.Catalog() == first.Catalog() || replaced.UpdateCount() != 0 || newIdentity.Generation != 2 ||
		newIdentity.EmitterInstanceID == identity.EmitterInstanceID || update(first) != oldUpdate ||
		update(normalFrame) != normal || frame(sibling, nextStamp).UpdateCount() != 0 {
		t.Fatal("换代沿用了旧目录或修改了已冻结的分支")
	}
}
