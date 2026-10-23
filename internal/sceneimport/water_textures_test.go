package sceneimport

import (
	"bytes"
	"encoding/binary"
	"errors"
	"reflect"
	"testing"

	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/blp"
)

func r5WaterTGA(w, h int, rgba []byte) []byte {
	out := make([]byte, 18+w*h*4)
	out[2], out[16], out[17] = 2, 32, 0x28
	binary.LittleEndian.PutUint16(out[12:], uint16(w))
	binary.LittleEndian.PutUint16(out[14:], uint16(h))
	for n := 18; n < len(out); n += 4 {
		copy(out[n:n+4], []byte{rgba[2], rgba[1], rgba[0], rgba[3]})
	}
	return out
}
func TestR5SceneImportWaterSlotsPreserveMissingMiddleAndProfiles(t *testing.T) {
	files := r5WaterFiles()
	delete(files, `water\frame01.blp`)
	files[`water\frame02.tga`] = r5WaterTGA(1, 1, []byte{0, 0, 192, 64})
	i, _ := r5WaterImporter(files)
	p := r5WaterPrepared()
	if err := i.prepareWater(p, nil); err != nil {
		t.Fatal(err)
	}
	d := p.Water.Source.Definitions[0]
	if len(d.Frames) != 3 || d.Frames[1].Profile != render.WaterSlotNullFallbackV2 || d.Frames[2].Profile != render.WaterSlotOrdinary {
		t.Fatal("中间缺帧压缩/截断", d.Frames)
	}
	a, b := i.textures[d.Frames[1].Texture], i.textures[d.Frames[2].Texture]
	if a.NativeSamplerFlags != 1 || b.NativeSamplerFlags != 14 || a.Sampling != render.SamplingNativeWater || b.Sampling != render.SamplingNativeWater || a.ModelSampler || b.ModelSampler || a.Key == b.Key {
		t.Fatal("normal和fallback实际flags混淆", a, b)
	}
	if !bytes.Equal(a.Levels[0].Pixels[:4], []byte{0, 0, 192, 64}) || a.Levels[0].Width != 8 || a.RepeatU || a.RepeatV || !b.RepeatU || !b.RepeatV {
		t.Fatal("V2兼容常量或采样改变")
	}
	if p.Water.Manifest.Frames[2].Selected == "" || p.Water.Manifest.Frames[1].Profile != "NullFallbackV2Flags1" {
		t.Fatal("槽来源未保留")
	}
}
func TestR5SceneImportWaterConstructionNullAndPostDecodeFailure(t *testing.T) {
	i, _ := r5WaterImporter(resourceMap{`test.tga`: []byte("拒绝的构造头"), `test.blp`: fixtureMips()})
	slot, source, err := i.waterTexture("test.TGA", 0)
	if err != nil || slot.Profile != render.WaterSlotOrdinary || source.Selected != "test.blp" || source.Attempts[0].Stage != "constructor-null" {
		t.Fatal("构造NULL没按原格式层回退", source, err)
	}
	selected := r5WaterTGA(2, 2, []byte{1, 2, 3, 255})[:18]
	i, _ = r5WaterImporter(resourceMap{`test.tga`: selected, `test.blp`: fixtureMips()})
	if _, source, err = i.waterTexture("test", 0); err == nil || source.Selected != "test.tga" || len(source.Attempts) != 2 || source.Attempts[1].Stage != "base-decode" {
		t.Fatal("选中后的坏像素被换BLP/常量", source, err)
	}
	game := &resourceGame{files: resourceMap{`test.tga`: r5WaterTGA(1, 1, []byte{1, 2, 3, 4})}}
	i, _ = r5WaterImporter(resourceMap{})
	i.doc = fakeMap{err: errors.New("地图成员CRC错误")}
	i.game = game
	if _, _, err = i.waterTexture("test", 0); err == nil || game.reads != 0 {
		t.Fatal("地图坏读偷偷换客户端/格式", err)
	}
}
func TestR5SceneImportWaterMipsExternalPriorityAndStrictFailures(t *testing.T) {
	files := resourceMap{`test_mip1.tga`: r5WaterTGA(2, 2, []byte{7, 8, 9, 200})}
	i, _ := r5WaterImporter(files)
	raw := r5WaterTGA(4, 4, []byte{100, 100, 100, 255})
	levels, sources, err := i.waterTextureLevels("test.tga", raw)
	if err != nil || len(levels) != 3 || sources[1].Kind != "external" || sources[2].Kind != "V2-generated" || sources[2].Path != "test_mip1.tga" || !bytes.Equal(levels[2].Pixels, []byte{7, 8, 9, 200}) {
		t.Fatal("原/外挂/生成来源或像素不符", sources, err)
	}
	old := waterTextureIdentity(levels, sources, 14, render.WaterSlotOrdinary)
	clone := append([]byte(nil), levels[2].Pixels...)
	levels[2].Pixels = clone
	clone[0]++
	if old == waterTextureIdentity(levels, sources, 14, render.WaterSlotOrdinary) {
		t.Fatal("末mip未入身份")
	}
	files[`test_mip1.tga`] = r5WaterTGA(1, 1, []byte{1, 2, 3, 4})
	i, _ = r5WaterImporter(files)
	if _, _, err = i.waterTextureLevels("test.tga", raw); err == nil {
		t.Fatal("坏外挂尺寸被生成掩盖")
	}
	badRead, game := r5WaterImporter(resourceMap{})
	game.files[`test_mip1.tga`] = r5WaterTGA(2, 2, []byte{1, 2, 3, 4})
	game.bad = errors.New("客户端mip读取失败")
	if _, _, err = badRead.waterTextureLevels("test.tga", raw); err == nil {
		t.Fatal("坏读被降格成真正缺失而生成")
	}
	files = resourceMap{`test_mip2.tga`: r5WaterTGA(1, 1, []byte{1, 2, 3, 4})}
	i, _ = r5WaterImporter(files)
	if _, _, err = i.waterTextureLevels("test.tga", raw); err != nil {
		t.Fatal(err)
	}
	if _, found := i.sources[`test_mip2.tga`]; found {
		t.Fatal("缺mip1后又跳取mip2")
	}
}
func TestR5SceneImportWaterGeneratedMipIntegerAlphaAndTGAOriginalSize(t *testing.T) {
	image := &blp.Image{Width: 2, Height: 2, Pix: []byte{100, 0, 0, 255, 0, 200, 0, 0, 0, 0, 30, 255, 0, 0, 0, 0}}
	before := bytes.Clone(image.Pix)
	out, err := waterGeneratedTGAMip(image, 1, 1)
	if err != nil || !bytes.Equal(out.Pix, []byte{50, 0, 15, 127}) || !bytes.Equal(before, image.Pix) {
		t.Fatal("独立整数alpha加权期望不符", out, err)
	}
	zero := &blp.Image{Width: 2, Height: 2, Pix: []byte{4, 8, 12, 0, 8, 12, 16, 0, 12, 16, 20, 0, 16, 20, 24, 0}}
	out, err = waterGeneratedTGAMip(zero, 1, 1)
	if err != nil || !bytes.Equal(out.Pix, []byte{10, 14, 18, 0}) {
		t.Fatal("零alpha原RGB均值改变", out, err)
	}
	npot := &blp.Image{Width: 5, Height: 5, Pix: make([]byte, 100)}
	for n := 0; n < 25; n++ {
		npot.Pix[n*4] = byte(n)
		npot.Pix[n*4+3] = 255
	}
	reduced, err := waterGeneratedTGAMip(npot, 2, 2)
	if err != nil || reduced.Pix[0] != 3 || reduced.Pix[4] != 5 || reduced.Pix[8] != 12 || reduced.Pix[12] != 14 {
		t.Fatal("NPOT原整数行步长被通用缩放替换", reduced, err)
	}
	raw24 := make([]byte, 18+12)
	raw24[2], raw24[16], raw24[17] = 2, 24, 0x28
	binary.LittleEndian.PutUint16(raw24[12:], 2)
	binary.LittleEndian.PutUint16(raw24[14:], 2)
	for n := 18; n < len(raw24); n += 3 {
		copy(raw24[n:n+3], []byte{30, 20, 10})
	}
	copy24 := bytes.Clone(raw24)
	decoder, _ := r5WaterImporter(resourceMap{})
	fixed, _, err := decoder.waterTextureLevels("alpha8.tga", raw24)
	if err != nil || !bytes.Equal(fixed[0].Pixels[:4], []byte{10, 20, 30, 255}) || !bytes.Equal(raw24, copy24) {
		t.Fatal("24bpp alpha8兼容改写原输入或数值错误", err)
	}
	i, _ := r5WaterImporter(resourceMap{})
	levels, _, err := i.waterTextureLevels("wide.tga", r5WaterTGA(1024, 512, []byte{1, 2, 3, 255}))
	if err != nil || levels[0].Width != 1024 || levels[0].Height != 512 || levels[len(levels)-1].Width != 1 {
		t.Fatal("TGA误套BLP512门或丢mip", err)
	}
}
func r5WaterBLP(width, height int) []byte {
	out := make([]byte, 156+1024)
	copy(out, "BLP1")
	binary.LittleEndian.PutUint32(out[4:], 1)
	binary.LittleEndian.PutUint32(out[12:], uint32(width))
	binary.LittleEndian.PutUint32(out[16:], uint32(height))
	binary.LittleEndian.PutUint32(out[24:], 1)
	for level := 0; ; level++ {
		binary.LittleEndian.PutUint32(out[28+level*4:], uint32(len(out)))
		binary.LittleEndian.PutUint32(out[92+level*4:], uint32(width*height))
		out = append(out, bytes.Repeat([]byte{1}, width*height)...)
		if width == 1 && height == 1 {
			break
		}
		width, height = max(1, width/2), max(1, height/2)
	}
	out[156+4+2] = 255
	return out
}
func TestR5SceneImportWaterBLPSelectedOriginalLevelsRemainWhole(t *testing.T) {
	i, _ := r5WaterImporter(resourceMap{})
	raw := r5WaterBLP(1024, 512)
	before := bytes.Clone(raw)
	levels, sources, err := i.waterTextureLevels("original.blp", raw)
	if err != nil || levels[0].Width != 512 || levels[0].Height != 256 || sources[0].Level != 1 || levels[len(levels)-1].Width != 1 {
		t.Fatal("原BLP设备选级或全链不符", sources, err)
	}
	if !reflect.DeepEqual(before, raw) {
		t.Fatal("改写原BLP尺寸或offset表")
	}
	changed := append([]WaterMipSource(nil), sources...)
	changed[0].Level++
	if waterTextureIdentity(levels, changed, 14, render.WaterSlotOrdinary) == waterTextureIdentity(levels, sources, 14, render.WaterSlotOrdinary) {
		t.Fatal("sourceMip未入身份")
	}
	bad := bytes.Clone(raw)
	binary.LittleEndian.PutUint32(bad[28+2*4:], 0)
	if _, _, err = i.waterTextureLevels("broken.blp", bad); err == nil {
		t.Fatal("原mip半声明被忽略")
	}
}

func TestR5SceneImportWaterBudgetRejectsBeforeDecodeAndGeneration(t *testing.T) {
	for _, test := range []struct {
		name, stage string
		raw         []byte
		files       resourceMap
		limit, need uint64
		level       uint32
	}{
		{"base", "base-decode", r5WaterTGA(2, 2, []byte{1, 2, 3, 255})[:18], nil, 15, 16, 0},
		{"external", "external-decode", r5WaterTGA(2, 2, []byte{1, 2, 3, 255}), resourceMap{`test_mip1.tga`: r5WaterTGA(1, 1, []byte{1, 2, 3, 255})[:18]}, 16, 4, 1},
		{"generated", "generated-mip", r5WaterTGA(2, 2, []byte{1, 2, 3, 255}), nil, 16, 4, 1},
	} {
		t.Run(test.name, func(t *testing.T) {
			i, _ := r5WaterImporter(test.files)
			budget := &waterDecodeBudget{remaining: test.limit}
			levels, _, err := i.waterTextureLevelsBudget("test.tga", test.raw, budget)
			var capacity *WaterBudgetError
			if !errors.As(err, &capacity) || capacity.Stage != test.stage || capacity.Required != test.need || capacity.Level != test.level || levels != nil {
				t.Fatal("超额步骤未被前置阻止", test.name, capacity, err)
			}
			// 首级与外挂只有头、没有像素：若先decode，返回的应是像素不足而非预算错误。
			if test.name != "base" && budget.remaining != 0 {
				t.Fatal("没有按前面实际级预留", budget.remaining)
			}
		})
	}
	i, _ := r5WaterImporter(nil)
	// nil源会被真实生成核立即拒绝；先得到预算错误证明没有进入该核。
	if _, err := i.waterGeneratedLevel(nil, "test.tga", 1, 1, 1, &waterDecodeBudget{}); err == nil {
		t.Fatal("零预算仍进入生成")
	} else {
		var capacity *WaterBudgetError
		if !errors.As(err, &capacity) || capacity.Stage != "generated-mip" {
			t.Fatal("生成在预算检查前开始", err)
		}
	}
	// 原1024×512 BLP选源级1，即512×256；缺像素也不能抢在容量预检前decode。
	raw := make([]byte, 156)
	copy(raw, "BLP1")
	binary.LittleEndian.PutUint32(raw[12:], 1024)
	binary.LittleEndian.PutUint32(raw[16:], 512)
	binary.LittleEndian.PutUint32(raw[24:], 1)
	binary.LittleEndian.PutUint32(raw[28+4:], 156)
	binary.LittleEndian.PutUint32(raw[92+4:], 1)
	_, _, err := i.waterTextureLevelsBudget("selected.blp", raw, &waterDecodeBudget{remaining: 1})
	var capacity *WaterBudgetError
	if !errors.As(err, &capacity) || capacity.Stage != "blp-decode" || capacity.Level != 1 || capacity.Required != 512*256*4 {
		t.Fatal("BLP没有按真实选中级预检", capacity, err)
	}
	if _, err = waterRGBABytes(^uint64(0), 2); err == nil {
		t.Fatal("RGBA字节乘法溢出未拒绝")
	}
	// 原NULL常量也先预留，不能用fallback越过整组余额。
	i, _ = r5WaterImporter(nil)
	if _, _, err = i.waterTextureBudget("missing", 0, &waterDecodeBudget{remaining: 255}); !errors.As(err, &capacity) || capacity.Stage != "null-allocation" || len(i.textures) != 0 {
		t.Fatal("NULL常量先分配或登记再拒绝", err)
	}
}

func TestR5SceneImportWaterBudgetRejectsNextSlotAtomically(t *testing.T) {
	files := r5WaterFiles()
	row := r5WaterRow()
	row["numtex"] = "2"
	files[`terrainart\water.slk`] = r5WaterSLK(map[string]map[string]string{"YSha": row}, "")
	delete(files, `water\frame01.blp`)
	files[`water\frame00.tga`] = r5WaterTGA(16, 16, []byte{1, 2, 3, 255})
	files[`water\frame01.tga`] = r5WaterTGA(16, 16, []byte{4, 5, 6, 255})[:18]
	before := bytes.Clone(files[`terrainart\water.slk`])
	i, _ := r5WaterImporter(files)
	p := r5WaterPrepared()
	err := i.prepareWaterBudget(p, nil, 2000)
	var capacity *WaterBudgetError
	var cold *WaterColdError
	if !errors.As(err, &capacity) || !errors.As(err, &cold) || capacity.Stage != "base-decode" || capacity.Required != 1024 || capacity.Remaining != 124 {
		t.Fatal("已有槽未消耗同一声明目录/像素余额", capacity, err)
	}
	if cold.Frame == nil || cold.Frame.Index != 1 || cold.Frame.Selected != "Water/Frame01.tga" || p.Water != nil || p.Scene.Water != nil || len(i.textures) != 1 || !bytes.Equal(before, files[`terrainart\water.slk`]) {
		t.Fatal("超额下一槽被登记/截帧，或部分Prepared被发布", cold, p.Water, len(i.textures))
	}
}
