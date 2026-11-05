package app

import (
	"context"
	"errors"
	"math"
	"reflect"
	"unsafe"

	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/sceneimport"
)

type modelColdAllocation struct {
	identity any
	bytes    uint64
}

// 私有票据只受FIFO写；后台I/O不占owner，也不把整Prepared/Native根挂进冷账。
type modelColdCredit struct {
	runtime         *ProcessRuntime
	cost            sceneimport.ModelPreparationCost
	renderWorkspace uint64
	held            bool
	released        bool
	holders         uint64
	setBaseBytes    uint64
	setTicket       uint64
	setValid        bool
}

func modelColdCost(c sceneimport.ModelPreparationCost) (uint64, error) {
	return terrainMemoryBytes(terrainMemoryPart{1, c.EncodedBytes}, terrainMemoryPart{1, c.WorkspaceBytes}, terrainMemoryPart{1, c.RetainedBytes})
}
func (r *ProcessRuntime) newModelColdCredit(ctx context.Context) (*modelColdCredit, error) {
	if r == nil {
		return nil, nil
	}
	var credit *modelColdCredit
	err := r.run(ctx, func() error {
		if _, e := r.metadataQuote(nil, uint64(unsafe.Sizeof(modelColdCredit{}))+128); e != nil {
			return e
		}
		credit = &modelColdCredit{runtime: r, holders: 1}
		if r.coldCredits == nil {
			r.coldCredits = map[*modelColdCredit]bool{}
		}
		r.coldCredits[credit] = true
		return nil
	})
	return credit, err
}
func (c *modelColdCredit) Set(cost sceneimport.ModelPreparationCost) error {
	if c == nil || c.runtime == nil {
		return errors.New("模型冷信用owner无效")
	}
	return c.runtime.run(context.Background(), func() error {
		if c.released || c.held || !c.runtime.coldCredits[c] {
			return errors.New("模型冷信用已经转移或释放")
		}
		return c.setOwned(cost, true)
	})
}
func (c *modelColdCredit) setOwned(cost sceneimport.ModelPreparationCost, reuseBase bool) error {
	n, e := modelColdCost(cost)
	if e != nil {
		return e
	}
	var ticket uint64
	if reuseBase {
		c.runtime.mu.Lock()
		ticket = c.runtime.serving
		c.runtime.mu.Unlock()
	}
	var counter *effectColdCounter
	// 只读移交输入在相邻同信用Set间不变；其它FIFO事件自然断开资格。
	if reuseBase && c.setValid && c.setTicket+1 == ticket {
		counter = &effectColdCounter{bytes: c.setBaseBytes}
	} else {
		counter, e = c.runtime.currentColdCounter()
		if e != nil {
			return e
		}
	}
	baseBytes := counter.bytes
	for other := range c.runtime.coldCredits {
		if other == c || other.held || other.released {
			continue
		}
		v, err := modelColdCost(other.cost)
		if err != nil {
			return err
		}
		if e = counter.add(v); e != nil {
			return e
		}
	}
	if e = counter.add(n); e != nil {
		return e
	}
	c.cost = cost
	if reuseBase {
		// 只保成功基数与票号，不保活完整扫描的allocation目录。
		c.setBaseBytes, c.setTicket, c.setValid = baseBytes, ticket, true
	}
	return nil
}
func modelCreditArgs(c *modelColdCredit) []sceneimport.ModelPreparationCredit {
	if c == nil {
		return nil
	}
	return []sceneimport.ModelPreparationCredit{c}
}

// 先报价自有收据目录，再由不回指Prepared的叶身份保资源到对应scene Close。
func (c *modelColdCredit) keep(prepared *sceneimport.Prepared) error {
	return c.keepReplacing(prepared, nil)
}

// 同Scene追加沿实际叶身份去重，旧目录仍活到提交；工作区只预扣较大值的增量。
func (c *modelColdCredit) keepReplacing(prepared *sceneimport.Prepared, previous *modelColdCredit) error {
	if c == nil {
		return nil
	}
	return c.runtime.run(context.Background(), func() error {
		if c.released || c.held {
			return errors.New("模型冷信用重复安装")
		}
		count := uint64(0)
		if e := prepared.VisitModelColdAllocations(func(id any, n uint64) error { count++; return nil }); e != nil {
			return e
		}
		if count >= uint64(^uint(0)>>1) || count == math.MaxUint64 {
			return errors.New("模型冷收据目录溢出")
		}
		renderWorkspace, e := render.QuoteClassicGeometryWorkspace(prepared.Scene)
		if e != nil {
			return e
		}
		// 两类首用临时完整顺序返回，沿原单标量只保场景最大值。
		for _, texture := range prepared.Scene.Textures {
			renderWorkspace = max(renderWorkspace, texture.ModelBLP1DecodeWorkspace())
		}
		if previous != nil {
			if previous.runtime != c.runtime || previous.released || !previous.held {
				return errors.New("模型追加冷信用前态已过期")
			}
			renderWorkspace = max(renderWorkspace, previous.renderWorkspace) - previous.renderWorkspace
		}
		directory, e := terrainMemoryBytes(terrainMemoryPart{count + 1, uint64(unsafe.Sizeof(modelColdAllocation{}))})
		if e != nil {
			return e
		}
		peak := c.cost
		peak.WorkspaceBytes, e = terrainMemoryBytes(terrainMemoryPart{1, peak.WorkspaceBytes}, terrainMemoryPart{1, directory})
		if e != nil {
			return e
		}
		if e = c.setOwned(peak, false); e != nil {
			return e
		}
		rows := make([]modelColdAllocation, int(count)+1)
		index := 0
		if e = prepared.VisitModelColdAllocations(func(id any, n uint64) error {
			if index >= len(rows)-1 {
				return errors.New("模型冷收据访问期间长度改变")
			}
			if id == nil || !reflect.TypeOf(id).Comparable() || n == 0 {
				return errors.New("模型冷分配身份不可比较/为空")
			}
			rows[index] = modelColdAllocation{id, n}
			index++
			return nil
		}); e != nil {
			return e
		}
		if index != len(rows)-1 {
			return errors.New("模型冷收据访问期间长度改变")
		}
		rows[index] = modelColdAllocation{unsafe.SliceData(rows), directory}
		counter, e := c.runtime.currentColdCounter()
		if e != nil {
			return e
		}
		if e = counter.add(renderWorkspace); e != nil {
			return e
		}
		for _, v := range rows {
			if e = counter.own(v.identity, v.bytes); e != nil {
				return e
			}
		}
		for other := range c.runtime.coldCredits {
			if other == c || other.held || other.released {
				continue
			}
			n, e := modelColdCost(other.cost)
			if e != nil {
				return e
			}
			if e = counter.add(n); e != nil {
				return e
			}
		}
		if c.runtime.sceneCold == nil {
			c.runtime.sceneCold = map[*modelColdCredit][]modelColdAllocation{}
		}
		if c.holders == math.MaxUint64 {
			return errors.New("模型冷信用持有数溢出")
		}
		c.holders++
		c.runtime.sceneCold[c] = rows
		delete(c.runtime.coldCredits, c)
		c.cost = sceneimport.ModelPreparationCost{}
		c.renderWorkspace = renderWorkspace
		c.held = true
		return nil
	})
}
func (c *modelColdCredit) retain() error {
	if c == nil {
		return nil
	}
	return c.runtime.run(context.Background(), func() error {
		if c.released || c.holders == math.MaxUint64 {
			return errors.New("模型冷信用已结束/持有数溢出")
		}
		c.holders++
		return nil
	})
}
func (c *modelColdCredit) release() {
	if c == nil || c.runtime == nil {
		return
	}
	_ = c.runtime.run(context.Background(), func() error {
		if c.released {
			return nil
		}
		if c.holders == 0 {
			return errors.New("模型冷信用重复释放")
		}
		c.holders--
		if c.holders != 0 {
			return nil
		}
		delete(c.runtime.coldCredits, c)
		delete(c.runtime.sceneCold, c)
		c.cost = sceneimport.ModelPreparationCost{}
		c.renderWorkspace = 0
		c.released = true
		return nil
	})
}
