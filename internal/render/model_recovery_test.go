package render

import (
	"reflect"
	"testing"
)

func TestR3RendererRecoveryCheckpointAndOrderedTail(t *testing.T) {
	input := testScene(9)
	r, _ := testRenderer(t, 9)
	prepareTestModel(t, r)
	cp, e := r.ExportModelState()
	if e != nil {
		t.Fatal(e)
	}
	shadow, e := r.ExportFixedShadowState()
	if e != nil {
		t.Fatal(e)
	}
	integrity := cp.Info().Integrity
	old := input.Objects[0]
	moved := old
	moved.World[12] = 128
	removed := ChangeSet{DocID: input.DocID, BaseRevision: 1, Revision: 2, Remove: []ObjectID{old.ID}}
	added := ChangeSet{DocID: input.DocID, BaseRevision: 2, Revision: 3, Upsert: []Object{moved}}
	for _, delta := range []ChangeSet{removed, added} {
		if e := r.Apply(delta); e != nil {
			t.Fatal(e)
		}
	}
	liveToken := r.scene.objects[old.ID].token
	input.Revision = 3
	input.Objects = []Object{moved}
	input.ModelRecovery = cp
	input.FixedShadowState = &shadow
	input.PendingShadowChanges = []ChangeSet{removed, added}
	for attempt := 0; attempt < 2; attempt++ {
		f := newFakeResources()
		next := newRenderer(f, 80+uint64(attempt))
		next.camera = f.ref()
		if e := next.SetView(testView()); e != nil {
			t.Fatal(e)
		}
		if attempt == 0 {
			f.failGeometry = f.geometryCalls + 1
		}
		e := next.Open(input)
		if attempt == 0 {
			if e == nil || next.scene != nil {
				t.Fatal("恢复Open失败部分发布")
			}
			continue
		}
		if e != nil {
			t.Fatal(e)
		}
		if next.lastSampleSerial != cp.Info().LastSampleSerial || next.scene.objects[old.ID].token != liveToken || next.scene.modelTokens.next != r.scene.modelTokens.next {
			t.Fatal("恢复重放重分token/丢时钟边界")
		}
		prepareTestModel(t, next)
		if next.modelFrame.sample <= cp.Info().LastSampleSerial {
			t.Fatal("恢复序号倒退")
		}
	}
	if cp.Info().Integrity != integrity || integrity != modelRecoveryIntegrity(cp) {
		t.Fatal("Open消费或改写checkpoint输入")
	}
	bad := input
	bad.PendingShadowChanges = []ChangeSet{added}
	if s, e := coldModelCPU(bad); e != nil {
		t.Fatal(e)
	} else if _, e = s.restoreModels(bad); e == nil {
		t.Fatal("tail跳号仍接受")
	}
	bad = input
	bad.PendingShadowChanges = []ChangeSet{removed, removed, added}
	if s, e := coldModelCPU(bad); e != nil {
		t.Fatal(e)
	} else if _, e = s.restoreModels(bad); e == nil {
		t.Fatal("重复tail仍接受")
	}
}
func TestR3RendererRecoveryColdBaseCatalogAndOwnership(t *testing.T) {
	input := testScene(9)
	cp, e := NewModelRecoveryState(input)
	if e != nil {
		t.Fatal(e)
	}
	shadow, e := NewFixedShadowState(input)
	if e != nil {
		t.Fatal(e)
	}
	if cp.Info().Revision != 1 || cp.Info().LastSampleSerial != 0 || cp.Info().SimulationRevision != 1 {
		t.Fatal("首次GPU失败缺独立真实冷基底", cp.Info())
	}
	input.ModelRecovery = cp
	input.FixedShadowState = &shadow
	s, e := coldModelCPU(input)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = s.restoreModels(input); e != nil {
		t.Fatal(e)
	}
	tokens := cp.tokens.next
	s.modelTokens.next++
	s.objects[input.Objects[0].ID].geoTokens[0]++
	if cp.tokens.next != tokens || reflect.DeepEqual(s.objects[input.Objects[0].ID].geoTokens, cp.instances[0].geos) {
		t.Fatal("checkpoint借用活页可写正文")
	}
	changed := input
	changed.Models = append([]ModelAsset(nil), input.Models...)
	changed.Models[0].SourceKey = LogicalSourceKey{33}
	next, e := coldModelCPU(changed)
	if e == nil {
		_, e = next.restoreModels(changed)
	}
	if e == nil {
		t.Fatal("来源catalog变化未拒绝恢复")
	}
	tampered := *cp
	tampered.info.Revision++
	input.ModelRecovery = &tampered
	next, e = coldModelCPU(input)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = next.restoreModels(input); e == nil {
		t.Fatal("checkpoint完整性变化仍接受")
	}
}
