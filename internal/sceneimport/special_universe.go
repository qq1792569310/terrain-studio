package sceneimport

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"path"
	"reflect"
	"sort"
	"strings"
	"unicode/utf8"
	"unsafe"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/doo"
	"terrainstudiokaijuv3/internal/war3/mdx"
	"terrainstudiokaijuv3/internal/war3/obj"
	"terrainstudiokaijuv3/internal/war3/slk"
	"terrainstudiokaijuv3/internal/war3/special"
	"terrainstudiokaijuv3/internal/war3/water"
)

// 固定池与当前Definition分域；池只在Open准备，热provider不读资源或重编地图。
type PreparedSpecialUniverse struct {
	Universe    *special.ResourceUniverse
	pool        *PreparedCliffUniverse
	height      *special.HeightDefinition
	classKey    special.Key
	choices     []editdoc.SpecialChoice
	sealed      bool
	owned       uint64
	unavailable string
}

func (p *PreparedSpecialUniverse) Choices(offset, limit uint32) (uint32, []editdoc.SpecialChoice, error) {
	if p == nil || !p.sealed || limit == 0 || limit > 256 || uint64(offset) > uint64(len(p.choices)) {
		return 0, nil, editdoc.ErrInvalidEdit
	}
	end := min(uint64(len(p.choices)), uint64(offset)+uint64(limit))
	return uint32(len(p.choices)), append([]editdoc.SpecialChoice(nil), p.choices[int(offset):int(end)]...), nil
}

func (b *cliffBuilder) modelBody(request string) ([]byte, string, mdx.ClassicFormat, []CliffTextureAttempt, uint64, error) {
	if b.prepared.SpecialUniverse == nil {
		body, selected, format, attempts, err := b.importer.cliffSelectedBody(request)
		return body, selected, format, attempts, 0, err
	}
	format := mdx.ClassicBinaryMDX
	ext := strings.ToLower(path.Ext(strings.ReplaceAll(request, `\`, "/")))
	candidates := []string{request}
	if ext == ".mdl" {
		candidates = []string{request[:len(request)-4] + ".mdx", request}
	} else if ext != ".mdx" {
		return nil, "", format, nil, 0, errors.New("固定池模型扩展不是MDX/MDL")
	}
	var attempts []CliffTextureAttempt
	for _, candidate := range candidates {
		body, source, held, err := b.importer.specialRead(candidate, b.budget)
		attempt := CliffTextureAttempt{Path: candidate, Source: source, Stage: "selected"}
		if err != nil {
			attempt.Stage, attempt.Error = "read-failed", err.Error()
			if errors.Is(err, ErrMissing) {
				attempt.Stage = "missing"
			}
			attempts = append(attempts, attempt)
			if errors.Is(err, ErrMissing) {
				continue
			}
			return nil, candidate, format, attempts, 0, cliffFailure("model-read", request, candidate, source, attempts, err)
		}
		attempts = append(attempts, attempt)
		if strings.EqualFold(path.Ext(candidate), ".mdl") && !bytes.HasPrefix(body, []byte("MDLX")) {
			format = mdx.ClassicTextMDL
		}
		return body, candidate, format, attempts, held, nil
	}
	return nil, "", format, attempts, 0, cliffFailure("selected-model-missing", request, "", ResourceSource{Path: request}, attempts, ErrMissing)
}

func (b *cliffBuilder) appendPooledCliffModel(out *cliff.Resources, request cliff.ModelRequest, isSpecial bool) error {
	u := b.prepared.SpecialUniverse
	var id [4]byte
	if uint64(request.CliffTypeIndex) < uint64(len(b.prepared.Terrain.CliffIDs)) {
		id = b.prepared.Terrain.CliffIDs[request.CliffTypeIndex]
	}
	if alias, ok := b.prepared.cliffAlias[id]; ok {
		// 缺CliffTypes行的表头ID沿替身崖型的已封模型（同cliffRowAlias取行）。
		copy(id[:], alias)
	}
	model, ok := u.pool.Models[cliffUniverseModelKey{id, universePath(request.RequestedPath)}]
	if !ok || model.Source == nil {
		return fmt.Errorf("%w：真实Selection请求%s/%s不在已封固定池", editdoc.ErrUnsupported, id, request.RequestedPath)
	}
	n, err := topologyMemoryBytes(topologyMemoryPart{2, uint64(unsafe.Sizeof(CliffModelSource{})) + uint64(unsafe.Sizeof(cliff.ModelResource{})) + 128}, topologyMemoryPart{uint64(len(model.Textures)), 2 * uint64(unsafe.Sizeof(cliff.TextureBinding{}))}, topologyMemoryPart{1, uint64(len(request.RequestedPath))})
	if err != nil {
		return err
	}
	if err = b.budget.reserve("pooled-model-logical-directory", request.RequestedPath, n); err != nil {
		return err
	}
	out.Models = append(out.Models, cliff.ModelResource{ID: request.ID, Source: model.Source})
	fact := model.Fact
	fact.ID, fact.TypeIndex, fact.Requested = request.ID, request.CliffTypeIndex, request.RequestedPath
	if fact.Info.Key != model.Source.Info().Key || fact.Resource.SHA256 == "" {
		return errSpecialSourceIdentity
	}
	b.manifest.Models = append(b.manifest.Models, fact)
	var refs []specialTextureReference
	for _, binding := range model.Textures {
		binding.Model = request.ID
		out.Textures = append(out.Textures, binding)
		if isSpecial {
			refs = append(refs, specialTextureReference{binding.TextureID, [32]byte(binding.Object)})
		}
	}
	if isSpecial && b.prepared.Special != nil {
		b.prepared.Special.recordModelTextures(uint32(request.ID), refs)
	}
	return nil
}

// 只从编辑器全局客户端源读class登记，Map覆盖不能篡改全局分类目录。
func (i *importer) specialClassC(b *cliffBudget) (special.Key, error) {
	reader, ok := i.game.(interface {
		SizeSource(string) (uint64, string, error)
		ReadSource(string) ([]byte, string, error)
	})
	if !ok {
		return special.Key{}, fmt.Errorf("%w：编辑器class源没有真实size/read接口", editdoc.ErrUnsupported)
	}
	name := `UI\WorldEditData.txt`
	n, origin, err := reader.SizeSource(name)
	if err != nil {
		return special.Key{}, err
	}
	peak, err := cliffMul(n, 2)
	if err != nil {
		return special.Key{}, err
	}
	if err = b.reserve("special-global-class-input", name, peak); err != nil {
		return special.Key{}, err
	}
	defer b.refund(peak)
	body, selected, err := reader.ReadSource(name)
	if err != nil {
		return special.Key{}, err
	}
	if selected != origin || uint64(len(body)) != n {
		return special.Key{}, errSpecialSourceIdentity
	}
	section := ""
	found := false
	for rest := body; len(rest) > 0; {
		lineBody := rest
		if at := bytes.IndexByte(rest, '\n'); at >= 0 {
			lineBody, rest = rest[:at], rest[at+1:]
		} else {
			rest = nil
		}
		// 每行借用已计费输入，避免把整个文件转字符串并拆成新目录。
		line := string(bytes.TrimSpace(lineBody))
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			section = strings.TrimSpace(line[1 : len(line)-1])
			continue
		}
		if !strings.EqualFold(section, "DoodadCategories") || strings.HasPrefix(line, "//") || strings.HasPrefix(line, ";") {
			continue
		}
		at := strings.IndexByte(line, '=')
		if at > 0 && strings.TrimSpace(line[:at]) == "C" {
			found = true
			break
		}
	}
	if !found {
		return special.Key{}, fmt.Errorf("%w：真实DoodadCategories未登记C", editdoc.ErrUnsupported)
	}
	h := sha256.New()
	h.Write([]byte("R15/editor-global-class-C/1"))
	h.Write([]byte(origin))
	h.Write([]byte{0})
	h.Write(body)
	var key special.Key
	copy(key[:], h.Sum(nil))
	return key, nil
}

type specialColdMaterial struct {
	entry                    special.ResourceEntryInput
	category                 *SpecialFieldSource
	eligible, legacyRequired bool
	choice                   editdoc.SpecialChoice
}

func specialShortReason(err error) string {
	if err == nil {
		return ""
	}
	text := err.Error()
	if len(text) > 768 {
		n := 768
		for n > 0 && !utf8.ValidString(text[:n]) {
			n--
		}
		text = text[:n] + "（后续省略）"
	}
	return text
}

func specialChoiceKey(choice editdoc.SpecialChoice) special.Key {
	w := cliffHashWriter{sha256.New()}
	w.text("R15/special-choice/1")
	w.fixed(choice.TypeID)
	w.fixed(choice.CategorySourceKey)
	w.fixed(choice.ClassCSourceKey)
	w.fixed(choice.FootprintSourceKey)
	w.fixed(choice.ModelSourceKey)
	w.fixed(choice.FootprintKind)
	w.fixed(choice.Width)
	w.fixed(choice.Height)
	w.fixed(choice.AuthorEligible)
	w.fixed(choice.ResourceReady)
	w.text(choice.ReasonCode)
	w.text(choice.Reason)
	var key special.Key
	copy(key[:], w.h.Sum(nil))
	return key
}

func (i *importer) specialModelRule(table *slk.Table, mods *obj.Table, id [4]byte, b *cliffBudget, s *PreparedSpecial, keep bool) (special.ModelRule, error) {
	file, err := i.specialField(table, mods, id, "file", b)
	if err != nil {
		return special.ModelRule{}, err
	}
	num, err := i.specialField(table, mods, id, "numVar", b)
	if err != nil {
		return special.ModelRule{}, err
	}
	rule := special.ModelRule{TypeID: special.FourCC(id), File: file.StringValue, NumVar: num.Int32, FileSourceKey: file.Key, NumVarSourceKey: num.Key}
	if _, err = special.ColdModelPath(rule); err != nil {
		return special.ModelRule{}, err
	}
	if keep {
		s.Manifest.Fields = append(s.Manifest.Fields, file, num)
	}
	return rule, nil
}

// 原有legacy纯夹具继续使用旧入口；真实产品Native必须经Probe和唯一CompileCold。
func (i *importer) prepareSpecial(p *Prepared, seed editdoc.SceneSeed, table *slk.Table, mods *obj.Table, b *cliffBuilder, previous *PreparedSpecial) error {
	if p.Scene.NativePoints == nil {
		return i.prepareSpecialLegacy(p, seed, table, mods, b, previous)
	}
	return i.prepareSpecialNative(p, seed, table, mods, b, nil)
}

func (i *importer) prepareSpecialNative(p *Prepared, seed editdoc.SceneSeed, table *slk.Table, mods *obj.Table, b *cliffBuilder, previous *Prepared) error {
	releaseScratch := func() {
		b.budget.refund(uint64(cap(b.readScratch)))
		b.readScratch, b.scratchAdded = nil, 0
	}
	defer releaseScratch()
	// 暖预览保原cold provenance；只重核实际资源，不再重做5F3900的coverage生产。
	var previousSpecial *PreparedSpecial
	var previousUniverse *PreparedSpecialUniverse
	if previous != nil && previous.Special != nil {
		previousSpecial, previousUniverse = previous.Special, previous.SpecialUniverse
		if previousSpecial.Definition == nil || previousSpecial.Height == nil || previous.Cliffs == nil || previousUniverse == nil || previousUniverse.pool == nil || previousUniverse.Universe == nil || !previousUniverse.sealed || previous.Scene.NativePoints == nil || p.Scene.NativePoints == nil || previous.Scene.DocID != seed.DocID || previousSpecial.Definition.ResourceUniverse() != previousUniverse.Universe {
			return errors.New("预览恢复缺原special固定定义或同Doc Native")
		}
		roots, e := water.NativePointsOwnedBytes([]*water.NativePointView{previous.Scene.NativePoints, p.Scene.NativePoints})
		if e != nil {
			return e
		}
		currentNative := p.Scene.NativePoints.Info().OwnedBytes
		if roots < currentNative {
			return errors.New("预览恢复Native并集小于当前真实根")
		}
		extraNative := roots - currentNative
		peak, e := cliffAdd(previous.Cliffs.CatalogBytes, previousSpecial.Definition.DynamicOwnedBytes())
		if e == nil {
			peak, e = cliffAdd(peak, extraNative)
		}
		if e != nil {
			return e
		}
		if e = b.budget.reserve("special-preview-old-and-verification-peak", "", peak); e != nil {
			return e
		}
		// 固定池成功分叉会替换b.budget；释放时必须归还当前接纳账本。
		defer func() { b.budget.refund(peak) }()
	}
	var rawTail []byte
	var raw []doo.SpecialDoodad
	reader, ok := i.doc.(interface{ OriginalMemberSize(string) (uint64, error) })
	if !ok {
		return fmt.Errorf("%w：特殊尾缺同源只读尺寸接口", errSpecialSourceIdentity)
	}
	n, sizeErr := reader.OriginalMemberSize(doo.FileName)
	var body []byte
	err := sizeErr
	if sizeErr == nil {
		peak, e := cliffMul(n, 8)
		if e != nil {
			return e
		}
		if e = b.budget.reserve("special-original-doo-parse", doo.FileName, peak); e != nil {
			return e
		}
		defer func() { b.budget.refund(peak) }()
		body, err = i.doc.ReadOriginalMember(doo.FileName)
		if err == nil && uint64(len(body)) != n {
			return errSpecialSourceIdentity
		}
	}
	if err == nil {
		parsed, e := doo.Parse(body)
		if e != nil {
			return e
		}
		rawTail = parsed.Special
		raw, e = doo.ParseSpecial(rawTail)
		if e != nil {
			return e
		}
		i.record(doo.FileName, "map", body)
	} else if !errors.Is(err, editdoc.ErrMemberNotFound) {
		return err
	}
	height, hs, err := i.specialHeight(b.budget)
	if err != nil {
		return err
	}
	classKey, classErr := i.specialClassC(b.budget)
	if len(raw) == 0 && classErr != nil {
		if previousSpecial != nil {
			return errors.New("预览恢复原special尾或分类源消失")
		}
		return nil
	}
	countUpper := uint64(len(raw)) + 1
	if table != nil {
		countUpper += uint64(len(table.Rows))
	}
	if mods != nil {
		countUpper += uint64(len(mods.Entries))
	}
	dir, err := cliffMul(countUpper, 2048)
	if err != nil {
		return err
	}
	if err = b.budget.reserve("special-potential-directories", "", dir); err != nil {
		return err
	}
	id := special.Identity{DocumentID: seed.DocID, W3ESHA: special.Key(p.Scene.NativePoints.Info().SourceSHA), DOOTailSHA: special.Key(sha256.Sum256(rawTail)), Width: uint32(seed.Terrain.Width), Height: uint32(seed.Terrain.Height)}
	if previousSpecial != nil && (id != previousSpecial.Manifest.Identity || id != previousSpecial.Definition.Info().Identity) {
		return errors.New("预览恢复原special尾/布局/Native盘源身份改变")
	}
	s := &PreparedSpecial{Height: height, Manifest: SpecialCatalogManifest{Identity: id, Height: hs}, modelTextures: map[uint32][]specialTextureReference{}}
	u := &PreparedSpecialUniverse{height: height, classKey: classKey, pool: &PreparedCliffUniverse{Rows: map[[4]byte]cliff.CliffTypeRow{}, Failures: map[[4]byte]string{}, Presence: map[string]bool{}, Models: map[cliffUniverseModelKey]cliffUniverseModel{}}, owned: dir}
	p.Special, p.SpecialUniverse = s, u
	b.budget.fixedInputs = true
	materials := map[[4]byte]*specialColdMaterial{}
	order := make([][4]byte, 0, int(countUpper))
	images := map[string]special.FootprintInput{}
	var rgbaHeld uint64
	defer func() { b.budget.refund(rgbaHeld) }()
	footprint := func(typ [4]byte, keep bool) (special.FootprintInput, error) {
		f, e := i.specialField(table, mods, typ, "pathTex", b.budget)
		if e != nil {
			return special.FootprintInput{}, e
		}
		if keep {
			s.Manifest.Fields = append(s.Manifest.Fields, f)
		}
		fp := special.FootprintInput{Kind: special.PathTexNone, FieldSourceKey: f.Key}
		if !nonePath(f.StringValue) {
			key := universePath(f.StringValue)
			if old, ok := images[key]; ok {
				fp = old
				fp.FieldSourceKey = f.Key
			} else {
				var src SpecialImageSource
				var held uint64
				fp, src, held, e = i.specialImage(uint32(len(order)), typ, f, b.budget)
				if e != nil {
					return fp, e
				}
				rgbaHeld += held
				images[key] = fp
				s.Manifest.Images = append(s.Manifest.Images, src)
			}
		}
		return fp, nil
	}
	records := make([]special.RawRecord, len(raw))
	feet := make([]special.FootprintInput, len(raw))
	for n, r := range raw {
		records[n] = special.RawRecord{TypeID: special.FourCC(r.TypeID), DiskValue: r.Variation, X: r.X, Y: r.Y}
		m, ok := materials[r.TypeID]
		if !ok {
			fp, e := footprint(r.TypeID, true)
			if e != nil {
				return e
			}
			m = &specialColdMaterial{entry: special.ResourceEntryInput{TypeID: special.FourCC(r.TypeID), Footprint: fp}, legacyRequired: true, choice: editdoc.SpecialChoice{TypeID: r.TypeID, FootprintKind: fp.Kind, Width: fp.Width, Height: fp.Height, FootprintSourceKey: fp.FieldSourceKey}}
			materials[r.TypeID] = m
			order = append(order, r.TypeID)
		}
		feet[n] = m.entry.Footprint
	}
	limits := special.Limits{MaxRecords: max(1, b.budget.limit/256), MaxImagePixels: max(1, b.budget.limit/4), MaxValidationPoints: 16777216, MaxOwnedBytes: b.budget.remaining}
	probe, err := special.ProbeColdAdmission(special.ColdAdmissionInput{Identity: id, Native: p.Scene.NativePoints, Records: records, Footprints: feet, Height: height, Limits: limits})
	if err != nil {
		return err
	}
	probeBytes := probe.Info().Cost.OwnedBytes
	if err = b.budget.reserve("special-cold-admission-probe", "", probeBytes); err != nil {
		return err
	}
	defer func() { b.budget.refund(probeBytes) }()
	active := map[[4]byte]bool{}
	for _, typ := range probe.ActiveTypes() {
		active[[4]byte(typ)] = true
	}
	// 分类只用于热候选；原raw准入已先完成，不把新的类门反加冷尾。
	var candidates [][4]byte
	seen := map[[4]byte]bool{}
	if table != nil && len(table.Columns) > 1 {
		col := strings.ToLower(table.Columns[1])
		for _, row := range table.Rows {
			v := row[col]
			if len(v) == 4 {
				var q [4]byte
				copy(q[:], v)
				if !seen[q] {
					seen[q] = true
					candidates = append(candidates, q)
				}
			}
		}
	}
	if mods != nil {
		for _, entry := range mods.Entries {
			q := entry.NewID
			if q == ([4]byte{}) {
				q = entry.OldID
			}
			if !seen[q] {
				seen[q] = true
				candidates = append(candidates, q)
			}
		}
	}
	for _, typ := range candidates {
		f, e := i.specialField(table, mods, typ, "category", b.budget)
		if e == nil && f.ValueKind != "S" && f.ValueKind != "omitted" {
			e = specialFieldFailure(f, "category非字符串typed值尚无原String getter转换证明")
		}
		category := byte(0)
		if e == nil {
			if f.StringValue == "" || f.StringValue[0] == '_' {
				category = typ[1]
			} else {
				category = f.StringValue[0]
			}
		}
		m, exists := materials[typ]
		if category != 'C' && !exists && e == nil {
			continue
		}
		if !exists {
			m = &specialColdMaterial{entry: special.ResourceEntryInput{TypeID: special.FourCC(typ)}, choice: editdoc.SpecialChoice{TypeID: typ}}
			materials[typ] = m
			order = append(order, typ)
		}
		m.category = &f
		m.choice.CategorySourceKey = f.Key
		m.choice.ClassCSourceKey = classKey
		if e != nil {
			m.choice.ReasonCode, m.choice.Reason = "classification_unknown", specialShortReason(e)
			continue
		}
		if category != 'C' {
			m.choice.ReasonCode, m.choice.Reason = "legacy_cold_only", "既有冷尾类型，不具备热C类新增资格"
			continue
		}
		if classErr != nil {
			m.choice.ReasonCode, m.choice.Reason = "class_registry_unavailable", specialShortReason(classErr)
			continue
		}
		m.eligible = true
		m.choice.AuthorEligible = true
		if m.entry.Footprint.FieldSourceKey == (special.Key{}) {
			fp, e := footprint(typ, false)
			if e != nil {
				m.choice.ReasonCode, m.choice.Reason = "footprint_unavailable", specialShortReason(e)
				continue
			}
			m.entry.Footprint = fp
			m.choice.FootprintKind, m.choice.Width, m.choice.Height, m.choice.FootprintSourceKey = fp.Kind, fp.Width, fp.Height, fp.FieldSourceKey
		}
	}
	// 无真实Surface/Definition的固定资源枚举，池含成功源与显式bad-unused记录。
	if err = i.prewarmSpecialOrdinaryPool(p, b, height); err != nil {
		if specialHardFailure(err) {
			return err
		}
		u.unavailable = specialShortReason(err)
		for _, typ := range order {
			m := materials[typ]
			if m.eligible && m.choice.ReasonCode == "" {
				m.choice.ReasonCode, m.choice.Reason = "universe_unavailable", u.unavailable
			}
		}
	}
	for _, typ := range order {
		m := materials[typ]
		needed := active[typ] || m.eligible && m.choice.ReasonCode == ""
		if !needed {
			continue
		}
		if m.entry.Footprint.Kind == special.PathTexNone {
			m.choice.KnownNoRuntime, m.choice.ResourceReady = true, true
			continue
		}
		rule, e := i.specialModelRule(table, mods, typ, b.budget, s, active[typ])
		if e == nil {
			e = i.prewarmSpecialModel(p, b, rule, active[typ])
		}
		if e != nil {
			if active[typ] {
				return e
			}
			m.choice.ReasonCode, m.choice.Reason = "model_unavailable", specialShortReason(e)
			continue
		}
		m.entry.Model = rule
		m.choice.ResourceReady = true
		w := cliffHashWriter{sha256.New()}
		w.fixed(rule.TypeID)
		w.text(rule.File)
		w.fixed(rule.NumVar)
		w.fixed(rule.FileSourceKey)
		w.fixed(rule.NumVarSourceKey)
		copy(m.choice.ModelSourceKey[:], w.h.Sum(nil))
	}
	// 最后一次冷prewarm已结束；固定池封口及后续Compile不再持这份临时输入信用。
	releaseScratch()
	var entries []special.ResourceEntryInput
	var authors []special.AuthorTypeInput
	for _, typ := range order {
		m := materials[typ]
		if m.legacyRequired || m.choice.ResourceReady {
			entries = append(entries, m.entry)
		}
		if m.eligible && m.choice.ResourceReady {
			authors = append(authors, special.AuthorTypeInput{TypeID: special.FourCC(typ), EffectiveCategory: 'C', CategorySourceKey: m.choice.CategorySourceKey, ClassCSourceKey: classKey})
		}
		m.choice.ChoiceKey = specialChoiceKey(m.choice)
		u.choices = append(u.choices, m.choice)
	}
	if err = u.sealPool(p, b); err != nil {
		return err
	}
	w := cliffHashWriter{sha256.New()}
	w.text("R15/special-fixed-source-metadata/1")
	w.fixed(id)
	w.fixed(classKey)
	w.fixed(height.Info())
	for _, f := range s.Manifest.Fields {
		w.fixed(f.Key)
	}
	var source special.Key
	copy(source[:], w.h.Sum(nil))
	credit := b.budget.remaining
	if credit == 0 {
		return &CliffBudgetError{Stage: "special-universe-and-cold", Required: 1}
	}
	if err = b.budget.reserve("special-universe-and-cold-peak", "", credit); err != nil {
		return err
	}
	limits.MaxOwnedBytes = credit
	compiled, e := special.CompileResourceUniverse(special.ResourceUniverseInput{Identity: id, ResourceUniverseKey: special.Key(u.pool.Key), SourceKey: source, Height: height, Entries: entries, AuthorTypes: authors, Limits: limits})
	if e != nil {
		b.budget.refund(credit)
		return e
	}
	u.Universe = compiled
	if compiled.Info().OwnedBytes >= credit {
		b.budget.refund(credit)
		return editdoc.ErrHistoryBudget
	}
	remaining := credit - compiled.Info().OwnedBytes
	limits.MaxOwnedBytes = remaining
	var definition *special.Definition
	var native *water.NativePointView
	if previousSpecial == nil {
		definition, native, e = special.CompileCold(special.ColdInput{Identity: id, CapturedRevision: seed.Revision, AdmissionKey: probe.Info().Key, Native: p.Scene.NativePoints, Records: records, Universe: compiled, Limits: limits})
	} else {
		definition, native = previousSpecial.Definition, p.Scene.NativePoints
		if height.Info() != previousSpecial.Height.Info() || u.pool.Key != previousUniverse.pool.Key || !reflect.DeepEqual(compiled.Info(), previousUniverse.Universe.Info()) || probe.Info().RuntimeCount != definition.Info().RuntimeCount || !reflect.DeepEqual(probe.ActiveTypes(), definition.ActiveTypes()) || uint32(len(records)) != definition.Info().RawCount {
			e = errors.New("预览恢复原Height/固定资源U/准入集合改变")
		}
		for n, record := range records {
			if e != nil {
				break
			}
			old, readErr := definition.Raw(uint32(n))
			if readErr != nil || old.Record != record || old.FieldSourceKey != feet[n].FieldSourceKey || old.ImageSourceKey != feet[n].ImageSourceKey || old.EncodedSHA != feet[n].EncodedSHA {
				e = errors.Join(readErr, errors.New("预览恢复原raw/footprint实际来源改变"))
				break
			}
			if old.HasOriginLayer {
				point, readErr := native.ProjectAuthor(uint32(record.Y)*id.Width+uint32(record.X), [7]byte{0, 0, 0, 0, 0, 0, 15})
				if readErr != nil || point[6]&15 != old.OriginLayer {
					e = errors.Join(readErr, errors.New("预览恢复原cold origin layer改变"))
				}
			}
		}
	}
	b.budget.refund(credit)
	if e != nil {
		return e
	}
	if err = b.budget.reserve("special-universe-retained", "", compiled.Info().OwnedBytes); err != nil {
		return err
	}
	if err = b.budget.reserve("special-definition-retained", "", definition.Info().Cost.OwnedBytes); err != nil {
		return err
	}
	// 动态定义（含始终强持的原cold provenance）归A的D/R并集；固定Universe/RGBA留冷账。
	b.budget.specialRootBytes += definition.Info().Cost.OwnedBytes
	if previousSpecial == nil {
		if err = installSpecialColdNative(p, b.budget, native); err != nil {
			return err
		}
	}
	s.Definition = definition
	s.Manifest.DefinitionKey = definition.Info().Key
	s.Manifest.DefinitionBytes = definition.Info().Cost.OwnedBytes
	s.Manifest.DirectoryBytes = dir
	for n := uint32(0); n < definition.Info().RawCount; n++ {
		v, e := definition.Raw(n)
		if e != nil {
			return e
		}
		s.Manifest.Raw = append(s.Manifest.Raw, v)
	}
	for n := uint32(0); n < definition.Info().RuntimeCount; n++ {
		v, e := definition.Runtime(n)
		if e != nil {
			return e
		}
		s.Manifest.Runtime = append(s.Manifest.Runtime, v)
	}
	for _, rule := range compiled.ModelRules() {
		if active[[4]byte(rule.TypeID)] {
			s.Manifest.ModelRules = append(s.Manifest.ModelRules, rule)
		}
	}
	if previousSpecial != nil {
		if !equalSpecial(previousSpecial, s) {
			return errors.New("预览恢复原special字段/来源/完整cold事实改变")
		}
		// 临时资源已经完整复核；旧不可变U/Definition继续强持，暖Native始终来自Doc。
		s.Height, s.coldFacts = previousSpecial.Height, previousSpecial.coldFacts
		p.SpecialUniverse = previousUniverse
	}
	return nil
}

// 池键只哈希真实已备源、纹理/flags和失败事实；2x2枚举几何不冒真实地图。
func (u *PreparedSpecialUniverse) sealPool(p *Prepared, b *cliffBuilder) error {
	work, err := topologyMemoryBytes(topologyMemoryPart{uint64(len(u.pool.Models)), uint64(unsafe.Sizeof(cliffUniverseModelKey{})) + 64}, topologyMemoryPart{uint64(len(b.manifest.Objects)), uint64(unsafe.Sizeof(CliffTextureObject{}))})
	if err != nil {
		return err
	}
	if err = b.budget.reserve("special-fixed-key-workspace", "", work); err != nil {
		return err
	}
	defer b.budget.refund(work)
	w := cliffHashWriter{sha256.New()}
	w.text("R15/fixed-cliff-special-resources/1")
	w.fixed(p.Scene.NativePoints.Info().SourceSHA)
	w.fixed(u.height.Info())
	w.fixed(b.manifest.GeometryProfile)
	w.fixed(b.manifest.GroundProfile)
	w.text(u.unavailable)
	for _, id := range u.pool.IDs {
		w.fixed(id)
		w.text(u.pool.Failures[id])
	}
	keys := make([]cliffUniverseModelKey, 0, len(u.pool.Models))
	for key := range u.pool.Models {
		keys = append(keys, key)
	}
	sort.Slice(keys, func(a, b int) bool {
		if keys[a].ID != keys[b].ID {
			return string(keys[a].ID[:]) < string(keys[b].ID[:])
		}
		return keys[a].Path < keys[b].Path
	})
	for _, key := range keys {
		v := u.pool.Models[key]
		w.fixed(key.ID)
		w.text(key.Path)
		w.fixed(v.Source.Info().Key)
		w.source(v.Fact.Resource)
		for _, binding := range v.Textures {
			w.fixed(binding)
		}
	}
	objects := append([]CliffTextureObject(nil), b.manifest.Objects...)
	sort.Slice(objects, func(a, b int) bool { return bytes.Compare(objects[a].Object[:], objects[b].Object[:]) < 0 })
	for _, object := range objects {
		w.fixed(object.Object)
		w.fixed(object.Texture)
		w.fixed(object.Flags)
		w.fixed(object.SourceKey)
		w.source(object.Source)
	}
	for _, choice := range u.choices {
		w.fixed(choice.ChoiceKey)
	}
	copy(u.pool.Key[:], w.h.Sum(nil))
	u.sealed = true
	return nil
}
