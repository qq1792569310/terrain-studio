package sceneimport

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/war3/imp"
	"terrainstudiokaijuv3/internal/war3/obj"
)

func TestModelImportExternalClosure(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	files := map[string]string{
		"models/主.mdl": `Version { FormatVersion 800, }
Textures 3 { Bitmap { Image "war3mapImported\same.blp", } Bitmap { Image "Other\same.blp", } Bitmap { Image "Textures\Client.blp", } }
Attachment "子" { Path "Children\child.mdl", }`,
		"models/Children/child.mdl": `Textures 1 { Bitmap { Image "war3mapImported\same.blp", } }`,
		"war3mapImported/same.blp":  "第一张",
		"Other/same.blp":            "另一张",
		"unused.mdx":                "未引用坏文件",
	}
	for name, body := range files {
		filename := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(filename), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filename, []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	request := ModelImportRequest{SourcePath: filepath.Join(dir, "models", "主.mdl"), DependencyRoot: dir}
	const prefix = "war3mapImported\\v3\\D000\\"
	var queried []string
	existing := func(name string) (bool, error) {
		queried = append(queried, name)
		return name == "Textures/Client.blp", nil
	}
	model, members, err := assembleExternalModel(ctx, request, prefix, existing)
	if err != nil || len(members) != 4 || model != members[0].Name {
		t.Fatal("外部模型没有闭合实际子模型与两张同名贴图", model, len(members), err)
	}
	if members[1].Name == members[2].Name || string(members[1].Data) != "第一张" || string(members[2].Data) != "另一张" {
		t.Fatal("外部同名贴图的目录身份被合并")
	}
	for _, want := range []string{members[1].Name, members[2].Name, members[3].Name, `Textures\Client.blp`} {
		if !bytes.Contains(members[0].Data, []byte(want)) {
			t.Fatal("外部或客户端路径未按来源改写", want)
		}
	}
	if !bytes.Contains(members[3].Data, []byte(members[1].Name)) || !reflect.DeepEqual(queried, []string{"Textures/Client.tga", "Textures/Client.blp"}) {
		t.Fatal("共享贴图或客户端依赖判定不符", queried)
	}
	raw, err := os.ReadFile(request.SourcePath)
	if err != nil || string(raw) != files["models/主.mdl"] {
		t.Fatal("外部模型源被修改", err)
	}
	if _, _, err = assembleExternalModel(ctx, request, prefix, func(string) (bool, error) { return false, nil }); !errors.Is(err, ErrMissing) || !strings.Contains(err.Error(), "Client.blp") {
		t.Fatal("真实缺席的依赖未报告原引用", err)
	}
	if err = os.MkdirAll(filepath.Join(dir, "Textures", "Client.blp"), 0700); err != nil {
		t.Fatal(err)
	}
	queried = nil
	if _, _, err = assembleExternalModel(ctx, request, prefix, existing); err == nil || len(queried) != 0 {
		t.Fatal("坏外部覆盖回退了客户端", queried, err)
	}
}

func TestModelImportProfileHistory(t *testing.T) {
	ctx := context.Background()
	files, game := r8FullColdFiles()
	files["doodads\\doodads.slk"] = r2SLK([]string{"ID", "Name", "file", "numVar", "pathtex", "shadow", "maxpitch"},
		[]string{"D000", "装饰模板", "Base/Model", "3", "_", "1", "20"})
	files["units\\destructabledata.slk"] = r2SLK([]string{"ID", "file", "pathtex", "pathtexdeath", "shadow", "walkable"},
		[]string{"B000", "Base/Model", "_", "_", "_", "0"})
	id := [4]byte{'D', '0', '0', '0'}
	original := &obj.Table{Version: 1, Leveled: true, Tail: make([]byte, 4), Entries: []obj.Entry{{
		OldID: id, Block: obj.OriginalBlock, Mods: []obj.Modification{{FieldID: [4]byte{'d', 'n', 'a', 'm'}, Type: obj.ValueString, String: "原改名"}},
	}}}
	body, err := original.Build()
	if err != nil {
		t.Fatal(err)
	}
	files["war3map.w3d"] = body
	files["war3map.imp"] = (&imp.File{Entries: []imp.Entry{{Flags: 5, Path: "旧贴图.tga"}}}).Build()
	shape := strings.Replace(r75SceneMesh, "ReplaceableId 1,", `Image "package.tga",`, 1)
	files["base\\model.mdl"] = []byte(shape)
	files["package.tga"] = r2TGA(1, 1, []byte{0, 0, 255, 255})
	mapPath, gameDir := filepath.Join(t.TempDir(), "model-import.w3x"), t.TempDir()
	r8Archive(t, mapPath, files)
	r8Archive(t, filepath.Join(gameDir, "war3.mpq"), game)
	rules, err := ReadOpenRules(ctx, mapPath, gameDir, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	holder := &PolicyHolder{}
	doc, err := editdoc.Open(mapPath, editdoc.OpenOptions{WorkDir: t.TempDir(), BrushRules: &rules, PlacementPolicy: holder.Placement})
	if err != nil {
		t.Fatal(err)
	}
	defer doc.Close()
	previous, err := Prepare(ctx, doc, gameDir, nil)
	if err != nil {
		t.Fatal("未到冷目录前置", err)
	}
	if err = holder.Publish(previous.Manifest); err != nil {
		t.Fatal(err)
	}
	if err = doc.BindNativePoints(previous.Scene.DocID, previous.Scene.Revision, previous.Scene.NativePoints); err != nil {
		t.Fatal(err)
	}
	if err = doc.BindPathingRules(previous.PathingRules); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	source := filepath.Join(dir, "新模型.mdl")
	if err = os.WriteFile(source, []byte(shape), 0600); err != nil {
		t.Fatal(err)
	}
	texture := filepath.Join(dir, "package.tga")
	if err = os.WriteFile(texture, []byte("坏外部贴图"), 0600); err != nil {
		t.Fatal(err)
	}
	request := ModelImportRequest{SourcePath: source}
	before := doc.State()
	if candidate, _, _, err := PrepareModelImport(ctx, doc, previous, request); err == nil || candidate != nil || doc.State() != before {
		t.Fatal("坏外部贴图被地图同名或替代像素覆盖", err)
	}
	externalTexture := r2TGA(1, 1, []byte{255, 0, 0, 255})
	if err = os.WriteFile(texture, externalTexture, 0600); err != nil {
		t.Fatal(err)
	}
	candidate, members, result, err := PrepareModelImport(ctx, doc, previous, request)
	if err != nil || result.TypeID == id || result.Kind != "doodad" || len(members) != 4 || doc.State() != before {
		t.Fatal("候选没有生成新的非单位类型及四个资源成员", result, err)
	}
	profile, ready := candidate.FindProfile(result.TypeID, 0)
	if !ready || !profile.Editable || profile.Name != "新模型" || profile.Kind != "doodad" || profile.DefinitionScale != 1 ||
		profile.DefinitionRGB != [3]byte{255, 255, 255} || profile.hasTerrainTilt() || profile.ModelShadow || !nonePath(profile.Pathing) {
		t.Fatal("默认导入物编的比例、色、倾斜、投影或寻路不符", profile)
	}
	wantOriginal, err := obj.Parse(body, true)
	if err != nil {
		t.Fatal(err)
	}
	gotTable, err := obj.Parse(members[3].Data, true)
	if err != nil || gotTable.Version != 1 || !bytes.Equal(gotTable.Tail, original.Tail) ||
		!bytes.Equal(gotTable.Entries[0].OriginalBytes(), wantOriginal.Entries[0].OriginalBytes()) ||
		gotTable.Entries[1].OldID != id || gotTable.Entries[1].NewID != result.TypeID || !bytes.Equal(members[1].Data, externalTexture) {
		t.Fatal("追加物编改变原版本、记录、尾部或外部贴图", err)
	}
	meta := func(command string) editdoc.Meta {
		return editdoc.Meta{CommandID: command, ExpectedRevision: doc.State().Revision}
	}
	change, err := doc.ImportResources(meta("model-import"), members)
	if err != nil || !change.ResourcesChanged {
		t.Fatal("候选成员未进入作者资源事务", err)
	}
	if err = doc.AppendPathingProfiles(before.DocID, doc.State().Revision, candidate.PathingRules.Placements, func() error {
		return holder.ReplaceProfiles(previous.Manifest, candidate.Manifest)
	}); err != nil {
		t.Fatal(err)
	}
	if _, err = doc.ReadOriginalMember(result.ModelPath); !errors.Is(err, editdoc.ErrMemberNotFound) {
		t.Fatal("原成员读口错误地看见导入资源", err)
	}
	if err = os.Remove(source); err != nil {
		t.Fatal(err)
	}
	if _, err = doc.Undo(meta("undo-import")); err != nil {
		t.Fatal(err)
	}
	undone, err := RefreshImportedProfiles(ctx, doc, candidate)
	if err != nil {
		t.Fatal(err)
	}
	intent := editdoc.PlacementIntent{AfterPresent: true, After: editdoc.Placement{TypeID: result.TypeID, Life: 255}}
	if undone.Manifest.CheckPlacement(intent) == nil || slices.ContainsFunc(undone.ObjectCatalog, func(e ObjectCatalogEntry) bool {
		return e.TypeID == result.TypeID
	}) || len(undone.Profiles) != 0 || len(undone.Scene.Models) != len(candidate.Scene.Models) {
		t.Fatal("撤销未移除资格或丢失冻结资源")
	}
	warm, err := PrepareRecovery(ctx, doc, undone)
	if err != nil || !SameResources(undone, warm) || warm.Manifest != undone.Manifest {
		t.Fatal("撤销后的同Doc恢复改变了已验证资源或资格", err)
	}
	if _, _, reuse, err := PrepareModelImport(ctx, doc, warm, ModelImportRequest{ModelPath: "Base/Model.mdl"}); err != nil || reuse.TypeID == result.TypeID {
		t.Fatal("撤销后重用了本会话物编ID", reuse, err)
	}
	if _, err = doc.Redo(meta("redo-import")); err != nil {
		t.Fatal(err)
	}
	redone, err := RefreshImportedProfiles(ctx, doc, warm)
	if err != nil || redone.Manifest.CheckPlacement(intent) != nil {
		t.Fatal("重做未从冻结资源恢复放置资格", err)
	}
	if _, copied, reused, err := PrepareModelImport(ctx, doc, redone, ModelImportRequest{ModelPath: result.ModelPath}); err != nil ||
		len(copied) != 1 || normalizedResource(reused.ModelPath) != normalizedResource(result.ModelPath) {
		t.Fatal("当前有效已有模型被重复打包或丢失", reused, err)
	}
	if _, _, _, err = PrepareModelImport(ctx, doc, redone, ModelImportRequest{ModelPath: result.ModelPath, BaseTypeID: [4]byte{'B', '0', '0', '0'}}); !errors.Is(err, editdoc.ErrInvalidEdit) {
		t.Fatal("doodad接受了destructible模板", err)
	}
}
