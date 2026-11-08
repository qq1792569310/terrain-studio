package render

import (
	"bytes"
	"reflect"
	"testing"
)

func TestModelTextureDecodeBatch(t *testing.T) {
	single, raw := r86pJPEGFixture(t, 19)
	chain := single
	chain.Key, chain.NativeSamplerFlags = AssetKey{4}, 3
	before := bytes.Clone(raw)
	input := testScene(5)
	input.Models[0].Textures[0].NativeSamplerFlags = single.NativeSamplerFlags
	input.Textures[1] = TakeModelBLP1Texture(single, raw, 4096)
	input.Textures = append(input.Textures, TakeModelBLP1Texture(chain, raw, 4096))
	r, owner := r86oOpen(t, TakeSceneModelTextures(input))

	keys := [2]AssetKey{chain.Key, single.Key}
	var batch modelTextureBatch
	batch.add(r.scene, [2]AssetKey{chain.Key, chain.Key})
	batch.add(r.scene, keys)
	batch.add(r.scene, keys)
	if len(batch.jobs) != 2 || batch.jobs[0].source.Key != chain.Key || batch.jobs[1].source.Key != single.Key {
		t.Fatal("未按首次需求顺序去重")
	}
	if err := batch.decode(r.scene); err != nil {
		t.Fatal(err)
	}
	for i, want := range []TextureAsset{single, chain} {
		key := want.Key
		got := r.scene.sourceTextures[key]
		mips := []int{1, 3}[i]
		if got.modelBLP1 != nil || !reflect.DeepEqual(got.Levels, want.Levels[:mips]) || len(owner.calls[r86oName(key)]) != 0 {
			t.Fatal("批解码未仅在私有目录发布实际所需的级", key)
		}
		ref, err := r.sceneTexture(key)
		calls := owner.calls[r86oName(key)]
		if err != nil || !ref.Valid() || len(calls) != 1 {
			t.Fatal("原登记入口未消费批解码结果", key, err)
		}
		r86pCheckTextureCall(t, calls[0], want)
		source := input.Textures[i+1]
		if source.modelBLP1 == nil || len(source.Levels) != len(want.Levels) {
			t.Fatal("首用改变了输入编码资产", key)
		}
		for j, level := range source.Levels {
			if level.Width != want.Levels[j].Width || level.Height != want.Levels[j].Height || level.Pixels != nil {
				t.Fatal("首用改写了共享 mip 描述符", key, j)
			}
		}
	}
	batch.restorePending(r.scene)
	var warm modelTextureBatch
	warm.add(r.scene, keys)
	if len(warm.jobs) != 0 || !bytes.Equal(raw, before) {
		t.Fatal("热路径重复解码或改写了共享编码正文")
	}
}
