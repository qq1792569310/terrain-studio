package mdx

import "testing"

// R86i：checkBudget改读维护的三项和；构造、clone、发布扩池、步进清池、退休、释放原型与warm候选后，
// 三项都必须与Cost()全表扫描同值。
func TestR86iPRE2BudgetSumsMatchCost(t *testing.T) {
	s := r13System(t)
	d := r13PRE2Definition(t, 2, "", "", nil)
	first, second := PRE2ModelKey{"doc", 1, 1}, PRE2ModelKey{"doc", 2, 1}
	check := func(name string, s *PRE2System) {
		t.Helper()
		c, b := s.Cost(), s.budgetCost()
		if b.EmitterCount != c.EmitterCount || b.AllocatedParticles != c.AllocatedParticles || b.RuntimeBytes != c.RuntimeBytes {
			t.Fatal(name, "预算和与全表扫描不同", b, c)
		}
	}
	process := r13Construct(t, s, d, first)
	check("构造", s)
	tx, _ := process.Begin()
	if err := s.CloneInstance(second, 1, tx); err != nil {
		t.Fatal(err)
	}
	tx.Commit()
	check("clone", s)
	for _, key := range []PRE2ModelKey{first, second} {
		if err := s.PublishParams(key, r13Publish(2, .5)); err != nil {
			t.Fatal(err)
		}
	}
	if s.Cost().LiveParticles == 0 || s.Cost().AllocatedParticles == 0 {
		t.Fatal("夹具未真实扩池出生")
	}
	check("发布扩池", s)
	candidate, err := s.BeginStep(s.stamp)
	if err != nil {
		t.Fatal(err)
	}
	check("warm候选", candidate)
	if err = candidate.RetireInstance(first); err != nil {
		t.Fatal(err)
	}
	check("退休", candidate)
	for n := 0; n < 400 && candidate.ModelReferences(first) != 0; n++ {
		if err = candidate.Step(.5); err != nil {
			t.Fatal(err)
		}
		check("步进", candidate)
	}
	if candidate.ModelReferences(first) != 0 || candidate.models[first] != nil {
		t.Fatal("退休模型未随粒子耗尽释放")
	}
	if err = candidate.ReleasePrototype(1); err != nil {
		t.Fatal(err)
	}
	check("释放原型", candidate)
	check("源系统不受候选影响", s)
}
