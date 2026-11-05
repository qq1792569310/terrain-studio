package sceneimport

import (
	"bytes"
	"testing"
	"unsafe"

	"terrainstudiokaijuv3/internal/render"
)

// 地图崖/地表纹理借Doc缓存正文：重复读取与保留的JPEG源共用同一backing；普通读口仍给独立副本。
func TestMemOwnerCliffTextureReadSharesDocumentBody(t *testing.T) {
	raw := fixtureR86pModelJPEG(t)
	document := r86uTextureDocument(t, resourceMap{"ground.blp": raw})
	b, _, _ := r6CliffBuilder(t, nil)
	b.importer.doc = document
	first, _, err := b.importer.cliffTextureBudgetRead("ground.blp", nil)
	if err != nil {
		t.Fatal(err)
	}
	second, _, err := b.importer.cliffTextureBudgetRead("ground.blp", nil)
	if err != nil {
		t.Fatal(err)
	}
	view, err := document.ReadOriginalTextureView("ground.blp")
	if err != nil {
		t.Fatal(err)
	}
	plain, err := b.importer.cliffRead("ground.blp")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(first, raw) || unsafe.SliceData(first) != unsafe.SliceData(second) || unsafe.SliceData(first) != unsafe.SliceData(view) {
		t.Fatal("纹理读取未共用Doc缓存正文")
	}
	if !bytes.Equal(plain, raw) || unsafe.SliceData(plain) == unsafe.SliceData(view) {
		t.Fatal("普通崖读口不再给独立副本")
	}
	loaded, err := b.texture("ground", 0, true)
	if err != nil {
		t.Fatal(err)
	}
	asset := b.importer.textures[loaded.texture]
	// 保留源字节数与直接接收同一缓存正文的描述符一致（render不导出正文指针，按cap口径核）。
	identity, owned := asset.ModelBLP1Allocation()
	_, shared := render.TakeGroundJPEGTexture(render.TextureAsset{Levels: asset.Levels}, view, 0, asset.ModelBLP1DecodeWorkspace()).ModelBLP1Allocation()
	if identity == nil || asset.Levels[0].Pixels != nil || owned != shared {
		t.Fatal("真实Doc未进入经济编码分支或保留源不是缓存正文口径", owned, shared)
	}
	if source := b.importer.source("ground.blp"); source.Source != "map" || source.Bytes != len(raw) {
		t.Fatal("共用正文改变来源记录", source)
	}
}

// 同名同源同正文重读沿用已登记字符串；正文或来源改变仍按新读取替换。
func TestMemOwnerRecordReusesUnchangedSource(t *testing.T) {
	i := &importer{}
	body := []byte("terrain-studio-mem-owner")
	i.record(`Textures\Ground.BLP`, "map", body)
	first := i.source(`textures\ground.blp`)
	i.record(`Textures/Ground.blp`, "map", bytes.Clone(body))
	second := i.source(`textures\ground.blp`)
	if first != second || unsafe.StringData(first.SHA256) != unsafe.StringData(second.SHA256) || unsafe.StringData(first.Path) != unsafe.StringData(second.Path) {
		t.Fatal("同正文重读仍新建来源字符串")
	}
	changed := append(bytes.Clone(body), '!')
	i.record(`Textures\Ground.blp`, "map", changed)
	third := i.source(`textures\ground.blp`)
	if third.SHA256 == first.SHA256 || third.Bytes != len(changed) || third.Path != first.Path {
		t.Fatal("正文改变未替换来源", third)
	}
	i.record(`Textures\Ground.blp`, `War3.mpq`, changed)
	if fourth := i.source(`textures\ground.blp`); fourth.Source != `War3.mpq` || fourth.SHA256 != third.SHA256 {
		t.Fatal("来源改变未替换", fourth)
	}
}
