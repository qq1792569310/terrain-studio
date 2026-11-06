package editdoc

// groundIndexUsed按当前作者点byte4低4位统计被引用的地面表下标。原表头无点引用的未知行
// （如Nighthaven的CAc2）不要求寻路/材质规则；保存仍按原表头字节写回。
func (d *Document) groundIndexUsed() [16]bool {
	var used [16]bool
	for i := 0; i < int(d.terrain.Width)*int(d.terrain.Height); i++ {
		used[d.pointValue(i)[4]&15] = true
	}
	return used
}
