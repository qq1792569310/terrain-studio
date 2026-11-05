package cliff

import "testing"

var r86ajScheduleBenchKey Key

func BenchmarkR86ajScheduleEpoch(b *testing.B) {
	// 来源：schedule.go首Build逐块freeze后写resident，末尾才建cache；只量该键/页周转。
	base := scheduleRoot{}
	for id := ChunkID(0); id < 256; id++ {
		x, y := float32(id%16)*512, float32(id/16)*512
		scheduleSet(&base, ChunkSchedule{ID: id, Dirty: 0x8000, StoredBoundsKey: Key{byte(id), 0x11}, StoredBounds: AABB{Min: Vec3{x, y, -128}, Max: Vec3{x + 512, y + 512, 256}}})
	}
	palette := Key{0x22}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		root := base
		writer := scheduleWriter{}
		root.writer = &writer
		root.copied = 0
		for id := ChunkID(0); id < 256; id++ {
			v := pageGet(root.chunks, uint32(id))
			v.Flags |= 2
			v.Dirty = 0
			v.BuiltPaletteKey = palette
			scheduleSet(&root, v)
			writer.freeze()
			v.Flags |= 1
			v.LastUse = root.tick
			scheduleSet(&root, v)
		}
		root.tick++
		for id := ChunkID(0); id < 256; id++ {
			v := pageGet(root.chunks, uint32(id))
			v.CachePresent = true
			v.CacheKey = Key{byte(id), 0x33}
			scheduleSet(&root, v)
		}
		writer.freeze()
		root.writer = nil
		r86ajScheduleBenchKey = pageKey(root.chunks)
	}
}
