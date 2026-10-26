package sceneimport

import (
	"errors"
	"terrainstudiokaijuv3/internal/war3/blp"
	"testing"
)

type r16ReadProbe struct {
	resourceMap
	reads int
	drift bool
}

func (p *r16ReadProbe) ReadOriginalMember(name string) ([]byte, error) {
	p.reads++
	v, e := p.resourceMap.ReadOriginalMember(name)
	if p.drift && e == nil {
		v = append(v, 0)
	}
	return v, e
}

type r16Credit struct {
	events []ModelPreparationCost
	limit  uint64
}

func (c *r16Credit) Set(v ModelPreparationCost) error {
	n, e := modelSum(v.EncodedBytes, v.WorkspaceBytes, v.RetainedBytes)
	if e != nil {
		return e
	}
	if c.limit != 0 && n > c.limit {
		return &ModelPreparationBudgetError{"受控联合银行", n, c.limit}
	}
	c.events = append(c.events, v)
	return nil
}
func TestR16SceneImportRibbonCreditBeforeReadAndDecode(t *testing.T) {
	source := r16ResourceSource(false, false, 2)
	probe := &r16ReadProbe{resourceMap: r16ResourceFiles(source)}
	i, _ := r3Importer(nil)
	i.doc = probe
	i.modelBank().limit = uint64(len(source)) - 1
	if _, _, e := i.modelRead("ribbon.mdl"); e == nil || probe.reads != 0 {
		t.Fatal("先Read后授信", e, probe.reads)
	}
	i.modelBank().limit = uint64(len(source))
	data, release, e := i.modelRead("ribbon.mdl")
	if e != nil || len(data) != len(source) || probe.reads != 1 {
		t.Fatal("恰好encoded预算被拒", e)
	}
	release()
	if i.modelBank().cost != (ModelPreparationCost{}) {
		t.Fatal("encoded未归还")
	}
	probe.drift = true
	if _, _, e = i.modelRead("ribbon.mdl"); e == nil || i.modelBank().cost != (ModelPreparationCost{}) {
		t.Fatal("size/read漂移或失败credit泄漏", e)
	}
	raw := fixtureMips()
	q, e := modelTextureHeaderQuote("a.blp", raw, 0)
	if e != nil {
		t.Fatal(e)
	}
	bank, _ := modelCredit(nil)
	stage := &modelPreparationStage{bank: bank}
	peak := q.Retained + q.Workspace + 256
	bank.limit = peak - 1
	decoded := 0
	decode := func() (*blp.Image, error) { decoded++; return blp.DecodeNativeMip(raw, 0) }
	if _, e = stage.textureLevel("a.blp", raw, 0, decode); e == nil || decoded != 0 {
		t.Fatal("decode前差一未拒", e)
	}
	bank.limit = peak
	if _, e = stage.textureLevel("a.blp", raw, 0, decode); e != nil || decoded != 1 || stage.held != q.Retained {
		t.Fatal("恰好decode峰值/退款错误", e, stage.held)
	}
	for _, values := range [][]ModelPreparationCredit{{nil}, {(*r16Credit)(nil)}, {&r16Credit{}, &r16Credit{}}} {
		if _, e = modelCredit(values); e == nil {
			t.Fatal("非法credit参数未拒")
		}
	}
	owner := &r16Credit{}
	i, _ = r3Importer(r16ResourceFiles(source))
	i.modelBudget, e = modelCredit([]ModelPreparationCredit{owner})
	if e != nil {
		t.Fatal(e)
	}
	before := i.modelBudget.cost
	branch, e := i.resourceFork()
	if e != nil {
		t.Fatal(e)
	}
	if _, e = branch.modelRequest(&Profile{Path: "ribbon.mdl"}, true); e != nil {
		t.Fatal(e)
	}
	branch.discardResourceFork()
	if i.modelBudget.cost != before || len(i.modelBudget.billed) != 0 || len(i.modelBudget.directories) != 0 {
		t.Fatal("失败fork保留候选收费或正文")
	}
	if len(owner.events) == 0 {
		t.Fatal("真实分配未经过外部联合银行")
	}
	// 同allocation异bytes是类型化拒绝；不能以SHA把独立分配假作共享。
	i, m := r16ImportModel(t, source)
	ptr := m.Ribbon
	i.modelBudget.billed[ptr] = 1
	if e = i.billModel(m, true); e == nil {
		t.Fatal("同identity异bytes未拒")
	} else {
		var typed *ModelPreparationBudgetError
		if !errors.As(e, &typed) {
			t.Fatal(e)
		}
	}
}
