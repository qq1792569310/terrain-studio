package app

import (
	"errors"
	"reflect"
	"testing"

	"terrainstudiokaijuv3/internal/editdoc"
)

func TestR15ControllerSpecialReadersAndColdSnapshot(t *testing.T) {
	t.Run("外部冻结头跨真实维护而内部State不挤出", func(t *testing.T) {
		p, d := r15AppSpecialFixture(t)
		c := &Controller{doc: d, prepared: p}
		maintain := func(serial uint64) {
			t.Helper()
			state := d.State()
			runtime, err := d.TerrainRuntime(state.DocID, state.Revision)
			if err != nil {
				t.Fatal(err)
			}
			in, err := scheduleWorkerInput(runtime, r11Request(runtime.Surface, serial, 1))
			if err != nil {
				t.Fatal(err)
			}
			change, err := d.PlanMaintenance(editdoc.Meta{CommandID: "read-maintenance-" + NewID(), ExpectedRevision: state.Revision, TerrainOrder: in.AfterOrder}, in)
			if err != nil || change.Terrain == nil || change.Revision != state.Revision || d.State().TerrainOrder != in.AfterOrder {
				t.Fatal("真实M未推进Order或改变作者rev", err)
			}
		}
		maintain(1)
		head := c.StateForRead().Document
		if head.TerrainOrder == 0 {
			t.Fatal("冻结头未使用真实正Order")
		}
		q := editdoc.SpecialQuery{DocID: head.DocID, ExpectedRevision: head.Revision, ExpectedTerrainOrder: head.TerrainOrder, Limit: 256}
		original, err := c.ReadSpecial(q)
		if err != nil || !original.Info.ReadFrozen {
			t.Fatal("外部State未捕获可验证读头", err)
		}
		maintain(2)
		for n := 0; n < 32; n++ {
			if c.State().Document.TerrainOrder <= head.TerrainOrder {
				t.Fatal("内部State不再报告当前真实Order")
			}
		}
		current, err := c.ReadSpecial(q)
		if err != nil || !reflect.DeepEqual(current, original) || current.Info.TerrainOrder == d.State().TerrainOrder {
			t.Fatal("M挤出已发头、冻结正文漂移或冒当前头", err)
		}
		choices, err := c.ReadSpecialChoices(q)
		if err != nil || !reflect.DeepEqual(choices.Info, original.Info) || choices.Total != 4 {
			t.Fatal("choices未沿同一冻结头读固定U", err)
		}
		future := q
		future.ExpectedTerrainOrder = d.State().TerrainOrder + 1
		if _, err = c.ReadSpecial(future); !errors.Is(err, editdoc.ErrRevisionConflict) {
			t.Fatal("未来Order被接纳", err)
		}
		zero := q
		zero.ExpectedTerrainOrder = 0
		if _, err = c.ReadSpecial(zero); !errors.Is(err, editdoc.ErrRevisionConflict) {
			t.Fatal("0被当成通配冻结头", err)
		}
		for serial := uint64(3); serial <= 11; serial++ {
			maintain(serial)
			_ = c.StateForRead()
		}
		if _, err = c.ReadSpecial(q); !errors.Is(err, editdoc.ErrRevisionConflict) {
			t.Fatal("被8槽驱逐的旧头仍被接纳", err)
		}
	})
	p, d := r15AppSpecialFixture(t)
	c := &Controller{doc: d, prepared: p}
	q := r15SpecialQuery(d)
	view, err := c.ReadSpecial(q)
	if err != nil || view.Total != 3 || view.Rows[1].PublicHandleOperable {
		t.Fatal(view, err)
	}
	cold := specialResourceSnapshot(p, "doc", false)
	if cold == nil || cold.RawCount != 4 || cold.RuntimeCount != 3 {
		t.Fatal(cold)
	}
	choices, err := c.ReadSpecialChoices(q)
	if err != nil || choices.Total != 4 {
		t.Fatal(choices, err)
	}
	q.Offset = 1
	q.Limit = 1
	page, err := c.ReadSpecial(q)
	if err != nil || len(page.Rows) != 1 || page.Rows[0].RuntimeIndex != 1 {
		t.Fatal(page, err)
	}
	page.Rows[0].Origin[0] = 99999
	again, _ := c.ReadSpecial(q)
	if again.Rows[0].Origin[0] == 99999 {
		t.Fatal("只读表借用作者")
	}
	change, err := d.ApplySpecial(editdoc.Meta{CommandID: "author-ahead", ExpectedRevision: 1}, editdoc.SpecialEdit{Steps: []editdoc.SpecialStep{{Remove: &editdoc.SpecialRemove{Handle: view.Rows[0].Handle}}}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = c.ReadSpecial(q); !errors.Is(err, editdoc.ErrRevisionConflict) {
		t.Fatal("旧CAS仍读当前", err)
	}
	q = r15SpecialQuery(d)
	if q.ExpectedTerrainOrder != change.Terrain.Info().AfterOrder || p.Scene.Revision == d.State().Revision {
		t.Fatal("bootstrap来自render镜像")
	}
	c.renderBlocked = true
	ahead, err := c.ReadSpecial(q)
	if err != nil || ahead.Info.Revision != d.State().Revision || ahead.Info.TerrainOrder != d.State().TerrainOrder {
		t.Fatal("作者已提交GPU失败时无法读真实Order", err)
	}
	if now := specialResourceSnapshot(p, "doc", false); now.RawCount != cold.RawCount || now.DefinitionKey != cold.DefinitionKey {
		t.Fatal("当前查询污染冷来源快照")
	}
	q.ExpectedTerrainOrder++
	if _, err = c.ReadSpecialChoices(q); !errors.Is(err, editdoc.ErrRevisionConflict) {
		t.Fatal("choices未来Order接纳", err)
	}
	c.loading = true
	if _, err = c.ReadSpecial(r15SpecialQuery(d)); !errors.Is(err, editdoc.ErrBusy) {
		t.Fatal(err)
	}
}
