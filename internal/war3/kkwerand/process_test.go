package kkwerand

import (
	"errors"
	"math"
	"reflect"
	"sort"
	"sync"
	"testing"
)

func testProcess(t testing.TB, seed uint32) *Process {
	t.Helper()
	p, err := NewProcess(func() (uint32, error) { return seed, nil })
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func peek(t testing.TB, p *Process) uint32 {
	t.Helper()
	x, err := p.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer x.Abort()
	v, err := x.Next15()
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func TestR8ProcessRandomMSVCRTAndSeedSource(t *testing.T) {
	for _, tc := range []struct{ seed, first uint32 }{{0, 38}, {1, 41}, {0xffffffff, 35}, {0x80000000, 38}} {
		calls := 0
		p, err := NewProcess(func() (uint32, error) { calls++; return tc.seed, nil })
		if err != nil || !p.Ready() || peek(t, p) != tc.first || peek(t, p) != tc.first || calls != 1 {
			t.Fatalf("启动DWORD/单次来源/Abort不符：seed=%d err=%v calls=%d", tc.seed, err, calls)
		}
	}
	// 原证与事前向量的26个字面raw；不是调用产品公式生成期望。
	want := []uint32{41, 18467, 6334, 26500, 19169, 15724, 11478, 29358, 26962, 24464, 5705, 28145, 23281, 16827, 9961, 491, 2995, 11942, 4827, 5436, 32391, 14604, 3902, 153, 292, 12382}
	p := testProcess(t, 1)
	x, _ := p.Begin()
	for n, expected := range want {
		v, err := x.Next15()
		if err != nil || v != expected {
			t.Fatalf("第%d抽=%d，期望%d：%v", n+1, v, expected, err)
		}
		if x.Draws() != uint64(n+1) {
			t.Fatal("Next15真实抽数未统一累计")
		}
	}
	x.Abort()
	if x.Draws() != 26 {
		t.Fatal("Abort擦除本事务诊断")
	}
	x, _ = p.Begin()
	if x.Draws() != 0 {
		t.Fatal("新事务继承旧抽数")
	}
	for _, bounds := range [][2]int32{{4, 4}, {4, -3}} {
		if v, err := x.Range(bounds[0], bounds[1]); err != nil || v != bounds[0] {
			t.Fatal("退化范围应不抽并返回min", v, err)
		}
	}
	if _, err := x.Range(math.MinInt32, math.MaxInt32); !errors.Is(err, ErrRange) {
		t.Fatal("越已证差值未拒", err)
	}
	if x.Draws() != 0 {
		t.Fatal("退化或非法Range增加抽数")
	}
	if v, err := x.Range(1, 100); err != nil || v != 42 {
		t.Fatal("退化/超差范围误抽，或半开1..99不符", v, err)
	}
	if v, err := x.Range(-10, 0); err != nil || v != -3 {
		t.Fatal("合法负min范围不符", v, err)
	}
	if x.Draws() != 2 {
		t.Fatal("Range未经过唯一next计数")
	}
	x.Abort()
	var nilProcess *Process
	for _, empty := range []*Process{nilProcess, {}} {
		if empty.Ready() {
			t.Fatal("空对象不可就绪")
		}
		if _, err := empty.Begin(); !errors.Is(err, ErrUninitialized) {
			t.Fatal("空流未失败关闭", err)
		}
	}
	if p, err := NewProcess(nil); p != nil || !errors.Is(err, ErrSeedSource) {
		t.Fatal("nil来源产生默认流")
	}
	cause := errors.New("受信时钟失败")
	if p, err := NewProcess(func() (uint32, error) { return 1, cause }); p != nil || !errors.Is(err, ErrSeedSource) || !errors.Is(err, cause) {
		t.Fatal("来源错误身份丢失", err)
	}
}

func TestR8ProcessRandomCandidateCommitAbortAndSharing(t *testing.T) {
	p := testProcess(t, 1)
	texture, blight := p, p
	x, _ := texture.Begin()
	x.Next15()
	x.Abort()
	x.Abort()
	x.Commit()
	if peek(t, blight) != 41 {
		t.Fatal("Abort推进或终止重入复活")
	}
	if x.Draws() != 1 {
		t.Fatal("幂等终止改变已抽计数")
	}
	x, _ = texture.Begin()
	if v, _ := x.Next15(); v != 41 {
		t.Fatal(v)
	}
	x.Commit()
	x.Commit()
	x.Abort()
	if peek(t, blight) != 18467 {
		t.Fatal("两消费者未共享已提交相位")
	}
	y, _ := blight.Begin()
	if v, _ := y.Range(1, 100); v != 54 {
		t.Fatal("第二消费者相位不符", v)
	}
	y.Commit()
	if x.Draws() != 1 || y.Draws() != 1 {
		t.Fatal("两消费者事务计数混合")
	}
	if peek(t, texture) != 6334 {
		t.Fatal("第二次提交不符")
	}
	for _, ended := range []*Transaction{nil, {}, x, y} {
		count := ended.Draws()
		if _, err := ended.Next15(); !errors.Is(err, ErrTransaction) {
			t.Fatal("失效事务仍可抽", err)
		}
		if _, err := ended.Range(4, 4); !errors.Is(err, ErrTransaction) {
			t.Fatal("退化范围绕过事务失效", err)
		}
		ended.Commit()
		ended.Abort()
		if ended.Draws() != count {
			t.Fatal("失效调用增加真实抽数")
		}
	}
	var empty *Transaction
	if empty.Draws() != 0 {
		t.Fatal("nil计数不是0")
	}
}

func TestR8ProcessRandomConcurrentTransactions(t *testing.T) {
	p := testProcess(t, 1)
	const count = 64
	got := make(chan uint32, count)
	errs := make(chan error, count*2)
	var wg sync.WaitGroup
	for n := 0; n < count; n++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			failed, err := p.Begin()
			if err != nil {
				errs <- err
				return
			}
			failed.Next15()
			failed.Abort()
			if failed.Draws() != 1 {
				errs <- errors.New("失败事务计数丢失")
			}
			committed, err := p.Begin()
			if err != nil {
				errs <- err
				return
			}
			v, err := committed.Next15()
			if err != nil {
				errs <- err
				committed.Abort()
				return
			}
			committed.Commit()
			if committed.Draws() != 1 {
				errs <- errors.New("提交事务计数丢失")
			}
			failed.Commit()
			failed.Abort()
			got <- v
		}()
	}
	wg.Wait()
	close(got)
	close(errs)
	for err := range errs {
		t.Error(err)
	}
	var actual, want []uint32
	for v := range got {
		actual = append(actual, v)
	}
	// 独立宽整数参考只规定提交全序的集合，不规定goroutine调度次序。
	state := uint64(1)
	for n := 0; n < count; n++ {
		state = (state*214013 + 2531011) % (uint64(1) << 32)
		want = append(want, uint32(state/65536%32768))
	}
	sort.Slice(actual, func(i, j int) bool { return actual[i] < actual[j] })
	sort.Slice(want, func(i, j int) bool { return want[i] < want[j] })
	if !reflect.DeepEqual(actual, want) {
		t.Fatal("并发事务漏抽/重抽或失败倒写其它提交")
	}
	state = (state*214013 + 2531011) % (uint64(1) << 32)
	if peek(t, p) != uint32(state/65536%32768) {
		t.Fatal("并发后全局相位不符")
	}
}
