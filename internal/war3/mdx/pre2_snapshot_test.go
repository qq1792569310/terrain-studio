package mdx

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"hash"
	"math"
	"reflect"
	"sort"
	"strings"
	"testing"
)

type pre2SnapshotHashProbe struct {
	hash.Hash
	stream []byte
}

func (h *pre2SnapshotHashProbe) Write(v []byte) (int, error) {
	h.stream = append(h.stream, v...)
	return h.Hash.Write(v)
}

func TestPRE2SnapshotBufferedDigestStream(t *testing.T) {
	payload := make([]byte, 4099)
	for i := range payload {
		payload[i] = byte(i*37 + 11)
	}
	for _, chunk := range []int{1, 7, 8, 31, 64, 511, 512, 513, 1027} {
		t.Run(fmt.Sprint(chunk), func(t *testing.T) {
			probe := &pre2SnapshotHashProbe{Hash: sha256.New()}
			h := p2hash{h: probe}
			var want []byte
			u32 := func(v uint32) { want = binary.LittleEndian.AppendUint32(want, v) }
			u64 := func(v uint64) { want = binary.LittleEndian.AppendUint64(want, v) }
			text := func(v string) { u64(uint64(len(v))); want = append(want, v...) }
			for offset := 0; offset < len(payload); offset += chunk {
				end := min(offset+chunk, len(payload))
				h.raw(payload[offset:end])
				want = append(want, payload[offset:end]...)
			}
			h.u32(0x12345678)
			u32(0x12345678)
			h.u64(0x0123456789abcdef)
			u64(0x0123456789abcdef)
			message := strings.Repeat("PRE2/文\x00", 137)
			h.text(message)
			text(message)
			h.text("")
			text("")
			key := PRE2ModelKey{DocID: "样本\x00文档", ModelInstanceID: 0xfedcba9876543210, Generation: 0x1020304050607080}
			h.model(key)
			text(key.DocID)
			u64(key.ModelInstanceID)
			u64(key.Generation)
			particle := PRE2Particle{Position: [3]float32{math.Float32frombits(0x80000000), float32(math.Inf(-1)), math.Float32frombits(0x7fc01234)}, Stage: 0xfedcba98, Velocity: [3]float32{1.25, -7.5, math.MaxFloat32}, Age: .25}
			h.particle(particle)
			for _, v := range particle.Position {
				u32(math.Float32bits(v))
			}
			u32(particle.Stage)
			for _, v := range particle.Velocity {
				u32(math.Float32bits(v))
			}
			u32(math.Float32bits(particle.Age))
			stamp := PRE2ClockStamp{DocID: "冻结", Revision: 1, TerrainOrder: 2, SimulationRevision: 3, SampleSerial: 4, StepSerial: 5, PosePublishSerial: 6, CameraRevision: 7}
			h.stamp(stamp)
			text(stamp.DocID)
			for _, v := range []uint64{1, 2, 3, 4, 5, 6, 7} {
				u64(v)
			}
			if got := h.sum(); got != sha256.Sum256(want) || !bytes.Equal(probe.stream, want) {
				t.Fatal("分块写入改变了独立编码字流或SHA256", got, sha256.Sum256(want))
			}
			if got := h.sum(); got != sha256.Sum256(want) {
				t.Fatal("重复Sum改变了摘要", got)
			}
			h.u32(0x76543210)
			u32(0x76543210)
			if got := h.sum(); got != sha256.Sum256(want) || !bytes.Equal(probe.stream, want) {
				t.Fatal("Sum后追加未保原字流", got)
			}
		})
	}
}

func TestPRE2SnapshotFrozenLiveDirectory(t *testing.T) {
	// 复用公开构造、发布和退休夹具：两个双发射器模型有Live，第三个保持pristine。
	f := r86anPRE2Setup(t, 3)
	full := f.snapshot
	render, err := f.system.SnapshotForRender(PRE2SnapshotInput{Stamp: f.stamp})
	if err != nil || full.EmitterCount() != 6 || render.EmitterCount() != 4 {
		t.Fatal("全量或render冷项目录改变", err, full.EmitterCount())
	}
	ids := make([]uint64, 0, len(f.system.emitters))
	for _, e := range f.system.emitters {
		ids = append(ids, e.id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	if full.Info().Digest != f.system.digest(f.stamp, ids) {
		t.Fatal("全量Snapshot与逻辑摘要入口不一致")
	}
	if render.Info().Digest == full.Info().Digest {
		t.Fatal("render与完整逻辑摘要未区分身份域")
	}
	oldInfo := []PRE2SnapshotInfo{full.Info(), render.Info()}
	oldEntries := make([][]PRE2EmitterSnapshot, 2)
	for n, snapshot := range []*PRE2RenderSnapshot{full, render} {
		for i := 0; i < snapshot.EmitterCount(); i++ {
			e, eerr := snapshot.Emitter(i)
			if eerr != nil {
				t.Fatal(eerr)
			}
			oldEntries[n] = append(oldEntries[n], e)
			borrowed, eerr := snapshot.BorrowEmitter(i)
			if eerr != nil || cap(borrowed.Live) != len(borrowed.Live) {
				t.Fatal("借用Live未精确限制容量", i, eerr)
			}
			if i < 4 {
				if borrowed.ModelInstanceID != uint64(i/2+1) || borrowed.SourceOrdinal != uint32(i%2) || len(borrowed.Live) != 4 || borrowed.Live[0].PoolSlot != 17 || borrowed.Live[3].PoolSlot != 14 {
					t.Fatal("源序、ID或LIFO Live顺序改变", i, borrowed)
				}
				e.Live[0].Particle.Age = 999
				if borrowed.Live[0].Particle.Age == 999 {
					t.Fatal("复制getter与冻结正文共享可写粒子")
				}
				oldEntries[n][i], eerr = snapshot.Emitter(i)
				if eerr != nil {
					t.Fatal(eerr)
				}
			} else if len(borrowed.Live) != 0 {
				t.Fatal("未发布冷模型意外产生Live", borrowed)
			}
		}
	}
	for i := 0; i < render.EmitterCount(); i++ {
		if !reflect.DeepEqual(oldEntries[0][i], oldEntries[1][i]) {
			t.Fatal("render保留项改变了全量正文", i)
		}
	}
	stamp := f.stamp
	stamp.CameraRevision++
	if _, err = f.system.Snapshot(PRE2SnapshotInput{Stamp: stamp}); !errors.Is(err, ErrPRE2Input) {
		t.Fatal("Snapshot接受了非当前完整stamp", err)
	}
	candidate, err := f.system.BeginStep(f.stamp)
	if err != nil {
		t.Fatal(err)
	}
	if err = candidate.Step(.125); err != nil {
		t.Fatal(err)
	}
	if err = f.system.PublishParams(f.keys[1], r13Publish(2, .125)); err != nil {
		t.Fatal(err)
	}
	if err = f.system.PublishParams(f.keys[2], r13Publish(2, 0)); err != nil {
		t.Fatal(err)
	}
	for n, snapshot := range []*PRE2RenderSnapshot{full, render} {
		if snapshot.Info() != oldInfo[n] {
			t.Fatal("克隆推进或原系统发布改写了旧快照身份")
		}
		for i, want := range oldEntries[n] {
			got, eerr := snapshot.Emitter(i)
			if eerr != nil || !reflect.DeepEqual(got, want) {
				t.Fatal("克隆推进或原系统发布改写了旧快照正文", i, eerr)
			}
		}
	}
	allPublished, err := f.system.Snapshot(PRE2SnapshotInput{Stamp: f.stamp})
	if err != nil {
		t.Fatal(err)
	}
	allRendered, err := f.system.SnapshotForRender(PRE2SnapshotInput{Stamp: f.stamp})
	if err != nil || allRendered.EmitterCount() != 6 || allRendered.Info().Digest == allPublished.Info().Digest {
		t.Fatal("未省冷项的render快照漏掉目录或失去独立摘要域", err)
	}
	fullInfo, renderInfo := allPublished.Info(), allRendered.Info()
	fullInfo.Digest, renderInfo.Digest = [32]byte{}, [32]byte{}
	if fullInfo != renderInfo {
		t.Fatal("render分域改变了快照clock身份")
	}
	for i := 0; i < allRendered.EmitterCount(); i++ {
		fullEntry, fullErr := allPublished.Emitter(i)
		renderEntry, renderErr := allRendered.Emitter(i)
		if fullErr != nil || renderErr != nil || !reflect.DeepEqual(fullEntry, renderEntry) {
			t.Fatal("未省冷项的render改变了冻结正文", i, fullErr, renderErr)
		}
	}
}

func TestPRE2SnapshotRenderDigestStream(t *testing.T) {
	// 输入值在摘要调用前固定；独立小端编码不使用产品hasher或快照输出回填预期。
	stamp := PRE2ClockStamp{DocID: "文档\x00", Revision: 0x0102030405060708, TerrainOrder: 2, SimulationRevision: 3, SampleSerial: 4, StepSerial: 5, PosePublishSerial: 6, CameraRevision: 7}
	emitters := []PRE2EmitterSnapshot{
		{DefinitionKey: ClassicDefinitionKey{1, 2, 3, 4, 31: 32}, ModelInstanceID: 11, EmitterInstanceID: 12, Generation: 13, SourceOrdinal: 14, NodeDomain: ClassicNodeDomain(1), VisibilityDomain: PRE2VisibilityDomain(0), NodeWorld: ClassicMatrix48{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12}, SortCenter: [3]float32{-1.25, math.Float32frombits(0x80000000), 3.5}, RuntimeFlags: 0x12345678, Retired: true, Live: []PRE2LiveParticle{
			{PoolSlot: 17, Particle: PRE2Particle{Position: [3]float32{1, 2, 3}, Stage: 4, Velocity: [3]float32{5, 6, 7}, Age: 8}},
			{PoolSlot: 9, Particle: PRE2Particle{Position: [3]float32{10, 11, 12}, Stage: 13, Velocity: [3]float32{14, 15, 16}, Age: 17}},
		}},
		{DefinitionKey: ClassicDefinitionKey{0: 255, 31: 1}, ModelInstanceID: 21, EmitterInstanceID: 22, Generation: 23, SourceOrdinal: 24, NodeDomain: ClassicNodeDomain(0), VisibilityDomain: PRE2VisibilityDomain(1), NodeWorld: classicIdentity48(), SortCenter: [3]float32{25, 26, 27}, RuntimeFlags: 28},
	}
	var stream []byte
	u32 := func(v uint32) { stream = binary.LittleEndian.AppendUint32(stream, v) }
	u64 := func(v uint64) { stream = binary.LittleEndian.AppendUint64(stream, v) }
	f32 := func(v float32) { u32(math.Float32bits(v)) }
	text := func(v string) { u64(uint64(len(v))); stream = append(stream, v...) }
	text("V3-PRE2-RENDER-1\x00")
	text(stamp.DocID)
	for _, v := range []uint64{0x0102030405060708, 2, 3, 4, 5, 6, 7} {
		u64(v)
	}
	u64(2)
	for _, e := range emitters {
		stream = append(stream, e.DefinitionKey[:]...)
		u64(e.ModelInstanceID)
		u64(e.EmitterInstanceID)
		u64(e.Generation)
		u32(e.SourceOrdinal)
		u32(uint32(e.NodeDomain))
		u32(uint32(e.VisibilityDomain))
		for _, v := range e.NodeWorld {
			f32(v)
		}
		for _, v := range e.SortCenter {
			f32(v)
		}
		u32(e.RuntimeFlags)
		retired := uint32(0)
		if e.Retired {
			retired = 1
		}
		u32(retired)
		u64(uint64(len(e.Live)))
		for _, live := range e.Live {
			u32(live.PoolSlot)
			for _, v := range live.Particle.Position {
				f32(v)
			}
			u32(live.Particle.Stage)
			for _, v := range live.Particle.Velocity {
				f32(v)
			}
			f32(live.Particle.Age)
		}
	}
	snapshot := &PRE2RenderSnapshot{emitters: emitters}
	if got, want := snapshot.renderDigest(stamp), sha256.Sum256(stream); got != want {
		t.Fatal("render独立域未完整覆盖固定输入字流", got, want)
	}
}

func TestPRE2SnapshotRenderDigestScope(t *testing.T) {
	f := r86anPRE2Setup(t, 3)
	before, err := f.system.SnapshotForRender(PRE2SnapshotInput{Stamp: f.stamp})
	if err != nil {
		t.Fatal(err)
	}
	candidate, err := f.system.WarmClone()
	if err != nil {
		t.Fatal(err)
	}
	// 私有池来自上述公开构造和发布；先取得独占小头并分离真实池，再改动未被Live消费的续态。
	e := candidate.writableEmitter(candidate.getModel(f.keys[1]).emitters[0])
	candidate.detachPool(e)
	e.random.value++
	candidate.aux.indices++
	freeBottom := len(e.slots) - 1
	e.particles[e.slots[freeBottom]].Age = 123
	e.slots[freeBottom], e.slots[freeBottom-1] = e.slots[freeBottom-1], e.slots[freeBottom]
	tx, err := f.process.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Abort()
	if err = candidate.CloneInstance(PRE2ModelKey{DocID: "其它文档", ModelInstanceID: 100, Generation: 2}, 1, tx); err != nil {
		t.Fatal(err)
	}
	tx.Commit()
	hidden, err := candidate.SnapshotForRender(PRE2SnapshotInput{Stamp: f.stamp})
	if err != nil || hidden.Info() != before.Info() {
		t.Fatal("隐藏续态或其它文档改变了render摘要", err)
	}
	full, err := candidate.Snapshot(PRE2SnapshotInput{Stamp: f.stamp})
	if err != nil || full.Info().Digest == f.snapshot.Info().Digest {
		t.Fatal("完整Snapshot丢失了隐藏续态诊断", err)
	}
	for i := 0; i < before.EmitterCount(); i++ {
		want, _ := before.Emitter(i)
		got, eerr := hidden.Emitter(i)
		if eerr != nil || !reflect.DeepEqual(got, want) {
			t.Fatal("隐藏续态修改了冻结正文", i, eerr)
		}
	}
	e.particles[e.live[0]].Age += .125
	visible, err := candidate.SnapshotForRender(PRE2SnapshotInput{Stamp: f.stamp})
	if err != nil || visible.Info().Digest == hidden.Info().Digest {
		t.Fatal("实际Live正文未进入render摘要", err)
	}
	stamp := f.stamp
	stamp.SampleSerial++
	advanced, err := candidate.BeginStep(stamp)
	if err != nil {
		t.Fatal(err)
	}
	stamped, err := advanced.SnapshotForRender(PRE2SnapshotInput{Stamp: stamp})
	if err != nil || stamped.Info().Digest == visible.Info().Digest {
		t.Fatal("完整stamp未进入render摘要", err)
	}
}

func TestPRE2SnapshotForRenderModelsSelection(t *testing.T) {
	// 公开夹具有退休尾、两个已发布模型和一个pristine模型，池与目录均由真实入口形成。
	f := r86anPRE2Setup(t, 4)
	take := func(models []PRE2ModelKey) *PRE2RenderSnapshot {
		t.Helper()
		snapshot, err := f.system.SnapshotForRenderModels(PRE2SnapshotInput{Stamp: f.stamp}, models)
		if err != nil {
			t.Fatal(err)
		}
		return snapshot
	}
	all, err := f.system.SnapshotForRender(PRE2SnapshotInput{Stamp: f.stamp})
	if err != nil || all.EmitterCount() != 6 {
		t.Fatal("公开夹具未形成完整render目录", err)
	}
	single := take([]PRE2ModelKey{f.keys[1]})
	if single.EmitterCount() != 2 {
		t.Fatal("单模型选择没有保留两个源发射器")
	}
	oldInfo := single.Info()
	oldEntries := make([]PRE2EmitterSnapshot, 2)
	for i := range oldEntries {
		oldEntries[i], err = single.Emitter(i)
		want, wantErr := all.Emitter(i + 2)
		borrowed, borrowErr := single.BorrowEmitter(i)
		if err != nil || wantErr != nil || borrowErr != nil || !reflect.DeepEqual(oldEntries[i], want) || cap(borrowed.Live) != len(borrowed.Live) {
			t.Fatal("选择项与全render正文不同或借用容量越界", i, err, wantErr, borrowErr)
		}
	}
	forward := take([]PRE2ModelKey{f.keys[1], f.keys[2]})
	reverse := take([]PRE2ModelKey{f.keys[2], f.keys[1]})
	if forward.EmitterCount() != 4 || reverse.Info() != forward.Info() {
		t.Fatal("输入模型顺序影响有序目录或摘要")
	}
	for i := 0; i < 4; i++ {
		first, _ := forward.Emitter(i)
		second, _ := reverse.Emitter(i)
		want, _ := all.Emitter(i + 2)
		if !reflect.DeepEqual(first, want) || !reflect.DeepEqual(second, want) {
			t.Fatal("选择项未按EmitterInstanceID保持源序", i)
		}
	}
	// 空快照的预期从输入stamp独立编码，保同render域且不借全Doc摘要。
	tag := "V3-PRE2-RENDER-1\x00"
	stream := binary.LittleEndian.AppendUint64(nil, uint64(len(tag)))
	stream = append(stream, tag...)
	stream = binary.LittleEndian.AppendUint64(stream, uint64(len(f.stamp.DocID)))
	stream = append(stream, f.stamp.DocID...)
	for _, v := range []uint64{f.stamp.Revision, f.stamp.TerrainOrder, f.stamp.SimulationRevision, f.stamp.SampleSerial, f.stamp.StepSerial, f.stamp.PosePublishSerial, f.stamp.CameraRevision, 0} {
		stream = binary.LittleEndian.AppendUint64(stream, v)
	}
	wantEmpty := PRE2SnapshotInfo{DocID: f.stamp.DocID, Revision: f.stamp.Revision, TerrainOrder: f.stamp.TerrainOrder, SimulationRevision: f.stamp.SimulationRevision, SampleSerial: f.stamp.SampleSerial, StepSerial: f.stamp.StepSerial, PosePublishSerial: f.stamp.PosePublishSerial, CameraRevision: f.stamp.CameraRevision, Digest: sha256.Sum256(stream)}
	for _, models := range [][]PRE2ModelKey{nil, {}, {f.keys[3]}} {
		empty := take(models)
		if empty.EmitterCount() != 0 || empty.Info() != wantEmpty {
			t.Fatal("空选择或pristine选择未形成完整stamp的空render快照", empty.Info())
		}
	}
	otherDoc, otherGeneration, missing := f.keys[1], f.keys[1], f.keys[1]
	otherDoc.DocID = "其它文档"
	otherGeneration.Generation++
	missing.ModelInstanceID = 100
	for _, tc := range []struct {
		name   string
		models []PRE2ModelKey
	}{
		{"异Doc", []PRE2ModelKey{otherDoc}},
		{"异代", []PRE2ModelKey{otherGeneration}},
		{"重复", []PRE2ModelKey{f.keys[1], f.keys[1]}},
		{"不存在", []PRE2ModelKey{f.keys[1], missing}},
		{"已退休", []PRE2ModelKey{f.keys[1], f.keys[0]}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, selectErr := f.system.SnapshotForRenderModels(PRE2SnapshotInput{Stamp: f.stamp}, tc.models)
			if got != nil || !errors.Is(selectErr, ErrPRE2Input) {
				t.Fatal("非法选择没有拒绝或泄漏了半快照", selectErr)
			}
		})
	}
	unchanged, err := f.system.Snapshot(PRE2SnapshotInput{Stamp: f.stamp})
	if err != nil || unchanged.Info() != f.snapshot.Info() {
		t.Fatal("选择入口改写了完整运行态", err)
	}
	oldUnselected, _ := all.Emitter(4)
	if err = f.system.Step(.125); err != nil {
		t.Fatal(err)
	}
	if err = f.system.PublishParams(f.keys[2], r13Publish(2, .125)); err != nil {
		t.Fatal(err)
	}
	returned := take([]PRE2ModelKey{f.keys[2]})
	latest, err := returned.Emitter(0)
	if err != nil || len(latest.Live) != 5 || latest.Live[0].Particle.Age <= oldUnselected.Live[0].Particle.Age {
		t.Fatal("未选模型没有持续步进、出生并返回最新Live", err)
	}
	if single.Info() != oldInfo {
		t.Fatal("运行态后续步进改写了旧选择快照身份")
	}
	for i, want := range oldEntries {
		got, getErr := single.Emitter(i)
		if getErr != nil || !reflect.DeepEqual(got, want) {
			t.Fatal("运行态后续步进改写了旧选择快照正文", i, getErr)
		}
	}
}
