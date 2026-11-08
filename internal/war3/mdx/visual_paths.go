package mdx

import (
	"encoding/binary"
	"fmt"
	"path"
	"strings"
)

type VisualPathKind uint8

const (
	VisualTexturePath VisualPathKind = iota
	VisualAttachmentPath
	VisualParticleModelPath
)

// RewriteVisualPaths只访问经典可视路径槽。回调返回空串时保留原字节。
// MDX保留其余块和字段，MDL保留其余词法文本；完整模型仍由正常编译入口验证。
func RewriteVisualPaths(data []byte, format ClassicFormat, replace func(VisualPathKind, string) (string, error)) ([]byte, error) {
	switch format {
	case ClassicBinaryMDX:
		return rewriteBinaryVisualPaths(data, replace)
	case ClassicTextMDL:
		return rewriteTextVisualPaths(data, replace)
	default:
		return nil, fmt.Errorf("模型路径改写不支持格式%d", format)
	}
}

func rewriteBinaryVisualPaths(data []byte, replace func(VisualPathKind, string) (string, error)) ([]byte, error) {
	if len(data) < 12 || string(data[:4]) != "MDLX" {
		return nil, fmt.Errorf("mdx: 魔数不是 MDLX")
	}
	var out []byte
	visit := func(kind VisualPathKind, start int) error {
		end := start + fixedVisualPathSize
		name := strings.TrimSpace(cString(data[start:end]))
		to, err := replaceVisualPath(kind, name, replace)
		if err != nil || to == "" {
			return err
		}
		if out == nil {
			out = append([]byte(nil), data...)
		}
		clear(out[start:end])
		copy(out[start:end], to)
		return nil
	}
	for off := 4; off < len(data); {
		if len(data)-off < 8 {
			return nil, fmt.Errorf("mdx: chunk 头截断")
		}
		tag := string(data[off : off+4])
		size := int(binary.LittleEndian.Uint32(data[off+4:]))
		start := off + 8
		if size < 0 || size > len(data)-start {
			return nil, fmt.Errorf("mdx: chunk %s 长度 %d 越界", tag, size)
		}
		body := data[start : start+size]
		switch tag {
		case "TEXS":
			if len(body)%textureRecordSize != 0 {
				return nil, fmt.Errorf("mdx: TEXS 长度 %d 不是 %d 的整数倍", len(body), textureRecordSize)
			}
			for p := 0; p < len(body); p += textureRecordSize {
				if binary.LittleEndian.Uint32(body[p:]) == 0 {
					if err := visit(VisualTexturePath, start+p+texturePathOffset); err != nil {
						return nil, err
					}
				}
			}
		case "ATCH", "PREM":
			kind, staticSize, offset := VisualAttachmentPath, attachmentStaticSize, 0
			if tag == "PREM" {
				kind, staticSize, offset = VisualParticleModelPath, particleStaticSize, particlePathOffset
			}
			for p, index := 0, 0; p < len(body); index++ {
				base, end, err := legacyEffectBounds(body, p, index, staticSize, tag)
				if err != nil {
					return nil, err
				}
				if err = visit(kind, start+base+offset); err != nil {
					return nil, err
				}
				p = end
			}
		}
		off = start + size
	}
	if out == nil {
		return data, nil
	}
	return out, nil
}

func rewriteTextVisualPaths(data []byte, replace func(VisualPathKind, string) (string, error)) ([]byte, error) {
	entries, err := parseMDLSyntax(data)
	if err != nil {
		return nil, err
	}
	var out []byte
	last := 0
	visit := func(kind VisualPathKind, e *mdlEntry, field string) error {
		prop, err := e.unique(field)
		if err != nil || prop == nil {
			return err
		}
		if len(prop.head) != 1 || prop.head[0].kind != 's' || prop.block {
			return prop.errorf("需要一个字符串")
		}
		token := prop.head[0]
		to, err := replaceVisualPath(kind, strings.TrimSpace(token.text), replace)
		if err != nil || to == "" {
			return err
		}
		if out == nil {
			out = make([]byte, 0, len(data))
		}
		out = append(out, data[last:token.stringOffset]...)
		out = append(out, to...)
		last = token.stringOffset + len(token.text)
		return nil
	}
	for _, e := range entries {
		switch e.token.text {
		case "Textures":
			for _, bitmap := range e.named("Bitmap") {
				id, err := bitmap.intProp("ReplaceableId", 0)
				if err != nil {
					return nil, err
				}
				if id == 0 {
					if err = visit(VisualTexturePath, bitmap, "Image"); err != nil {
						return nil, err
					}
				}
			}
		case "Attachment":
			if err = visit(VisualAttachmentPath, e, "Path"); err != nil {
				return nil, err
			}
		case "ParticleEmitter":
			particle, err := e.unique("Particle")
			if err != nil {
				return nil, err
			}
			if particle != nil {
				if err = visit(VisualParticleModelPath, particle, "Path"); err != nil {
					return nil, err
				}
			}
		}
	}
	if out == nil {
		return data, nil
	}
	return append(out, data[last:]...), nil
}

func replaceVisualPath(kind VisualPathKind, name string, replace func(VisualPathKind, string) (string, error)) (string, error) {
	if name == "" {
		return "", nil
	}
	if kind == VisualParticleModelPath {
		ext := path.Ext(strings.ReplaceAll(name, "\\", "/"))
		if !strings.EqualFold(ext, ".mdx") && !strings.EqualFold(ext, ".mdl") {
			return "", nil
		}
	}
	to, err := replace(kind, name)
	if err != nil {
		return "", err
	}
	if len(to) >= fixedVisualPathSize || strings.ContainsAny(to, "\x00\"") {
		return "", fmt.Errorf("模型路径替换值%q不能写入经典路径槽", to)
	}
	return to, nil
}
