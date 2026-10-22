package sceneimport

import (
	"context"
	"encoding/binary"
	"errors"
	"testing"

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
