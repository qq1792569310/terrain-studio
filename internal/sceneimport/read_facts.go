package sceneimport

import "strings"

// readFact 是同一次准备里某成员一次真实读取的来源记录。
// 地图原包与客户端归档在一次准备内只读不变：同名、同实际来源、同长度的再次读取必是同一正文，
// 沿用已算的SHA，不再整段重算。分叉importer共享同一张表；表随importer结束，不跨准备继承。
type readFact struct {
	origin string
	bytes  int
	source ResourceSource
}

// recordRead 与record登记相同的来源记录；同次准备内重复读取同一成员时只省SHA计算。
func (i *importer) recordRead(name, origin string, data []byte) {
	key := strings.ToLower(strings.ReplaceAll(strings.TrimSpace(name), "/", `\`))
	if f, ok := i.readFacts[key]; ok && f.origin == origin && f.bytes == len(data) {
		if i.sources == nil {
			i.sources = map[string]ResourceSource{}
		}
		i.sources[key] = f.source
		return
	}
	i.record(name, origin, data)
	if i.readFacts != nil {
		i.readFacts[key] = readFact{origin, len(data), i.sources[key]}
	}
}
