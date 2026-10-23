package sceneimport

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"path"
	"strings"

	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/blight"
)

type BlightAttemptStage uint8

const (
	BlightMissing             BlightAttemptStage = 1
	BlightBadRead             BlightAttemptStage = 2
	BlightBadDecode           BlightAttemptStage = 3
	BlightConstructorSelected BlightAttemptStage = 4
)

type BlightTextureAttempt struct {
	Candidate string
	Stage     BlightAttemptStage
	Source    ResourceSource
	Message   string
}

type BlightColdError struct {
	Stage, Requested, Selected string
	Source                     ResourceSource
	Attempts                   []BlightTextureAttempt
	Cause                      error
}

func (e *BlightColdError) Error() string {
	return fmt.Sprintf("荒芜冷准备%s %s→%s 来源%s SHA=%s：%v", e.Stage, e.Requested, e.Selected, e.Source.Source, e.Source.SHA256, e.Cause)
}
func (e *BlightColdError) Unwrap() error { return e.Cause }

func blightFailure(stage string, m BlightManifest, source ResourceSource, cause error) error {
	return &BlightColdError{Stage: stage, Requested: m.Requested, Selected: m.Selected, Source: source, Attempts: append([]BlightTextureAttempt(nil), m.Attempts...), Cause: cause}
}

type BlightFieldSource struct {
	Resource          ResourceSource
	Section, Key      string
	Index             uint32
	State, Raw, Value string
}
type BlightManifest struct {
	Field                         BlightFieldSource
	Requested, Selected           string
	Attempts                      []BlightTextureAttempt
	Outcome                       render.BlightTextureOutcome
	NativeObjectPresent           bool
	OriginalWidth, OriginalHeight uint32
	Extended                      bool
	Mips                          []CliffMipSource
	Binding                       render.BlightTextureBinding
	Profile                       render.BlightProfile
}
type PreparedBlight struct {
	CatalogHash           render.AssetKey
	Definition            *blight.Definition
	State                 *blight.State
	Manifest              BlightManifest
	CatalogIncrementBytes uint64
}

var errBlightSourceIdentity = errors.New("荒芜资源来源身份漂移或存在查询失败")

// 每suffix只读取最高命中源；查询与来源漂移是硬错，真实坏读则由构造层分类。
func (i *importer) blightRead(name string) ([]byte, ResourceSource, error) {
	source := ResourceSource{Path: strings.ReplaceAll(name, "/", `\`), Source: "map"}
	if i.ctx != nil {
		if e := i.ctx.Err(); e != nil {
			return nil, source, e
		}
	}
	d, ok := i.doc.(interface{ HasOriginalMember(string) (bool, error) })
	if !ok {
		return nil, source, fmt.Errorf("%w：地图没有存在查询", errBlightSourceIdentity)
	}
	found, e := d.HasOriginalMember(source.Path)
	if e != nil {
		return nil, source, fmt.Errorf("%w：%w", errBlightSourceIdentity, e)
	}
	if found {
		raw, e := i.doc.ReadOriginalMember(source.Path)
		if errors.Is(e, editdoc.ErrMemberNotFound) {
			return nil, source, fmt.Errorf("%w：地图命中后消失", errBlightSourceIdentity)
		}
		if e != nil {
			return nil, source, &ResourceReadError{Path: source.Path, Source: source.Source, Cause: e}
		}
		actual, e := i.recordBlightSource(name, source.Source, raw)
		return raw, actual, e
	}
	g, ok := i.game.(interface {
		HasSource(string) (bool, string, error)
	})
	if !ok {
		return nil, source, fmt.Errorf("%w：客户端没有存在查询", errBlightSourceIdentity)
	}
	found, origin, e := g.HasSource(source.Path)
	source.Source = origin
	if e != nil {
		return nil, source, fmt.Errorf("%w：%w", errBlightSourceIdentity, e)
	}
	if !found {
		return nil, source, fmt.Errorf("%w：%s", ErrMissing, name)
	}
	r, ok := i.game.(interface {
		ReadSource(string) ([]byte, string, error)
	})
	if !ok {
		return nil, source, fmt.Errorf("%w：客户端没有来源读取", errBlightSourceIdentity)
	}
	raw, actual, e := r.ReadSource(source.Path)
	if actual != "" && actual != origin {
		source.Source = actual
		return nil, source, fmt.Errorf("%w：%s→%s", errBlightSourceIdentity, origin, actual)
	}
	if e != nil {
		return nil, source, &ResourceReadError{Path: source.Path, Source: origin, Cause: e}
	}
	if actual == "" {
		return nil, source, fmt.Errorf("%w：成功读取缺少实际归档身份", errBlightSourceIdentity)
	}
	actualSource, e := i.recordBlightSource(name, origin, raw)
	return raw, actualSource, e
}

func (i *importer) recordBlightSource(name, origin string, raw []byte) (ResourceSource, error) {
	hash := sha256.Sum256(raw)
	actual := ResourceSource{Path: strings.ToLower(strings.ReplaceAll(name, "/", `\`)), Source: origin, SHA256: fmt.Sprintf("%x", hash), Bytes: len(raw)}
	old := i.source(name)
	if old.Path != "" && (old.Source != actual.Source || old.SHA256 != actual.SHA256 || old.Bytes != actual.Bytes) {
		return actual, fmt.Errorf("%w：同冷目录先前已读的源字节/归档改变", errBlightSourceIdentity)
	}
	i.record(name, origin, raw)
	return i.source(name), nil
}

func blightHardFailure(e error) bool {
	var budget *CliffBudgetError
	return errors.As(e, &budget) || errors.Is(e, context.Canceled) || errors.Is(e, context.DeadlineExceeded) || errors.Is(e, errBlightSourceIdentity)
}

// 配置整体先经原typed门；仅字段选择保原CSV字节，不改变共享INI接受集。
func blightTileSetField(raw []byte, key byte, source ResourceSource) (BlightFieldSource, error) {
	f := BlightFieldSource{Resource: source, Section: "TileSets", Key: string([]byte{key}), Index: 1, State: "missing-section"}
	parsed, e := parseINI(raw)
	if e != nil {
		return f, e
	}
	if parsed["tilesets"] == nil {
		return f, nil
	}
	f.State = "missing-key"
	section := ""
	for _, line := range strings.Split(strings.TrimPrefix(string(raw), "\ufeff"), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			section = strings.ToLower(strings.TrimSpace(line[1 : len(line)-1]))
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok || section != "tilesets" || !strings.EqualFold(strings.TrimSpace(k), f.Key) {
			continue
		}
		f.Raw = strings.TrimSpace(v)
		fields, e := blightFields(f.Raw)
		if e != nil {
			return f, e
		}
		f.State = "missing-field"
		if len(fields) < 2 {
			return f, nil
		}
		f.Value = fields[1]
		f.State = "value"
		if strings.IndexByte(f.Value, 0) >= 0 {
			return f, errors.New("TileSets字段含NUL")
		}
		if len(f.Value) > 259 {
			f.Value = f.Value[:259]
		}
		if f.Value == "" {
			f.State = "empty"
		}
		if strings.HasPrefix(strings.ToUpper(f.Value), "WESTRING_") {
			f.State = "unresolved"
			return f, errors.New("TileSets路径未解析的WESTRING")
		}
		return f, nil
	}
	return f, nil
}
func blightFields(raw string) ([]string, error) {
	var out []string
	start := 0
	quoted := false
	for n := 0; n < len(raw); n++ {
		if raw[n] == '"' {
			if quoted && n+1 < len(raw) && raw[n+1] == '"' {
				n++
				continue
			}
			quoted = !quoted
		}
		if raw[n] == ',' && !quoted {
			out = append(out, strings.Trim(strings.TrimSpace(raw[start:n]), "\""))
			start = n + 1
		}
	}
	if quoted {
		return nil, errors.New("TileSets字段引号不闭合")
	}
	return append(out, strings.Trim(strings.TrimSpace(raw[start:]), "\"")), nil
}

func (i *importer) loadBlight(request string, profile render.BlightProfile, budget *cliffBudget) (BlightManifest, []rendering.TextureMipRGBA, error) {
	m := BlightManifest{Requested: request, Profile: profile}
	if e := budget.reserve("blight-request-directory", request, uint64(512+len(request)*4)); e != nil {
		return m, nil, blightFailure("directory", m, ResourceSource{}, e)
	}
	base := strings.ReplaceAll(request, `\`, "/")
	base = strings.TrimSuffix(base, path.Ext(base))
	for _, candidate := range []string{base + ".tga", base + ".blp"} {
		raw, source, e := i.blightRead(candidate)
		a := BlightTextureAttempt{Candidate: candidate, Source: source}
		if e != nil {
			a.Stage, a.Message = BlightBadRead, e.Error()
			if errors.Is(e, ErrMissing) {
				a.Stage = BlightMissing
			}
			if charge := blightAttemptReserve(budget, a); charge != nil {
				return m, nil, blightFailure("attempt-directory", m, source, charge)
			}
			m.Attempts = append(m.Attempts, a)
			if blightHardFailure(e) {
				return m, nil, blightFailure("initial-read", m, source, e)
			}
			continue
		}
		before := budget.remaining
		initial, e := i.blightInitial(candidate, raw, budget, profile.Ground)
		if e != nil {
			hard := blightHardFailure(e)
			if !hard {
				budget.refund(before - budget.remaining)
			}
			a.Stage, a.Message = BlightBadDecode, e.Error()
			if charge := blightAttemptReserve(budget, a); charge != nil {
				return m, nil, blightFailure("attempt-directory", m, source, charge)
			}
			m.Attempts = append(m.Attempts, a)
			if hard {
				return m, nil, blightFailure("initial-decode", m, source, e)
			}
			continue
		}
		m.Selected, m.Outcome, m.NativeObjectPresent = candidate, render.BlightOrdinary, true
		m.OriginalWidth, m.OriginalHeight = initial.originalWidth, initial.originalHeight
		m.Extended = int32(m.OriginalWidth) > int32(m.OriginalHeight)
		a.Stage = BlightConstructorSelected
		if e = blightAttemptReserve(budget, a); e != nil {
			m.Attempts = append(m.Attempts, a)
			return m, nil, blightFailure("selected-directory", m, source, e)
		}
		m.Attempts = append(m.Attempts, a)
		levels, sources, e := i.blightCompleteLevels(initial, raw, budget)
		if e != nil {
			var level *blightLevelError
			if errors.As(e, &level) {
				return m, nil, blightFailure(level.stage, m, level.source, e)
			}
			return m, nil, blightFailure("selected-mips", m, source, e)
		}
		m.Mips = sources
		m.Binding.NativeSamplerFlags = 0x0000000e
		return m, levels, nil
	}
	m.Outcome = render.BlightNativeNullFallback
	m.Selected = "stock:2/alpha1/argb:80ff0000"
	m.Binding.NativeSamplerFlags = 0x80ff0001
	if _, e := budget.rgba("blight-stock", m.Selected, 0, 8, 8); e != nil {
		return m, nil, blightFailure("stock", m, ResourceSource{}, e)
	}
	budget.step("blight-stock")
	pixels := make([]byte, 256)
	for n := 0; n < len(pixels); n += 4 {
		copy(pixels[n:n+4], []byte{255, 0, 0, 128})
	}
	m.Mips = []CliffMipSource{{Kind: "native-stock", Path: m.Selected, Width: 8, Height: 8}}
	return m, []rendering.TextureMipRGBA{{Width: 8, Height: 8, Pixels: pixels}}, nil
}
func blightAttemptReserve(b *cliffBudget, a BlightTextureAttempt) error {
	n := uint64(128)
	for _, s := range []string{a.Candidate, a.Source.Path, a.Source.Source, a.Source.SHA256, a.Message} {
		var e error
		n, e = cliffAdd(n, uint64(len(s)))
		if e != nil {
			return fmt.Errorf("%w：%w", errBlightSourceIdentity, e)
		}
	}
	return b.reserve("blight-attempt-directory", a.Candidate, n)
}
