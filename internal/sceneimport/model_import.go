package sceneimport

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"path"
	"path/filepath"
	"strings"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/gamedata"
	"terrainstudiokaijuv3/internal/war3/imp"
	"terrainstudiokaijuv3/internal/war3/obj"
)

type ModelImportRequest struct {
	SourcePath, ModelPath, DependencyRoot, Kind, Name string
	BaseTypeID                                        [4]byte
}

type ModelImportResult struct {
	TypeID          [4]byte
	Kind, ModelPath string
	Members         []string
}

// PrepareModelImport在未发布的资源视图中验证一个新普通对象类型及其直接派生。
// 返回成员供调用方一次作者提交；失败不改作者、历史或先前资源目录。
func PrepareModelImport(ctx context.Context, doc *editdoc.Document, previous *Prepared, request ModelImportRequest) (*Prepared, []editdoc.ResourceMember, ModelImportResult, error) {
	var result ModelImportResult
	if doc == nil || previous == nil || previous.Manifest == nil {
		return nil, nil, result, fmt.Errorf("模型导入缺少当前Doc资源")
	}
	state := doc.State()
	if state.Closed || state.DocID != previous.Scene.DocID || state.DocID != previous.Manifest.docID {
		return nil, nil, result, fmt.Errorf("模型导入不是当前Doc")
	}
	if err := ctx.Err(); err != nil {
		return nil, nil, result, err
	}
	request.SourcePath = strings.TrimSpace(request.SourcePath)
	request.ModelPath = strings.TrimSpace(request.ModelPath)
	request.DependencyRoot = strings.TrimSpace(request.DependencyRoot)
	request.Name = strings.TrimSpace(request.Name)
	request.Kind = strings.TrimSpace(request.Kind)
	if request.Kind == "" {
		request.Kind = "doodad"
	}
	external := request.SourcePath != ""
	if external == (request.ModelPath != "") || !external && request.DependencyRoot != "" {
		return nil, nil, result, fmt.Errorf("%w：SourcePath与ModelPath二选一，DependencyRoot只用于外部模型", editdoc.ErrInvalidEdit)
	}
	if request.Kind != "doodad" && request.Kind != "destructible" {
		return nil, nil, result, fmt.Errorf("%w：模型导入Kind只支持doodad或destructible", editdoc.ErrInvalidEdit)
	}
	if strings.ContainsRune(request.Name, 0) {
		return nil, nil, result, fmt.Errorf("%w：对象名称含NUL", editdoc.ErrInvalidEdit)
	}
	game, err := gamedata.Open(previous.GameDir)
	if err != nil {
		return nil, nil, result, err
	}
	defer game.Close()
	i := newProfileImporter(ctx, doc, game, previous)
	definitions, err := i.ordinaryDefinitions()
	if err != nil {
		return nil, nil, result, err
	}
	member, leveled, target := "war3map.w3d", true, &definitions.dmods
	if request.Kind == "destructible" {
		member, leveled, target = "war3map.w3b", false, &definitions.bmods
	}
	if *target == nil {
		*target = &obj.Table{Version: 2, Leveled: leveled}
	}
	if (*target).UnknownTail {
		return nil, nil, result, fmt.Errorf("%w：%s含未知尾部，无法追加物编", editdoc.ErrUnsupported, member)
	}
	template, err := selectImportTemplate(previous, definitions, request.Kind, request.BaseTypeID)
	if err != nil {
		return nil, nil, result, err
	}
	id, err := allocateImportedType(previous, definitions, request.Kind)
	if err != nil {
		return nil, nil, result, err
	}
	view := i.doc.(*editdoc.ResourceView)
	var members []editdoc.ResourceMember
	var model string
	if external {
		present := func(name string) (bool, error) {
			found, err := view.HasOriginalMember(name)
			if err != nil {
				return false, &ResourceReadError{Path: name, Source: "map", Cause: err}
			}
			if found {
				return true, nil
			}
			found, source, err := game.HasSource(name)
			if err != nil {
				return false, &ResourceReadError{Path: name, Source: source, Cause: err}
			}
			return found, nil
		}
		prefix := fmt.Sprintf("war3mapImported\\v3\\%s\\%s\\", id, rand.Text())
		model, members, err = assembleExternalModel(ctx, request, prefix, present)
		if err != nil {
			return nil, nil, result, err
		}
		body, err := appendImportTable(view, members)
		if err != nil {
			return nil, nil, result, err
		}
		members = append(members, editdoc.ResourceMember{Name: imp.MemberName, Data: body})
	} else {
		model, err = modelImportPath(request.ModelPath)
		if err != nil {
			return nil, nil, result, err
		}
	}
	name := request.Name
	if name == "" {
		base := path.Base(model)
		if external {
			base = filepath.Base(request.SourcePath)
		}
		name = strings.TrimSuffix(base, path.Ext(base))
	}
	table := *target
	entry := importedDefinition(table, template, id, request.Kind, name, strings.ReplaceAll(model, "/", "\\"), request.BaseTypeID != ([4]byte{}))
	table.Entries = append(table.Entries, entry)
	table.Reindex()
	body, err := table.Build()
	if err != nil {
		return nil, nil, result, fmt.Errorf("追加物编%s：%w", member, err)
	}
	members = append(members, editdoc.ResourceMember{Name: member, Data: body})
	candidateView, err := view.WithMembers(members)
	if err != nil {
		return nil, nil, result, err
	}
	i.doc = candidateView
	i.strictVisualPaths = external
	i.record(member, "map", body)
	profile := resolveProfile(id, 0, definitions.doodads, definitions.destructs, definitions.dmods, definitions.bmods)
	next, err := i.prepareProfile(previous, profile, state.Revision)
	if err != nil {
		return nil, nil, result, err
	}
	profile, _ = next.FindProfile(id, 0)
	if external && normalizedResource(profile.Path) != normalizedResource(model) {
		return nil, nil, result, fmt.Errorf("导入模型%s实际取源为%s", model, profile.Path)
	}
	next.ObjectCatalog = append(append([]ObjectCatalogEntry(nil), previous.ObjectCatalog...), importedCatalogEntry(profile))
	sortObjectCatalog(next.ObjectCatalog)
	next.imported = cloneMap(previous.imported)
	next.imported[id] = cacheImportedProfile(previous, next, profile)
	result = ModelImportResult{TypeID: id, Kind: request.Kind, ModelPath: strings.ReplaceAll(profile.Path, "/", "\\")}
	for _, asset := range members {
		result.Members = append(result.Members, asset.Name)
	}
	return next, members, result, nil
}

func appendImportTable(view *editdoc.ResourceView, members []editdoc.ResourceMember) ([]byte, error) {
	file := &imp.File{}
	body, err := view.ReadOriginalMember(imp.MemberName)
	if err == nil {
		file, err = imp.Parse(body)
	}
	if err != nil && !errors.Is(err, editdoc.ErrMemberNotFound) {
		return nil, fmt.Errorf("导入清单%s：%w", imp.MemberName, err)
	}
	seen := make(map[string]bool, len(file.Entries)+len(members))
	for _, entry := range file.Entries {
		seen[normalizedResource(entry.StoragePath())] = true
	}
	for _, member := range members {
		key := normalizedResource(member.Name)
		present, err := view.HasOriginalMember(member.Name)
		if err != nil {
			return nil, err
		}
		if present || seen[key] {
			return nil, fmt.Errorf("%w：导入成员%s已经存在", editdoc.ErrInvalidEdit, member.Name)
		}
		seen[key] = true
		file.Entries = append(file.Entries, imp.Entry{Flags: 13, Path: member.Name})
	}
	return file.Build(), nil
}
