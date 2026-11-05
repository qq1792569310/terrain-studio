package sceneimport

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"math"
	"path"
	"strings"
	"sync"

	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/slk"
)

// 同时解码的地表数；读取仍经客户端锁串行，只有解码并行。队列不缓冲：在途正文至多worker数+1份。
const groundPrefetchWorkers = 2

type groundPrefetchReader interface {
	ReadSource(string) ([]byte, string, error)
}

// groundPrefetch 在冷Open主线程到达之前并行完整解码地表BLP1 JPEG，得到与完整解码相同的登记Key与原像素身份。
// 结果按正文SHA+地表profile寻址：主线程照常真实读取、核来源、扣预算，正文相符才replay，否则照常解码。
// 后台只读客户端归档与自有临时importer，不碰主线程的来源表、预算或资源目录；每项只留两个Key。
type groundPrefetch struct {
	cancel context.CancelFunc
	wg     sync.WaitGroup
	items  map[string]*groundPrefetchItem
}

type groundPrefetchItem struct {
	name  string
	done  chan struct{}
	ok    bool
	key   rebuildGroundKey
	value rebuildGround
}

// startGroundPrefetch 按names顺序串行读取并交给有界worker解码；items在启动前建好，之后只读。
func startGroundPrefetch(ctx context.Context, game groundPrefetchReader, names []string, profile render.GroundProfile) *groundPrefetch {
	ctx, cancel := context.WithCancel(ctx)
	g := &groundPrefetch{cancel: cancel, items: make(map[string]*groundPrefetchItem, len(names))}
	queue := make([]*groundPrefetchItem, 0, len(names))
	for _, name := range names {
		key := normalizedResource(name)
		if g.items[key] != nil {
			continue
		}
		item := &groundPrefetchItem{name: name, done: make(chan struct{})}
		g.items[key] = item
		queue = append(queue, item)
	}
	type job struct {
		item *groundPrefetchItem
		raw  []byte
	}
	jobs := make(chan job)
	g.wg.Add(1 + groundPrefetchWorkers)
	go func() {
		defer g.wg.Done()
		defer close(jobs)
		for _, item := range queue {
			if ctx.Err() != nil {
				close(item.done)
				continue
			}
			raw, _, err := game.ReadSource(strings.ReplaceAll(item.name, "/", `\`))
			if err != nil {
				close(item.done)
				continue
			}
			jobs <- job{item, raw}
		}
	}()
	for range groundPrefetchWorkers {
		go func() {
			defer g.wg.Done()
			for j := range jobs {
				if ctx.Err() == nil {
					j.item.key, j.item.value, j.item.ok = decodeGroundPrefetch(ctx, j.item.name, j.raw, profile)
				}
				close(j.item.done)
			}
		}()
	}
	return g
}

// decodeGroundPrefetch 走与冷路径相同的cliffBLPMips完整解码（各级都解码并核尺寸），只在全部成功时给出结果。
func decodeGroundPrefetch(ctx context.Context, name string, raw []byte, profile render.GroundProfile) (rebuildGroundKey, rebuildGround, bool) {
	if !groundJPEGSource(name, raw) {
		return rebuildGroundKey{}, rebuildGround{}, false
	}
	key := rebuildGroundKey{sha256.Sum256(raw), profile}
	levels, sources, err := (&importer{ctx: ctx}).cliffBLPMips(name, raw, newCliffBudget(math.MaxUint64), false)
	if err != nil {
		return rebuildGroundKey{}, rebuildGround{}, false
	}
	first := levels[:1]
	asset := render.TakeGroundJPEGTexture(render.TextureAsset{Levels: first}, nil, sources[0].Level, 0)
	base, _ := asset.GroundJPEGBase()
	return key, rebuildGround{key: nativeGroundIdentity(first, sources[0].Level, profile), base: base}, true
}

// groundJPEGSource 是地表记录的适用范围：.blp扩展的BLP1 JPEG正文。
func groundJPEGSource(name string, raw []byte) bool {
	return strings.EqualFold(path.Ext(name), ".blp") && len(raw) >= 160 && string(raw[:4]) == "BLP1" && binary.LittleEndian.Uint32(raw[4:8]) == 0
}

// wait 等该名的预解码结束；正文与profile相符才返回结果。g为nil（非冷Open）时直接未命中。
func (g *groundPrefetch) wait(name string, key rebuildGroundKey) (rebuildGround, bool) {
	if g == nil {
		return rebuildGround{}, false
	}
	item := g.items[normalizedResource(name)]
	if item == nil {
		return rebuildGround{}, false
	}
	<-item.done
	if !item.ok || item.key != key {
		return rebuildGround{}, false
	}
	return item.value, true
}

func (g *groundPrefetch) stop() {
	g.cancel()
	g.wg.Wait()
}

// groundPrefetchNames 按主线程请求的先后给出地表.blp名：先W3E实际地表，再固定池按Terrain表原序逐ID的全部行。
// 与texture()的候选名同式构造；某行最终选.tga或读不到时，该项只是白做，主线程照常处理。
func groundPrefetchNames(table *slk.Table, ids [][4]byte) []string {
	name := func(row map[string]string) string {
		base := strings.ReplaceAll(strings.TrimRight(row["dir"], `\/`)+`\`+row["file"], `\`, "/")
		return strings.TrimSuffix(base, path.Ext(base)) + ".blp"
	}
	var names []string
	for _, id := range ids {
		if row := table.Row(string(id[:])); row != nil {
			names = append(names, name(row))
		}
	}
	if len(table.Columns) > 1 {
		column := strings.ToLower(table.Columns[1])
		seen := map[string]bool{}
		for _, row := range table.Rows {
			id := row[column]
			if len(id) != 4 || seen[id] {
				continue
			}
			seen[id] = true
			names = append(names, name(row))
		}
	}
	return names
}
