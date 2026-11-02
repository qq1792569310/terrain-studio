package sceneimport

import (
	"bytes"
	"errors"
	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/war3/blp"
	"testing"
	"unsafe"
)

type r16ReadProbe struct {
	resourceMap
	reads     int
	viewReads int
	drift     bool
	capacity  int
}

func (p *r16ReadProbe) ReadOriginalMember(name string) ([]byte, error) {
	p.reads++
	v, e := p.resourceMap.ReadOriginalMember(name)
	if p.drift && e == nil {
		v = append(v, 0)
	}
	if e == nil && p.capacity > cap(v) {
		body := make([]byte, len(v), p.capacity)
		copy(body, v)
		v = body
	}
	return v, e
}

// 同名方法不授予泛地图独占合同，专用纹理仍须经过此探针的普通读取。
func (p *r16ReadProbe) ReadOriginalTextureView(string) ([]byte, error) {
	p.viewReads++
	return nil, errors.New("未知地图同名只读口不可替代普通读取")
}

type r16Credit struct {
	events                []ModelPreparationCost
	limit                 uint64
	rejectEncodedTransfer bool
	transferRejects       int
}

func (c *r16Credit) Set(v ModelPreparationCost) error {
	if c.rejectEncodedTransfer && len(c.events) != 0 {
		previous := c.events[len(c.events)-1]
		// 模型源lease在完整装配返回才退，纹理移交仅减少自身编码额度。
		if v.EncodedBytes < previous.EncodedBytes && v.WorkspaceBytes > previous.WorkspaceBytes {
			c.transferRejects++
			return &ModelPreparationBudgetError{"测试拒绝真实编码移交", v.WorkspaceBytes, previous.WorkspaceBytes}
		}
	}
	n, e := modelSum(v.EncodedBytes, v.WorkspaceBytes, v.RetainedBytes)
	if e != nil {
		return e
	}
	if c.limit != 0 && n > c.limit {
		return &ModelPreparationBudgetError{"受控联合银行", n, c.limit}
	}
	c.events = append(c.events, v)
	return nil
}
func TestR16SceneImportRibbonCreditBeforeReadAndDecode(t *testing.T) {
	source := r16ResourceSource(false, false, 2)
	probe := &r16ReadProbe{resourceMap: r16ResourceFiles(source)}
	i, _ := r3Importer(nil)
	i.doc = probe
	i.modelBank().limit = uint64(len(source)) - 1
	if _, _, e := i.modelRead("ribbon.mdl"); e == nil || probe.reads != 0 {
		t.Fatal("先Read后授信", e, probe.reads)
	}
	i.modelBank().limit = uint64(len(source))
	data, release, e := i.modelRead("ribbon.mdl")
	if e != nil || len(data) != len(source) || probe.reads != 1 {
		t.Fatal("恰好encoded预算被拒", e)
	}
	release()
	if i.modelBank().cost != (ModelPreparationCost{}) {
		t.Fatal("encoded未归还")
	}
	probe.drift = true
	if _, _, e = i.modelRead("ribbon.mdl"); e == nil || i.modelBank().cost != (ModelPreparationCost{}) {
		t.Fatal("size/read漂移或失败credit泄漏", e)
	}
	raw := fixtureMips()
	q, e := modelTextureHeaderQuote("a.blp", raw, 0)
	if e != nil {
		t.Fatal(e)
	}
	bank, _ := modelCredit(nil)
	stage := &modelPreparationStage{bank: bank}
	peak := q.Retained + q.Workspace + 256
	bank.limit = peak - 1
	decoded := 0
	decode := func() (*blp.Image, error) { decoded++; return blp.DecodeNativeMip(raw, 0) }
	if _, e = stage.textureLevel("a.blp", raw, 0, decode); e == nil || decoded != 0 {
		t.Fatal("decode前差一未拒", e)
	}
	bank.limit = peak
	if _, e = stage.textureLevel("a.blp", raw, 0, decode); e != nil || decoded != 1 || stage.held != q.Retained {
		t.Fatal("恰好decode峰值/退款错误", e, stage.held)
	}
	for _, values := range [][]ModelPreparationCredit{{nil}, {(*r16Credit)(nil)}, {&r16Credit{}, &r16Credit{}}} {
		if _, e = modelCredit(values); e == nil {
			t.Fatal("非法credit参数未拒")
		}
	}
	owner := &r16Credit{}
	i, _ = r3Importer(r16ResourceFiles(source))
	i.modelBudget, e = modelCredit([]ModelPreparationCredit{owner})
	if e != nil {
		t.Fatal(e)
	}
	before := i.modelBudget.cost
	branch, e := i.resourceFork()
	if e != nil {
		t.Fatal(e)
	}
	if _, e = branch.modelRequest(&Profile{Path: "ribbon.mdl"}, true); e != nil {
		t.Fatal(e)
	}
	branch.discardResourceFork()
	if i.modelBudget.cost != before || len(i.modelBudget.billed) != 0 || len(i.modelBudget.directories) != 0 {
		t.Fatal("失败fork保留候选收费或正文")
	}
	if len(owner.events) == 0 {
		t.Fatal("真实分配未经过外部联合银行")
	}
	t.Run("重复纹理来源与失败候选回滚", func(t *testing.T) {
		files := r16ResourceFiles(source)
		files["ribbon-copy.mdl"] = append([]byte(nil), source...)
		probe := &r6CliffMap{files: files}
		loader, _ := r3Importer(nil)
		loader.doc = probe
		if _, err := loader.modelRequest(&Profile{Path: "ribbon.mdl"}, true); err != nil {
			t.Fatal(err)
		}
		firstReads := len(probe.reads)
		second, err := loader.modelRequest(&Profile{Path: "ribbon-copy.mdl"}, true)
		if err != nil || len(probe.reads) != firstReads+1 || probe.reads[firstReads] != "ribbon-copy.mdl" {
			t.Fatal("不同模型的相同贴图未复用已验证请求", err, probe.reads)
		}
		directory := loader.modelBank().directories[modelIdentity{second.Key, second.SourceKey}]
		if directory == nil {
			t.Fatal("重复贴图的模型缺少冷目录")
		}
		sources := map[string]ResourceSource{}
		for _, actual := range directory.sources {
			sources[actual.Path] = actual
		}
		for _, name := range []string{"a.blp", "b.blp"} {
			if sources[name].Path != name || sources[name] != loader.source(name) {
				t.Fatal("缓存命中丢失当前模型的纹理来源", name, sources[name])
			}
		}

		rollbackProbe := &r6CliffMap{files: files}
		rollback, _ := r3Importer(nil)
		rollback.doc = rollbackProbe
		before := rollback.modelBank().cost
		candidate, err := rollback.resourceFork()
		if err != nil {
			t.Fatal(err)
		}
		if _, err = candidate.modelRequest(&Profile{Path: "ribbon.mdl"}, true); err != nil {
			t.Fatal(err)
		}
		candidate.discardResourceFork()
		if rollback.modelBank().cost != before || len(rollback.modelBank().billed) != 0 || len(rollback.modelBank().directories) != 0 || len(rollback.textures) != 0 || len(rollback.sources) != 0 {
			t.Fatal("外层失败保留了内层来源、纹理或信用")
		}
		firstReads = len(rollbackProbe.reads)
		if _, err = rollback.modelRequest(&Profile{Path: "ribbon.mdl"}, true); err != nil {
			t.Fatal("失败候选后的请求未成功", err)
		}
		reads := map[string]int{}
		for _, name := range rollbackProbe.reads[firstReads:] {
			reads[name]++
		}
		if reads["ribbon.mdl"] != 1 || reads["a.blp"] != 1 || reads["b.blp"] != 1 {
			t.Fatal("失败候选的纹理请求泄漏到下一次准备", reads)
		}
	})
	// 同allocation异bytes是类型化拒绝；不能以SHA把独立分配假作共享。
	i, m := r16ImportModel(t, source)
	ptr := m.Ribbon
	i.modelBudget.billed[ptr] = 1
	if e = i.billModel(m, true); e == nil {
		t.Fatal("同identity异bytes未拒")
	} else {
		var typed *ModelPreparationBudgetError
		if !errors.As(e, &typed) {
			t.Fatal(e)
		}
	}
	t.Run("JPEG验证沿原峰值预扣且虚拟额度明确归还", func(t *testing.T) {
		raw := fixtureR86pModelJPEG(t)
		q, err := modelTextureHeaderQuote("a.blp", raw, 0)
		if err != nil || q.Retained != 64*64*4 {
			t.Fatal("冻结首级报价改变", err, q)
		}
		peak := q.Retained + q.Workspace + 256
		bank, _ := modelCredit(nil)
		stage := &modelPreparationStage{bank: bank}
		validated := 0
		validate := func() (int, int, error) {
			validated++
			return blp.ValidateNativeJPEGMip(raw, 0)
		}
		bank.limit = peak - 1
		var budget *ModelPreparationBudgetError
		if _, _, err = stage.validateJPEGLevel("a.blp", raw, 0, validate); !errors.As(err, &budget) || validated != 0 || stage.held != 0 || bank.cost != (ModelPreparationCost{}) {
			t.Fatal("JPEG验证差一峰值未先typed拒绝", err, bank.cost)
		}
		bank.limit = peak
		w, h, err := stage.validateJPEGLevel("a.blp", raw, 0, validate)
		if err != nil || validated != 1 || w != 64 || h != 64 || stage.held != 64*64*4 || bank.cost != (ModelPreparationCost{WorkspaceBytes: 64 * 64 * 4}) {
			t.Fatal("无像素时未保原Workspace临时预留", err, stage.held, bank.cost)
		}
		stage.release(64 * 64 * 4)
		if bank.cost != (ModelPreparationCost{}) {
			t.Fatal("虚拟RGBA预留归还后残账")
		}
		// 异常预判只回原路；原mip目录信用仍在坏头检查前拒绝。
		bad := []byte("BLP1")
		bank.limit = 16*uint64(unsafe.Sizeof(rendering.TextureMipRGBA{})) + 255
		budget = nil
		if _, err = textureLevelsWithJPEGValidation("a.blp", bad, economicModelJPEG("a.blp", bad), stage); !errors.As(err, &budget) || stage.held != 0 {
			t.Fatal("经济预判抢在原目录预扣前报坏头", err)
		}
	})
	t.Run("JPEG移交与重复来源全退虚拟RGBA", func(t *testing.T) {
		raw := fixtureR86pModelJPEG(t)
		loader, _ := r3Importer(resourceMap{"a.blp": raw, "b.blp": raw})
		stage := &modelPreparationStage{bank: loader.modelBank()}
		loader.modelStage = stage
		first, _, substitution, err := loader.classicTexture("a.blp", 0, 2, 0)
		if err != nil || substitution.Feature != "" {
			t.Fatal(err, substitution)
		}
		asset := loader.textures[first]
		identity, sourceBytes := asset.ModelBLP1Allocation()
		descriptor := uint64(unsafe.Sizeof(rendering.TextureMipRGBA{}))
		// 冻结原三处预留公式：读取来源元数据、mip目录上界、成功请求条目；a/b名称等长。
		metadata := uint64(unsafe.Sizeof(ResourceSource{})) + 2*uint64(len("a.blp")+len("map")) + 320 + 16*descriptor + 256 + uint64(unsafe.Sizeof(classicTextureRequest{})) + uint64(unsafe.Sizeof(classicTextureCached{})) + 1 + 320
		if identity == nil || len(asset.Levels) != 3 || stage.held != metadata+sourceBytes+3*descriptor || loader.modelBank().cost.EncodedBytes != 0 {
			t.Fatal("移交后仍保虚拟RGBA或未按真实source/descriptor计费", stage.held, sourceBytes)
		}
		for _, level := range asset.Levels {
			if level.Pixels != nil {
				t.Fatal("验证分支保留了像素")
			}
		}
		before := stage.held
		second, _, substitution, err := loader.classicTexture("b.blp", 0, 2, 0)
		if err != nil || substitution.Feature != "" || first != second || len(loader.textures) != 1 || stage.held-before != metadata || loader.modelBank().cost.EncodedBytes != 0 {
			t.Fatal("duplicate未全退虚拟RGBA或重复保encoded owner", err, substitution, stage.held-before)
		}
		stage.release(stage.held)
		if loader.modelBank().cost != (ModelPreparationCost{}) {
			t.Fatal("验证候选结束残留信用")
		}
	})
	t.Run("编码读取信用原子移交与失败候选回滚", func(t *testing.T) {
		jpeg := fixtureR86pModelJPEG(t)
		levels, err := textureLevels("a.blp", jpeg)
		if err != nil {
			t.Fatal(err)
		}
		firstOnly, err := modelBLP1Workspace("a.blp", jpeg, levels, 0)
		if err != nil {
			t.Fatal(err)
		}
		allLevels, err := modelBLP1Workspace("a.blp", jpeg, levels, 2)
		if err != nil || allLevels <= firstOnly {
			t.Fatal("裁切较大次级的完整选级峰值未高于仅首级", allLevels, firstOnly, err)
		}
		for _, limit := range []uint64{89, 90} {
			bank, _ := modelCredit(nil)
			bank.limit = limit
			release, err := bank.hold("encoded", 80)
			if err != nil {
				t.Fatal(err)
			}
			lease := &modelEncodedLease{bank: bank, bytes: 80, release: release}
			stage := &modelPreparationStage{bank: bank}
			err = lease.transfer(stage, 90)
			if limit == 89 {
				if err == nil || bank.cost.EncodedBytes != 80 || bank.cost.WorkspaceBytes != 0 || stage.held != 0 {
					t.Fatal("差一拒绝改变原读取信用", err, bank.cost)
				}
				lease.close()
			} else {
				if err != nil || bank.cost.EncodedBytes != 0 || bank.cost.WorkspaceBytes != 90 || stage.held != 90 {
					t.Fatal("恰好信用未原子移交", err, bank.cost)
				}
				lease.close()
				stage.release(90)
			}
			if bank.cost != (ModelPreparationCost{}) {
				t.Fatal("编码候选信用未归还", bank.cost)
			}
		}
		files := r16ResourceFiles(source)
		files["a.blp"] = fixtureR86pModelJPEG(t)
		rejected, game := r3Importer(files)
		credit := &r16Credit{rejectEncodedTransfer: true}
		rejected.modelBudget, err = modelCredit([]ModelPreparationCredit{credit})
		if err != nil {
			t.Fatal(err)
		}
		_, err = rejected.modelRequest(&Profile{Path: "ribbon.mdl"}, true)
		var budget *ModelPreparationBudgetError
		if !errors.As(err, &budget) || credit.transferRejects != 1 || game.reads != 0 || rejected.modelBank().cost != (ModelPreparationCost{}) || len(rejected.modelBank().billed) != 0 || len(rejected.modelBank().directories) != 0 || len(rejected.textures) != 0 || len(rejected.sources) != 0 || len(rejected.classicTextureCache) != 0 {
			t.Fatal("真实JPEG移交拒绝被降级或残留虚拟额度/候选", err, credit.transferRejects)
		}
		loader, _ := r3Importer(files)
		before := loader.modelBank().cost
		candidate, err := loader.resourceFork()
		if err != nil {
			t.Fatal(err)
		}
		if _, err = candidate.modelRequest(&Profile{Path: "ribbon.mdl"}, true); err != nil {
			t.Fatal(err)
		}
		found := false
		for _, texture := range candidate.textures {
			if id, size := texture.ModelBLP1Allocation(); id != nil {
				found = true
				if candidate.modelBank().billed[id] != size {
					t.Fatal("真实FX编码源未进冷账")
				}
			}
		}
		if !found {
			t.Fatal("夹具没有到达模型JPEG编码分支")
		}
		candidate.discardResourceFork()
		if loader.modelBank().cost != before || len(loader.modelBank().billed) != 0 || len(loader.modelBank().directories) != 0 || len(loader.textures) != 0 || len(loader.sources) != 0 || len(loader.classicTextureCache) != 0 {
			t.Fatal("失败fork残留编码源或信用")
		}
	})
	t.Run("调色板原级额度真实移交拒绝与嵌套回退", func(t *testing.T) {
		raw := fixtureR86zModelPalette()
		frozen := bytes.Clone(raw)
		levels := []rendering.TextureMipRGBA{{Width: 64, Height: 64}, {Width: 32, Height: 32}, {Width: 16, Height: 16}}
		descriptorBytes := uint64(unsafe.Sizeof(rendering.TextureMipRGBA{}))
		const pixelBytes = (64*64 + 32*32 + 16*16) * 4
		for _, tc := range []struct {
			flags uint32
			want  uint64
		}{{0, descriptorBytes + 64*64*4 + 256}, {2, 3*descriptorBytes + pixelBytes + 256}} {
			workspace, err := modelBLP1Workspace("a.blp", raw, levels, tc.flags)
			if err != nil || workspace != tc.want {
				t.Fatal("调色板所选原级累计峰值错误", tc.flags, workspace, tc.want, err)
			}
		}
		files := r16ResourceFiles(source)
		files["a.blp"] = raw
		rejected, game := r3Importer(files)
		credit := &r16Credit{rejectEncodedTransfer: true}
		var err error
		rejected.modelBudget, err = modelCredit([]ModelPreparationCredit{credit})
		if err != nil {
			t.Fatal(err)
		}
		_, err = rejected.modelRequest(&Profile{Path: "ribbon.mdl"}, true)
		var budget *ModelPreparationBudgetError
		if !errors.As(err, &budget) || credit.transferRejects != 1 || game.reads != 0 || rejected.modelBank().cost != (ModelPreparationCost{}) || len(rejected.modelBank().billed) != 0 || len(rejected.modelBank().directories) != 0 || len(rejected.textures) != 0 || len(rejected.sources) != 0 || len(rejected.classicTextureCache) != 0 {
			t.Fatal("真实调色板移交拒绝被降级或残留候选", err, credit.transferRejects)
		}
		document := r86uTextureDocument(t, files)
		loader, _ := r3Importer(nil)
		loader.doc = document
		before := loader.modelBank().cost
		candidate, err := loader.resourceFork()
		if err != nil {
			t.Fatal(err)
		}
		model, err := candidate.modelRequest(&Profile{Path: "ribbon.mdl"}, true)
		if err != nil {
			t.Fatal("真实文档调色板未到达内层成功", err)
		}
		view, err := document.ReadOriginalTextureView("a.blp")
		if err != nil {
			t.Fatal(err)
		}
		var retained rendering.TextureMipRGBA
		var keptID any
		var keptBytes uint64
		for _, texture := range candidate.textures {
			if id, size := texture.ModelBLP1Allocation(); id != nil {
				keptID, keptBytes = id, size
				if size < uint64(cap(view)) || candidate.modelBank().billed[id] != size || texture.ModelBLP1DecodeWorkspace() != 3*descriptorBytes+pixelBytes+256 || len(texture.Levels) != 3 || candidate.modelBank().billed[unsafe.SliceData(texture.Levels)] != uint64(cap(texture.Levels))*descriptorBytes {
					t.Fatal("共享调色板未按真实源和描述符分别兑现")
				}
				for _, level := range texture.Levels {
					if level.Pixels != nil {
						t.Fatal("共享经济调色板仍持RGBA正文")
					}
				}
				retained = texture.Levels[0]
			}
		}
		if keptID == nil || retained.Width != 64 || candidate.modelBank().cost.EncodedBytes != 0 {
			t.Fatal("共享夹具没有到达经济调色板移交")
		}
		directory := candidate.modelBank().directories[modelIdentity{model.Key, model.SourceKey}]
		if directory == nil {
			t.Fatal("调色板模型缺少固定来源目录")
		}
		found := false
		for _, actual := range directory.sources {
			found = found || actual.Path == "a.blp" && actual.Source == "map" && actual.Bytes == len(raw) && actual == candidate.source("a.blp")
		}
		if !found {
			t.Fatal("调色板固定目录丢失原胜出来源")
		}
		candidate.discardResourceFork()
		if loader.modelBank().cost != before || len(loader.modelBank().billed) != 0 || len(loader.modelBank().directories) != 0 || len(loader.textures) != 0 || len(loader.sources) != 0 || len(loader.classicTextureCache) != 0 || !bytes.Equal(view, frozen) {
			t.Fatal("内层成功后外层失败残留调色板来源或信用")
		}
		if _, err = loader.modelRequest(&Profile{Path: "ribbon.mdl"}, true); err != nil {
			t.Fatal("调色板外层回退后的完整请求失败", err)
		}
		if err = document.Close(); err != nil || !bytes.Equal(view, frozen) {
			t.Fatal("文档关闭改写只读调色板正文", err)
		}
		found = false
		for _, texture := range candidate.textures {
			id, size := texture.ModelBLP1Allocation()
			found = found || id == keptID && size == keptBytes
		}
		if !found {
			t.Fatal("外层候选旧引用没有继续保活实际编码源")
		}
	})
	t.Run("真实文档纹理读取额度和失败fork保持", func(t *testing.T) {
		raw := fixtureR86pModelJPEG(t)
		files := r16ResourceFiles(source)
		files["a.blp"] = raw
		document := r86uTextureDocument(t, files)
		loader, _ := r3Importer(nil)
		loader.doc = document
		loader.modelBank().limit = uint64(len(raw)) - 1
		if data, lease, err := loader.modelReadClassicTextureLease("a.blp"); err == nil || data != nil || lease != nil || loader.modelBank().cost != (ModelPreparationCost{}) {
			t.Fatal("真实专用读取差一额度未拒或留信用", err)
		}
		loader.modelBank().limit = uint64(len(raw))
		data, lease, err := loader.modelReadClassicTextureLease("a.blp")
		if err != nil {
			t.Fatal("真实专用读取恰好encoded额度被拒", err)
		}
		view, err := document.ReadOriginalTextureView("a.blp")
		if err != nil || len(data) == 0 || len(view) != len(raw) || &data[0] != &view[0] || cap(data) != cap(view) || loader.modelBank().cost.EncodedBytes != uint64(len(raw)) {
			t.Fatal("共享读取改变真实容量或encoded预扣", err, loader.modelBank().cost)
		}
		lease.close()
		if loader.modelBank().cost != (ModelPreparationCost{}) {
			t.Fatal("共享encoded信用未原路归还")
		}
		loader, _ = r3Importer(nil)
		loader.doc = document
		before := loader.modelBank().cost
		candidate, err := loader.resourceFork()
		if err != nil {
			t.Fatal(err)
		}
		if _, err = candidate.modelRequest(&Profile{Path: "ribbon.mdl"}, true); err != nil {
			t.Fatal("真实文档JPEG候选未到达账断言", err)
		}
		found := false
		for _, texture := range candidate.textures {
			if identity, size := texture.ModelBLP1Allocation(); identity != nil {
				found = true
				if size < uint64(cap(view)) || candidate.modelBank().billed[identity] != size || texture.ModelBLP1DecodeWorkspace() == 0 {
					t.Fatal("共享经济JPEG未按原实际编码及额度入账")
				}
			}
		}
		if !found {
			t.Fatal("真实文档夹具未进入经济JPEG分支")
		}
		candidate.discardResourceFork()
		if loader.modelBank().cost != before || len(loader.modelBank().billed) != 0 || len(loader.modelBank().directories) != 0 || len(loader.textures) != 0 || len(loader.sources) != 0 || len(loader.classicTextureCache) != 0 || !bytes.Equal(view, raw) {
			t.Fatal("共享候选失败泄漏正文、来源、请求或信用")
		}
		model, err := loader.modelRequest(&Profile{Path: "ribbon.mdl"}, true)
		if err != nil {
			t.Fatal("共享候选回滚后重读失败", err)
		}
		directory := loader.modelBank().directories[modelIdentity{model.Key, model.SourceKey}]
		if directory == nil || loader.modelBank().cost.EncodedBytes != 0 {
			t.Fatal("共享候选成功后缺冷目录或残留读取信用")
		}
		for _, name := range []string{"a.blp", "b.blp"} {
			found := false
			for _, actual := range directory.sources {
				found = found || actual.Path == name && actual.Source == "map" && actual.Bytes == len(files[name]) && actual == loader.source(name)
			}
			if !found {
				t.Fatal("真实共享纹理冷目录缺原地图来源", name)
			}
		}
	})
}
