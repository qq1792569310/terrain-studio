package sceneimport

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"testing"
	"unsafe"

	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/editdoc"
)

// fixture独立写BLP1头/调色板/原mip，不由产品解码器构造期望。
func fixtureMips() []byte {
	data := make([]byte, 156+1024+16+4+1)
	copy(data, "BLP1")
	put := func(off int, v uint32) { binary.LittleEndian.PutUint32(data[off:], v) }
	put(4, 1)
	put(12, 4)
	put(16, 4)
	put(24, 1)
	data[156+4+2] = 255
	data[156+8+1] = 255
	data[156+12] = 255
	for n, count := range []int{16, 4, 1} {
		offset := 156 + 1024
		if n > 0 {
			offset += 16
		}
		if n > 1 {
			offset += 4
		}
		put(28+n*4, uint32(offset))
		put(92+n*4, uint32(count))
		for k := 0; k < count; k++ {
			data[offset+k] = byte(n + 1)
		}
	}
	return data
}

func TestR86nTextureBLPFirstLevelNative(t *testing.T) {
	want := []struct {
		size   uint32
		pixels []byte
	}{
		{4, bytes.Repeat([]byte{255, 0, 0, 255}, 16)},
		{2, bytes.Repeat([]byte{0, 255, 0, 255}, 4)},
		{1, []byte{0, 0, 255, 255}},
	}
	for _, tc := range []struct {
		name   string
		staged bool
	}{
		{"普通小写.blp", false},
		{"普通大写.BLP", false},
		{"信用小写.blp", true},
		{"信用大写.BLP", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var levels []rendering.TextureMipRGBA
			var err error
			if tc.staged {
				bank, e := modelCredit(nil)
				if e != nil {
					t.Fatal(e)
				}
				levels, err = textureLevels(tc.name, fixtureMips(), &modelPreparationStage{bank: bank})
			} else {
				levels, err = textureLevels(tc.name, fixtureMips())
			}
			if err != nil || len(levels) != len(want) {
				t.Fatalf("原mip级数不符：%d，%v", len(levels), err)
			}
			for n, expected := range want {
				got := levels[n]
				if got.Width != expected.size || got.Height != expected.size || !bytes.Equal(got.Pixels, expected.pixels) {
					t.Fatalf("第%d级尺寸或像素不符：%dx%d %v", n, got.Width, got.Height, got.Pixels)
				}
			}
		})
	}
}

func TestR86nTextureBLPFirstLevelCredit(t *testing.T) {
	data := fixtureMips()
	binary.LittleEndian.PutUint32(data[12:], 1)
	binary.LittleEndian.PutUint32(data[16:], 1)
	quote, err := modelTextureHeaderQuote("测试.blp", data, 0)
	if err != nil || quote.Retained != 4 || quote.Workspace != 0 {
		t.Fatalf("单像素调色板报价不符：%+v，%v", quote, err)
	}
	// 级目录和单像素正文分别预留，解码入口另固定预留256字节。
	directory := 16*uint64(unsafe.Sizeof(rendering.TextureMipRGBA{})) + 256
	peak := directory + 4 + 256
	bank, err := modelCredit(nil)
	if err != nil {
		t.Fatal(err)
	}
	bank.limit = peak
	stage := &modelPreparationStage{bank: bank}
	levels, err := textureLevels("测试.blp", data, stage)
	if err != nil || len(levels) != 1 || levels[0].Width != 1 || levels[0].Height != 1 || !bytes.Equal(levels[0].Pixels, []byte{255, 0, 0, 255}) {
		t.Fatalf("单次峰值应足够取得原像素：%v，%v", levels, err)
	}
	if stage.held != directory+4 || bank.cost.WorkspaceBytes != directory+4 {
		t.Fatalf("成功后信用未保实际正文：%d，%+v", stage.held, bank.cost)
	}

	// 偏移指向空调色板，可报价但实际读取索引时应报正文错误。
	bad := append([]byte(nil), data...)
	binary.LittleEndian.PutUint32(bad[28:], 156)
	binary.LittleEndian.PutUint32(bad[92:], 1)
	for _, tc := range []struct {
		name       string
		limit      uint64
		wantBudget bool
	}{
		{"差一先拒", peak - 1, true},
		{"足额后正文坏值", peak, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			bank, e := modelCredit(nil)
			if e != nil {
				t.Fatal(e)
			}
			bank.limit = tc.limit
			stage := &modelPreparationStage{bank: bank}
			got, e := textureLevels("测试.blp", bad, stage)
			var budget *ModelPreparationBudgetError
			var content textureContentError
			if got != nil || e == nil || errors.As(e, &budget) != tc.wantBudget || errors.As(e, &content) == tc.wantBudget {
				t.Fatalf("预算与正文错误分类不符：%v，%v", got, e)
			}
			if tc.wantBudget && (budget.Required != peak || budget.Limit != peak-1) {
				t.Fatalf("预算拒绝的实际峰值不符：%+v", budget)
			}
			if stage.held != directory || bank.cost.WorkspaceBytes != directory {
				t.Fatalf("失败后的信用不符：%d，%+v", stage.held, bank.cost)
			}
		})
	}
}

func TestSceneImportKeepsOriginalMipsAndIdentity(t *testing.T) {
	data := fixtureMips()
	levels, err := textureLevels("original.BLP", data)
	if err != nil {
		t.Fatal(err)
	}
	if len(levels) != 3 {
		t.Fatalf("丢原mip：%d", len(levels))
	}
	for n, size := range []uint32{4, 2, 1} {
		if levels[n].Width != size || levels[n].Height != size || len(levels[n].Pixels) != int(size*size*4) {
			t.Fatal("原mip尺寸不符")
		}
	}
	if got := levels[0].Pixels[:4]; got[0] != 255 || got[1] != 0 || got[2] != 0 || got[3] != 255 {
		t.Fatalf("首层颜色不符：%v", got)
	}
	if got := levels[1].Pixels[:4]; got[0] != 0 || got[1] != 255 || got[2] != 0 {
		t.Fatalf("次层颜色不符：%v", got)
	}
	key := textureIdentity(levels, 0)
	changed := append([]rendering.TextureMipRGBA(nil), levels...)
	changed[2].Pixels = append([]byte(nil), changed[2].Pixels...)
	changed[2].Pixels[0] ^= 1
	if textureIdentity(changed, 0) == key || textureIdentity(levels, 1) == key {
		t.Fatal("Key未覆盖尾mip或sampler")
	}
	broken := fixtureMips()
	binary.LittleEndian.PutUint32(broken[28+4:], 0)
	binary.LittleEndian.PutUint32(broken[92+4:], 0)
	if _, err = textureLevels("hole.blp", broken); err == nil {
		t.Fatal("有空洞的原mip被静默降级")
	}
	broken = fixtureMips()
	binary.LittleEndian.PutUint32(broken[92+8:], 4)
	if _, err = textureLevels("bad.blp", broken); err == nil {
		t.Fatal("坏尾mip被静默忽略")
	}
}

func fixtureRepeatedOnePixelMips(alias bool) []byte {
	data := fixtureMips()
	terminal := binary.LittleEndian.Uint32(data[28+2*4:])
	for level := 3; level <= 4; level++ {
		offset := terminal
		if !alias {
			offset = uint32(len(data))
			data = append(data, data[terminal])
		}
		binary.LittleEndian.PutUint32(data[28+level*4:], offset)
		binary.LittleEndian.PutUint32(data[92+level*4:], 1)
	}
	return data
}

// JPEG夹具独立编码完整各级正文，末两项复用1×1内容，复现地图覆盖的表形状。
func fixtureJPEGRepeatedOnePixelMips(t *testing.T) []byte {
	t.Helper()
	data := make([]byte, 160)
	copy(data, "BLP1")
	binary.LittleEndian.PutUint32(data[12:], 4)
	binary.LittleEndian.PutUint32(data[16:], 4)
	binary.LittleEndian.PutUint32(data[24:], 1)
	var terminal []byte
	for level := 0; level < 5; level++ {
		body := terminal
		if level < 3 {
			size := 4 >> level
			picture := image.NewRGBA(image.Rect(0, 0, size, size))
			for y := 0; y < size; y++ {
				for x := 0; x < size; x++ {
					picture.SetRGBA(x, y, color.RGBA{R: byte(45 + level*60), G: byte(110 - level*30), B: 80, A: 255})
				}
			}
			var encoded bytes.Buffer
			if err := jpeg.Encode(&encoded, picture, &jpeg.Options{Quality: 85}); err != nil {
				t.Fatal(err)
			}
			body = encoded.Bytes()
			if level == 2 {
				terminal = append([]byte(nil), body...)
			}
		}
		binary.LittleEndian.PutUint32(data[28+level*4:], uint32(len(data)))
		binary.LittleEndian.PutUint32(data[92+level*4:], uint32(len(body)))
		data = append(data, body...)
	}
	return data
}

func TestSceneImportAcceptsValidatedOnePixelMipTail(t *testing.T) {
	for _, tc := range []struct {
		name string
		data []byte
	}{{"调色板独立尾", fixtureRepeatedOnePixelMips(false)}, {"调色板同正文别名", fixtureRepeatedOnePixelMips(true)}, {"JPEG独立尾", fixtureJPEGRepeatedOnePixelMips(t)}} {
		t.Run(tc.name, func(t *testing.T) {
			levels, err := textureLevels("map-override.blp", tc.data)
			if err != nil {
				t.Fatal(err)
			}
			if len(levels) != 3 {
				t.Fatalf("GPU应仅保4/2/1三级，实际%d", len(levels))
			}
			for n, size := range []uint32{4, 2, 1} {
				if levels[n].Width != size || levels[n].Height != size {
					t.Fatalf("原有效级%d丢失或替换", n)
				}
			}
			withoutTail := append([]byte(nil), tc.data...)
			for level := 3; level < 16; level++ {
				binary.LittleEndian.PutUint32(withoutTail[28+level*4:], 0)
				binary.LittleEndian.PutUint32(withoutTail[92+level*4:], 0)
			}
			original, err := textureLevels("normal.blp", withoutTail)
			if err != nil {
				t.Fatal(err)
			}
			if textureIdentity(levels, 0) != textureIdentity(original, 0) {
				t.Fatal("冗余1×1尾改变了实际可采样正文")
			}
		})
	}
}

// R81起：原7BEA60逻辑级数止于1×1，其后表项原生不读；这些尾项不再拒整张贴图，也不进入可采样级。
func TestSceneImportIgnoresMalformedTableAfterNativeOnePixelLevel(t *testing.T) {
	for _, kind := range []string{"半声明", "越界", "空洞", "坏JPEG"} {
		t.Run(kind, func(t *testing.T) {
			data := fixtureRepeatedOnePixelMips(false)
			switch kind {
			case "半声明":
				binary.LittleEndian.PutUint32(data[92+3*4:], 0)
			case "越界":
				binary.LittleEndian.PutUint32(data[28+3*4:], uint32(len(data)))
			case "空洞":
				binary.LittleEndian.PutUint32(data[28+3*4:], 0)
				binary.LittleEndian.PutUint32(data[92+3*4:], 0)
			case "坏JPEG":
				data = fixtureJPEGRepeatedOnePixelMips(t)
				offset := binary.LittleEndian.Uint32(data[28+3*4:])
				data[offset] = 0
			}
			levels, err := textureLevels("broken-tail.blp", data)
			if err != nil || len(levels) != 3 {
				t.Fatal("1×1后原生不读的表项改变了结果", err)
			}
		})
	}
}

type fakeMap struct {
	data []byte
	err  error
}

func (f fakeMap) ReadOriginalMember(string) ([]byte, error) { return f.data, f.err }

type fakeGame struct {
	reads int
	has   bool
	err   error
}

func (f *fakeGame) Has(string) bool             { return f.has }
func (f *fakeGame) Read(string) ([]byte, error) { f.reads++; return []byte("client"), f.err }
func TestSceneImportMapFailureCannotBecomeClientFallback(t *testing.T) {
	bad := errors.New("地图覆盖损坏")
	game := &fakeGame{has: true}
	i := importer{ctx: context.Background(), doc: fakeMap{err: bad}, game: game}
	if _, err := i.read("same.blp"); !errors.Is(err, bad) || game.reads != 0 {
		t.Fatal("坏覆盖被客户端掩盖")
	}
	i.doc = fakeMap{err: editdoc.ErrMemberNotFound}
	if data, err := i.read("same.blp"); err != nil || string(data) != "client" || game.reads != 1 {
		t.Fatal("确定缺失没有进入实际客户端读")
	}
	game.err = bad
	if _, err := i.read("same.blp"); !errors.Is(err, bad) {
		t.Fatal("客户端坏读未保留")
	}
}

func TestSceneImportCaseInsensitiveModelExtensionAndAxes(t *testing.T) {
	if modelBasename("Some/FOO.MDX") != "Some/FOO" || modelBasename("Some/FOO.mDl") != "Some/FOO" {
		t.Fatal("已识别扩展名未正确去除")
	}
	p := editdoc.Placement{Position: [3]float32{3, 5, 7}, Scale: [3]float32{2, 3, 4}}
	o := ObjectFor(p, Profile{DefinitionScale: 1})
	if o.World[12] != 3 || o.World[13] != 7 || o.World[14] != 5 || o.World[0] != 2 || o.World[5] != 4 || o.World[10] != 3 {
		t.Fatal("作者World的P*W*P轴转换错误")
	}
}
