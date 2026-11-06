package sceneimport

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"os"
	"path"
	"strings"
	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/war3/blp"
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
		if !i.game.Has(name) {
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
	// 仅接纳文档自身的独占原成员合同；方法提升或同名泛地图能力仍走普通读取。
	if document, ok := i.doc.(*editdoc.Document); ok {
		read = func(name string) ([]byte, error) {
			return i.readWithOriginal(name, document.ReadOriginalTextureView)
		}
	}
	return i.modelReadUsing(name, read)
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

type modelTextureQuote struct{ Retained, Workspace uint64 }

func modelJPEGQuote(header, scan []byte) (uint64, uint64, error) {
	// 顺序解析两段，避免为预读SOF先拼整份JPEG。
	at := func(p int) byte {
		if p < len(header) {
			return header[p]
		}
		return scan[p-len(header)]
	}
	size := len(header) + len(scan)
	if size < 2 || at(0) != 255 || at(1) != 216 {
		return 0, 0, errors.New("JPEG缺SOI")
	}
	var w, h, ncomp, maxH, maxV uint64
	var hs, vs [4]uint64
	for p := 2; p < size; {
		if at(p) != 255 {
			return 0, 0, errors.New("JPEG标记流非法")
		}
		for p < size && at(p) == 255 {
			p++
		}
		if p >= size {
			return 0, 0, errors.New("JPEG标记截断")
		}
		tag := at(p)
		p++
		if tag == 0xd9 || tag == 0xda {
			break
		}
		if tag == 0xd8 || tag == 0x01 || tag >= 0xd0 && tag <= 0xd7 {
			continue
		}
		if p+2 > size {
			return 0, 0, errors.New("JPEG长度截断")
		}
		n := int(at(p))<<8 | int(at(p+1))
		if n < 2 || n > size-p {
			return 0, 0, errors.New("JPEG段越界")
		}
		if tag == 0xc0 || tag == 0xc1 || tag == 0xc2 {
			if w != 0 || n < 8 || at(p+2) != 8 {
				return 0, 0, errors.New("JPEG SOF不支持/重复")
			}
			h = uint64(at(p+3))<<8 | uint64(at(p+4))
			w = uint64(at(p+5))<<8 | uint64(at(p+6))
			ncomp = uint64(at(p + 7))
			if w == 0 || h == 0 || w*h > 1<<24 || ncomp < 1 || ncomp > 4 || uint64(n) < 8+ncomp*3 {
				return 0, 0, errors.New("JPEG SOF尺寸/分量无效")
			}
			maxH, maxV = 1, 1
			for j := uint64(0); j < ncomp; j++ {
				hv := at(p + 9 + int(j)*3)
				hs[j], vs[j] = uint64(hv>>4), uint64(hv&15)
				if hs[j] < 1 || hs[j] > 4 || vs[j] < 1 || vs[j] > 4 {
					return 0, 0, errors.New("JPEG采样因子无效")
				}
				maxH = max(maxH, hs[j])
				maxV = max(maxV, vs[j])
			}
		}
		p += n
	}
	if w == 0 {
		return 0, 0, errors.New("JPEG缺有效SOF")
	}
	pixels := w * h
	rgba := pixels * 4
	// 系数/分量/上采样/标准JPEG并存的保守实际域上界，不冒heap实测。
	var blocks uint64
	for j := uint64(0); j < ncomp; j++ {
		bx := (w*hs[j] + maxH*8 - 1) / (maxH * 8)
		by := (h*vs[j] + maxV*8 - 1) / (maxV * 8)
		blocks += bx * by
	}
	work, e := modelSum(uint64(size)*2+32, blocks*64*8, pixels*(ncomp*3+8), 65536)
	return rgba, work, e
}
func modelTextureHeaderQuote(name string, raw []byte, level int) (modelTextureQuote, error) {
	q := modelTextureQuote{}
	rawDecode := level < 0
	if rawDecode {
		level = 0
	}
	if !strings.EqualFold(path.Ext(name), ".blp") && path.Ext(name) != "" {
		if level != 0 || len(raw) < 18 {
			return q, errors.New("TGA头截断或级数无效")
		}
		w, h := uint64(binary.LittleEndian.Uint16(raw[12:])), uint64(binary.LittleEndian.Uint16(raw[14:]))
		if w == 0 || h == 0 || w*h > 1<<26 {
			return q, errors.New("TGA尺寸越界")
		}
		q.Retained = w * h * 4
		if raw[2] == 9 || raw[2] == 10 {
			q.Workspace = w*h*uint64(max(1, int(raw[16])/8)) + 128*4
		}
		return q, nil
	}
	info, e := blp.Probe(raw)
	if e != nil {
		return q, e
	}
	if info.Version != 1 || level < 0 || level >= 16 || len(raw) < 156 {
		return q, errors.New("模型原mip仅接受BLP1")
	}
	w, h := uint64(info.Width), uint64(info.Height)
	for j := 0; j < level; j++ {
		w, h = max(uint64(1), w/2), max(uint64(1), h/2)
	}
	q.Retained = w * h * 4
	off, n := uint64(binary.LittleEndian.Uint32(raw[28+level*4:])), uint64(binary.LittleEndian.Uint32(raw[92+level*4:]))
	if off == 0 || n == 0 || off > uint64(len(raw)) || n > uint64(len(raw))-off {
		return q, errors.New("BLP mip声明越界")
	}
	if info.Kind == blp.KindJPEG {
		if len(raw) < 160 {
			return q, errors.New("BLP共享JPEG头截断")
		}
		hn := uint64(binary.LittleEndian.Uint32(raw[156:]))
		if hn > uint64(len(raw))-160 || off < 160+hn {
			return q, errors.New("BLP共享JPEG头越界")
		}
		rgba, work, err := modelJPEGQuote(raw[160:160+hn], raw[off:off+n])
		otherRGBA, otherWork, otherErr := modelJPEGQuote(nil, raw[off:off+n])
		if err != nil {
			rgba, work, err = otherRGBA, otherWork, otherErr
		} else if otherErr == nil {
			work, err = modelSum(work, otherWork)
			rgba = max(rgba, otherRGBA)
		}
		if err != nil {
			return q, err
		}
		if rawDecode {
			q.Retained = rgba
		}
		q.Workspace, err = modelSum(work, rgba, q.Retained)
		if err != nil {
			return q, err
		}
	}
	return q, nil
}
