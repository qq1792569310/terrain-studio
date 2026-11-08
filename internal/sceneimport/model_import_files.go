package sceneimport

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

type externalModelFile struct {
	root *os.Root
	name string
}

type externalImportSlot struct {
	name    string
	loading bool
}

type externalModelImport struct {
	ctx     context.Context
	root    *os.Root
	prefix  string
	present func(string) (bool, error)
	files   map[externalModelFile]externalImportSlot
	members []editdoc.ResourceMember
}

func assembleExternalModel(ctx context.Context, request ModelImportRequest, prefix string, present func(string) (bool, error)) (string, []editdoc.ResourceMember, error) {
	source, err := filepath.Abs(request.SourcePath)
	if err != nil {
		return "", nil, err
	}
	ext := strings.ToLower(filepath.Ext(source))
	if ext != ".mdx" && ext != ".mdl" {
		return "", nil, fmt.Errorf("%w：外部模型必须是MDX或MDL：%s", editdoc.ErrInvalidEdit, source)
	}
	dir := filepath.Dir(source)
	if request.DependencyRoot != "" {
		dir, err = filepath.Abs(request.DependencyRoot)
		if err != nil {
			return "", nil, err
		}
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return "", nil, fmt.Errorf("打开模型依赖目录%s：%w", dir, err)
	}
	defer root.Close()
	file := externalModelFile{root: root}
	file.name, err = filepath.Rel(dir, source)
	if err != nil || !filepath.IsLocal(file.name) {
		// 指定的依赖根也可与主模型所在目录分开；两侧都按各自根内的相对路径查找。
		file.root, err = os.OpenRoot(filepath.Dir(source))
		if err != nil {
			return "", nil, err
		}
		defer file.root.Close()
		file.name = filepath.Base(source)
	}
	body, found, err := readExternalAsset(file)
	if err != nil {
		return "", nil, err
	}
	if !found {
		return "", nil, fmt.Errorf("%w：外部模型%s", ErrMissing, source)
	}
	batch := externalModelImport{
		ctx: ctx, root: root, prefix: prefix, present: present,
		files: map[externalModelFile]externalImportSlot{},
	}
	model, err := batch.add(file, body, true)
	if err != nil {
		return "", nil, err
	}
	return model, batch.members, nil
}

func readExternalAsset(file externalModelFile) ([]byte, bool, error) {
	info, err := file.root.Stat(file.name)
	if errors.Is(err, os.ErrNotExist) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("检查外部资源%s：%w", filepath.Join(file.root.Name(), file.name), err)
	}
	if !info.Mode().IsRegular() {
		return nil, false, fmt.Errorf("外部资源%s不是普通文件", filepath.Join(file.root.Name(), file.name))
	}
	body, err := file.root.ReadFile(file.name)
	if err != nil {
		return nil, false, fmt.Errorf("读取外部资源%s：%w", filepath.Join(file.root.Name(), file.name), err)
	}
	return body, true, nil
}

func (b *externalModelImport) add(file externalModelFile, body []byte, model bool) (string, error) {
	if err := b.ctx.Err(); err != nil {
		return "", err
	}
	key := externalModelFile{root: file.root, name: normalizedResource(file.name)}
	if slot, found := b.files[key]; found {
		if slot.loading {
			return "", fmt.Errorf("外部模型依赖成环：%s", filepath.Join(file.root.Name(), file.name))
		}
		return slot.name, nil
	}
	ext := strings.ToLower(filepath.Ext(file.name))
	index := len(b.members)
	name := fmt.Sprintf("%sasset%dx%s", b.prefix, index, ext)
	b.members = append(b.members, editdoc.ResourceMember{Name: name})
	b.files[key] = externalImportSlot{name: name, loading: true}
	if model {
		format := mdx.ClassicBinaryMDX
		if ext == ".mdl" {
			format = mdx.ClassicTextMDL
		}
		var err error
		body, err = mdx.RewriteVisualPaths(body, format, func(kind mdx.VisualPathKind, ref string) (string, error) {
			member, err := b.dependency(file, kind, ref)
			if err != nil {
				return "", fmt.Errorf("引用%s：%w", ref, err)
			}
			return member, nil
		})
		if err != nil {
			return "", fmt.Errorf("外部模型%s：%w", filepath.Join(file.root.Name(), file.name), err)
		}
	}
	b.members[index].Data = body
	b.files[key] = externalImportSlot{name: name}
	return name, nil
}

func (b *externalModelImport) dependency(owner externalModelFile, kind mdx.VisualPathKind, ref string) (string, error) {
	if err := b.ctx.Err(); err != nil {
		return "", err
	}
	name, err := modelImportPath(ref)
	if err != nil {
		return "", err
	}
	model := kind != mdx.VisualTexturePath
	ext := strings.ToLower(path.Ext(name))
	var gameCandidates []string
	declared := ""
	if model {
		gameCandidates = ordinaryModelCandidates(name, 0, kind == mdx.VisualParticleModelPath)
		if ext == ".mdx" || ext == ".mdl" {
			declared = name
		}
	} else {
		switch ext {
		case ".blp", ".tga":
			declared = name
		case "":
		default:
			return "", fmt.Errorf("贴图路径%s不是经典BLP或TGA", ref)
		}
		base := classicTextureBasename(name)
		gameCandidates = []string{base + ".tga", base + ".blp"}
	}
	localCandidates := gameCandidates
	if declared != "" {
		// 外部原文件的声明扩展优先；地图/客户端回退仍走现普通模型的取源顺序。
		localCandidates = append([]string{declared}, gameCandidates...)
	}
	seen := map[externalModelFile]bool{}
	for _, candidate := range localCandidates {
		rel := filepath.FromSlash(candidate)
		base := filepath.Base(rel)
		ownerDir := filepath.Dir(owner.name)
		locations := []externalModelFile{
			{b.root, rel},
			{owner.root, filepath.Join(ownerDir, rel)},
			{owner.root, filepath.Join(ownerDir, base)},
			{b.root, filepath.Join("war3mapImported", base)},
			{owner.root, filepath.Join(ownerDir, "war3mapImported", base)},
		}
		for _, file := range locations {
			key := externalModelFile{root: file.root, name: normalizedResource(file.name)}
			if seen[key] {
				continue
			}
			seen[key] = true
			if _, found := b.files[key]; found {
				return b.add(file, nil, model)
			}
			body, found, err := readExternalAsset(file)
			if err != nil {
				return "", err
			}
			if found {
				return b.add(file, body, model)
			}
		}
	}
	for _, candidate := range gameCandidates {
		found, err := b.present(candidate)
		if err != nil || found {
			return "", err
		}
	}
	return "", fmt.Errorf("%w：外部目录、地图和客户端均无%s", ErrMissing, ref)
}

func modelImportPath(name string) (string, error) {
	name = strings.ReplaceAll(strings.TrimSpace(name), "\\", "/")
	if !filepath.IsLocal(filepath.FromSlash(name)) || strings.ContainsAny(name, "\x00:") ||
		slices.Contains(strings.Split(name, "/"), "..") || path.Clean(name) == "." {
		return "", fmt.Errorf("%w：模型资源路径%q不是有效的相对路径", editdoc.ErrInvalidEdit, name)
	}
	return path.Clean(name), nil
}
