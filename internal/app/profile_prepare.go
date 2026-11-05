package app

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"time"
	"unsafe"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/sceneimport"
)

type profilePrepareMemo struct {
	fingerprint [32]byte
	job         string
}

type profilePrepareWork struct {
	item               work
	fingerprint        [32]byte
	doc                *editdoc.Document
	previous, snapshot *sceneimport.Prepared
	candidate          *sceneimport.Prepared
	credit             *modelColdCredit
	kept, published    bool
}

func cloneProfilePrepareCommand(cmd *Command) error {
	if cmd.Action != "profile.prepare" {
		if cmd.ProfilePrepare != nil {
			return errors.New("只有profile.prepare接受对象准备正文")
		}
		return nil
	}
	v := cmd.ProfilePrepare
	if v == nil || v.TypeID == ([4]byte{}) || v.Variation < 0 || cmd.ExpectedRevision == 0 || cmd.Special != nil || cmd.Playback != nil || cmd.Weather != nil || cmd.TerrainView != nil || cmd.BrushBegin != nil || cmd.BrushStamp != nil || cmd.BrushEnd != nil || len(cmd.Edit.Add)+len(cmd.Edit.Remove)+len(cmd.Edit.Update)+len(cmd.Edit.Height) != 0 || cmd.Path != "" || cmd.GameDir != "" {
		return errors.New("profile.prepare需要唯一typed正文、类型和非负变体")
	}
	x := *v
	x.Owner = cloneStaticValue(v.Owner)
	cmd.ProfilePrepare = &x
	return nil
}

func profilePrepareFingerprint(cmd Command) ([32]byte, error) {
	data, err := json.Marshal(struct {
		DocID    string
		Revision uint64
		Control  *ProfilePrepareControl
	}{cmd.DocID, cmd.ExpectedRevision, cmd.ProfilePrepare})
	if err != nil {
		return [32]byte{}, err
	}
	return sha256.Sum256(data), nil
}

// 事件保留独立信用；worker取消等待也不能提前释放owner尚未接纳的候选。
func (w *profilePrepareWork) close() {
	if w == nil {
		return
	}
	if w.kept && !w.published {
		w.credit.release()
		w.kept = false
	}
	w.credit.release()
}

func (c *Controller) queueProfilePrepare(item work) {
	fingerprint, err := profilePrepareFingerprint(item.command)
	if err != nil {
		c.fail(item.job, err)
		return
	}
	c.mu.RLock()
	doc, previous := c.doc, c.prepared
	_, replay := c.profilePrepareMemos[item.command.ID]
	var snapshot *sceneimport.Prepared
	if previous != nil {
		x := *previous
		snapshot = &x
	}
	c.mu.RUnlock()
	w := &profilePrepareWork{item: item, fingerprint: fingerprint, doc: doc, previous: previous, snapshot: snapshot}
	if !replay {
		if doc == nil || snapshot == nil {
			c.fail(item.job, errors.New("对象准备所需文档未安装"))
			return
		}
		state := doc.State()
		if state.DocID != item.command.DocID || state.Revision != item.command.ExpectedRevision {
			c.fail(item.job, editdoc.ErrRevisionConflict)
			return
		}
		if state.ActiveStrokeID != "" {
			c.fail(item.job, editdoc.ErrStrokeActive)
			return
		}
		if err = c.renderWriteAllowed(state.DocID, item.generation); err != nil {
			c.fail(item.job, err)
			return
		}
		w.credit, err = c.runtime.newModelColdCredit(item.ctx)
		if err != nil {
			c.fail(item.job, err)
			return
		}
		defer w.credit.release()
		control := item.command.ProfilePrepare
		w.candidate, err = sceneimport.PrepareProfileOwner(item.ctx, doc, snapshot, control.TypeID, control.Variation, control.Owner, modelCreditArgs(w.credit)...)
		if err != nil {
			c.fail(item.job, err)
			return
		}
	}
	if err = w.credit.retain(); err != nil {
		c.fail(item.job, err)
		return
	}
	reply := make(chan error, 1)
	select {
	case c.events <- event{job: item.job, generation: item.generation, profilePrepare: w, reply: reply}:
	case <-item.ctx.Done():
		w.close()
		c.fail(item.job, item.ctx.Err())
		return
	}
	select {
	case <-reply:
	case <-item.ctx.Done():
		c.fail(item.job, item.ctx.Err())
	}
}

// 候选只替换资源目录；解析期间已接纳的地形、天气和镜像正文仍取当前owner。
func rebaseProfileCandidate(candidate, previous *sceneimport.Prepared, revision uint64) *sceneimport.Prepared {
	next := *candidate
	next.Scene = previous.Scene
	next.Scene.Revision = revision
	next.Scene.Models, next.Scene.Textures, next.Scene.ShadowMasks = candidate.Scene.Models, candidate.Scene.Textures, candidate.Scene.ShadowMasks
	next.Terrain, next.GroundBytes, next.Rules = previous.Terrain, previous.GroundBytes, previous.Rules
	next.PathingRules = previous.PathingRules
	next.PathingRules.Revision = revision
	next.PathingRules.Placements = candidate.PathingRules.Placements
	next.Cliffs, next.Blight, next.Special, next.SpecialUniverse = previous.Cliffs, previous.Blight, previous.Special, previous.SpecialUniverse
	next.Water, next.Shore, next.Weather = previous.Water, previous.Shore, previous.Weather
	next.Placements, next.UnitItems, next.UnitItemObjects = previous.Placements, previous.UnitItems, previous.UnitItemObjects
	if candidate.UnitItems != nil && previous.UnitItems != nil && candidate.UnitItems.File == nil {
		// 单位类型准备只带冻结类型缓存；逐槽作者镜像沿当前owner正文。
		catalog := *previous.UnitItems
		catalog.Types, catalog.Sources = candidate.UnitItems.Types, candidate.UnitItems.Sources
		next.UnitItems = &catalog
	}
	return &next
}

func (c *Controller) acceptProfilePrepare(e event) error {
	w, cmd := e.profilePrepare, e.profilePrepare.item.command
	c.mu.Lock()
	if memo, ok := c.profilePrepareMemos[cmd.ID]; ok {
		if memo.fingerprint != w.fingerprint {
			c.mu.Unlock()
			return editdoc.ErrCommandConflict
		}
		old, ok := c.jobs[memo.job]
		c.mu.Unlock()
		if !ok {
			return errors.New("对象准备原作业已退出保留窗口")
		}
		c.updateJob(e.job, func(j *Job) {
			id, order, generation := j.ID, j.order, j.generation
			*j = old
			j.ID, j.order, j.generation, j.Replayed = id, order, generation, true
		})
		return nil
	}
	doc, previous, r, fx, clock, policy, oldCredit := c.doc, c.prepared, c.renderer, c.fx, c.playback, c.authorPolicy, c.activeModelCredit
	if err := c.renderWriteAllowedLocked(cmd.DocID, e.generation); err != nil {
		c.mu.Unlock()
		return err
	}
	state := doc.State()
	if doc != w.doc || previous != w.previous || state.DocID != cmd.DocID || state.Revision != cmd.ExpectedRevision || state.ActiveStrokeID != "" || c.mirrorRevision != state.Revision || len(c.renderTail) != 0 || c.renderReserved != 0 {
		c.mu.Unlock()
		return editdoc.ErrRevisionConflict
	}
	if w.candidate == nil {
		c.mu.Unlock()
		return errors.New("对象准备候选为空")
	}
	noop := w.candidate == w.snapshot
	var candidate *sceneimport.Prepared
	if !noop {
		if r == nil || fx == nil || clock == nil || policy == nil {
			c.mu.Unlock()
			return errors.New("对象准备所需资源owner未安装")
		}
		candidate = rebaseProfileCandidate(w.candidate, previous, state.Revision)
	}
	c.mu.Unlock()
	if !noop {
		commit, abort, err := r.PrepareObjectResources(candidate.Scene)
		if err != nil {
			return err
		}
		defer func() {
			if !w.published {
				abort()
			}
		}()
		clockWorkspace, err := terrainClockWorkspace(candidate, len(clock.objects))
		if err != nil {
			return err
		}
		workspace, err := terrainMemoryBytes(terrainMemoryPart{1, clockWorkspace}, terrainMemoryPart{uint64(len(candidate.Scene.Models)), uint64(unsafe.Sizeof(render.ModelAsset{})) + 128}, terrainMemoryPart{uint64(len(candidate.Scene.Textures)), uint64(unsafe.Sizeof(render.TextureAsset{})) + 128})
		if err != nil {
			return err
		}
		workspaceCredit, err := c.acquireTerrainWorkspace(workspace)
		if err != nil {
			return err
		}
		defer workspaceCredit.release()
		if err = w.credit.keepReplacing(candidate, oldCredit); err != nil {
			return err
		}
		w.kept = w.credit != nil
		err = c.runtime.run(w.item.ctx, func() error {
			if c.runtime.documents[fx.docID] != fx || fx.docID != cmd.DocID || fx.revision != state.Revision {
				return editdoc.ErrRevisionConflict
			}
			// 只为新增模型取一次播放元数据；现有锚点、时钟、实例和FX正文不动。
			assets := make(map[playbackAsset]playbackDefinition, len(candidate.Scene.Models))
			for key, value := range clock.assets {
				assets[key] = value
			}
			for _, model := range candidate.Scene.Models {
				key := playbackAsset{model.Key, model.SourceKey}
				if _, ok := assets[key]; !ok {
					value, _, err := modelPlaybackDefinition(model)
					if err != nil {
						return err
					}
					assets[key] = value
				}
			}
			nextFX := *fx
			nextFX.assets, nextFX.textures = preparedEffectCatalog(candidate)
			metadata, err := terrainMemoryBytes(terrainMemoryPart{uint64(len(assets)), uint64(unsafe.Sizeof(playbackAsset{})) + uint64(unsafe.Sizeof(playbackDefinition{})) + 128})
			if err != nil {
				return err
			}
			if _, err = c.runtime.metadataQuote(&nextFX, metadata); err != nil {
				return err
			}
			clockOwned := clockWorkspace
			clockObjects, err := terrainClockObjects(len(clock.objects))
			if err != nil {
				return err
			}
			var additions []editdoc.PlacementPathingRule
			for _, rule := range candidate.PathingRules.Placements {
				if rule.TypeID == cmd.ProfilePrepare.TypeID && rule.Variation == cmd.ProfilePrepare.Variation {
					additions = append(additions, rule)
				}
			}
			// 单位类型准备不追加寻路profile（D-02：单位不贡献编辑器pathing）。
			unitType := w.candidate.UnitItems != nil && w.candidate.UnitItems.File == nil
			if len(additions) != 1 && !(unitType && len(additions) == 0) {
				return errors.New("对象准备缺少唯一寻路profile")
			}
			c.mu.Lock()
			defer c.mu.Unlock()
			if c.closed || c.generation != e.generation || c.doc != doc || c.prepared != previous || c.renderer != r || c.fx != fx || c.playback != clock || c.activeModelCredit != oldCredit || c.mirrorRevision != state.Revision || c.renderBlocked {
				return editdoc.ErrRevisionConflict
			}
			return doc.AppendPathingProfiles(state.DocID, state.Revision, additions, func() error {
				if err := policy.ReplaceProfiles(previous.Manifest, candidate.Manifest); err != nil {
					return err
				}
				commit()
				fx.assets, fx.textures, clock.assets = nextFX.assets, nextFX.textures, assets
				if w.credit != nil && oldCredit != nil {
					w.credit.renderWorkspace += oldCredit.renderWorkspace
					oldCredit.renderWorkspace = 0
				}
				c.prepared, c.activeModelCredit = candidate, w.credit
				c.terrainBudget.clockOwned, c.terrainBudget.clockFixed = clockOwned, clockOwned-clockObjects
				c.recovery, c.modelRecovery, c.cliffRecovery = nil, nil, nil
				c.history.quoteValid = false
				w.published = true
				return nil
			})
		})
		if err != nil {
			return err
		}
		oldCredit.release()
	}
	c.mu.Lock()
	if c.profilePrepareMemos == nil {
		c.profilePrepareMemos = map[string]profilePrepareMemo{}
	}
	for len(c.profilePrepareMemoOrder) >= 1024 {
		delete(c.profilePrepareMemos, c.profilePrepareMemoOrder[0])
		c.profilePrepareMemoOrder = c.profilePrepareMemoOrder[1:]
	}
	c.profilePrepareMemos[cmd.ID] = profilePrepareMemo{w.fingerprint, e.job}
	c.profilePrepareMemoOrder = append(c.profilePrepareMemoOrder, cmd.ID)
	c.mu.Unlock()
	c.updateJob(e.job, func(j *Job) {
		j.DocID, j.Revision, j.Noop = state.DocID, state.Revision, noop
		j.Status, j.CompletedUTC = "completed", time.Now().UTC()
		j.ApplyAcceptedUTC = j.CompletedUTC
	})
	return nil
}

func (c *Controller) ObjectCatalog() []sceneimport.ObjectCatalogEntry {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.prepared == nil {
		return nil
	}
	return append([]sceneimport.ObjectCatalogEntry(nil), c.prepared.ObjectCatalog...)
}
