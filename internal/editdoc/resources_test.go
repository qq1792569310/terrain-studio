package editdoc

import (
	"bytes"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"

	"terrainstudiokaijuv3/internal/mpq"
)

// 沿用document_test/save_test的合法作者与独占reader夹具；资源格式解析属于准备层，本文只检查正文所有权。
func TestResourceViewFreezesCurrentAndOriginalMembers(t *testing.T) {
	d := fixtureDocument(t, 9, 9, 0, OpenOptions{})
	d.reader = &fixtureReader{files: map[string][]byte{"shared.blp": []byte("原纹理")}, reads: map[string]int{}}
	before := d.State()
	old := d.ResourceView()
	members := []ResourceMember{{Name: "Models/New.mdx", Data: []byte("新模型")}, {Name: "SHARED.BLP", Data: []byte("新纹理")}}
	candidate, err := old.WithMembers(members)
	if err != nil || d.State() != before {
		t.Fatal("候选资源改动作者状态", err)
	}
	members[0].Data[0] = 0
	if got, err := candidate.ReadOriginalMember("models\\new.mdx"); err != nil || string(got) != "新模型" {
		t.Fatal("候选借入可写正文", err)
	}
	if _, err := old.ReadOriginalMember("models\\new.mdx"); !errors.Is(err, ErrMemberNotFound) {
		t.Fatal("候选污染原视图", err)
	}
	members[0].Data = []byte("新模型")
	reader := d.reader.(*fixtureReader)
	reader.err = errors.New("受控原包坏读")
	if _, err := d.ImportResources(command(d, "坏读导入"), members); !errors.Is(err, reader.err) || d.State() != before {
		t.Fatal("原包坏读被当缺失或提前提交资源", err)
	}
	reader.err = nil
	change, err := d.ImportResources(command(d, "导入"), members)
	if err != nil || !change.ResourcesChanged || !slices.Equal(change.ResourceMembers, []string{"models\\new.mdx", "shared.blp"}) {
		t.Fatal("导入未返回净成员", change, err)
	}
	current := d.ResourceView()
	members[0].Data[0] = 0
	for _, read := range []func(string) ([]byte, error){d.ReadOriginalMember, old.ReadOriginalMember} {
		if got, err := read("shared.blp"); err != nil || string(got) != "原纹理" {
			t.Fatal("导入改写原始读面", err)
		}
	}
	copyBody, err := current.ReadOriginalMember("models/new.mdx")
	if err != nil || string(copyBody) != "新模型" {
		t.Fatal("导入借入调用方可写正文", err)
	}
	copyBody[0] = 0
	if got, err := current.ReadOriginalMember("models/new.mdx"); err != nil || string(got) != "新模型" {
		t.Fatal("普通资源读取没有返回副本", err)
	}
	if present, err := current.HasOriginalMember("MODELS/NEW.MDX"); err != nil || !present {
		t.Fatal("有效资源存在查询漏覆盖", err)
	}
	if size, err := current.OriginalMemberSize("MODELS/NEW.MDX"); err != nil || size != uint64(len("新模型")) {
		t.Fatal("有效资源大小查询漏覆盖", size, err)
	}
	held, err := current.ReadOriginalTextureView("shared.blp")
	if err != nil {
		t.Fatal(err)
	}
	second, err := current.ReadOriginalTextureView("shared.blp")
	if err != nil || &held[0] != &second[0] {
		t.Fatal("纹理只读口未共享冻结正文", err)
	}
	if _, err := d.Undo(command(d, "撤销导入")); err != nil {
		t.Fatal(err)
	}
	if got, err := d.ResourceView().ReadOriginalMember("shared.blp"); err != nil || string(got) != "原纹理" {
		t.Fatal("撤销未恢复有效资源", err)
	}
	if got, err := current.ReadOriginalMember("shared.blp"); err != nil || string(got) != "新纹理" {
		t.Fatal("撤销写穿旧视图", err)
	}
	if err := d.Close(); err != nil {
		t.Fatal(err)
	}
	if got, err := current.ReadOriginalTextureView("shared.blp"); err != nil || string(got) != "新纹理" || &got[0] != &held[0] {
		t.Fatal("关闭覆写仍由旧视图持有的资源", err)
	}
}

func TestResourceImportSharesHistoryAndMemo(t *testing.T) {
	// r11ScaleDocument提供真实已绑定的调度作者，避免仅凭未绑定Doc掩盖版本/order断裂。
	d := r11ScaleDocument(t, 33)
	state := d.State()
	if err := d.AppendPathingProfiles(state.DocID, state.Revision, []PlacementPathingRule{{TypeID: [4]byte{'Z', 'P', 'f', 'w'}, Variation: 3, Kind: "doodad"}}, nil); err != nil {
		t.Fatal(err)
	}
	members := []ResourceMember{{Name: "models/import.mdx", Data: []byte("模型正文")}}
	meta := command(d, "资源导入")
	imported, err := d.ImportResources(meta, members)
	if err != nil || imported.Terrain == nil || imported.Terrain.Info().Kind != TerrainPlanStampOnly || imported.Terrain.Info().Revision != imported.Revision || imported.Terrain.Info().AfterOrder <= state.TerrainOrder || !d.State().Dirty {
		t.Fatal("资源作者没有推进真实调度身份", imported, err)
	}
	committed := d.State()
	if replay, err := d.ImportResources(meta, members); err != nil || !replay.Replayed || replay.ResourcesChanged || d.State() != committed {
		t.Fatal("资源memo重放改变作者", replay, err)
	}
	if _, err := d.ImportResources(meta, []ResourceMember{{Name: members[0].Name, Data: []byte("不同正文")}}); !errors.Is(err, ErrCommandConflict) || d.State() != committed {
		t.Fatal("同命令不同资源没有冲突", err)
	}
	if noop, err := d.ImportResources(command(d, "相同资源"), members); err != nil || !noop.Noop || noop.ResourcesChanged || d.State() != committed {
		t.Fatal("相同资源误加历史或版本", noop, err)
	}
	for _, invalid := range [][]ResourceMember{
		{{Name: "../escape.mdx", Data: []byte("正文")}},
		{{Name: "a.mdx"}, {Name: "A.MDX"}},
	} {
		if _, err := d.ImportResources(command(d, "非法成员"), invalid); !errors.Is(err, ErrInvalidEdit) || d.State() != committed {
			t.Fatal("成员边界失败改变作者", err)
		}
	}
	placed := applyOK(t, d, "普通放置", Edit{Add: []PlacementSpec{simplePlacement(1024, 1024)}})
	if placed.ResourcesChanged || len(placed.Added) != 1 || placed.Terrain.Info().BeforeOrder != imported.Terrain.Info().AfterOrder {
		t.Fatal("导入后普通作者未接同一调度前态", placed)
	}
	undoPlacement, err := d.Undo(command(d, "撤销放置"))
	if err != nil || undoPlacement.ResourcesChanged || len(undoPlacement.Removed) != 1 {
		t.Fatal("历史没有先撤销后续放置", undoPlacement, err)
	}
	undoImport, err := d.Undo(command(d, "撤销资源"))
	if err != nil || !undoImport.ResourcesChanged || undoImport.Terrain.Info().BeforeOrder != undoPlacement.Terrain.Info().AfterOrder || undoImport.Terrain.Info().Revision != undoImport.Revision {
		t.Fatal("资源撤销未接普通历史或调度前态", undoImport, err)
	}
	if _, err := d.ResourceView().ReadOriginalMember(members[0].Name); !errors.Is(err, ErrMemberNotFound) {
		t.Fatal("资源撤销后仍激活", err)
	}
	redoImport, err := d.Redo(command(d, "重做资源"))
	if err != nil || !redoImport.ResourcesChanged || redoImport.Terrain.Info().BeforeOrder != undoImport.Terrain.Info().AfterOrder {
		t.Fatal("资源重做未接实际调度前态", redoImport, err)
	}
	if redo, err := d.Redo(command(d, "重做放置")); err != nil || redo.ResourcesChanged || len(redo.Added) != 1 {
		t.Fatal("重做没有恢复后续放置", redo, err)
	}
	if _, err := d.Undo(command(d, "分支撤销放置")); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Undo(command(d, "分支撤销资源")); err != nil {
		t.Fatal(err)
	}
	if _, err := d.ImportResources(command(d, "新资源分支"), []ResourceMember{{Name: "models/branch.mdx", Data: []byte("分支正文")}}); err != nil || d.State().CanRedo {
		t.Fatal("新资源没有截断同一Redo历史", err)
	}
}

func TestResourceSaveNetWritesAndSavedDirty(t *testing.T) {
	d, output := fakeSaveDocument(t)
	d.reader = &fixtureReader{files: map[string][]byte{"war3map.w3d": []byte("原物编"), "same.blp": []byte("未变纹理")}, reads: map[string]int{}}
	members := []ResourceMember{{Name: "models/new.mdx", Data: []byte("模型正文")}, {Name: "war3map.w3d", Data: []byte("新物编")}, {Name: "same.blp", Data: []byte("未变纹理")}}
	if _, err := d.ImportResources(command(d, "导入"), members); err != nil {
		t.Fatal(err)
	}
	before := d.State()
	failure := errors.New("受控保存失败")
	d.saver = func(string, string, map[string][]byte, mpq.SaveChecks, mpq.Logf) error { return failure }
	if _, err := d.SaveAs(output); !errors.Is(err, failure) || d.State() != before {
		t.Fatal("资源保存失败改变保存根", err)
	}
	wantWrites := []string{"models\\new.mdx", "war3map.w3d"}
	// 夹具原本没有区域、镜头和单位摆放表，资源保存仍需保留这些缺失断言。
	originalMissing := []string{"war3map.w3c", "war3map.w3r", "war3mapUnits.doo"}
	wantMissing := originalMissing
	d.saver = func(source, target string, writes map[string][]byte, checks mpq.SaveChecks, logf mpq.Logf) error {
		var names []string
		for name, body := range writes {
			names = append(names, name)
			if !bytes.Equal(checks.Members[name], body) {
				return fmt.Errorf("资源写入没有独立回读预期：%s", name)
			}
		}
		slices.Sort(names)
		if source != d.basePath || target != output || !slices.Equal(names, wantWrites) || !slices.Equal(checks.Missing, wantMissing) {
			return fmt.Errorf("没有从原包净写资源：写%v，缺失%v", names, checks.Missing)
		}
		if err := checks.BeforePublish(); err != nil {
			return err
		}
		*checks.PublishedSHA256 = strings.Repeat("1", 64)
		return nil
	}
	if receipt, err := d.SaveAs(output); err != nil || !reflect.DeepEqual(receipt.WrittenMembers, wantWrites) || d.State().Dirty {
		t.Fatal("资源保存未建立检查点", receipt, err)
	}
	if _, err := d.Undo(command(d, "撤销已保存资源")); err != nil || !d.State().Dirty {
		t.Fatal("撤销离开已保存根未标dirty", err)
	}
	wantWrites, wantMissing = nil, append([]string{"models\\new.mdx"}, originalMissing...)
	if _, err := d.SaveAs(output); err != nil || d.State().Dirty {
		t.Fatal("撤销后保存残留新资源或未更新检查点", err)
	}
	if _, err := d.Redo(command(d, "重做已撤销资源")); err != nil || !d.State().Dirty {
		t.Fatal("重做离开撤销后保存根未标dirty", err)
	}
	wantWrites, wantMissing = []string{"models\\new.mdx", "war3map.w3d"}, originalMissing
	if _, err := d.SaveAs(output); err != nil || d.State().Dirty {
		t.Fatal("重做资源保存失败", err)
	}
	if _, err := d.ImportResources(command(d, "修改已保存模型"), []ResourceMember{{Name: members[0].Name, Data: []byte("其它模型")}}); err != nil || !d.State().Dirty {
		t.Fatal("改变已保存正文没有dirty", err)
	}
	if _, err := d.ImportResources(command(d, "恢复保存正文"), members[:1]); err != nil || d.State().Dirty {
		t.Fatal("等价新根不能恢复已保存正文", err)
	}
	if _, err := d.ImportResources(command(d, "恢复原物编"), []ResourceMember{{Name: "war3map.w3d", Data: []byte("原物编")}}); err != nil {
		t.Fatal(err)
	}
	wantWrites = []string{"models\\new.mdx"}
	if _, err := d.SaveAs(output); err != nil || d.State().Dirty {
		t.Fatal("原物编净零仍进入写集", err)
	}
}
