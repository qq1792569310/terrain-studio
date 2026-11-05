package sceneimport

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"path"
	"strings"
	"unicode/utf8"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/war3/blp"
	"terrainstudiokaijuv3/internal/war3/special"
	"terrainstudiokaijuv3/internal/war3/texture"
)

type SpecialResourceError struct {
	Stage               string
	RawOrdinal          uint32
	TypeID              [4]byte
	Requested, Selected string
	Resource            ResourceSource
	Attempts            []CliffTextureAttempt
	Cause               error
}

func (e *SpecialResourceError) Error() string {
	return fmt.Sprintf("特殊地形%s 原序%d/%s %s→%s（来源%s SHA=%s）：%v", e.Stage, e.RawOrdinal, e.TypeID, e.Requested, e.Selected, e.Resource.Source, e.Resource.SHA256, e.Cause)
}
func (e *SpecialResourceError) Unwrap() error { return e.Cause }

var errSpecialSourceIdentity = errors.New("特殊地形实际来源身份改变")

// 固定池所有编码输入沿同一尺寸票据；旧nil池继续原有读取语义。
func (i *importer) cliffBudgetRead(name string, b *cliffBudget) ([]byte, uint64, error) {
	if b == nil || !b.fixedInputs {
		body, err := i.cliffRead(name)
		return body, 0, err
	}
	body, _, held, err := i.specialRead(name, b)
	return body, held, err
}

// 崖/地表纹理解码链只读输入；地图成员借Doc缓存正文，不另存独立副本，保留的JPEG源与缓存共用backing。
func (i *importer) cliffTextureBudgetRead(name string, b *cliffBudget) ([]byte, uint64, error) {
	var readMember func(string) ([]byte, error)
	if document, ok := i.doc.(*editdoc.Document); ok {
		readMember = document.ReadOriginalTextureView
	}
	if b == nil || !b.fixedInputs {
		body, err := i.cliffReadUsing(name, readMember)
		return body, 0, err
	}
	body, _, held, err := i.specialReadMember(name, b, nil, readMember)
	return body, held, err
}

// 先锁候选实际源；同suffix坏地图覆盖不偷换客户端，同名两次读取也不能漂移。
func (i *importer) specialRead(name string, b *cliffBudget) ([]byte, ResourceSource, uint64, error) {
	return i.specialReadUsing(name, b, nil)
}

// 只替换显式冷调用的客户端正文读取；地图与全部先读／实际来源／SHA门共用原流程。
func (i *importer) specialReadUsing(name string, b *cliffBudget, readSource func(string) ([]byte, string, error)) ([]byte, ResourceSource, uint64, error) {
	return i.specialReadMember(name, b, readSource, nil)
}

// readMember只替换地图成员读取；nil沿普通独立副本读口。
func (i *importer) specialReadMember(name string, b *cliffBudget, readSource func(string) ([]byte, string, error), readMember func(string) ([]byte, error)) ([]byte, ResourceSource, uint64, error) {
	name = strings.ReplaceAll(name, "/", `\`)
	found, origin, err := i.cliffPresence(name)
	if err != nil {
		return nil, waterFailedReadSource(name, err), 0, errors.Join(errSpecialSourceIdentity, err)
	}
	if !found {
		return nil, ResourceSource{Path: name}, 0, ErrMissing
	}
	var size uint64
	if origin == "map" {
		reader, ok := i.doc.(interface{ OriginalMemberSize(string) (uint64, error) })
		if !ok {
			return nil, ResourceSource{Path: name, Source: origin}, 0, fmt.Errorf("%w：原包没有只读尺寸接口", errSpecialSourceIdentity)
		}
		size, err = reader.OriginalMemberSize(name)
	} else {
		reader, ok := i.game.(interface {
			SizeSource(string) (uint64, string, error)
		})
		if !ok {
			return nil, ResourceSource{Path: name, Source: origin}, 0, fmt.Errorf("%w：客户端没有同源尺寸接口", errSpecialSourceIdentity)
		}
		var selected string
		size, selected, err = reader.SizeSource(name)
		if selected != origin {
			return nil, ResourceSource{Path: name, Source: selected}, 0, errSpecialSourceIdentity
		}
	}
	if err != nil {
		return nil, ResourceSource{Path: name, Source: origin}, 0, &ResourceReadError{Path: name, Source: origin, Cause: err}
	}
	// map读取的base/cache/返回副本可同时存活；先保这一读取峰值，解码结束才退款。
	inputBytes := size
	if origin == "map" {
		inputBytes, err = cliffMul(size, 3)
		if err != nil {
			return nil, ResourceSource{Path: name, Source: origin}, 0, err
		}
	}
	if err = b.reserve("special-source-input-peak", name, inputBytes); err != nil {
		return nil, ResourceSource{Path: name, Source: origin}, 0, err
	}
	accepted := false
	defer func() {
		if !accepted {
			b.refund(inputBytes)
		}
	}()
	var body []byte
	if origin == "map" {
		if readMember == nil {
			readMember = i.doc.ReadOriginalMember
		}
		body, err = readMember(name)
	} else if reader, ok := i.game.(interface {
		ReadSource(string) ([]byte, string, error)
	}); ok {
		var actual string
		if readSource == nil {
			body, actual, err = reader.ReadSource(name)
		} else {
			body, actual, err = readSource(name)
		}
		if actual != origin {
			return nil, ResourceSource{Path: name, Source: actual}, 0, errSpecialSourceIdentity
		}
	} else {
		return nil, ResourceSource{Path: name, Source: origin}, 0, fmt.Errorf("%w：缺少真实ReadSource", errSpecialSourceIdentity)
	}
	if err != nil {
		return nil, ResourceSource{Path: name, Source: origin}, 0, &ResourceReadError{Path: name, Source: origin, Cause: err}
	}
	if uint64(len(body)) != size {
		return nil, ResourceSource{Path: name, Source: origin}, 0, fmt.Errorf("%w：已选成员尺寸在读取间改变", errSpecialSourceIdentity)
	}
	prior, known := i.sources[strings.ToLower(name)]
	if !known {
		prior = b.sourceBase[strings.ToLower(name)]
	}
	i.recordRead(name, origin, body)
	actual := i.source(name)
	if prior.SHA256 != "" && prior != actual {
		return nil, actual, 0, errSpecialSourceIdentity
	}
	accepted = true
	return body, actual, inputBytes, nil
}
func specialHardFailure(err error) bool {
	var capacity *CliffBudgetError
	return errors.As(err, &capacity) || errors.Is(err, errSpecialSourceIdentity) || errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded)
}

// pathTex按TGA/BLP逐候选eager构造；NULL语义只来自合法None字段。
func (i *importer) specialImage(ordinal uint32, typ [4]byte, field SpecialFieldSource, b *cliffBudget) (special.FootprintInput, SpecialImageSource, uint64, error) {
	out := SpecialImageSource{TypeID: typ, Requested: field.StringValue, Field: field}
	fail := func(stage, selected string, src ResourceSource, cause error) (special.FootprintInput, SpecialImageSource, uint64, error) {
		return special.FootprintInput{}, out, 0, &SpecialResourceError{Stage: stage, RawOrdinal: ordinal, TypeID: typ, Requested: out.Requested, Selected: selected, Resource: src, Attempts: append([]CliffTextureAttempt(nil), out.Attempts...), Cause: cause}
	}
	base := strings.ReplaceAll(field.StringValue, `\`, "/")
	base = strings.TrimSuffix(base, path.Ext(base))
	var failures []error
	for _, ext := range []string{".tga", ".blp"} {
		candidate := strings.ReplaceAll(base+ext, "/", `\`)
		if err := b.reserve("special-attempt-directory", candidate, uint64(512+len(candidate))); err != nil {
			return fail("attempt-budget", candidate, ResourceSource{}, err)
		}
		body, src, inputBytes, err := i.specialRead(candidate, b)
		a := CliffTextureAttempt{Path: candidate, Source: src}
		if err != nil {
			failures = append(failures, err)
			a.Stage, a.Error = "bad-read", err.Error()
			if errors.Is(err, ErrMissing) {
				a.Stage = "missing"
			}
			out.Attempts = append(out.Attempts, a)
			if specialHardFailure(err) {
				return fail("image-read", candidate, src, err)
			}
			continue
		}
		headerErr := waterTextureProbe(candidate, body)
		var width, height uint32
		if headerErr == nil {
			if ext == ".tga" {
				width, height = uint32(binary.LittleEndian.Uint16(body[12:])), uint32(binary.LittleEndian.Uint16(body[14:]))
			} else {
				width, height = binary.LittleEndian.Uint32(body[12:]), binary.LittleEndian.Uint32(body[16:])
			}
		}
		var rgbaBytes, workspace uint64
		if headerErr == nil {
			rgbaBytes, headerErr = waterRGBABytes(uint64(width), uint64(height))
		}
		if headerErr == nil {
			workspace, headerErr = cliffMul(rgbaBytes, 4)
		}
		if headerErr == nil {
			headerErr = b.reserve("special-image-workspace", candidate, workspace)
		}
		if headerErr != nil {
			failures = append(failures, headerErr)
			b.refund(inputBytes)
			a.Stage, a.Error = "bad-decode", headerErr.Error()
			out.Attempts = append(out.Attempts, a)
			if specialHardFailure(headerErr) {
				return fail("image-workspace", candidate, src, headerErr)
			}
			continue
		}
		b.step("special-image-decode")
		var image *blp.Image
		if ext == ".blp" {
			image, err = blp.DecodeNativeMip(body, 0)
		} else {
			// 兼容既有24bpp TGA alpha标志适配，临时头副本也先计费。
			extra := uint64(0)
			if len(body) >= 18 && body[16] == 24 && body[17]&15 == 8 {
				extra = uint64(len(body))
				err = b.reserve("special-tga-adapter", candidate, extra)
			}
			if err == nil {
				image, err = texture.Decode(candidate, waterTGAInput(body))
			}
			if extra != 0 && err == nil {
				b.refund(extra)
			} else if extra != 0 {
				var budgetErr *CliffBudgetError
				if !errors.As(err, &budgetErr) {
					b.refund(extra)
				}
			}
		}
		b.refund(inputBytes)
		if err == nil && (image == nil || image.Width != int(width) || image.Height != int(height) || uint64(len(image.Pix)) != rgbaBytes) {
			err = errors.New("pathTex实际原级尺寸/正文与预检不符")
		}
		if err != nil {
			b.refund(workspace)
			failures = append(failures, err)
			a.Stage, a.Error = "bad-decode", err.Error()
			out.Attempts = append(out.Attempts, a)
			if specialHardFailure(err) {
				return fail("image-decode", candidate, src, err)
			}
			continue
		}
		b.refund(workspace - rgbaBytes)
		a.Stage = "selected"
		out.Attempts = append(out.Attempts, a)
		out.Selected, out.Resource, out.Width, out.Height = candidate, src, width, height
		w := cliffHashWriter{sha256.New()}
		w.text("v3/special-image-source/v1")
		w.source(src)
		w.fixed(width)
		w.fixed(height)
		fp := special.FootprintInput{Kind: special.PathTexImage, FieldSourceKey: field.Key, Width: width, Height: height, RGBA: image.Pix}
		copy(fp.ImageSourceKey[:], w.h.Sum(nil))
		encoded, e := hex.DecodeString(src.SHA256)
		if e != nil || len(encoded) != 32 {
			b.refund(rgbaBytes)
			return fail("image-identity", candidate, src, errSpecialSourceIdentity)
		}
		copy(fp.EncodedSHA[:], encoded)
		return fp, out, rgbaBytes, nil
	}
	return fail("image-unavailable", "", ResourceSource{}, errors.Join(append([]error{fmt.Errorf("%w：所有pathTex构造候选失败", ErrMissing)}, failures...)...))
}

// 以下事实只在冷准备时物化。State只复制这个有界体，不读资源或hash任意长token。
type SpecialTextFact struct {
	Value     string
	Bytes     uint64
	SHA256    string
	Truncated bool
}
type SpecialSourceFact struct {
	Path, Source SpecialTextFact
	SHA256       string
	Bytes        int
}
type SpecialHeightFact struct {
	State                       string
	Raw                         SpecialTextFact
	ValueBits                   uint32
	Selected, Base, Map         SpecialSourceFact
	MapPresent, MapFieldPresent bool
	SourceKey                   string
}
type SpecialFieldFact struct {
	TypeID                                      [4]byte
	Field, State, Adapter, ValueKind, SourceKey string
	RawToken, StringValue                       SpecialTextFact
	Int32                                       int32
	Float32Bits                                 uint32
	Resource                                    SpecialSourceFact
	RowID                                       [4]byte
	Block, EntryOrdinal, ModOrdinal             int32
	OldID, NewID, FieldID, EndMarker            [4]byte
	Level, DataPtr                              int32
}
type SpecialTextureFact struct {
	TextureID                    uint32
	ObjectKey, SourceKey         string
	Requested, Selected, Profile SpecialTextFact
	NativeSamplerFlags           uint32
	Resource                     SpecialSourceFact
	MipCount                     uint32
}
type SpecialModelFact struct {
	ModelID, TypeIndex                uint32
	Requested, Selected               SpecialTextFact
	Format                            uint32
	Resource                          SpecialSourceFact
	GEOS, Materials, Layers, Textures uint32
	CompilerABI, SourceVersion        uint32
	TextureSources                    []SpecialTextureFact
	Truncated                         bool
}
type SpecialColdFacts struct {
	DocID, DefinitionKey                    string
	MaxHeightSource                         SpecialHeightFact
	MaxLayer                                int32
	RawCount, RuntimeCount, DiagnosticCount uint32
	Raw                                     []special.RawInfo
	FieldCount, ModelCount                  uint32
	Fields                                  []SpecialFieldFact
	Models                                  []SpecialModelFact
	Truncated                               bool
}

type specialTextBudget struct {
	remaining int
	truncated bool
}

func (b *specialTextBudget) text(v string, limit int) SpecialTextFact {
	sum := sha256.Sum256([]byte(v))
	f := SpecialTextFact{Bytes: uint64(len(v)), SHA256: hex.EncodeToString(sum[:])}
	// 非UTF-8原字节只以原SHA/bytes保身份，展示不返回破损码点。
	if !utf8.ValidString(v) {
		f.Truncated = true
		b.truncated = true
		return f
	}
	n := min(len(v), limit, b.remaining)
	for n > 0 && n < len(v) && !utf8.RuneStart(v[n]) {
		n--
	}
	f.Value = strings.Clone(v[:n])
	f.Truncated = n < len(v)
	b.remaining -= n
	b.truncated = b.truncated || f.Truncated
	return f
}
func (b *specialTextBudget) source(v ResourceSource) SpecialSourceFact {
	return SpecialSourceFact{b.text(v.Path, 1024), b.text(v.Source, 1024), v.SHA256, v.Bytes}
}

func (p *PreparedSpecial) freezeColdFacts(cliffs *PreparedCliffs) {
	if p == nil || p.Definition == nil || cliffs == nil {
		return
	}
	i := p.Definition.Info()
	h := p.Manifest.Height
	b := specialTextBudget{remaining: 32 << 10}
	f := &SpecialColdFacts{DocID: i.Identity.DocumentID, DefinitionKey: specialKeyText(i.Key), MaxLayer: i.Height.MaxLayer, RawCount: i.RawCount, RuntimeCount: i.RuntimeCount, DiagnosticCount: i.DiagnosticCount, FieldCount: uint32(len(p.Manifest.Fields))}
	f.MaxHeightSource = SpecialHeightFact{State: h.State, Raw: b.text(h.Raw, 256), ValueBits: h.ValueBits, Selected: b.source(h.Selected), Base: b.source(h.Base), Map: b.source(h.Map), MapPresent: h.MapPresent, MapFieldPresent: h.MapFieldPresent, SourceKey: specialKeyText(h.Key)}
	f.Raw = append([]special.RawInfo(nil), p.Manifest.Raw[:min(32, len(p.Manifest.Raw))]...)
	f.Truncated = len(f.Raw) != len(p.Manifest.Raw)
	for _, v := range p.Manifest.Fields[:min(32, len(p.Manifest.Fields))] {
		var row [4]byte
		copy(row[:], v.RowID)
		f.Fields = append(f.Fields, SpecialFieldFact{TypeID: v.TypeID, Field: v.Field, State: v.State, Adapter: v.Adapter, ValueKind: v.ValueKind, SourceKey: specialKeyText(v.Key), RawToken: b.text(v.RawToken, 256), StringValue: b.text(v.StringValue, 256), Int32: v.Int32, Float32Bits: v.Float32Bits, Resource: b.source(v.Resource), RowID: row, Block: v.Block, EntryOrdinal: v.EntryOrdinal, ModOrdinal: v.ModOrdinal, OldID: v.OldID, NewID: v.NewID, FieldID: v.FieldID, EndMarker: v.EndMarker, Level: v.Level, DataPtr: v.DataPtr})
	}
	f.Truncated = f.Truncated || len(f.Fields) != len(p.Manifest.Fields)
	textureCount := 0
	for _, v := range cliffs.Manifest.Models {
		refs, exists := p.modelTextures[uint32(v.ID)]
		if !exists {
			continue
		}
		f.ModelCount++
		if len(f.Models) >= 32 {
			f.Truncated = true
			continue
		}
		m := SpecialModelFact{ModelID: uint32(v.ID), TypeIndex: v.TypeIndex, Requested: b.text(v.Requested, 1024), Selected: b.text(v.Selected, 1024), Format: uint32(v.Format), Resource: b.source(v.Resource), GEOS: v.Info.GeosetCount, Materials: v.Info.MaterialCount, Layers: v.Info.LayerCount, Textures: v.Info.TextureCount, CompilerABI: v.Info.CompilerABI, SourceVersion: v.Info.SourceVersion}
		for _, ref := range refs {
			if len(m.TextureSources) >= 32 || textureCount >= 32 {
				m.Truncated = true
				f.Truncated = true
				continue
			}
			for _, o := range cliffs.Manifest.Objects {
				if [32]byte(o.Object) == ref.object {
					m.TextureSources = append(m.TextureSources, SpecialTextureFact{TextureID: ref.texture, ObjectKey: fmt.Sprintf("%x", o.Object), SourceKey: fmt.Sprintf("%x", o.SourceKey), Requested: b.text(o.Requested, 1024), Selected: b.text(o.Selected, 1024), Profile: b.text(o.Profile, 1024), NativeSamplerFlags: o.Flags, Resource: b.source(o.Source), MipCount: uint32(len(o.Levels))})
					textureCount++
					break
				}
			}
		}
		f.Models = append(f.Models, m)
	}
	f.Truncated = f.Truncated || b.truncated
	p.coldFacts = f
}

// 返回自有有界切片；不暴露Definition图像、GEOS或任何可变资源目录。
func (p *PreparedSpecial) ColdFacts() *SpecialColdFacts {
	if p == nil || p.coldFacts == nil {
		return nil
	}
	out := *p.coldFacts
	out.Raw = append([]special.RawInfo(nil), out.Raw...)
	out.Fields = append([]SpecialFieldFact(nil), out.Fields...)
	out.Models = append([]SpecialModelFact(nil), out.Models...)
	for n := range out.Models {
		out.Models[n].TextureSources = append([]SpecialTextureFact(nil), out.Models[n].TextureSources...)
	}
	return &out
}

// 保持实际binding的完整对象身份，摘要在冷末端读取真实目录而不反推来源。
func (p *PreparedSpecial) recordModelTextures(model uint32, bindings []specialTextureReference) {
	if p == nil {
		return
	}
	// builder交出私有列表的唯一所有权，避免再保一份未计费的全texture目录。
	p.modelTextures[model] = bindings
}
