package sceneimport

import (
	"context"
	"crypto/sha256"
	"errors"
	"maps"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/blp"
)

// rebuildMemo 记录只由正文字节决定的纯计算结果，按内容SHA-256寻址。
// 来源仍每次真实读取并计算身份；同字节必得同结果，所以只省重复计算，不放宽来源或预算门。
// 冷Open新建空表；同会话recover与整图重排从上一Prepared复制继承，各Prepared互不共享写入。
type rebuildMemo struct {
	jpeg   map[rebuildJPEGKey][2]int
	ground map[rebuildGroundKey]rebuildGround
	// 仅冷Open的prepare期间非nil；clone不继承。
	prefetch *groundPrefetch
}

// 地表BLP1 JPEG：同正文+同地表profile的登记Key与原像素身份均由正文决定。
type rebuildGroundKey struct {
	sha     [32]byte
	profile render.GroundProfile
}

type rebuildGround struct {
	key, base render.AssetKey
}

// groundHit 是一次地表纹理请求的记录查询结果；hit为nil时照常完整解码。
type groundHit struct {
	memo *rebuildMemo
	key  rebuildGroundKey
	hit  *rebuildGround
}

type rebuildJPEGKey struct {
	sha   [32]byte
	level int
}

// stopPrefetch 取消并等完后台预解码，之后记录不再引用它。
func (m *rebuildMemo) stopPrefetch() {
	m.prefetch.stop()
	m.prefetch = nil
}

func (m *rebuildMemo) clone() *rebuildMemo {
	if m == nil {
		return &rebuildMemo{jpeg: map[rebuildJPEGKey][2]int{}, ground: map[rebuildGroundKey]rebuildGround{}}
	}
	return &rebuildMemo{jpeg: maps.Clone(m.jpeg), ground: maps.Clone(m.ground)}
}

// lookupGround 只对.blp的BLP1 JPEG地表查询；其它地表不经记录。
// 冷Open时记录未命中再等同名预解码；正文与profile相符的预解码结果同样是完整解码成功的结果，并入记录。
func (m *rebuildMemo) lookupGround(name string, raw []byte, profile render.GroundProfile) *groundHit {
	if m == nil || !groundJPEGSource(name, raw) {
		return nil
	}
	g := &groundHit{memo: m, key: rebuildGroundKey{sha256.Sum256(raw), profile}}
	v, ok := m.ground[g.key]
	if !ok {
		if v, ok = m.prefetch.wait(name, g.key); ok {
			m.ground[g.key] = v
		}
	}
	if ok {
		g.hit = &v
	}
	return g
}

// record 只在完整解码并按JPEG地表登记成功后调用。
func (g *groundHit) record(key render.AssetKey, asset render.TextureAsset) {
	if base, ok := asset.GroundJPEGBase(); g != nil && ok {
		g.memo.ground[g.key] = rebuildGround{key: key, base: base}
	}
}

// validateJPEGMip 与blp.ValidateNativeJPEGMip同结果；只缓存成功，失败照原路径每次重验。
// sum在同一纹理的各级之间复用，首个未命中才算一次正文SHA。
func (m *rebuildMemo) validateJPEGMip(data []byte, level int, sum *[32]byte, summed *bool) (int, int, error) {
	if m == nil {
		return blp.ValidateNativeJPEGMip(data, level)
	}
	if !*summed {
		*sum, *summed = sha256.Sum256(data), true
	}
	key := rebuildJPEGKey{*sum, level}
	if v, ok := m.jpeg[key]; ok {
		return v[0], v[1], nil
	}
	w, h, err := blp.ValidateNativeJPEGMip(data, level)
	if err == nil {
		m.jpeg[key] = [2]int{w, h}
	}
	return w, h, err
}

// PrepareRebuildWithProfile 是整图重排的冷准备：语义与PrepareWithProfile相同（新Doc、从零建拓扑、
// 重新读取并核对全部来源），只继承reuse已证实的纯计算结果。reuse为nil时等同PrepareWithProfile。
func PrepareRebuildWithProfile(ctx context.Context, doc *editdoc.Document, gameDir string, profile EditorProfile, reuse *Prepared, progress func(string), credit ...ModelPreparationCredit) (*Prepared, error) {
	if !profile.valid() {
		return nil, errors.New("冷准备缺少登记的编辑器profile")
	}
	bank, err := modelCredit(credit)
	if err != nil {
		return nil, err
	}
	if reuse != nil {
		bank.memo = reuse.memo.clone()
	}
	prepared, err := prepare(ctx, doc, gameDir, progress, nil, nil, bank, profile)
	if err != nil {
		return prepared, err
	}
	prepared.Scene = render.TakeSceneModelTextures(prepared.Scene)
	return prepared, nil
}
