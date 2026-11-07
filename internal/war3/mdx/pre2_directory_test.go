package mdx

import (
	"slices"
	"testing"
	"unsafe"
)

func TestPRE2DirectoryGrowthAndWarmCopy(t *testing.T) {
	system := r13System(t)
	var directory []uint64
	changes := 0
	for id := uint64(1); id <= 4096; id++ {
		before, length := unsafe.SliceData(directory), len(directory)
		if err := system.reserveDirectory(&directory, 1); err != nil || len(directory) != length || cap(directory) < length+1 {
			t.Fatal("目录预留改变长度或未提供追加空间", id, err)
		}
		reserved := unsafe.SliceData(directory)
		if reserved != before {
			changes++
		}
		directory = append(directory, id)
		if unsafe.SliceData(directory) != reserved {
			t.Fatal("追加未使用目录刚预留的容量", id)
		}
	}
	if len(directory) != 4096 || changes == 0 || changes > 32 {
		t.Fatal("目录未按摊还增长保留4096个ID", len(directory), changes)
	}
	for i, id := range directory {
		if id != uint64(i+1) {
			t.Fatal("扩容改变顺序ID", i, id)
		}
	}

	f := r86anPRE2Setup(t, 3)
	source, cost := f.system, f.system.Cost()
	// 私有目录来自pre2_runtime.go；R86an公开构造形成原型1/2、模型3..8及真实退休尾。
	want := [][]uint64{{1, 2, 8, 7}, {6, 5}, {3, 4}}
	var sourceCaps [3]int
	for i, dir := range []*[]uint64{&source.held, &source.active, &source.retired} {
		if !slices.Equal(*dir, want[i]) {
			t.Fatal("公开夹具未形成事前held/active/retired目录", i, *dir)
		}
		if err := source.reserveDirectory(dir, 16); err != nil || cap(*dir) <= len(*dir) {
			t.Fatal("真实目录未保留未使用容量", i, err)
		}
		sourceCaps[i] = cap(*dir)
	}
	first, err := source.WarmClone()
	if err != nil {
		t.Fatal(err)
	}
	sibling, err := source.WarmClone()
	if err != nil {
		t.Fatal(err)
	}
	for i, dir := range [][]uint64{source.held, source.active, source.retired} {
		if cap(dir) != sourceCaps[i] || !slices.Equal(dir, want[i]) {
			t.Fatal("暖拷贝改写了源目录的容量或内容", i)
		}
	}
	for _, clone := range []*PRE2System{first, sibling} {
		if clone.Cost() != cost {
			t.Fatal("目录容量变化改变了数量统计")
		}
		r113PRE2Unchanged(t, clone, f.snapshot)
		for i, dir := range [][]uint64{clone.held, clone.active, clone.retired} {
			if !slices.Equal(dir, want[i]) || cap(dir) != len(dir) {
				t.Fatal("暖候选没有只复制有效目录或改变了ID顺序", i, dir, cap(dir))
			}
		}
	}
	for _, dir := range [][]uint64{first.held, first.active, first.retired} {
		dir[0], dir[1] = dir[1], dir[0]
	}
	r113PRE2Unchanged(t, source, f.snapshot)
	r113PRE2Unchanged(t, sibling, f.snapshot)
	firstBefore := r113PRE2Snapshot(t, first)
	if err = source.RetireInstance(f.keys[1]); err != nil {
		t.Fatal(err)
	}
	if err = source.ReleasePrototype(1); err != nil {
		t.Fatal(err)
	}
	r113PRE2Unchanged(t, first, firstBefore)
	r113PRE2Unchanged(t, sibling, f.snapshot)

	empty, err := NewPRE2System(PRE2SystemOptions{Density: 1})
	if err != nil {
		t.Fatal(err)
	}
	// 先覆盖真实nil三列，再覆盖len0但有预留容量的三列；暖拷贝均返回非nil空切片。
	for _, extra := range []int{0, 16} {
		for _, dir := range []*[]uint64{&empty.held, &empty.active, &empty.retired} {
			if err = empty.reserveDirectory(dir, extra); err != nil {
				t.Fatal(err)
			}
		}
		clone, cloneErr := empty.WarmClone()
		if cloneErr != nil {
			t.Fatal(cloneErr)
		}
		for _, dir := range [][]uint64{clone.held, clone.active, clone.retired} {
			if dir == nil || len(dir) != 0 || cap(dir) != 0 {
				t.Fatal("空目录暖拷贝未保非nil空切片及零容量", extra, dir, cap(dir))
			}
		}
	}
}
