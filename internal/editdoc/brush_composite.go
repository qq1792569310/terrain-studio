package editdoc

import (
	"crypto/sha256"
	"math"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/kkwerand"
	"terrainstudiokaijuv3/internal/war3/special"
	"terrainstudiokaijuv3/internal/war3/water"
)

type CompositeStructureKind string

const (
	CompositeNone    CompositeStructureKind = "none"
	CompositeCliff   CompositeStructureKind = "cliff"
	CompositeDeep    CompositeStructureKind = "deep"
	CompositeShallow CompositeStructureKind = "shallow"
	CompositeRamp    CompositeStructureKind = "ramp"
)

type CompositeStructure struct {
	Kind      CompositeStructureKind
	CliffID   *[4]byte        `json:"CliffID,omitempty"`
	Operation *CliffOperation `json:"Operation,omitempty"`
}
type CompositeHeight struct{ Tool BrushTool }
type CompositeBrush struct {
	Structure CompositeStructure
	Material  RampMaterial
	Height    *CompositeHeight `json:"Height,omitempty"`
}

func ValidateCompositeBrush(b *CompositeBrush) error {
	if b == nil {
		return ErrInvalidEdit
	}
	s := b.Structure
	switch s.Kind {
	case CompositeNone, CompositeRamp:
		if s.CliffID != nil || s.Operation != nil {
			return ErrInvalidEdit
		}
	case CompositeCliff:
		if s.CliffID == nil || *s.CliffID == ([4]byte{}) || s.Operation == nil || *s.Operation > CliffRaiseTwo {
			return ErrInvalidEdit
		}
	case CompositeDeep, CompositeShallow:
		if s.CliffID == nil || *s.CliffID == ([4]byte{}) || s.Operation != nil {
			return ErrInvalidEdit
		}
	default:
		return ErrInvalidEdit
	}
	if e := ValidateRampBrush(&RampBrush{Entry: RampComposite, Material: &b.Material}); e != nil {
		return e
	}
	if b.Height != nil && !isForwardHeightTool(b.Height.Tool) {
		return ErrInvalidEdit
	}
	if s.Kind == CompositeNone && b.Material.Kind == RampKeep && b.Height == nil {
		return ErrInvalidEdit
	}
	return nil
}

func CloneCompositeBrush(b *CompositeBrush) *CompositeBrush {
	if b == nil {
		return nil
	}
	q := *b
	if b.Structure.CliffID != nil {
		v := *b.Structure.CliffID
		q.Structure.CliffID = &v
	}
	if b.Structure.Operation != nil {
		v := *b.Structure.Operation
		q.Structure.Operation = &v
	}
	m := cloneRamp(&RampBrush{Material: &b.Material})
	q.Material = *m.Material
	if b.Height != nil {
		v := *b.Height
		q.Height = &v
	}
	return &q
}

func compositeNeedsRandom(b *CompositeBrush) bool {
	if b == nil {
		return false
	}
	return b.Structure.Kind == CompositeCliff || b.Structure.Kind == CompositeDeep || b.Structure.Kind == CompositeShallow || b.Material.Kind == RampBlight || b.Material.Kind == RampGround && *b.Material.Variation == -1 || b.Height != nil && b.Height.Tool == BrushNoise
}

func (d *Document) validateCompositeBegin(b BrushBegin) error {
	if e := ValidateCompositeBrush(b.Composite); e != nil {
		return e
	}
	if b.Size < 1 || b.Size > 8 || b.Shape != BrushCircle && b.Shape != BrushSquare || b.Texture != nil || b.Cliff != nil || b.Ramp != nil || b.Water != nil {
		return ErrInvalidEdit
	}
	r := d.terrainRuntime
	if r == nil || !r.surface.Scheduled() || d.nativePoints == nil || d.pathing == nil || r.materials == nil || d.brushRules == nil || d.brushRules.Cliff == nil {
		return ErrUnsupported
	}
	if r.surface.NativeTileQueryInfo().Representation != cliff.NativeTileQueryKnownUniform00 {
		return ErrUnsupported
	}
	if e := d.validateRampGrant(&RampBrush{Entry: RampComposite, Material: &b.Composite.Material}, b.MaterialGrant); e != nil {
		return e
	}
	if id := b.Composite.Structure.CliffID; id != nil {
		if _, _, e := d.cliffCandidate(*id, b.CliffPrefix); e != nil {
			return e
		}
	} else if b.CliffPrefix != nil {
		return ErrInvalidEdit
	}
	if (b.Composite.Structure.Kind == CompositeDeep || b.Composite.Structure.Kind == CompositeShallow) && r.water == nil {
		return ErrUnsupported
	}
	return nil
}

type compositeAuthorStage struct {
	source             TerrainCompositeSource
	outcome            TerrainCompositeOutcome
	height             BrushTool
	points             []TerrainPointChange
	native             *water.NativePointView
	work               cliff.TopologyWork
	cliffDelta         TerrainCliffPaletteDelta
	ensures            []TerrainWaterEnsure
	origin             TerrainWaterOrigin
	created            bool
	special            *special.Definition
	events             []specialTraceEvent
	drawStart, drawEnd uint64
	marker             *cliff.MarkerRefreshRect
	markers            []cliff.MarkerRefreshRect
	markerNative       *water.NativePointView
	proof              []TerrainCompositeReplayPoint
}
type compositeAuthorResult struct {
	terrain                       *TerrainPlan
	path                          *pathingPlan
	points                        []TerrainPointChange
	heightAnchor, structureAnchor float64
	waterAnchor                   waterBrushAnchor
}

// 编译槽不是Stage；只有真正执行的作者、触及、ensure或工作会进入阶段目录。
func (d *Document) planComposite(s *brushSession, req BrushStamp, meta Meta, random *kkwerand.Transaction) (*compositeAuthorResult, error) {
	if e := d.validateCompositeBegin(s.begin); e != nil {
		return nil, e
	}
	if !validRampWorld(req.World) {
		return nil, ErrInvalidEdit
	}
	if e := d.preflightDocWorkspace(0, uint64(len(d.pathing.pages))*24+16384); e != nil {
		return nil, e
	}
	startRuntime, startNative, startPath := d.terrainRuntime, d.nativePoints, d.pathing
	startGround, startCliff := d.terrain.GroundIDs, d.terrain.CliffIDs
	startBlight := d.blightGround
	startBrushRules := d.brushRules
	startPending, startInput := d.pendingNative, d.pendingInputNative
	d.nativeCompleted = append(d.nativeCompleted, startNative)
	defer func() {
		d.terrainRuntime = startRuntime
		d.nativePoints = startNative
		d.pathing = startPath
		d.terrain.GroundIDs = startGround
		d.terrain.CliffIDs = startCliff
		d.blightGround = startBlight
		d.brushRules = startBrushRules
		d.pendingInputNative = startInput
		d.terrainBatch = nil
		d.terrainBatchNext = cliff.GroundStamp{}
		d.compositeCapture = nil
		d.batchRetained = 0
		_ = startPending
	}()
	next := startRuntime.surface.Info().GroundStamp
	if next.Revision == math.MaxUint64 {
		return nil, ErrInvalidEdit
	}
	next.Revision++
	batch, e := cliff.BeginCompositeAuthorBatch(startRuntime.surface, next)
	if e != nil {
		return nil, e
	}
	d.terrainBatch, d.terrainBatchNext = batch, next
	current := *startRuntime
	d.terrainRuntime = &current
	pathCopy := *startPath
	pathCopy.pages = append([][]pathingCell(nil), startPath.pages...)
	d.pathing = &pathCopy
	out := &compositeAuthorResult{heightAnchor: s.compositeHeightAnchor, structureAnchor: s.compositeStructureAnchor, waterAnchor: s.waterAnchor}
	var authored []compositeAuthorStage
	var children []*TerrainPlan
	var stageInfos []TerrainCompositeStageInfo
	combinedPath := newPathingPlan(startPath, max(1, int(min(d.historyLimit/16, 1<<20))))
	order := meta.TerrainOrder
	if order == 0 {
		order = startRuntime.surface.ScheduleInfo().Order + 1
	}
	if order != startRuntime.surface.ScheduleInfo().Order+1 || order > math.MaxUint64-4 {
		return nil, ErrInvalidEdit
	}
	step := uint32(0)
	var program []compositeProgramStep
	appendStage := func(a compositeAuthorStage) error {
		if len(children) >= 5 || a.native == nil {
			return ErrInvalidEdit
		}
		if e := d.preflightDocWorkspace(0, uint64(len(a.points))*128+uint64(len(a.proof))*uint64(compositeProofBytes)+8192); e != nil {
			return e
		}
		if t := d.specialPending; t != nil {
			t.planAfter = a.special
			t.planEvents = a.events
		}
		d.pendingNative = a.native
		d.pendingNativeErr = nil
		d.pendingCliff = a.cliffDelta
		m := meta
		m.TerrainOrder = order + uint64(len(children))
		if a.marker != nil || len(a.markers) > 0 {
			a.work.TileQueryChunks = append([]cliff.ChunkID(nil), a.work.PrimaryDisplayChunks...)
		}
		p, e := d.planTerrain(m, a.points, len(a.points) != 0 || len(a.cliffDelta.Appended) != 0, &a.work, a.drawEnd-a.drawStart)
		if e != nil {
			return e
		}
		if p == nil {
			return ErrInvalidEdit
		}
		path, e := d.planPathingWorkWithHeightAuthor(a.points, nil, nil, nil, nil, &a.work, a.source == TerrainCompositeHeight)
		if e != nil {
			return e
		}
		if e = d.bindTerrainPathing(p, path, &a.work); e != nil {
			return e
		}
		if e = batch.RebindCurrent(p.surface.Next); e != nil {
			return e
		}
		if path != nil {
			for index := range path.before {
				if _, ok := combinedPath.before[index]; !ok {
					combinedPath.before[index] = pathingDisk(startPath.cell(index).layers, 3)
				}
			}
			for id, page := range path.pages {
				combinedPath.pages[id] = page
			}
			combinedPath.touched = combinedPath.touched || path.touched
			d.installPathing(path)
		}
		if p.waterInfo != nil {
			p.waterInfo.Origin = a.origin
			p.waterInfo.AfterCreated = a.created
		}
		for n := range a.ensures {
			a.ensures[n].Stage = uint32(len(children))
		}
		p.ensures = append([]TerrainWaterEnsure(nil), a.ensures...)
		if a.marker != nil {
			a.markers = append(a.markers, *a.marker)
		}
		if len(a.markers) > 0 {
			p.markerTrace = &terrainMarkerTrace{}
			read := a.markerNative
			if read == nil {
				read = p.nativeAfter
			}
			for _, rect := range a.markers {
				upper, e := markerAppendUpper(p.markerTrace, read, rect)
				if e != nil {
					return e
				}
				if e = d.preflightDocWorkspace(markerTraceOwnedBytes(p.markerTrace), upper); e != nil {
					return e
				}
				if e = appendMarkerRefresh(p.markerTrace, TerrainMarkerNothingImmediate, TerrainMarkerNoLeaf, p.info.BeforeOrder, p.info.AfterOrder, [32]byte(a.work.TraceKey), read, rect); e != nil {
					return e
				}
			}
			if e = p.sealMarkerTrace(); e != nil {
				return e
			}
		}
		i := compositeStageInfo(p, uint32(len(children)), step, a)
		children = append(children, p)
		stageInfos = append(stageInfos, i)
		authored = append(authored, a)
		d.batchRetained += p.info.RetainedBytes
		current.surface, current.blight, current.catalog, current.waterCreated = p.surface.Next, p.blight.Next, p.catalogAfter, a.created
		d.nativePoints = p.nativeAfter
		d.pendingNative = nil
		if p.palette.AfterGroundIDs != nil {
			d.terrain.GroundIDs = p.palette.AfterGroundIDs
			d.rebindBlightPalette(current.materials)
		}
		if p.cliffPalette.AfterCliffIDs != nil {
			d.terrain.CliffIDs = p.cliffPalette.AfterCliffIDs
		}
		d.nativeCompleted = append(d.nativeCompleted, p.nativeAfter)
		return nil
	}
	beginLeaf := func(source TerrainCompositeSource) {
		d.compositeCapture = &compositeWriteCapture{source: source, role: TerrainCompositeDirect}
		if source == TerrainCompositeCliff {
			d.compositeCapture.origin = TerrainWaterOriginCliffTail
		}
		d.pendingNative = nil
		d.pendingInputNative = nil
	}
	finishLeaf := func(a compositeAuthorStage) error {
		if d.compositeCapture != nil {
			var e error
			a.proof, e = d.cloneCompositeProof(d.compositeCapture.points)
			if e != nil {
				return e
			}
		}
		d.compositeCapture = nil
		return appendStage(a)
	}
	b := s.begin.Composite
	if b.Structure.Kind != CompositeNone {
		child := *s
		child.begin = s.begin
		child.begin.Composite = nil
		child.begin.MaterialGrant = nil
		startDraw := random.Draws()
		startCount := len(children)
		switch b.Structure.Kind {
		case CompositeDeep, CompositeShallow:
			child.begin.Tool = BrushDeep
			if b.Structure.Kind == CompositeShallow {
				child.begin.Tool = BrushShallow
			}
			child.begin.Water = &WaterBrush{CliffID: *b.Structure.CliffID}
			child.hasAnchor = s.hasAnchor
			beginLeaf(TerrainCompositeWaterWrite)
			wa, e := d.planWater(&child, req, random)
			if e != nil {
				return nil, e
			}
			out.waterAnchor = wa.anchor
			for n, v := range wa.stages {
				source := TerrainCompositeWaterWrite
				if n == 1 {
					source = TerrainCompositeWaterPlateau
				}
				if n == 2 {
					source = TerrainCompositeWaterCliffFlatten
				}
				a := compositeAuthorStage{source: source, outcome: TerrainCompositeApplied, points: v.points, native: v.native, work: v.work, origin: TerrainWaterOriginDeepShallow, created: wa.created, special: v.special, events: v.events, drawStart: v.drawStart, drawEnd: v.drawEnd}
				if n == 0 {
					a.cliffDelta = wa.cliffDelta
				}
				for _, ev := range wa.ensures {
					if int(ev.Stage) == n {
						a.ensures = append(a.ensures, ev)
					}
				}
				if d.compositeCapture != nil {
					a.proof, e = d.cloneCompositeSourceProof(d.compositeCapture.points, source)
					if e != nil {
						return nil, e
					}
				}
				if e = appendStage(a); e != nil {
					return nil, e
				}
			}
			d.compositeCapture = nil
		case CompositeCliff:
			child.begin.Tool = BrushCliff
			child.begin.Cliff = &CliffBrush{CliffID: *b.Structure.CliffID, Operation: *b.Structure.Operation}
			child.anchor = s.compositeStructureAnchor
			beginLeaf(TerrainCompositeCliff)
			points, anchor, ca, e := d.planCliff(&child, req, random)
			if e != nil {
				return nil, e
			}
			out.structureAnchor = anchor
			if ca != nil && (!ca.invalidTarget || len(ca.cliffDelta.Appended) > 0) {
				n, e := ca.p.nativeAfter()
				if e != nil {
					return nil, e
				}
				a := compositeAuthorStage{source: TerrainCompositeCliff, outcome: TerrainCompositeApplied, points: points, native: n, work: ca.work(), cliffDelta: ca.cliffDelta, ensures: ca.ensures, origin: TerrainWaterOriginCliffTail, created: ca.waterCreated, drawStart: startDraw, drawEnd: random.Draws()}
				if ca.invalidTarget {
					a.outcome = TerrainCompositeHeaderOnly
				}
				if t := d.specialPending; t != nil {
					a.special = t.after
					a.events = t.events
				}
				if e = finishLeaf(a); e != nil {
					return nil, e
				}
			}
		case CompositeRamp:
			child.begin.Tool = BrushRamp
			child.begin.Size = 0
			child.begin.Shape = ""
			child.begin.Ramp = &RampBrush{Entry: RampComposite, Material: &b.Material}
			child.begin.MaterialGrant = s.begin.MaterialGrant
			beginLeaf(TerrainCompositeRamp)
			points, ra, e := d.planRamp(&child, req, random)
			if e != nil {
				return nil, e
			}
			if ra != nil && !ra.core.invalidTarget {
				n, e := ra.core.p.nativeAfter()
				if e != nil {
					return nil, e
				}
				a := compositeAuthorStage{source: TerrainCompositeRamp, outcome: TerrainCompositeApplied, points: points, native: n, work: ra.work(), created: current.waterCreated, drawStart: startDraw, drawEnd: random.Draws()}
				if ra.failed {
					a.outcome = TerrainCompositeLocalRampFailure
				}
				if t := d.specialPending; t != nil {
					a.special = t.after
					a.events = t.events
				}
				if e = finishLeaf(a); e != nil {
					return nil, e
				}
			}
		}
		program = append(program, compositeProgramStep{first: uint32(startCount), count: uint32(len(children) - startCount), source: compositeStructureSource(b.Structure.Kind)})
		step++
	}
	if b.Structure.Kind != CompositeRamp && b.Material.Kind != RampKeep {
		startDraw := random.Draws()
		source := compositeMaterialSource(b.Material.Kind)
		beginLeaf(source)
		child := *s
		child.begin = s.begin
		child.begin.Composite = nil
		child.begin.CliffPrefix = nil
		child.begin.MaterialGrant = nil
		var points []TerrainPointChange
		var work cliff.TopologyWork
		var rects []cliff.MarkerRefreshRect
		var markerNative *water.NativePointView
		switch b.Material.Kind {
		case RampGround:
			child.begin.Tool = BrushTexture
			child.begin.Texture = &TextureBrush{GroundID: *b.Material.GroundID, Variation: *b.Material.Variation}
			points, e = d.planCompositeGround(&child, req, random, &work)
		case RampBlight:
			child.begin.Tool = BrushBlight
			points, e = d.planBlight(&child, req, random)
			work = d.compositeTouchedWork(s, req, false)
		case RampNothing, RampUnnothing:
			points, work, rects, markerNative, e = d.planCompositeNothing(s, req, b.Material.Kind == RampNothing)
		}
		if e != nil {
			return nil, e
		}
		n := d.pendingNative
		if n == nil {
			n = d.nativePoints
		}
		a := compositeAuthorStage{source: source, outcome: TerrainCompositeApplied, points: points, native: n, work: work, markers: rects, markerNative: markerNative, created: current.waterCreated, drawStart: startDraw, drawEnd: random.Draws()}
		if len(points) == 0 {
			a.outcome = TerrainCompositeSameValueTouched
		}
		if t := d.specialPending; t != nil {
			a.special = t.after
			a.events = t.events
		}
		count := uint32(1)
		if (source == TerrainCompositeNothing || source == TerrainCompositeUnnothing) && len(rects) == 0 && len(points) == 0 {
			count = 0
		}
		if source == TerrainCompositeGround && len(work.PrimaryDisplayChunks) == 0 && len(points) == 0 && work.AuthorAppendCount == 0 {
			count = 0
		}
		if source == TerrainCompositeBlight && len(points) == 0 && (d.compositeCapture == nil || len(d.compositeCapture.points) == 0) {
			count = 0
		}
		program = append(program, compositeProgramStep{first: uint32(len(children)), count: count, source: source})
		if count != 0 {
			if e = finishLeaf(a); e != nil {
				return nil, e
			}
		}
		step++
	}
	if b.Height != nil {
		beginLeaf(TerrainCompositeHeight)
		startDraw := random.Draws()
		child := *s
		child.begin = s.begin
		child.begin.Tool = b.Height.Tool
		child.begin.Composite = nil
		child.anchor = s.compositeHeightAnchor
		points, anchor, e := d.planBrush(&child, req, random)
		if e != nil {
			return nil, e
		}
		out.heightAnchor = anchor
		count := uint32(0)
		if len(points) > 0 || d.compositeCapture != nil && len(d.compositeCapture.points) > 0 {
			n := d.pendingNative
			if n == nil {
				n = d.nativePoints
			}
			a := compositeAuthorStage{source: TerrainCompositeHeight, outcome: TerrainCompositeApplied, height: b.Height.Tool, points: points, native: n, work: d.compositeTouchedWork(s, req, false), created: current.waterCreated, drawStart: startDraw, drawEnd: random.Draws()}
			if t := d.specialPending; t != nil {
				a.special = t.after
				a.events = t.events
			}
			if e = finishLeaf(a); e != nil {
				return nil, e
			}
			count = 1
		}
		program = append(program, compositeProgramStep{first: uint32(len(children)) - count, count: count, source: TerrainCompositeHeight})
		step++
	}
	d.compositeCapture = nil
	if len(children) == 0 {
		d.pendingNative = startNative
		return out, nil
	}
	root, e := d.finishComposite(meta, s, req, startRuntime, startNative, children, stageInfos, program, authored, random.Draws())
	if e != nil {
		return nil, e
	}
	if !root.info.AuthorChanged {
		// 作者核和CRT已完成；净零只以固定作者prefix重封共同Next。
		loan := terrainPlanMetadata(root) + compositeProofMetadata(root.composite)
		if loan > ^uint64(0)-d.batchRetained {
			return nil, ErrHistoryBudget
		}
		d.batchRetained += loan
		d.terrainRuntime = startRuntime
		d.nativePoints = startNative
		d.pathing = startPath
		d.terrain.GroundIDs = startGround
		d.terrain.CliffIDs = startCliff
		root, combinedPath, e = d.replanCompositeNetZero(meta, s, req, authored, program, startRuntime, startNative, startPath, random.Draws())
		if e != nil {
			return nil, e
		}
	}
	out.terrain = root
	out.path = combinedPath
	out.points = fromCliffChanges(root.changes, int(d.terrain.Width))
	d.pendingNative = root.nativeAfter
	return out, nil
}

func compositeStructureSource(k CompositeStructureKind) TerrainCompositeSource {
	switch k {
	case CompositeCliff:
		return TerrainCompositeCliff
	case CompositeRamp:
		return TerrainCompositeRamp
	default:
		return TerrainCompositeWaterWrite
	}
}
func compositeMaterialSource(k RampMaterialKind) TerrainCompositeSource {
	switch k {
	case RampGround:
		return TerrainCompositeGround
	case RampBlight:
		return TerrainCompositeBlight
	case RampNothing:
		return TerrainCompositeNothing
	default:
		return TerrainCompositeUnnothing
	}
}

func (d *Document) compositeTouchedWork(s *brushSession, req BrushStamp, offset bool) cliff.TopologyWork {
	w, h := int(d.terrain.Width), int(d.terrain.Height)
	world := req.World
	if offset {
		world[0] = float64(float32(world[0]) - 64)
		world[1] = float64(float32(world[1]) - 64)
	}
	x, ok := brushPointIndex(world[0], d.terrain.CenterX, w)
	y, oy := brushPointIndex(world[1], d.terrain.CenterY, h)
	work := cliff.TopologyWork{TraceKey: cliff.Key(sha256.Sum256([]byte("R25/CompositeActualTouch/1"))), GroundIDs: d.terrainRuntime.surface.GroundIDs()}
	if !ok || !oy {
		return work
	}
	var selected []TerrainPointChange
	size := int(s.begin.Size)
	for c := max(0, x-size+1); c <= min(w-1, x+size-1); c++ {
		for r := max(0, y-size+1); r <= min(h-1, y+size-1); r++ {
			if s.begin.Shape == BrushCircle && size > 1 && (c-x)*(c-x)+(r-y)*(r-y) > (size-1)*(size-1) {
				continue
			}
			selected = append(selected, TerrainPointChange{X: c, Y: r})
			work.QualificationPoints = append(work.QualificationPoints, cliff.PointID(r*w+c))
		}
	}
	for _, q := range pointChunks(selected, w, h) {
		work.PrimaryDisplayChunks = append(work.PrimaryDisplayChunks, cliff.ChunkID(q[1]*((w+2)/4)+q[0]))
	}
	return work
}

func (d *Document) planCompositeGround(s *brushSession, req BrushStamp, random *kkwerand.Transaction, work *cliff.TopologyWork) ([]TerrainPointChange, error) {
	id := s.begin.Texture.GroundID
	palette := append([][4]byte(nil), d.terrain.GroundIDs...)
	index := -1
	for n, v := range palette {
		if v == id {
			index = n
			break
		}
	}
	appendCount := uint32(0)
	if index < 0 {
		index = len(palette)
		palette = append(palette, id)
		appendCount = 1
	}
	// 仅私有组合入口走fullN；旧textureIndex的低4位资格保持。
	d.compositeGroundIndex = &index
	defer func() { d.compositeGroundIndex = nil }()
	points, e := d.planTexture(s, req, random)
	if e != nil {
		return nil, e
	}
	*work = d.compositeTouchedWork(s, req, false)
	if d.compositeCapture != nil {
		work.PrimaryDisplayChunks = append([]cliff.ChunkID(nil), d.compositeCapture.touchChunks...)
	}
	work.GroundIDs = make([]cliff.FourCC, len(palette))
	for n, id := range palette {
		work.GroundIDs[n] = cliff.FourCC(id)
	}
	work.AuthorAppendCount = appendCount
	return points, nil
}

func (d *Document) planCompositeNothing(s *brushSession, req BrushStamp, nothing bool) ([]TerrainPointChange, cliff.TopologyWork, []cliff.MarkerRefreshRect, *water.NativePointView, error) {
	w, h := int(d.terrain.Width), int(d.terrain.Height)
	x, ok := brushPointIndex(float64(float32(req.World[0])-64), d.terrain.CenterX, w)
	y, oy := brushPointIndex(float64(float32(req.World[1])-64), d.terrain.CenterY, h)
	if !ok || !oy {
		return nil, cliff.TopologyWork{}, nil, nil, ErrInvalidEdit
	}
	a := d.newCliffAuthor(nil, -1, nil)
	a.trace.Write([]byte("R25/55EE30/NOTH/1"))
	size := int(s.begin.Size)
	set := nothing != req.Shift
	x0, x1, y0, y1 := max(0, x-size+1), min(w-1, x+size-1), max(0, y-size+1), min(h-1, y+size-1)
	for c := x0; c <= x1; c++ {
		for r := y0; r <= y1; r++ {
			record, e := a.p.record(r*w + c)
			if e != nil {
				return nil, cliff.TopologyWork{}, nil, nil, e
			}
			if record.KnownMask[3]&1 == 0 {
				return nil, cliff.TopologyWork{}, nil, nil, &water.NativePointUnknownError{Slot: uint32(r*w + c), Required: [7]uint32{0, 0, 0, 1}, KnownMask: record.KnownMask}
			}
			if record.Words[3]&1 != 0 {
				continue
			}
			if s.begin.Shape == BrushCircle && size > 1 && (c-x)*(c-x)+(r-y)*(r-y) > (size-1)*(size-1) {
				continue
			}
			v := a.point(c, r)
			if set {
				v[4] |= 0x80
			} else {
				v[4] &^= 0x80
			}
			a.write(c, r, v, true)
			target := int(record.Words[1] & 0x3ffff)
			a.primaryAt(target%w, target/w)
		}
	}
	read, e := a.p.nativeAfter()
	if e != nil {
		return nil, cliff.TopologyWork{}, nil, nil, e
	}
	var rects []cliff.MarkerRefreshRect
	cw := uint32((w + 2) / 4)
	for _, id := range a.primary {
		c, r := uint32(id)%cw*4, uint32(id)/cw*4
		rect, e := cliff.NormalizeMarkerRefresh(uint32(w-1), uint32(h-1), [4]int64{int64(r), int64(c), int64(min(r+4, uint32(h-1))), int64(min(c+4, uint32(w-1)))})
		if e != nil {
			return nil, cliff.TopologyWork{}, nil, nil, e
		}
		rects = append(rects, rect)
	}
	// 立即marker读取发生在55F1D0/5EE2A0/5E88F0尾之前；暖态不可拿末根替代。
	k := newTerrainPathingKernel(&a.p, d.pathing)
	a.chunkPoints(a.primary, func(c, r int) {
		v := a.point(c, r)
		if v[4]&0x20 != 0 && !k.canBlight(c, r) {
			v[4] &^= 0x20
			func() { defer a.compositeRole(TerrainCompositeBlightCleanup)(); a.write(c, r, v, false) }()
		}
	})
	a.clearSpecial()
	points := a.p.changes()
	if a.err != nil {
		return nil, cliff.TopologyWork{}, nil, nil, a.err
	}
	if a.p.err != nil {
		return nil, cliff.TopologyWork{}, nil, nil, a.p.err
	}
	work := a.work()
	return points, work, rects, read, nil
}
