package app

import (
	"sync"
	"testing"

	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/sceneimport"
)

// 仅建立公开Prepared字段的菜单资格；不冒冷资源解析、作者事务或GPU准备。
func r86akMenuPrepared(revision uint64, show bool) *sceneimport.Prepared {
	return &sceneimport.Prepared{Blight: &sceneimport.PreparedBlight{}, Scene: render.InitialScene{Environment: render.EnvironmentState{Revision: revision, ShowBlight: show}}}
}

func TestR86akTerrainMenuState(t *testing.T) {
	for _, tc := range []struct {
		name     string
		prepared *sceneimport.Prepared
		loading  bool
		revision uint64
		show     bool
	}{
		{name: "未准备"},
		{name: "无荒芜资格", prepared: &sceneimport.Prepared{Scene: render.InitialScene{Environment: render.EnvironmentState{Revision: 7, ShowBlight: true}}}},
		{name: "当前环境", prepared: r86akMenuPrepared(11, true), revision: 11, show: true},
		{name: "加载中保现菜单", prepared: r86akMenuPrepared(13, true), loading: true, revision: 13, show: true},
		{name: "显示关闭", prepared: r86akMenuPrepared(17, false), revision: 17},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := &Controller{prepared: tc.prepared, loading: tc.loading}
			revision, show := c.TerrainMenuState()
			full := c.State().TerrainView
			if revision != tc.revision || show != tc.show || full.EnvironmentRevision != tc.revision || full.ShowBlight != tc.show {
				t.Fatal("菜单窄读与原资格或固定值不符", revision, show, full)
			}
			c.mu.Lock()
			c.prepared = r86akMenuPrepared(19, false)
			c.mu.Unlock()
			if revision, show = c.TerrainMenuState(); revision != 19 || show {
				t.Fatal("菜单查询沿用了旧准备值", revision, show)
			}
		})
	}
	t.Run("并发环境发布保同次值", func(t *testing.T) {
		c := &Controller{prepared: r86akMenuPrepared(23, true)}
		first, second := r86akMenuPrepared(23, true), r86akMenuPrepared(29, false)
		var wg sync.WaitGroup
		start := make(chan struct{})
		for n := 0; n < 4; n++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				<-start
				for i := 0; i < 64; i++ {
					revision, show := c.TerrainMenuState()
					if !(revision == 23 && show || revision == 29 && !show) {
						t.Error("菜单两个值来自不同次发布", revision, show)
						return
					}
				}
			}()
		}
		close(start)
		for i := 0; i < 64; i++ {
			c.mu.Lock()
			if i%2 == 0 {
				c.prepared = second
			} else {
				c.prepared = first
			}
			c.mu.Unlock()
		}
		wg.Wait()
	})
}

var r86akMenuRevisionBenchSink uint64
var r86akMenuShowBenchSink bool

// 固定16地表项／256诊断项，不含Doc、Manifest或renderer；只对照两条菜单读取路径。
func BenchmarkR86akTerrainMenuState(b *testing.B) {
	p := r86akMenuPrepared(31, true)
	p.Terrain.GroundIDs = make([][4]byte, 16)
	for i := range p.Terrain.GroundIDs {
		p.Terrain.GroundIDs[i] = [4]byte{'G', '0', '0', byte(i)}
	}
	p.Unsupported = make([]sceneimport.Unsupported, 256)
	c := &Controller{prepared: p}
	b.Run("完整状态取菜单", func(b *testing.B) {
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			view := c.State().TerrainView
			r86akMenuRevisionBenchSink, r86akMenuShowBenchSink = view.EnvironmentRevision, view.ShowBlight
		}
	})
	b.Run("菜单两标量", func(b *testing.B) {
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			r86akMenuRevisionBenchSink, r86akMenuShowBenchSink = c.TerrainMenuState()
		}
	})
}
