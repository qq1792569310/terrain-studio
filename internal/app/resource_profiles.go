package app

import (
	"context"
	"errors"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/sceneimport"
)

type resourceProfilesWork struct {
	item                work
	doc                 *editdoc.Document
	previous, candidate *sceneimport.Prepared
}

// 未激活导入保留寻路正文供Redo；当前可放置资格由Manifest与Profiles共同决定。
func additionalPathingProfiles(previous, candidate *sceneimport.Prepared) []editdoc.PlacementPathingRule {
	type key struct {
		id        [4]byte
		variation int32
	}
	known := make(map[key]bool, len(previous.PathingRules.Placements))
	for _, rule := range previous.PathingRules.Placements {
		known[key{rule.TypeID, rule.Variation}] = true
	}
	var additions []editdoc.PlacementPathingRule
	for _, rule := range candidate.PathingRules.Placements {
		if !known[key{rule.TypeID, rule.Variation}] {
			additions = append(additions, rule)
		}
	}
	return additions
}

func (c *Controller) acceptResourceProfiles(e event) error {
	w := e.resourceProfiles
	if w == nil || w.candidate == nil || e.delta == nil {
		return errors.New("资源作者变更缺少已验证候选")
	}
	d := e.delta
	c.mu.RLock()
	previous, doc := c.prepared, c.doc
	valid := doc == w.doc && previous == w.previous && c.generation == e.generation && c.mirrorRevision == d.BaseRevision
	c.mu.RUnlock()
	if !valid {
		return editdoc.ErrRevisionConflict
	}
	state := doc.State()
	if state.DocID != d.DocID || state.Revision != d.Revision || state.ActiveStrokeID != "" {
		return editdoc.ErrRevisionConflict
	}
	return c.acceptProfileResources(w.item.ctx, doc, previous, w.candidate, e.generation, d.BaseRevision, d.Revision, additionalPathingProfiles(previous, w.candidate))
}

// profile.prepare与资源作者事务共用GPU/FX/播放/清单接纳；GPU报价仍在当前渲染基底。
func (c *Controller) acceptProfileResources(ctx context.Context, doc *editdoc.Document, previous, prepared *sceneimport.Prepared, generation, baseRevision, authorRevision uint64, additions []editdoc.PlacementPathingRule) error {
	c.mu.RLock()
	r, fx, clock, policy := c.renderer, c.fx, c.playback, c.authorPolicy
	c.mu.RUnlock()
	if r == nil || fx == nil || clock == nil || policy == nil || c.runtime == nil {
		return errors.New("对象准备所需资源owner未安装")
	}
	candidate := rebaseProfileCandidate(prepared, previous, baseRevision)
	commit, abort, err := r.PrepareObjectResources(candidate.Scene)
	if err != nil {
		return err
	}
	published := false
	defer func() {
		if !published {
			abort()
		}
	}()
	return c.runtime.run(ctx, func() error {
		if c.runtime.documents[fx.docID] != fx || fx.docID != candidate.Scene.DocID || fx.revision != baseRevision {
			return editdoc.ErrRevisionConflict
		}
		assets, err := preparePlaybackAssets(clock.assets, candidate)
		if err != nil {
			return err
		}
		nextFX := *fx
		nextFX.assets, nextFX.textures = preparedEffectCatalog(candidate)
		c.mu.Lock()
		defer c.mu.Unlock()
		if c.closed || c.generation != generation || c.doc != doc || c.prepared != previous || c.renderer != r || c.fx != fx || c.playback != clock || c.mirrorRevision != baseRevision || c.renderBlocked {
			return editdoc.ErrRevisionConflict
		}
		return doc.AppendPathingProfiles(candidate.Scene.DocID, authorRevision, additions, func() error {
			if err := policy.ReplaceProfiles(previous.Manifest, candidate.Manifest); err != nil {
				return err
			}
			commit()
			published = true
			fx.assets, fx.textures, clock.assets = nextFX.assets, nextFX.textures, assets
			c.prepared = candidate
			if c.resourceRecovery == prepared {
				c.resourceRecovery = nil
			}
			c.recovery, c.modelRecovery, c.cliffRecovery = nil, nil, nil
			return nil
		})
	})
}

func preparePlaybackAssets(current map[playbackAsset]playbackDefinition, candidate *sceneimport.Prepared) (map[playbackAsset]playbackDefinition, error) {
	assets := make(map[playbackAsset]playbackDefinition, len(candidate.Scene.Models))
	for key, value := range current {
		assets[key] = value
	}
	for _, model := range candidate.Scene.Models {
		key := playbackAsset{model.Key, model.SourceKey}
		if _, ok := assets[key]; !ok {
			value, _, err := modelPlaybackDefinition(model)
			if err != nil {
				return nil, err
			}
			assets[key] = value
		}
	}
	return assets, nil
}

// 资源作者已提交但GPU接纳失败时，先在旧owner暖追加同一冻结候选，再由旧owner真实导出三CP。
// 不更改作者、旧scene版本或实例；新目录仍经过原CatalogHash和完整尾部恢复强门。
func (c *Controller) preparePendingResourceRecovery(e event, previous *sceneimport.Prepared, r *render.Renderer, revision uint64) error {
	c.mu.RLock()
	pending := c.resourceRecovery
	valid := !c.closed && c.recoveryCaptureValidLocked(e) && c.prepared == previous && c.renderer == r && c.mirrorRevision == revision
	c.mu.RUnlock()
	if pending == nil {
		return nil
	}
	if !valid || r == nil {
		return editdoc.ErrRevisionConflict
	}
	candidate := rebaseProfileCandidate(pending, previous, revision)
	commit, abort, err := r.PrepareObjectResources(candidate.Scene)
	if err != nil {
		return err
	}
	defer abort()
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed || !c.recoveryCaptureValidLocked(e) || c.resourceRecovery != pending || c.prepared != previous || c.renderer != r || c.mirrorRevision != revision {
		return editdoc.ErrRevisionConflict
	}
	commit()
	c.recovery, c.modelRecovery, c.cliffRecovery = nil, nil, nil
	return nil
}
