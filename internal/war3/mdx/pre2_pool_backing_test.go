package mdx

import (
	"testing"
	"unsafe"
)

// 保留分配产物以强制逃逸，避免把栈上消除当成每池一次分配。
var pre2PoolBackingAllocationSink struct {
	particles []PRE2Particle
	slots     []uint32
}

func TestPRE2PoolSharedBacking(t *testing.T) {
	// 私有视图来自pre2_pool_backing.go；固定布局来自pre2_types.go的经典粒子定义。
	if unsafe.Sizeof(PRE2Particle{}) != 32 || unsafe.Alignof(PRE2Particle{}) != 4 {
		t.Fatal("经典粒子不再是32字节、4字节对齐布局")
	}
	wantParticle := PRE2Particle{Position: [3]float32{1, 2, 3}, Stage: 0x10203040, Velocity: [3]float32{-4, -5, -6}, Age: 7.5}
	// 第十六批容量合同新增非2次幂的18槽整容量输入，仍核两段完整边界。
	for _, size := range [][2]int{{0, 0}, {0, 4}, {3, 4}, {4, 4}, {18, 18}} {
		length, capacity := size[0], size[1]
		particles, slots := newPRE2Pool(length, capacity)
		if particles == nil || slots == nil || len(particles) != length || len(slots) != length || cap(particles) != capacity || cap(slots) != capacity {
			t.Fatal("单块池改变了零长读面或两列长度容量", size, len(particles), cap(particles), len(slots), cap(slots))
		}
		if capacity == 0 {
			continue
		}
		if unsafe.Pointer(unsafe.SliceData(slots)) != unsafe.Add(unsafe.Pointer(unsafe.SliceData(particles)), capacity*32) {
			t.Fatal("槽列没有紧接完整容量的粒子列", size)
		}
		fullParticles, fullSlots := particles[:capacity], slots[:capacity]
		for i := range capacity {
			if fullParticles[i] != (PRE2Particle{}) || fullSlots[i] != 0 {
				t.Fatal("新池完整容量没有清零", size, i)
			}
			fullParticles[i] = wantParticle
		}
		for i := range capacity {
			fullSlots[i] = 0xa0b0c000 + uint32(i)
		}
		for i := range capacity {
			if fullParticles[i] != wantParticle || fullSlots[i] != 0xa0b0c000+uint32(i) {
				t.Fatal("两列完整容量的写入发生重叠", size, i)
			}
		}
		otherParticles, otherSlots := newPRE2Pool(length, capacity)
		if unsafe.SliceData(otherParticles) == unsafe.SliceData(particles) || unsafe.SliceData(otherSlots) == unsafe.SliceData(slots) {
			t.Fatal("不同池复用了同一个可写数值块", size)
		}
	}
	defer func() {
		pre2PoolBackingAllocationSink.particles = nil
		pre2PoolBackingAllocationSink.slots = nil
	}()
	if allocations := testing.AllocsPerRun(10, func() {
		pre2PoolBackingAllocationSink.particles, pre2PoolBackingAllocationSink.slots = newPRE2Pool(18, 32)
	}); allocations != 1 {
		t.Fatal("每池未保持一次实际堆分配", allocations)
	}
}
