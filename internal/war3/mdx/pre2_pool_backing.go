package mdx

import "unsafe"

// pre2_types.go的经典粒子是32字节、4字节对齐且无Go指针的八字布局。
// 每池独占一个数值块；两段视图的完整容量不重叠，沿原受信容量边界分配。
func newPRE2Pool(length, capacity int) ([]PRE2Particle, []uint32) {
	backing := make([]uint32, capacity*9)
	particles := unsafe.Slice((*PRE2Particle)(unsafe.Pointer(unsafe.SliceData(backing))), capacity)
	return particles[:length:capacity], backing[capacity*8 : capacity*8+length : capacity*9]
}
