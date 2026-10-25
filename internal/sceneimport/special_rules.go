package sceneimport

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"reflect"
	"strings"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/war3/doo"
	"terrainstudiokaijuv3/internal/war3/obj"
	"terrainstudiokaijuv3/internal/war3/slk"
	"terrainstudiokaijuv3/internal/war3/special"
)

type SpecialImageSource struct {
	TypeID              [4]byte
	Requested, Selected string
	Field               SpecialFieldSource
	Resource            ResourceSource
	Width, Height       uint32
	Attempts            []CliffTextureAttempt
}

type SpecialCatalogManifest struct {
	DefinitionKey                   special.Key
	Identity                        special.Identity
	Height                          SpecialHeightSource
	Raw                             []special.RawInfo
	Runtime                         []special.RuntimeInfo
	Fields                          []SpecialFieldSource
	Images                          []SpecialImageSource
	ModelRules                      []special.ModelRule
	DefinitionBytes, DirectoryBytes uint64
}

type PreparedSpecial struct {
	Definition    *special.Definition
	Height        *special.HeightDefinition
	Manifest      SpecialCatalogManifest
	coldFacts     *SpecialColdFacts
	modelTextures map[uint32][]specialTextureReference
}

type specialTextureReference struct {
	texture uint32
	object  [32]byte
}

func specialKeyText(k special.Key) string { return hex.EncodeToString(k[:]) }

func writeSpecialManifest(w cliffHashWriter, m SpecialCatalogManifest) {
	w.text("v3/special-catalog/v1")
	w.fixed(m.DefinitionKey)
	w.text(m.Identity.DocumentID)
	w.fixed(m.Identity.W3ESHA)
	w.fixed(m.Identity.DOOTailSHA)
	w.fixed(m.Identity.Width)
	w.fixed(m.Identity.Height)
	h := m.Height
	w.text(h.Section)
	w.text(h.Field)
	w.text(h.State)
	w.text(h.Raw)
	w.fixed(h.ValueBits)
	w.source(h.Selected)
	w.source(h.Base)
	w.source(h.Map)
	w.fixed(h.MapPresent)
	w.fixed(h.MapFieldPresent)
	w.fixed(h.Key)
	w.fixed(uint64(len(m.Raw)))
	for _, r := range m.Raw {
		w.fixed(r)
	}
	w.fixed(uint64(len(m.Runtime)))
	for _, r := range m.Runtime {
		w.fixed(r)
	}
	w.fixed(uint64(len(m.Fields)))
	for _, f := range m.Fields {
		writeSpecialField(w, f)
		w.fixed(f.Key)
	}
	w.fixed(uint64(len(m.Images)))
	for _, v := range m.Images {
		w.fixed(v.TypeID)
		w.text(v.Requested)
		w.text(v.Selected)
		writeSpecialField(w, v.Field)
		w.fixed(v.Field.Key)
		w.source(v.Resource)
		w.fixed(v.Width)
		w.fixed(v.Height)
		w.attempts(v.Attempts)
	}
	w.fixed(uint64(len(m.ModelRules)))
	for _, r := range m.ModelRules {
		w.fixed(r.TypeID)
		w.text(r.File)
		w.fixed(r.NumVar)
		w.fixed(r.FileSourceKey)
		w.fixed(r.NumVarSourceKey)
	}
	w.fixed(m.DefinitionBytes)
	w.fixed(m.DirectoryBytes)
}

// 原序、源与准入事实完整比较；不以指针或热revision代替资源语义。
func equalSpecial(a, b *PreparedSpecial) bool {
	if a == nil || b == nil {
		return a == b
	}
	return a.Definition != nil && b.Definition != nil && a.Height != nil && b.Height != nil && a.Definition.Info().Key == b.Definition.Info().Key && a.Height.Info() == b.Height.Info() && reflect.DeepEqual(a.Manifest, b.Manifest)
}
func sameSpecialResources(a, b *Prepared) bool {
	if a == nil || b == nil || !equalSpecial(a.Special, b.Special) {
		return false
	}
	if a.SpecialUniverse == nil || b.SpecialUniverse == nil {
		return a.SpecialUniverse == b.SpecialUniverse
	}
	return a.SpecialUniverse.ResourceUniverseKey() == b.SpecialUniverse.ResourceUniverseKey() && a.SpecialUniverse.Universe.Info().Key == b.SpecialUniverse.Universe.Info().Key
}

// 初次只编译一体；恢复临时重核等价后，在创建新selection/State前复用原体。
func (i *importer) prepareSpecialLegacy(p *Prepared, seed editdoc.SceneSeed, table *slk.Table, mods *obj.Table, b *cliffBuilder, previous *PreparedSpecial) error {
	start := b.budget.remaining
	body, err := i.doc.ReadOriginalMember(doo.FileName)
	if errors.Is(err, editdoc.ErrMemberNotFound) {
		if previous != nil {
			return errors.New("特殊地形恢复DOO丢失")
		}
		return nil
	}
	if err != nil {
		return &SpecialResourceError{Stage: "doo-read", Cause: err}
	}
	// 包括解析器私有条目/尾副本，先保守预留再Parse；退出释放临时输入。
	parseBytes, err := cliffArrayBytes(uint64(len(body)), 4)
	if err != nil {
		return err
	}
	if err = b.budget.reserve("special-doo-input", doo.FileName, parseBytes); err != nil {
		return err
	}
	defer b.budget.refund(parseBytes)
	parsed, err := doo.Parse(body)
	if err != nil {
		return &SpecialResourceError{Stage: "doo-parse", Cause: err}
	}
	count, err := doo.CountSpecial(parsed.Special)
	if err != nil {
		return &SpecialResourceError{Stage: "doo-tail", Cause: err}
	}
	if count == 0 {
		if previous != nil {
			return errors.New("特殊地形恢复raw集合变空")
		}
		return nil
	}
	directory, err := cliffArrayBytes(uint64(count), 1024)
	if err != nil {
		return err
	}
	if err = b.budget.reserve("special-raw-directory", doo.FileName, directory); err != nil {
		return err
	}
	if err = b.budget.reserve("special-bounded-facts", "", 128<<10); err != nil {
		return err
	}
	raw, err := doo.ParseSpecial(parsed.Special)
	if err != nil {
		return err
	}
	i.record(doo.FileName, "map", body)
	w3e, err := i.doc.ReadOriginalMember("war3map.w3e")
	if err != nil {
		return &SpecialResourceError{Stage: "original-w3e", Cause: err}
	}
	i.record("war3map.w3e", "map", w3e)
	wsha, tsha := sha256.Sum256(w3e), sha256.Sum256(parsed.Special)
	id := special.Identity{DocumentID: seed.DocID, W3ESHA: special.Key(wsha), DOOTailSHA: special.Key(tsha), Width: uint32(seed.Terrain.Width), Height: uint32(seed.Terrain.Height)}
	height, hs, err := i.specialHeight(b.budget)
	if err != nil {
		return &SpecialResourceError{Stage: "maxheight", Cause: err}
	}
	s := &PreparedSpecial{Height: height, Manifest: SpecialCatalogManifest{Identity: id, Height: hs}, modelTextures: map[uint32][]specialTextureReference{}}
	in := special.Input{Identity: id, CapturedRevision: seed.Revision, Points: p.Scene.Terrain.Points, Height: height, Records: make([]special.RawRecord, count), Footprints: make([]special.FootprintInput, count)}
	fields := map[[4]byte]special.FootprintInput{}
	images := map[string]special.FootprintInput{}
	imageSources := map[string]SpecialImageSource{}
	var pixelBytes uint64
	defer func() { b.budget.refund(pixelBytes) }()
	for n, r := range raw {
		if err = i.ctx.Err(); err != nil {
			return err
		}
		in.Records[n] = special.RawRecord{TypeID: special.FourCC(r.TypeID), DiskValue: r.Variation, X: r.X, Y: r.Y}
		fp, ok := fields[r.TypeID]
		if !ok {
			f, e := i.specialField(table, mods, r.TypeID, "pathTex", b.budget)
			if e != nil {
				return e
			}
			s.Manifest.Fields = append(s.Manifest.Fields, f)
			fp = special.FootprintInput{Kind: special.PathTexNone, FieldSourceKey: f.Key}
			if !nonePath(f.StringValue) {
				cache := strings.ToLower(strings.ReplaceAll(f.StringValue, "/", `\`))
				var imageSource SpecialImageSource
				if cached, exists := images[cache]; exists {
					fp = cached
					fp.FieldSourceKey = f.Key
					imageSource = imageSources[cache]
				} else {
					var held uint64
					fp, imageSource, held, e = i.specialImage(uint32(n), r.TypeID, f, b.budget)
					if e != nil {
						return e
					}
					pixelBytes += held
					images[cache] = fp
					imageSources[cache] = imageSource
				}
				imageSource.TypeID, imageSource.Field, imageSource.Requested = r.TypeID, f, f.StringValue
				if e = b.budget.reserve("special-image-source-directory", f.StringValue, uint64(len(imageSource.Attempts))*128); e != nil {
					return e
				}
				imageSource.Attempts = append([]CliffTextureAttempt(nil), imageSource.Attempts...)
				s.Manifest.Images = append(s.Manifest.Images, imageSource)
			}
			fields[r.TypeID] = fp
		}
		in.Footprints[n] = fp
	}
	if b.budget.remaining == 0 {
		return &CliffBudgetError{Stage: "special-definition", Required: 1}
	}
	in.Limits = special.Limits{MaxRecords: uint64(count), MaxImagePixels: max(1, b.budget.limit/4), MaxValidationPoints: max(1, b.budget.limit/16), MaxOwnedBytes: b.budget.remaining}
	cost, err := special.Estimate(in)
	if err != nil {
		return &SpecialResourceError{Stage: "runtime-estimate", Cause: err}
	}
	if err = b.budget.reserve("special-definition", "", cost.OwnedBytes); err != nil {
		return err
	}
	if previous != nil { // 旧体仍在Doc中，临时核验候选须另计峰值。
		if err = b.budget.reserve("special-recovery-candidate", "", cost.OwnedBytes); err != nil {
			return err
		}
		defer b.budget.refund(cost.OwnedBytes)
	}
	b.budget.step("special-runtime-compile")
	s.Definition, err = special.Compile(in)
	if err != nil {
		return &SpecialResourceError{Stage: "runtime-compile", Cause: err}
	}
	info := s.Definition.Info()
	s.Manifest.DefinitionKey, s.Manifest.DefinitionBytes = info.Key, cost.OwnedBytes
	for n := uint32(0); n < info.RawCount; n++ {
		v, e := s.Definition.Raw(n)
		if e != nil {
			return e
		}
		s.Manifest.Raw = append(s.Manifest.Raw, v)
	}
	for n := uint32(0); n < info.RuntimeCount; n++ {
		v, e := s.Definition.Runtime(n)
		if e != nil {
			return e
		}
		s.Manifest.Runtime = append(s.Manifest.Runtime, v)
	}
	for _, typ := range s.Definition.ActiveTypes() {
		file, e := i.specialField(table, mods, [4]byte(typ), "file", b.budget)
		if e != nil {
			return e
		}
		num, e := i.specialField(table, mods, [4]byte(typ), "numVar", b.budget)
		if e != nil {
			return e
		}
		rule := special.ModelRule{TypeID: typ, File: file.StringValue, NumVar: num.Int32, FileSourceKey: file.Key, NumVarSourceKey: num.Key}
		name, e := special.ColdModelPath(rule)
		if e != nil {
			return e
		}
		if len(name) > 259 || strings.ContainsRune(name, 0) {
			return specialFieldFailure(file, "实际模型路径超出本批安全表述域")
		}
		s.Manifest.Fields = append(s.Manifest.Fields, file, num)
		s.Manifest.ModelRules = append(s.Manifest.ModelRules, rule)
	}
	// 目录不计临时解析、RGBA和恢复候选，最终只保A唯一RGBA体。
	temporary := parseBytes + pixelBytes
	if previous != nil {
		temporary += cost.OwnedBytes
	}
	s.Manifest.DirectoryBytes = start - b.budget.remaining - temporary - cost.OwnedBytes
	if previous != nil {
		if !equalSpecial(previous, s) {
			return errors.New("特殊地形恢复定义/原序/字段或实际源改变")
		}
		s.Definition, s.Height = previous.Definition, previous.Height
	}
	p.Special = s
	return nil
}

func specialManifestIdentity(m SpecialCatalogManifest) string {
	w := cliffHashWriter{sha256.New()}
	writeSpecialManifest(w, m)
	return fmt.Sprintf("%x", w.h.Sum(nil))
}
