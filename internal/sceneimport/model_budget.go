package sceneimport

import (
	"errors"
	"fmt"
	"math"
	"os"
	"strings"

	"terrainstudiokaijuv3/internal/editdoc"
)

const ModelCompileMaxWorkSteps uint64 = 1 << 26

func modelSum(v ...uint64) (uint64, error) {
	var n uint64
	for _, x := range v {
		if x > math.MaxUint64-n {
			return 0, errors.New("模型资源成本加法溢出")
		}
		n += x
	}
	return n, nil
}
func modelMul(a, b uint64) (uint64, error) {
	if b != 0 && a > math.MaxUint64/b {
		return 0, errors.New("模型资源成本乘法溢出")
	}
	return a * b, nil
}

// 缺Size能力不得读正文探大小；尺寸和Read必须指向同一真实胜出源。
func (i *importer) modelRead(name string) ([]byte, error) {
	return i.modelReadUsing(name, i.read)
}

func (i *importer) modelReadUsing(name string, read func(string) ([]byte, error)) ([]byte, error) {
	name = strings.ReplaceAll(strings.TrimSpace(name), "/", `\`)
	if i.ctx != nil {
		if e := i.ctx.Err(); e != nil {
			return nil, e
		}
	}
	sized, ok := i.doc.(interface{ OriginalMemberSize(string) (uint64, error) })
	if !ok {
		return nil, fmt.Errorf("模型源%s没有地图只读尺寸能力", name)
	}
	n, e := sized.OriginalMemberSize(name)
	origin := "map"
	if errors.Is(e, editdoc.ErrMemberNotFound) {
		if !i.strictVisualPaths && !i.game.Has(name) {
			return nil, fmt.Errorf("%w：%s", ErrMissing, name)
		}
		game, yes := i.game.(interface {
			SizeSource(string) (uint64, string, error)
		})
		if !yes {
			return nil, fmt.Errorf("模型源%s没有客户端只读尺寸能力", name)
		}
		n, origin, e = game.SizeSource(name)
		if errors.Is(e, os.ErrNotExist) {
			return nil, fmt.Errorf("%w：%s", ErrMissing, name)
		}
	}
	if e != nil {
		return nil, &ResourceReadError{Path: name, Source: origin, Cause: e}
	}
	if n > uint64(^uint(0)>>1) {
		return nil, errors.New("模型源尺寸不能由本机int索引")
	}
	data, e := read(name)
	if e != nil {
		return nil, e
	}
	actual := i.source(name)
	if uint64(len(data)) != n || actual.Source != origin {
		return nil, fmt.Errorf("模型资源%s在Size与Read之间来源/尺寸漂移：%s/%d→%s/%d", name, origin, n, actual.Source, len(data))
	}
	return data, nil
}

func (i *importer) modelReadClassicTexture(name string) ([]byte, error) {
	read := i.read
	if readTexture := i.originalTextureReader(); readTexture != nil {
		read = func(name string) ([]byte, error) {
			return i.readWithOriginal(name, readTexture)
		}
	}
	return i.modelReadUsing(name, read)
}

// 仅接纳Doc及其冻结资源视图的只读借阅合同；同名包装方法仍走独占普通读。
func (i *importer) originalTextureReader() func(string) ([]byte, error) {
	switch document := i.doc.(type) {
	case *editdoc.Document:
		return document.ReadOriginalTextureView
	case *editdoc.ResourceView:
		return document.ReadOriginalTextureView
	}
	return nil
}

// 岸浪模型候选需明确区分真实缺席和失败查询，不借布尔Has或纹理回退语义。
func (i *importer) modelReadShore(name string) ([]byte, error) {
	name = strings.ReplaceAll(strings.TrimSpace(name), "/", `\`)
	if i.ctx != nil {
		if err := i.ctx.Err(); err != nil {
			return nil, err
		}
	}
	sized, ok := i.doc.(interface{ OriginalMemberSize(string) (uint64, error) })
	if !ok {
		return nil, fmt.Errorf("岸浪模型源%s没有地图只读尺寸能力", name)
	}
	n, err := sized.OriginalMemberSize(name)
	origin := "map"
	var reader interface {
		HasSource(string) (bool, string, error)
		SizeSource(string) (uint64, string, error)
		ReadSource(string) ([]byte, string, error)
	}
	if err == editdoc.ErrMemberNotFound {
		var capable bool
		reader, capable = i.game.(interface {
			HasSource(string) (bool, string, error)
			SizeSource(string) (uint64, string, error)
			ReadSource(string) ([]byte, string, error)
		})
		if !capable {
			return nil, fmt.Errorf("岸浪模型源%s缺少严格客户端来源能力", name)
		}
		present, selected, queryErr := reader.HasSource(name)
		if queryErr != nil {
			return nil, &ResourceReadError{Path: name, Source: selected, Cause: queryErr}
		}
		if !present {
			if selected != "" {
				return nil, fmt.Errorf("岸浪模型%s缺席查询仍带胜出来源", name)
			}
			return nil, fmt.Errorf("%w：%s", errShoreCandidateMissing, name)
		}
		n, origin, err = reader.SizeSource(name)
		if err != nil {
			return nil, &ResourceReadError{Path: name, Source: origin, Cause: err}
		}
		if selected == "" || origin != selected {
			return nil, fmt.Errorf("岸浪模型%s存在性与尺寸来源漂移：%s→%s", name, selected, origin)
		}
	} else if err != nil {
		return nil, &ResourceReadError{Path: name, Source: origin, Cause: err}
	}
	if n > uint64(^uint(0)>>1) {
		return nil, errors.New("岸浪模型源尺寸不能由本机int索引")
	}
	var data []byte
	readOrigin := origin
	if reader == nil {
		data, err = i.doc.ReadOriginalMember(name)
	} else {
		data, readOrigin, err = reader.ReadSource(name)
	}
	if err != nil {
		return nil, &ResourceReadError{Path: name, Source: readOrigin, Cause: err}
	}
	if readOrigin != origin || uint64(len(data)) != n {
		return nil, fmt.Errorf("岸浪模型%s在Size与Read之间来源/尺寸漂移：%s/%d→%s/%d", name, origin, n, readOrigin, len(data))
	}
	i.record(name, origin, data)
	return data, nil
}
