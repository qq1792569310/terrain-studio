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

func (h *pre2SnapshotHashProbe) Reset() {
	h.Hash.Reset()
	h.stream = h.stream[:0]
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
			h.text("待丢弃的缓冲尾")
			h.reset()
			h.raw(payload[:32])
			if got := h.sum(); got != sha256.Sum256(payload[:32]) || !bytes.Equal(probe.stream, payload[:32]) {
				t.Fatal("Reset保留了此前的缓冲正文", got)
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
	for id := range f.system.emitters {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	if full.Info().Digest != f.system.digest(f.stamp, ids) {
		t.Fatal("全量Snapshot与逻辑摘要入口不一致")
	}
	fullDigest := full.Info().Digest
	wantRenderStream := append([]byte(nil), fullDigest[:]...)
	tag := "KKWE-PRE2-RENDER-COLD-1\x00"
	wantRenderStream = binary.LittleEndian.AppendUint64(wantRenderStream, uint64(len(tag)))
	wantRenderStream = append(wantRenderStream, tag...)
	wantRenderStream = binary.LittleEndian.AppendUint64(wantRenderStream, 4)
	for i := 0; i < 4; i++ {
		e, eerr := render.BorrowEmitter(i)
		if eerr != nil {
			t.Fatal(eerr)
		}
		wantRenderStream = binary.LittleEndian.AppendUint64(wantRenderStream, e.EmitterInstanceID)
	}
	if render.Info().Digest != sha256.Sum256(wantRenderStream) {
		t.Fatal("render冷项目录包装字流改变")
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
	if err != nil || allRendered.EmitterCount() != 6 || allRendered.Info() != allPublished.Info() {
		t.Fatal("未省冷项的render快照额外包装了摘要或漏掉目录", err)
	}
}
