package editdoc

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"unsafe"

	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/kkwerand"
	"terrainstudiokaijuv3/internal/war3/water"
)

type brushSession struct {
	compositeProof                                  []TerrainCompositeReplayPoint
	compositeHeightAnchor, compositeStructureAnchor float64
	special                                         *specialHistoryGroup
	specialBuffered                                 *specialHistoryGroup
	nativeRecords                                   map[uint32]water.NativePointWrite
	waterOrigin                                     TerrainWaterOrigin
	waterAnchor                                     waterBrushAnchor
	begin                                           BrushBegin
	sequence                                        uint64
	anchor                                          float64
	hasAnchor, branched                             bool
	points                                          map[int]TerrainPointChange
	cost                                            int64
	historyPointSlots, historyNativeSlots           uint64
	endHistoryCredit                                uint64
	// 普通DOO的Z跟随与地形同一手势累计，End时并入同一历史项。
	follow             map[Handle]PlacementChange
	historyFollowSlots uint64
	// paletteBefore：纹理笔画首次自动追加地面行前的完整表头；nil表示本笔画未改表。
	paletteBefore [][4]byte
}

func brushFingerprint(meta Meta, kind byte, value any) ([32]byte, error) {
	data, err := json.Marshal(struct {
		Revision uint64
		Kind     byte
		Value    any
	}{meta.ExpectedRevision, kind, value})
	if err != nil {
		return [32]byte{}, fmt.Errorf("%w：笔刷请求不可编码", ErrInvalidEdit)
	}
	return sha256.Sum256(data), nil
}
func (d *Document) beginBrushCommand(meta Meta, kind byte, request any) (BrushReceipt, [32]byte, bool, error) {
	f, err := brushFingerprint(meta, kind, request)
	if err != nil {
		return BrushReceipt{}, f, false, err
	}
	change, f, replay, err := d.beginFingerprint(meta, f)
	receipt := BrushReceipt{Change: change}
	if replay {
		m := d.memos[meta.CommandID]
		receipt.StrokeID, receipt.NextSequence, receipt.Ended, receipt.Cancelled = m.stroke, m.nextSequence, m.ended, m.cancelled
	}
	return receipt, f, replay, err
}
func (d *Document) rememberBrush(receipt BrushReceipt, f [32]byte) {
	// brush.stroke的内部begin/stamp/end不各占memo；整笔只在提交时留一条。
	if d.strokeBatch != nil {
		return
	}
	d.remember(receipt.Change, f)
	m := d.memos[receipt.Change.CommandID]
	m.stroke, m.nextSequence, m.ended, m.cancelled = receipt.StrokeID, receipt.NextSequence, receipt.Ended, receipt.Cancelled
	d.memos[receipt.Change.CommandID] = m
}

// BeginBrush只固定设置与身份，不采点、不清Redo、不预先消耗作者版本。
func (d *Document) BeginBrush(meta Meta, request BrushBegin) (BrushReceipt, error) {
	if err := d.lockWrite(); err != nil {
		return BrushReceipt{}, err
	}
	defer d.unlockWrite()
	receipt, f, replay, err := d.beginBrushCommand(meta, 'b', request)
	if err != nil || replay {
		return receipt, err
	}
	if d.stroke != nil {
		return BrushReceipt{}, ErrStrokeActive
	}
	// 与命令memo相同的有界窗口内不复用手势身份；调用方仍须为新手势生成新ID。
	for _, memo := range d.memos {
		if memo.stroke != "" && memo.stroke == request.StrokeID {
			return BrushReceipt{}, ErrStrokeSequence
		}
	}
	if request.StrokeID == "" || len(request.StrokeID) > 128 {
		return BrushReceipt{}, ErrInvalidEdit
	}
	if request.Tool == BrushComposite {
		if e := d.validateCompositeBegin(request); e != nil {
			return BrushReceipt{}, e
		}
	} else if request.Tool == BrushRamp {
		if request.Size != 0 || request.Shape != "" || request.Texture != nil || request.Cliff != nil || request.Water != nil || request.CliffPrefix != nil {
			return BrushReceipt{}, ErrInvalidEdit
		}
		if e := d.validateRampGrant(request.Ramp, request.MaterialGrant); e != nil {
			return BrushReceipt{}, e
		}
	} else if request.Size < 1 || request.Size > 8 || (request.Shape != BrushCircle && request.Shape != BrushSquare) || request.Ramp != nil || request.MaterialGrant != nil {
		return BrushReceipt{}, ErrInvalidEdit
	}
	if request.Tool != BrushComposite && request.Composite != nil {
		return BrushReceipt{}, ErrInvalidEdit
	}
	if request.Tool != BrushComposite && request.Tool != BrushDeep && request.Tool != BrushShallow && request.Tool != BrushCliff && request.CliffPrefix != nil {
		return BrushReceipt{}, ErrInvalidEdit
	}
	switch request.Tool {
	case BrushComposite:
	case BrushRaise, BrushLower, BrushPlateau, BrushNoise, BrushSmooth:
		if request.Texture != nil || request.Cliff != nil || request.Water != nil {
			return BrushReceipt{}, ErrInvalidEdit
		}
	case BrushTexture:
		if request.Cliff != nil || request.Water != nil {
			return BrushReceipt{}, ErrInvalidEdit
		}
		if _, err := d.textureIndex(request.Texture); err != nil {
			return BrushReceipt{}, err
		}
		if d.pathing == nil {
			return BrushReceipt{}, fmt.Errorf("%w：完整冷寻路规则未就绪", ErrUnsupported)
		}
	case BrushBlight:
		if request.Texture != nil || request.Cliff != nil || request.Water != nil {
			return BrushReceipt{}, ErrInvalidEdit
		}
		if d.brushRules == nil || d.brushRules.Blight == nil || d.pathing == nil {
			return BrushReceipt{}, fmt.Errorf("%w：荒芜完整冷规则未就绪", ErrUnsupported)
		}
	case BrushRamp:
		// 原独立ramp不消费size/shape。
	case BrushDeep, BrushShallow:
		if request.Water == nil || request.Water.CliffID == ([4]byte{}) || request.Texture != nil || request.Cliff != nil || request.Ramp != nil {
			return BrushReceipt{}, ErrInvalidEdit
		}
		if d.terrainRuntime == nil || d.terrainRuntime.water == nil || d.nativePoints == nil || !d.terrainRuntime.surface.Scheduled() {
			return BrushReceipt{}, ErrUnsupported
		}
		if _, _, e := d.cliffCandidate(request.Water.CliffID, request.CliffPrefix); e != nil {
			return BrushReceipt{}, e
		}
	case BrushCliff:
		if request.Texture != nil || request.Water != nil {
			return BrushReceipt{}, ErrInvalidEdit
		}
		if request.Cliff == nil || request.Cliff.Operation > CliffRaiseTwo {
			return BrushReceipt{}, ErrInvalidEdit
		}
		if _, _, e := d.cliffCandidate(request.Cliff.CliffID, request.CliffPrefix); e != nil {
			return BrushReceipt{}, e
		}
		if d.terrainRuntime == nil || d.brushRules == nil || d.brushRules.Cliff == nil || d.pathing == nil {
			return BrushReceipt{}, fmt.Errorf("%w：悬崖完整冷包未就绪", ErrUnsupported)
		}
	default:
		return BrushReceipt{}, ErrUnsupported
	}
	if d.brushRules == nil || request.RulesID != d.brushRules.ID || d.terrainPolicy == nil || d.terrain.Width < 2 || d.terrain.Height < 2 {
		return BrushReceipt{}, fmt.Errorf("%w：笔刷配置或能力清单未就绪", ErrUnsupported)
	}
	if (request.Tool == BrushComposite && compositeNeedsRandom(request.Composite) || request.Tool == BrushDeep || request.Tool == BrushShallow || request.Tool == BrushNoise || request.Tool == BrushCliff || request.Tool == BrushBlight || request.Tool == BrushTexture && request.Texture.Variation == -1 || request.Tool == BrushRamp && rampNeedsRandom(request.Ramp)) && !d.random.Ready() {
		return BrushReceipt{}, fmt.Errorf("%w：%w", ErrUnsupported, kkwerand.ErrUninitialized)
	}
	hb, err := d.beginHistoryBudget(meta, HistoryBudgetBegin, request.StrokeID, 0)
	if err != nil {
		return BrushReceipt{}, err
	}
	defer hb.close()
	settings, err := historyBrushSettings(request)
	if err != nil {
		return BrushReceipt{}, err
	}
	settings, err = historyAdd(settings, uint64(unsafe.Sizeof(brushSession{})))
	if err != nil {
		return BrushReceipt{}, err
	}
	if request.CliffPrefix != nil {
		settings, err = historyAdd(settings, request.CliffPrefix.RetainedMetadataBytes())
		if err != nil {
			return BrushReceipt{}, err
		}
	}
	if err = hb.hold(settings); err != nil {
		return BrushReceipt{}, err
	}
	if request.Texture != nil {
		copyTexture := *request.Texture
		request.Texture = &copyTexture
	}
	if request.Cliff != nil {
		copyCliff := *request.Cliff
		request.Cliff = &copyCliff
	}
	if request.Water != nil {
		v := *request.Water
		request.Water = &v
	}
	request.Ramp = cloneRamp(request.Ramp)
	request.Composite = CloneCompositeBrush(request.Composite)
	if request.CliffPrefix != nil {
		q := request.CliffPrefix.Info()
		if request.CliffPrefix.RetainedMetadataBytes() > uint64(d.historyLimit) || q.AfterCount < q.BeforeCount {
			return BrushReceipt{}, ErrHistoryBudget
		}
	}
	// 空End也需要同锁事务小头；只保障固定小头，不预造不存在的entry或目录。
	endHeader := uint64(unsafe.Sizeof(historyBudgetAttempt{}))
	if err = hb.hold(endHeader); err != nil {
		return BrushReceipt{}, err
	}
	stroke := &brushSession{begin: request, points: make(map[int]TerrainPointChange), endHistoryCredit: endHeader}
	if err = hb.project(historyStorageView{entries: d.history, directory: d.history, stroke: stroke, lease: endHeader}, nil, false); err != nil {
		return BrushReceipt{}, err
	}
	if err = d.terrainPolicy(TerrainIntent{}); err != nil {
		return BrushReceipt{}, err
	}
	if err = hb.admitFinal(); err != nil {
		return BrushReceipt{}, err
	}
	d.stroke = stroke
	hb.commit()
	receipt.StrokeID, receipt.NextSequence, receipt.Change.Noop = request.StrokeID, 1, true
	d.rememberBrush(receipt, f)
	d.publishState()
	return receipt, nil
}

// StampBrush先完成实际松弛、政策与活动历史预算规划，之后才一次提交局部页。
func (d *Document) StampBrush(meta Meta, request BrushStamp) (BrushReceipt, error) {
	if err := d.lockWrite(); err != nil {
		return BrushReceipt{}, err
	}
	defer d.unlockWrite()
	d.resetNativeCandidate()
	d.pendingCliff = TerrainCliffPaletteDelta{}
	defer func() { d.resetNativeCandidate(); d.pendingCliff = TerrainCliffPaletteDelta{}; d.specialPending = nil }()
	receipt, f, replay, err := d.beginBrushCommand(meta, 's', request)
	if err != nil || replay {
		return receipt, err
	}
	s := d.stroke
	if s == nil || request.StrokeID != s.begin.StrokeID || request.Sequence == 0 || request.Sequence == math.MaxUint64 || request.Sequence != s.sequence+1 {
		return BrushReceipt{}, ErrStrokeSequence
	}
	hb, err := d.beginHistoryBudget(meta, HistoryBudgetStamp, request.StrokeID, request.Sequence)
	if err != nil {
		return BrushReceipt{}, err
	}
	defer hb.close()
	if d.specialUniverse != nil {
		if _, e := d.beginSpecialCandidate(d.currentSpecial().Info().RuntimeCount); e != nil {
			return BrushReceipt{}, e
		}
		d.nativeHeld[0] = d.nativePoints
		d.nativeHeldCount = 1
	}
	var points []TerrainPointChange
	anchor := s.anchor
	var random *kkwerand.Transaction
	if s.begin.Tool == BrushComposite && compositeNeedsRandom(s.begin.Composite) || s.begin.Tool == BrushDeep || s.begin.Tool == BrushShallow || s.begin.Tool == BrushNoise || s.begin.Tool == BrushCliff || s.begin.Tool == BrushBlight || s.begin.Tool == BrushTexture && s.begin.Texture.Variation == -1 || s.begin.Tool == BrushRamp && rampNeedsRandom(s.begin.Ramp) {
		random, err = d.random.Begin()
		if err != nil {
			return BrushReceipt{}, fmt.Errorf("%w：%w", ErrUnsupported, err)
		}
		defer random.Abort()
	}
	var waterAuthorPlan *waterAuthor
	var compositeAuthorPlan *compositeAuthorResult
	var author *cliffAuthor
	var work *cliff.TopologyWork
	var draws uint64
	switch s.begin.Tool {
	case BrushComposite:
		compositeAuthorPlan, err = d.planComposite(s, request, meta, random)
		if compositeAuthorPlan != nil {
			points = compositeAuthorPlan.points
		}
	case BrushDeep, BrushShallow:
		waterAuthorPlan, err = d.planWater(s, request, random)
		if waterAuthorPlan != nil {
			points = waterAuthorPlan.points
			draws = waterAuthorPlan.draws
		}
	case BrushCliff:
		points, anchor, author, err = d.planCliff(s, request, random)
		if author != nil {
			d.pendingCliff = author.cliffDelta
		}
		if author != nil && !author.invalidTarget {
			v := author.work()
			work = &v
			draws = author.draws
		}
		if author != nil && author.invalidTarget && len(d.pendingCliff.Appended) > 0 {
			v := cliff.TopologyWork{TraceKey: cliff.Key(sha256.Sum256([]byte("R14/CliffHeaderOnly/1"))), GroundIDs: d.terrainRuntime.surface.GroundIDs()}
			work = &v
		}
	case BrushRamp:
		var ramp *rampAuthor
		points, ramp, err = d.planRamp(s, request, random)
		if ramp != nil && !ramp.core.invalidTarget {
			v := ramp.work()
			work = &v
		}
	case BrushTexture:
		points, work, err = d.planTextureWork(s, request, random)
	case BrushBlight:
		points, err = d.planBlight(s, request, random)
	default:
		points, anchor, err = d.planBrush(s, request, random)
	}
	if err != nil {
		return BrushReceipt{}, err
	}
	draws = random.Draws()
	dirty := d.dirtyChunks(points)
	if work != nil {
		dirty = d.dirtyWithWork(dirty, *work)
	}
	// Plan尚未生成：从原作者候选保留完整头追加，不能以空点集或后段无效layer丢弃。
	cliffAppend := len(d.pendingCliff.Appended) > 0
	if waterAuthorPlan != nil {
		cliffAppend = len(waterAuthorPlan.cliffDelta.Appended) > 0
	}
	authorChanged := len(points) != 0 || work != nil && work.AuthorAppendCount > 0 || cliffAppend
	var terrain *TerrainPlan
	var pathing *pathingPlan
	heightAuthor := isForwardHeightTool(s.begin.Tool)
	if compositeAuthorPlan != nil {
		terrain, pathing = compositeAuthorPlan.terrain, compositeAuthorPlan.path
	} else if waterAuthorPlan != nil {
		terrain, pathing, err = d.planWaterTerrain(meta, waterAuthorPlan, false)
	} else {
		terrain, err = d.planTerrain(meta, points, authorChanged, work, draws)
	}
	if err != nil {
		return BrushReceipt{}, err
	}
	if waterAuthorPlan == nil && compositeAuthorPlan == nil {
		pathing, err = d.planPathingWorkWithHeightAuthor(points, nil, nil, nil, nil, work, heightAuthor)
		if err != nil {
			return BrushReceipt{}, err
		}
		if e := d.bindTerrainPathing(terrain, pathing, work); e != nil {
			return BrushReceipt{}, e
		}
	}
	native, err := d.nativeDelta(points)
	if err != nil {
		return BrushReceipt{}, err
	}
	if s.begin.Tool == BrushComposite && native != nil {
		filtered := make([]water.NativePointWrite, 0, len(native.writes))
		for _, w := range native.writes {
			if compositeNativePayload([]water.NativePointWrite{w}) {
				filtered = append(filtered, w)
			}
		}
		native.writes = filtered
	}
	if terrain != nil && author != nil && !author.invalidTarget && d.terrainRuntime.water != nil && d.nativePoints != nil {
		terrain.waterInfo.Origin = TerrainWaterOriginCliffTail
		terrain.waterInfo.CliffID = s.begin.Cliff.CliffID
		terrain.waterInfo.FullCliffIndex = int32(author.typ)
		terrain.waterInfo.StoredCliffType = uint8(author.typ) & 15
		terrain.waterInfo.AfterCreated = author.waterCreated
		terrain.ensures = append([]TerrainWaterEnsure(nil), author.ensures...)
		terrain.info.RuntimeChanged = terrain.info.RuntimeChanged || terrain.waterInfo.BeforeCreated != author.waterCreated || len(author.ensures) != 0
		if e := d.sealTerrainBudget(terrain); e != nil {
			return BrushReceipt{}, e
		}
	}

	if terrain != nil {
		authorChanged = terrain.info.AuthorChanged
	}
	var follow []PlacementChange
	if authorChanged {
		if follow, err = d.planGroundFollow(points, native.After(), nil); err != nil {
			return BrushReceipt{}, err
		}
	}
	count := len(s.points)
	for _, change := range points {
		index := change.Y*int(d.terrain.Width) + change.X
		old, ok := s.points[index]
		if ok {
			if old.Before == change.After {
				count--
			}
		} else if change.Before != change.After {
			count++
		}
	}
	cost := int64(0)
	nativeCount := len(s.nativeRecords)
	if count != 0 || s.begin.Tool == BrushComposite {
		if native != nil {
			for _, w := range native.writes {
				old, ok := s.nativeRecords[w.TargetSlot]
				if ok {
					if old.Before == w.After || s.begin.Tool == BrushComposite && !compositeNativePayload([]water.NativePointWrite{{Before: old.Before, After: w.After}}) {
						nativeCount--
					}
				} else if w.Before != w.After {
					nativeCount++
				}
			}
		}
		if count != 0 || s.begin.Tool == BrushComposite && nativeCount != 0 {
			cost, err = historyQuotaCost(count, 0, 0, 0, nativeCount)
		}
		if err != nil {
			return BrushReceipt{}, err
		}
	}
	if s.begin.Tool == BrushTexture && (s.paletteBefore != nil || work != nil && work.AuthorAppendCount > 0) {
		n := len(d.terrain.GroundIDs)
		if s.paletteBefore != nil {
			n = len(s.paletteBefore)
		}
		if count == 0 {
			cost = historyEntryBaseCost
		}
		cost += texturePaletteCost(n)
	}
	// Z跟随记录与地形同一历史项计费：每条按一次对象更新加一个事件报价。
	followCount, _ := s.groundFollowCount(follow)
	if followCount != 0 {
		n, e := historyMul(uint64(followCount), 256+16)
		if e == nil && cost == 0 {
			n, e = historyAdd(n, uint64(historyEntryBaseCost))
		}
		if e != nil || n > uint64(math.MaxInt64-cost) {
			return BrushReceipt{}, ErrHistoryBudget
		}
		cost += int64(n)
	}
	retained := d.historyUsed
	if !s.branched {
		for _, entry := range d.history[d.cursor:] {
			retained -= entry.cost
		}
	}
	if cost > d.historyLimit-retained {
		return BrushReceipt{}, ErrHistoryBudget
	}
	if t := d.specialPending; t != nil && t.structural || s.special != nil {
		extra, e := checkedSpecialHistoryBytes(s.specialBuffered, hb)
		if e != nil {
			return BrushReceipt{}, e
		}
		if d.specialPending != nil {
			v, e := checkedSpecialHistoryBytes(d.specialPending.group, hb)
			if e != nil {
				return BrushReceipt{}, e
			}
			extra, e = historyAdd(extra, v)
			if e != nil {
				return BrushReceipt{}, e
			}
		}
		if extra > uint64(d.historyLimit-retained) || cost > d.historyLimit-retained-int64(extra) {
			return BrushReceipt{}, ErrHistoryBudget
		}
		cost += int64(extra)
		if count == 0 {
			if cost > math.MaxInt64-historyEntryBaseCost {
				return BrushReceipt{}, ErrHistoryBudget
			}
			cost += historyEntryBaseCost
		}
		if cost > d.historyLimit-retained {
			return BrushReceipt{}, ErrHistoryBudget
		}
	}
	if authorChanged && d.revision == math.MaxUint64 {
		return BrushReceipt{}, ErrInvalidEdit
	}
	nextHistory, err := hb.prepareStroke(s, points, native, count, terrain, authorChanged, follow)
	if err != nil {
		return BrushReceipt{}, err
	}
	if s.begin.Tool == BrushComposite && (count != 0 || nativeCount != 0 || nextHistory.special != nil) {
		bytes, e := historyMul(uint64(len(nextHistory.compositeProof)), uint64(compositeProofBytes))
		if e != nil {
			return BrushReceipt{}, e
		}
		bytes, e = historyAdd(bytes, uint64(unsafe.Sizeof(compositeHistorySeal{})))
		if e != nil || bytes > uint64(math.MaxInt64-cost) {
			return BrushReceipt{}, ErrHistoryBudget
		}
		cost += int64(bytes)
		if cost > d.historyLimit-retained {
			return BrushReceipt{}, ErrHistoryBudget
		}
	}
	if e := d.checkPoliciesTerrain(points, dirty, nil, nil, nil, terrain); e != nil {
		return BrushReceipt{}, e
	}
	if err = hb.admitFinal(); err != nil {
		return BrushReceipt{}, err
	}
	// 之后只有无错发布；无变化事件仍接受序号，但不清已有Redo分支。
	if len(points) != 0 {
		if !s.branched {
			d.dropRedo()
			s.branched = true
		}
		for _, change := range points {
			index := change.Y*int(d.terrain.Width) + change.X
			record, ok := s.points[index]
			if !ok {
				record = change
			} else {
				record.After = change.After
			}
			if record.Before == record.After {
				delete(s.points, index)
			} else {
				s.points[index] = record
			}
			d.setPoint(change)
		}
	}
	if s.begin.Tool == BrushComposite && native != nil && len(native.writes) != 0 && !s.branched {
		d.dropRedo()
		s.branched = true
	}
	if nextHistory.paletteBefore != nil && !s.branched {
		d.dropRedo()
		s.branched = true
	}
	s.paletteBefore = nextHistory.paletteBefore
	if len(follow) != 0 {
		if !s.branched {
			d.dropRedo()
			s.branched = true
		}
		d.applyPlacementEvents(groundFollowEvents(nil, follow), follow)
		s.mergeGroundFollow(follow)
	}
	if (count != 0 || s.begin.Tool == BrushComposite) && native != nil {
		if s.nativeRecords == nil {
			s.nativeRecords = map[uint32]water.NativePointWrite{}
		}
		for _, w := range native.writes {
			old, ok := s.nativeRecords[w.TargetSlot]
			if ok {
				old.After = w.After
				w = old
			}
			if w.Before == w.After || s.begin.Tool == BrushComposite && !compositeNativePayload([]water.NativePointWrite{w}) {
				delete(s.nativeRecords, w.TargetSlot)
			} else {
				s.nativeRecords[w.TargetSlot] = w
			}
		}
	}
	if authorChanged {
		d.revision++
	}
	if t := d.specialPending; t != nil {
		s.specialBuffered = nextHistory.specialBuffered
		if t.structural || s.special != nil {
			s.special = nextHistory.special
			if !s.branched && authorChanged {
				d.dropRedo()
				s.branched = true
			}
		}
	}
	d.installPathing(pathing)
	d.installTerrain(terrain)
	if native != nil {
		d.nativePoints = native.after
	}
	if terrain != nil && len(terrain.cliffPalette.Appended) > 0 {
		s.begin.CliffPrefix = nil
	}
	if waterAuthorPlan != nil {
		s.waterAnchor = waterAuthorPlan.anchor
	}
	if compositeAuthorPlan != nil {
		s.compositeHeightAnchor = compositeAuthorPlan.heightAnchor
		s.compositeStructureAnchor = compositeAuthorPlan.structureAnchor
		s.waterAnchor = compositeAuthorPlan.waterAnchor
		s.compositeProof = nextHistory.compositeProof
	}
	if terrain != nil && terrain.waterInfo != nil && terrain.waterInfo.Origin != 0 {
		s.waterOrigin = terrain.waterInfo.Origin
	}
	s.cost, s.sequence, s.anchor, s.hasAnchor = cost, request.Sequence, anchor, true
	s.historyPointSlots, s.historyNativeSlots, s.endHistoryCredit = nextHistory.historyPointSlots, nextHistory.historyNativeSlots, nextHistory.endHistoryCredit
	s.historyFollowSlots = nextHistory.historyFollowSlots
	hb.commit()
	receipt.StrokeID, receipt.NextSequence = request.StrokeID, request.Sequence+1
	receipt.Change.Revision, receipt.Change.Noop = d.revision, !authorChanged
	receipt.Change.Points, receipt.Change.DirtyChunks = points, dirty
	receipt.Change.Updated, receipt.Change.PlacementEvents = follow, groundFollowEvents(nil, follow)
	receipt.Change.Terrain = terrain
	receipt.Change.Native = native
	if pathing != nil {
		receipt.Change.Pathing = pathing.changes()
	}
	d.rememberBrush(receipt, f)
	random.Commit()
	d.publishState()
	return receipt, nil
}

// EndBrush封存一项外层历史；取消不撤回已发布事件，净零不留下空历史。
func (d *Document) EndBrush(meta Meta, request BrushEnd) (BrushReceipt, error) {
	if err := d.lockWrite(); err != nil {
		return BrushReceipt{}, err
	}
	defer d.unlockWrite()
	receipt, f, replay, err := d.beginBrushCommand(meta, 'e', request)
	if err != nil || replay {
		return receipt, err
	}
	s := d.stroke
	if s == nil || request.StrokeID != s.begin.StrokeID || request.LastSequence != s.sequence {
		return BrushReceipt{}, ErrStrokeSequence
	}
	hb, err := d.beginHistoryBudget(meta, HistoryBudgetEnd, request.StrokeID, request.LastSequence)
	if err != nil {
		return BrushReceipt{}, err
	}
	defer hb.close()
	terrainAuthor := len(s.points) != 0 || s.special != nil || s.begin.Tool == BrushComposite && len(s.nativeRecords) != 0
	if terrainAuthor || len(s.follow) != 0 || s.paletteBefore != nil {
		indexBytes, e := historyMul(uint64(len(s.points)), uint64(unsafe.Sizeof(int(0))))
		if e != nil {
			return BrushReceipt{}, e
		}
		if e = hb.hold(indexBytes); e != nil {
			return BrushReceipt{}, e
		}
		indices := make([]int, 0, len(s.points))
		for index := range s.points {
			indices = append(indices, index)
		}
		sort.Ints(indices)
		pointBytes, e := historyMul(uint64(len(indices)), uint64(unsafe.Sizeof(TerrainPointChange{})))
		if e != nil {
			return BrushReceipt{}, e
		}
		if e = hb.hold(pointBytes); e != nil {
			return BrushReceipt{}, e
		}
		entry := historyEntry{cost: s.cost, points: make([]TerrainPointChange, 0, len(indices)), terrainSource: brushTerrainHistorySource(s.begin.Tool), waterOrigin: s.waterOrigin, special: s.special}
		if s.paletteBefore != nil {
			if e = hb.hold(uint64(unsafe.Sizeof(terrainPaletteHistory{})) + 4*uint64(2*len(s.paletteBefore)+1)); e != nil {
				return BrushReceipt{}, e
			}
			// 本笔画只追加了笔刷那一行；维护随后追加的display尾由历史回放按前缀保留。
			after := make([][4]byte, len(s.paletteBefore)+1)
			copy(after, s.paletteBefore)
			after[len(s.paletteBefore)] = s.begin.Texture.GroundID
			entry.palette = &terrainPaletteHistory{beforeGround: s.paletteBefore, afterGround: after}
		}
		// 只剩Z跟随时没有组合净证可封，按普通历史回放。
		if s.begin.Tool == BrushComposite && terrainAuthor {
			if e = hb.hold(uint64(unsafe.Sizeof(compositeHistorySeal{}))); e != nil {
				return BrushReceipt{}, e
			}
			entry.composite = &compositeHistorySeal{points: s.compositeProof}
		}
		for _, index := range indices {
			entry.points = append(entry.points, s.points[index])
		}
		indexBytes, e = historyMul(uint64(len(s.nativeRecords)), uint64(unsafe.Sizeof(int(0))))
		if e != nil {
			return BrushReceipt{}, e
		}
		if e = hb.hold(indexBytes); e != nil {
			return BrushReceipt{}, e
		}
		nativeIDs := make([]int, 0, len(s.nativeRecords))
		for id := range s.nativeRecords {
			nativeIDs = append(nativeIDs, int(id))
		}
		sort.Ints(nativeIDs)
		nativeBytes, e := historyMul(uint64(len(nativeIDs)), uint64(nativeHistoryRecordBytes))
		if e != nil {
			return BrushReceipt{}, e
		}
		if e = hb.hold(nativeBytes); e != nil {
			return BrushReceipt{}, e
		}
		entry.native = make([]water.NativePointWrite, 0, len(nativeIDs))
		for _, id := range nativeIDs {
			entry.native = append(entry.native, s.nativeRecords[uint32(id)])
		}
		if entry.updated, e = hb.sealGroundFollow(s); e != nil {
			return BrushReceipt{}, e
		}
		historyPlan, e := hb.appendPlan(entry)
		if e != nil {
			return BrushReceipt{}, e
		}
		if e = hb.project(historyPlan.view(d), nil, false); e != nil {
			return BrushReceipt{}, e
		}
		if e = hb.admitFinal(); e != nil {
			return BrushReceipt{}, e
		}
		d.retainHistory(entry)
		historyPlan.install(d)
		d.cursor++
		d.historyUsed += entry.cost
	} else {
		if err = hb.project(historyStorageView{entries: d.history, directory: d.history}, nil, false); err != nil {
			return BrushReceipt{}, err
		}
		if err = hb.admitFinal(); err != nil {
			return BrushReceipt{}, err
		}
	}
	d.stroke = nil
	hb.commit()
	receipt.StrokeID, receipt.NextSequence, receipt.Ended, receipt.Cancelled = request.StrokeID, request.LastSequence+1, true, request.Cancelled
	receipt.Change.Noop = true
	d.rememberBrush(receipt, f)
	d.publishState()
	return receipt, nil
}

// 正向高度不主动更新寻路；不能从净位相同的悬崖、水或历史回放推断来源。
func isForwardHeightTool(tool BrushTool) bool {
	switch tool {
	case BrushRaise, BrushLower, BrushPlateau, BrushNoise, BrushSmooth:
		return true
	default:
		return false
	}
}

// 原作者类别来自已验证并固定的Tool，即使净位仅剩高度也保cliff/ramp身份。
func brushTerrainHistorySource(tool BrushTool) TerrainHistorySource {
	switch tool {
	case BrushComposite:
		return TerrainHistoryComposite
	case BrushRaise, BrushLower, BrushPlateau, BrushNoise, BrushSmooth, BrushTexture, BrushBlight:
		return TerrainHistoryHeightMaterial
	case BrushDeep, BrushShallow:
		return TerrainHistoryWater
	case BrushCliff:
		return TerrainHistoryTopology
	case BrushRamp:
		return TerrainHistoryRamp
	default:
		return TerrainHistoryUnknown
	}
}
