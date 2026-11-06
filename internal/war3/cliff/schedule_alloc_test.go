package cliff

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"math"
	"reflect"
	"testing"
)

func TestR86ajScheduleChunkEncoding(t *testing.T) {
	v := ChunkSchedule{
		ID: ChunkID(0x78563412), Dirty: 0xa1b2, Flags: 0xc3, LastUse: 0x0f1e2d3c,
		StoredBounds: AABB{
			Min: Vec3{math.Float32frombits(0x80000000), math.Float32frombits(1), math.Float32frombits(0x7fc12345)},
			Max: Vec3{math.Float32frombits(0xff800000), 1, math.Float32frombits(0x80000001)},
		},
		PendingAuthorOrder: 0x0123456789abcdef,
	}
	for i := 0; i < 32; i++ {
		v.BuiltPaletteKey[i], v.ExecutedWPMKey[i] = byte(i), byte(i+32)
		v.StoredBoundsKey[i], v.CacheKey[i] = byte(i+64), byte(i+96)
	}
	// 事前字面预期：原字段顺序、LE整数及六个F32Bits，不从新编码器回填。
	gold, err := hex.DecodeString(
		"12345678b2a10000c33c2d1e0f" +
			"000102030405060708090a0b0c0d0e0f101112131415161718191a1b1c1d1e1f" +
			"202122232425262728292a2b2c2d2e2f303132333435363738393a3b3c3d3e3f" +
			"404142434445464748494a4b4c4d4e4f505152535455565758595a5b5c5d5e5f" +
			"606162636465666768696a6b6c6d6e6f707172737475767778797a7b7c7d7e7f" +
			"00000080010000004523c17f000080ff0000803f01000080" +
			"efcdab896745230100")
	if err != nil || len(gold) != 174 {
		t.Fatal("固定编码预期无效", len(gold), err)
	}
	for _, present := range []bool{false, true} {
		v.CachePresent = present
		want := bytes.Clone(gold)
		if present {
			want[173] = 1
		}
		var storage [3 + 174]byte
		prefix := []byte{0xa5, 0, 0xff}
		copy(storage[:], prefix)
		got := scheduleChunkBytes(storage[:3], v)
		if !bytes.Equal(got[:3], prefix) || !bytes.Equal(got[3:], want) {
			t.Fatalf("固定174B或追加前缀改变：cache=%t got=%x want=%x", present, got, want)
		}
	}
	var storage [174]byte
	if got := scheduleChunkBytes(storage[:0], ChunkSchedule{}); !bytes.Equal(got, make([]byte, 174)) {
		t.Fatal("零值块正文不是固定174个零字节")
	}
}

func TestBindSchedulePathingPageBatchIdentity(t *testing.T) {
	s, _, _ := r10TopologyFixture(t, 69, 69, 14, false, 1, true)
	cold, err := ColdSchedule(s, rlimits())
	if err != nil {
		t.Fatal(err)
	}
	keys := make(map[ChunkID]Key)
	for _, c := range cold.ScheduleChunks() {
		keys[c.ID] = Key{byte(c.ID), byte(uint32(c.ID) >> 8), 0x71}
	}
	p := SchedulePatch{Next: cold, Surface: HeightPatch{Next: cold}, Before: cold.ScheduleInfo(), After: cold.ScheduleInfo()}
	for _, binding := range []map[ChunkID]Key{nil, keys, {0: {9}, 255: {8}, 256: {7}, 288: {6}}} {
		held, info, schedule := p.Next, p.Next.Info(), p.Next.ScheduleInfo()
		chunks := held.ScheduleChunks()
		// 参考沿用未改的逐项COW写入；逐页实现必须产生完全相同的正文及身份。
		reference := held.Clone()
		root := *reference.schedule
		reference.schedule = &root
		for id, key := range binding {
			v := pageGet(root.chunks, uint32(id))
			v.ExecutedWPMKey = key
			scheduleSet(&root, v)
			reference.executedWPM = pageSet(reference.executedWPM, uint32(id), key, keyBytes)
		}
		reference.refreshTopologyCost()
		sealScheduleCoverage(reference)
		got := BindSchedulePathing(p, binding)
		if got.Next.Info() != reference.Info() || got.After != reference.ScheduleInfo() || !reflect.DeepEqual(got.Next.ScheduleChunks(), reference.ScheduleChunks()) || pageKey(got.Next.executedWPM) != pageKey(reference.executedWPM) {
			t.Fatal("批量寻路绑定改变正文、执行键或调度身份")
		}
		if got.Surface.Next != got.Next || got.Before != p.Before || got.After.Order != schedule.Order || got.After.Tick != schedule.Tick || got.Next.schedule.writer != nil {
			t.Fatal("绑定改变同体根、顺序或泄漏私有写权")
		}
		if held.Info() != info || held.ScheduleInfo() != schedule || !reflect.DeepEqual(held.ScheduleChunks(), chunks) {
			t.Fatal("后续绑定写穿旧根")
		}
		p = got
	}
}

func TestR86ajSchedulePageEpochKeys(t *testing.T) {
	a := ChunkSchedule{ID: 255, Dirty: 0x8000, LastUse: 3, PendingAuthorOrder: 9}
	aAgain := a
	aAgain.LastUse = 5
	b := ChunkSchedule{ID: 256, Dirty: 0x0100, Flags: 3, LastUse: 4, CachePresent: true}
	aClean := ChunkSchedule{ID: 255, Flags: 3, LastUse: 7, BuiltPaletteKey: Key{9}, CacheKey: Key{8}, PendingAuthorOrder: 9, CachePresent: true}
	aUpdated := aClean
	aUpdated.LastUse = 11
	bClean := ChunkSchedule{ID: 256, Flags: 3, LastUse: 8, CachePresent: true}
	// 冻结正文仅按声明偏移给字面字节；页参考使用未改的pageSet/pageInstall。
	aBytes := make([]byte, 174)
	aBytes[0], aBytes[5], aBytes[9], aBytes[165] = 255, 0x80, 3, 9
	aAgainBytes := bytes.Clone(aBytes)
	aAgainBytes[9] = 5
	bBytes := make([]byte, 174)
	bBytes[1], bBytes[5], bBytes[8], bBytes[9], bBytes[173] = 1, 1, 3, 4, 1
	aCleanBytes := make([]byte, 174)
	aCleanBytes[0], aCleanBytes[8], aCleanBytes[9] = 255, 3, 7
	aCleanBytes[13], aCleanBytes[109], aCleanBytes[165], aCleanBytes[173] = 9, 8, 9, 1
	aUpdatedBytes := bytes.Clone(aCleanBytes)
	aUpdatedBytes[9] = 11
	bCleanBytes := bytes.Clone(bBytes)
	bCleanBytes[5], bCleanBytes[9] = 0, 8
	gold := map[ChunkSchedule][]byte{
		{}: make([]byte, 174), a: aBytes, aAgain: aAgainBytes, b: bBytes,
		aClean: aCleanBytes, aUpdated: aUpdatedBytes, bClean: bCleanBytes,
	}
	encode := func(v ChunkSchedule) []byte {
		body, ok := gold[v]
		if !ok {
			t.Fatal("独立页参考遇到未声明块值", v)
		}
		return body
	}
	for _, private := range []bool{false, true} {
		name := "逐次COW"
		if private {
			name = "私有epoch"
		}
		t.Run(name, func(t *testing.T) {
			root := scheduleRoot{}
			writer := scheduleWriter{}
			if private {
				root.writer = &writer
			}
			var expectedChunks *pageNode[ChunkSchedule]
			var expectedPending *pageNode[Key]
			var frozen scheduleRoot
			var frozenChunkKey, frozenPendingKey Key
			var sameEpochCopied uint64
			for i, step := range []struct {
				value   ChunkSchedule
				pending uint32
			}{{a, 1}, {b, 2}, {aAgain, 2}, {aClean, 1}, {aUpdated, 1}, {bClean, 0}} {
				if i == 3 {
					// 来源：schedule.go freezeStage复制root并撤销writer写权，原Stage继续持旧页。
					frozen = root
					frozen.writer = nil
					frozenChunkKey, frozenPendingKey = pageKey(frozen.chunks), pageKey(frozen.pendingPages)
					writer.freeze()
				}
				beforeCopied := root.copied
				scheduleSet(&root, step.value)
				if private {
					// 私有页键延到读前补算；生产路径在重建票据与封口前flush，owned仍逐次维护。
					writer.flush()
				}
				expectedChunks = pageSet(expectedChunks, uint32(step.value.ID), step.value, encode)
				var pending Key
				if step.value.Dirty != 0 {
					pending = sha256.Sum256(encode(step.value))
				}
				expectedPending = pageSet(expectedPending, uint32(step.value.ID), pending, keyBytes)
				if pageKey(root.chunks) != pageKey(expectedChunks) || pageKey(root.pendingPages) != pageKey(expectedPending) || root.pendingCount != step.pending {
					t.Fatal("叶/目录/pending键或实际pending计数改变", i, root.pendingCount, step.pending)
				}
				if pageOwned(root.chunks) != pageOwned(expectedChunks) || pageOwned(root.pendingPages) != pageOwned(expectedPending) {
					t.Fatal("编码缓冲改变自有页计量", i)
				}
				if private {
					// 来源：scheduleSet把同笔真实私页分配同时累计到copied和writer.allocated。
					if writer.allocated != root.copied {
						t.Fatal("分配/复制累计口径改变", i, writer.allocated, root.copied)
					}
					if i == 0 && root.copied != pageOwned(root.chunks)+pageOwned(root.pendingPages) {
						t.Fatal("首笔私有页计量不等独立页自有量")
					}
					if i == 1 || i == 3 {
						sameEpochCopied = root.copied
					}
					if (i == 2 || i == 4) && root.copied != sameEpochCopied {
						t.Fatal("同epoch同叶重复修改误复制正文", i)
					}
					if i == 3 && root.copied <= beforeCopied {
						t.Fatal("freeze后复用旧Stage写权")
					}
				}
				if i >= 3 && (pageKey(frozen.chunks) != frozenChunkKey || pageKey(frozen.pendingPages) != frozenPendingKey || pageGet(frozen.chunks, 255) != aAgain || pageGet(frozen.chunks, 256) != b) {
					t.Fatal("后续编码或写页覆盖已封Stage", i)
				}
			}
			var chunks [256]ChunkSchedule
			chunks[255] = aClean
			installed := pageInstall[ChunkSchedule](nil, 0, &chunks, 24, encode)
			written := pageSet[ChunkSchedule](nil, 255, aClean, encode)
			if pageKey(installed) != pageKey(written) || pageOwned(installed) != pageOwned(written) {
				t.Fatal("整页冷安装与逐项COW的字节/自有量不同")
			}
		})
	}
}
