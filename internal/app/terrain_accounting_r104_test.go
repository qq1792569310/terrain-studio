package app

import (
	"errors"
	"testing"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/cliff"
)

func TestR104TerrainWorkspaceCacheLifetime(t *testing.T) {
	newController := func(t *testing.T) (*Controller, render.TerrainRecoveryQuote) {
		t.Helper()
		p, doc := r10AppFixtureKind(t, false, true)
		quote, err := render.QuoteColdTerrainRecovery(p.Scene)
		if err != nil {
			t.Fatal(err)
		}
		c := &Controller{doc: doc, prepared: p, mirrorRevision: p.Scene.Revision, renderWake: make(chan struct{})}
		if err = c.cacheTerrainOwnerQuote(nil, quote); err != nil {
			t.Fatal(err)
		}
		// 沿R10同Key不同小头夹具，强制走真实union而非单published对快捷相加。
		root := terrainPreparedRoot(p)
		root.Surface = root.Surface.Clone()
		c.terrainBudget.baseRoot = root
		return c, quote
	}
	type cacheState struct {
		keys         [24]terrainRootIdentity
		count        int
		owned, upper uint64
	}
	cache := func(c *Controller) cacheState {
		// 只读recovery.go既有小值身份，不加计数hook，也不把它当正文owner。
		return cacheState{c.terrainBudget.rootCache, c.terrainBudget.rootCacheN, c.terrainBudget.rootOwned, c.terrainBudget.rootUpper}
	}
	settled := func(t *testing.T, c *Controller) uint64 {
		t.Helper()
		c.mu.Lock()
		defer c.mu.Unlock()
		if err := c.refreshTerrainDocumentLocked(); err != nil {
			t.Fatal(err)
		}
		value, err := c.terrainInstanceBytesLocked(c.renderReserved, 0)
		if err != nil {
			t.Fatal(err)
		}
		return value
	}
	t.Run("纯工作区保缓存仍过动态预算门", func(t *testing.T) {
		c, _ := newController(t)
		wantOwned, err := editdoc.TerrainRootsOwnedBytes([]editdoc.TerrainBudgetRoot{c.terrainBudget.baseRoot})
		if err != nil {
			t.Fatal(err)
		}
		baseBytes := settled(t, c)
		before := cache(c)
		if before.count == 0 || before.owned != wantOwned {
			t.Fatal("真实强根并集未建立身份缓存", before, wantOwned)
		}
		for range 3 {
			credit, err := c.acquireTerrainWorkspace(4096)
			if err != nil || credit == nil {
				t.Fatal("合法纯工作区申请失败", err)
			}
			credit.retain()
			credit.release()
			credit.release()
			credit.release()
			if cache(c) != before || settled(t, c) != baseBytes {
				t.Fatal("无根放还清了cache或改变完整物理账", before, cache(c))
			}
		}
		if baseBytes+4096 >= cliff.InstanceBudgetBytes {
			t.Fatal("受控夹具没有预算边界空间")
		}
		held, err := c.acquireTerrainWorkspace(4096)
		if err != nil || held == nil {
			t.Fatal(err)
		}
		t.Cleanup(held.release)
		// 第二份真实work信用须继续入当次parts，缓存不能把动态余额冻结。
		if denied, err := c.acquireTerrainWorkspace(cliff.InstanceBudgetBytes - baseBytes - 4096 + 1); !errors.Is(err, editdoc.ErrHistoryBudget) || denied != nil {
			t.Fatal("命中rootCache时跳过了新增工作区预算", denied, err)
		}
		if cache(c) != before {
			t.Fatal("无根失败作废了仍有强owner的缓存")
		}
		held.release()
		if settled(t, c) != baseBytes || cache(c) != before {
			t.Fatal("动态信用放还没有恢复原账")
		}
		for _, credit := range c.terrainBudget.work {
			if credit != nil {
				t.Fatal("成功／失败／重复归还遗留工作区")
			}
		}
	})
	t.Run("带根失败及最后归还作废候选身份", func(t *testing.T) {
		c, _ := newController(t)
		settled(t, c)
		added := terrainPreparedRoot(c.prepared)
		added.Surface = added.Surface.Clone()
		if denied, err := c.acquireTerrainWorkspace(cliff.InstanceBudgetBytes, added); !errors.Is(err, editdoc.ErrHistoryBudget) || denied != nil || c.terrainBudget.rootCacheN != 0 {
			t.Fatal("未接纳AddedRoot失败后仍留缓存身份", denied, err)
		}
		baseBytes := settled(t, c)
		wantBase := c.terrainBudget.rootOwned
		credit, err := c.acquireTerrainWorkspace(4096, added)
		if err != nil || credit == nil {
			t.Fatal(err)
		}
		t.Cleanup(credit.release)
		if c.terrainBudget.rootCacheN != 2 || c.terrainBudget.rootOwned <= wantBase {
			t.Fatal("同Key不同头被折叠或未进入候选根域")
		}
		credit.release()
		if c.terrainBudget.rootCacheN != 0 || c.terrainBudget.rootCache != ([24]terrainRootIdentity{}) || settled(t, c) != baseBytes || c.terrainBudget.rootOwned != wantBase {
			t.Fatal("最后根owner归还没有失效／重计原并集")
		}
	})
	t.Run("无AddedRoot的CP与提交仍重基失效", func(t *testing.T) {
		c, quote := newController(t)
		credit, err := c.acquireTerrainWorkspace(4096)
		if err != nil || credit == nil {
			t.Fatal(err)
		}
		c.checkpointTerrainCredit(credit, c.terrainBudget.baseRoot, quote.RecoveryRetainedBytes)
		credit.release()
		if c.terrainBudget.rootCacheN != 0 || c.terrainBudget.cpRoot.Surface == nil || c.terrainBudget.cpRetained != quote.RecoveryRetainedBytes {
			t.Fatal("rootCount0的CP发布错误地沿用了纯信用缓存")
		}
		credit, err = c.acquireTerrainWorkspace(4096)
		if err != nil || credit == nil || c.terrainBudget.rootCacheN == 0 {
			t.Fatal("CP接纳后无法按原链重新计量", err)
		}
		c.commitTerrainCredit(credit, c.prepared, quote)
		credit.release()
		if c.terrainBudget.rootCacheN != 0 || c.terrainBudget.baseRoot != terrainPreparedRoot(c.prepared) || c.terrainBudget.cpRoot != (editdoc.TerrainBudgetRoot{}) || c.terrainBudget.cpRetained != 0 {
			t.Fatal("无AddedRoot的提交没有失效／切换真实基底")
		}
		settled(t, c)
		want, err := editdoc.TerrainRootsOwnedBytes([]editdoc.TerrainBudgetRoot{terrainPreparedRoot(c.prepared)})
		if err != nil || c.terrainBudget.rootOwned != want {
			t.Fatal("提交后的并集仍计旧clone头", want, c.terrainBudget.rootOwned, err)
		}
	})
}
