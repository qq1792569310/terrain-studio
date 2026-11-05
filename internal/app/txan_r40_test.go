package app

import (
	"context"
	"testing"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/sceneimport"
	"terrainstudiokaijuv3/internal/war3/kkwerand"
)

// 冷开按实际产品双policy和完整运行根接纳，不以Prepare成功代替宿主绑定。
func r40HostOpen(t *testing.T, path string, base *sceneimport.Prepared, id string, random *kkwerand.Process) (*sceneimport.Prepared, *editdoc.Document) {
	t.Helper()
	work := t.TempDir()
	rules, err := sceneimport.ReadOpenRulesWithProfile(context.Background(), path, base.GameDir, work, base.EditorProfile)
	if err != nil {
		t.Fatal(err)
	}
	policy := new(sceneimport.PolicyHolder)
	controller := &Controller{opts: Options{Random: random}}
	options := controller.authorOpenOptions(work, base.GamePaths, &rules, policy)
	options.DocumentID = id
	document, err := editdoc.Open(path, options)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = document.Close() })
	prepared, err := sceneimport.PrepareWithProfile(context.Background(), document, base.GameDir, base.EditorProfile, nil)
	if err != nil || prepared.Rules.ID != rules.ID {
		t.Fatal("TXAN正式冷Prepare失败", err)
	}
	if prepared.Scene.DocID == "" || document.State().DocID != prepared.Scene.DocID {
		t.Fatal("TXAN冷根缺实际Doc身份", id)
	}
	if err = bindPreparedNative(document, prepared); err != nil {
		t.Fatal(err)
	}
	if err = document.BindPathingRules(prepared.PathingRules); err != nil {
		t.Fatal(err)
	}
	if err = bindPreparedTerrain(document, prepared); err != nil {
		t.Fatal(err)
	}
	if err = policy.Publish(prepared.Manifest); err != nil {
		t.Fatal(err)
	}
	return prepared, document
}
