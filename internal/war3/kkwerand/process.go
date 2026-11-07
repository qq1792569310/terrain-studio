// Package kkwerand 提供作者与预览使用的MSVCRT整数随机流。
package kkwerand

import (
	"errors"
	"fmt"
	"math"
	"sync"
)

var (
	ErrSeedSource    = errors.New("kkwerand: 启动随机来源无效")
	ErrUninitialized = errors.New("kkwerand: 进程随机流未初始化")
	ErrTransaction   = errors.New("kkwerand: 随机事务已结束或无效")
	ErrRange         = errors.New("kkwerand: 整数随机范围超出已证调用域")
)

// SeedSource由NewProcess在启动时调用一次。产品由宿主提供真实GetTickCount DWORD。
type SeedSource func() (uint32, error)

// Process只按指针持有，随机状态随所属运行域延续。
type Process struct {
	mu    sync.Mutex
	ready bool
	state uint32
}

func NewProcess(source SeedSource) (*Process, error) {
	if source == nil {
		return nil, ErrSeedSource
	}
	seed, err := source()
	if err != nil {
		return nil, fmt.Errorf("%w：%w", ErrSeedSource, err)
	}
	return &Process{ready: true, state: seed}, nil
}

// Ready只读取构造后不再改变的身份，不等待正在进行的随机事务。
func (p *Process) Ready() bool { return p != nil && p.ready }

// Fork等待当前事务结束，从已提交状态创建独立的就绪随机流。
// 宿主在首次构造预览运行域时调用一次。
func (p *Process) Fork() (*Process, error) {
	if !p.Ready() {
		return nil, ErrUninitialized
	}
	p.mu.Lock()
	state := p.state
	p.mu.Unlock()
	return &Process{ready: true, state: state}, nil
}

// Begin串行借用所属运行域的随机流。作者在借用前先持文档写锁。
// 事务中不能执行I/O、等待GPU或重入同一随机流。
func (p *Process) Begin() (*Transaction, error) {
	if !p.Ready() {
		return nil, ErrUninitialized
	}
	p.mu.Lock()
	return &Transaction{owner: p, state: p.state}, nil
}

// Transaction只同步借用；候选状态在Commit前不写入进程状态。
type Transaction struct {
	mu    sync.Mutex
	owner *Process
	state uint32
	draws uint64
}

func (t *Transaction) next() uint32 {
	t.state = t.state*214013 + 2531011
	t.draws++
	return (t.state >> 16) & 0x7fff
}

// Draws只读本事务实际状态推进次数；nil为0，结束后仍保本事务诊断，不触进程锁。
func (t *Transaction) Draws() uint64 {
	if t == nil {
		return 0
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.draws
}

func (t *Transaction) Next15() (uint32, error) {
	if t == nil {
		return 0, ErrTransaction
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.owner == nil {
		return 0, ErrTransaction
	}
	return t.next(), nil
}

// Range复用原4D6150半开整数域；先验事务，退化范围不抽，超已证差值不抽。
func (t *Transaction) Range(min, max int32) (int32, error) {
	if t == nil {
		return 0, ErrTransaction
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.owner == nil {
		return 0, ErrTransaction
	}
	if max <= min {
		return min, nil
	}
	delta := int64(max) - int64(min)
	if delta > math.MaxInt32 {
		return 0, ErrRange
	}
	return int32(int64(min) + int64(t.next())%delta), nil
}

func (t *Transaction) Commit() { t.finish(true) }
func (t *Transaction) Abort()  { t.finish(false) }

// 终止幂等，不能在失败时倒写旧状态，也不能二次释放另一笔事务的锁。
func (t *Transaction) finish(commit bool) {
	if t == nil {
		return
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.owner == nil {
		return
	}
	p := t.owner
	if commit {
		p.state = t.state
	}
	t.owner = nil
	p.mu.Unlock()
}
