package mdx

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"slices"
	"testing"
)

func TestPRE2SlotDirectoryLegacySequence(t *testing.T) {
	source, key := r113PRE2Setup(t, r13PRE2Source(1, "", "", nil), 1, .5)
	before := r113PRE2Snapshot(t, source)
	candidate, err := source.WarmClone()
	if err != nil {
		t.Fatal(err)
	}
	sibling, err := source.WarmClone()
	if err != nil {
		t.Fatal(err)
	}
	id := candidate.getModel(key).emitters[0]
	e := candidate.getEmitter(id)
	// 原R13公开输入固定生成18槽、17..14四个live；参考继续保留旧双目录算法。
	live := []uint32{17, 16, 15, 14}
	free := make([]uint32, 14)
	for i := range free {
		free[i] = uint32(i)
	}
	// 第十六批容量合同只取消多余尾段，槽序与free参考仍沿原输入。
	poolLen, poolCap := 18, 18
	check := func(stage string) {
		t.Helper()
		if len(e.particles) != poolLen || cap(e.particles) != poolCap || !slices.Equal(e.live, live) || !slices.Equal(r13PRE2Free(e), free) {
			t.Fatal(stage, "单目录改变了旧粒子容量、live或free顺序", e.live, r13PRE2Free(e))
		}
		// 独立编码旧live/free逻辑尾；不从新物理目录回填参考栈或摘要预期。
		var tail []byte
		for _, directory := range [][]uint32{live, free} {
			tail = binary.LittleEndian.AppendUint64(tail, uint64(len(directory)))
			for _, slot := range directory {
				tail = binary.LittleEndian.AppendUint32(tail, slot)
			}
		}
		probe := &pre2SnapshotHashProbe{Hash: sha256.New()}
		h := p2hash{h: probe}
		candidate.writeLogicalDigest(&h, candidate.stamp, []uint64{candidate.prototypes[1].emitters[0], id})
		h.flush()
		if !bytes.HasSuffix(probe.stream, tail) {
			t.Fatal(stage, "完整摘要没有保旧双目录字流")
		}
		r113PRE2Unchanged(t, source, before)
		r113PRE2Unchanged(t, sibling, before)
	}
	check("初始")
	// 私有粒子来自公开池；分离后仅改Age，触发原swap-last/revisit死亡路径。
	e = candidate.writableEmitter(id)
	candidate.detachPool(e)
	e.flags = 0x800
	e.particles[17].Age, e.particles[15].Age = 2, 2
	if err = candidate.stepEmitter(e, .25); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < len(live); {
		if live[i] == 17 || live[i] == 15 {
			free = append(free, live[i])
			live[i] = live[len(live)-1]
			live = live[:len(live)-1]
			continue
		}
		i++
	}
	check("死亡回填")
	e.parameters.rate = 100
	if err = candidate.ensurePool(e); err != nil {
		t.Fatal(err)
	}
	// 原两次f32落点仍为230槽，第十六批容量同为230；新增free仍按18..229压到旧栈顶。
	for slot := poolLen; slot < 230; slot++ {
		free = append(free, uint32(slot))
	}
	poolLen, poolCap = 230, 230
	check("带旧free增长")
	if spawned, spawnErr := candidate.spawnCount(e, 3, 0); spawnErr != nil || spawned != 3 {
		t.Fatal("增长后出生失败", spawned, spawnErr)
	}
	for range 3 {
		live = append(live, free[len(free)-1])
		free = free[:len(free)-1]
	}
	check("增长后LIFO出生")
	again, err := before.Emitter(0)
	if err != nil || len(again.Live) != 4 || again.Live[0].PoolSlot != 17 || again.Live[3].PoolSlot != 14 || before.Info() != r113PRE2Snapshot(t, source).Info() {
		t.Fatal("候选操作改写了旧冻结消费者", err)
	}
}
