package editdoc

import (
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"math"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/kkwerand"
	"terrainstudiokaijuv3/internal/war3/special"
	"terrainstudiokaijuv3/internal/war3/water"
)

type waterBrushAnchor struct {
	layer         int
	ground, water float32
}
type waterAuthorStage struct {
	drawStart, drawEnd uint64
	special            *special.Definition
	events             []specialTraceEvent
	points             []TerrainPointChange
	native             *water.NativePointView
	work               cliff.TopologyWork
	trace              [32]byte
	pathing            []cliff.ChunkID
}
type waterAuthor struct {
	stages     []waterAuthorStage
	anchor     waterBrushAnchor
	cliffDelta TerrainCliffPaletteDelta
	ensures    []TerrainWaterEnsure
	created    bool
	typ        int
	draws      uint64
	points     []TerrainPointChange
}

func nativeBrushInt(v float64) (int, error) {
	if math.IsNaN(v) || math.IsInf(v, 0) || v < math.MinInt32 || v >= 2147483648 {
		return 0, ErrUnsupported
	}
	return int(math.Trunc(v)), nil
}
func (a *cliffAuthor) ground(x, y int) float32 {
	if a.err != nil {
		return 0
	}
	w, h := uint32(a.p.d.terrain.Width), uint32(a.p.d.terrain.Height)
	g := a.p.d.brushRules.Cliff.Height.Ground()
	if a.p.nativeBase() != nil {
		z, e := g.GroundHeightRecords(w, h, uint32(y)*w+uint32(x), func(i uint32) (water.NativePointRecord, error) {
			a.step('g', int(i))
			a.reads[cliff.PointID(i)] = true
			return a.p.record(int(i))
		})
		if e != nil {
			a.err = e
		}
		return z
	}
	k := newTerrainPathingKernel(&a.p, a.p.d.pathing)
	return float32(k.visualHeight(x, y))
}
func (a *cliffAuthor) waterDefinition() *TerrainWaterBinding {
	if a.p.d.terrainRuntime == nil {
		return nil
	}
	return a.p.d.terrainRuntime.water
}
func (a *cliffAuthor) ensureWater(site TerrainWaterEnsureSite, x, y int) {
	before := a.waterCreated
	if !before {
		var unknown error
		w, h := int(a.p.d.terrain.Width), int(a.p.d.terrain.Height)
		for i := 0; i < w*h; i++ {
			a.step('e', i)
			p := a.p.project(i, [7]byte{0, 0, 0, 0, 0x40})
			if a.p.err != nil {
				if errors.Is(a.p.err, water.ErrNativePointUnknown) {
					if unknown == nil {
						unknown = a.p.err
					}
					a.p.err = nil
					continue
				}
				a.err = a.p.err
				return
			}
			if p[4]&0x40 != 0 {
				a.waterCreated = true
				break
			}
		}
		if !a.waterCreated && unknown != nil {
			a.err = unknown
			return
		}
	}
	a.ensures = append(a.ensures, TerrainWaterEnsure{Ordinal: a.steps, Site: site, SourceSlot: uint32(y*int(a.p.d.terrain.Width) + x), HasSourceSlot: site == TerrainWaterEnsureRepair, BeforeCreated: before, AfterCreated: a.waterCreated})
}
func (a *cliffAuthor) wetMinimum(x, y int) int {
	b := a.waterDefinition()
	if b == nil || !a.p.d.brushRules.EnforceWaterLimits {
		return 0
	}
	q := a.point(x, y)
	if q[4]&0x40 == 0 {
		return 0
	}
	z := float32(float64(binary.LittleEndian.Uint16(q[2:4])&0x3fff)*.25 - 2048 + float64(b.HeightOffset))
	n, e := nativeBrushInt((float64(a.ground(x, y)) - float64(z)) / 128)
	if e != nil {
		a.err = e
		return 0
	}
	return max(0, int(q[6]&15)-(n+2))
}
func (a *cliffAuthor) repairWater(x, y int) {
	defer a.compositeRole(TerrainCompositeCliffRepair)()
	if a.err != nil || !a.p.d.brushRules.EnforceWaterLimits {
		return
	}
	b := a.waterDefinition()
	if b == nil {
		return
	}
	q := a.point(x, y)
	g := a.ground(x, y)
	w, h := int(a.p.d.terrain.Width), int(a.p.d.terrain.Height)
	raw := func(p [7]byte) float64 { return float64(binary.LittleEndian.Uint16(p[2:4])&0x3fff)*.25 - 2048 }
	if q[4]&0x40 != 0 {
		clearFlag := a.waterCreated && raw(q)+float64(b.HeightOffset) < float64(g)
		if !clearFlag {
			z := raw(q)
			for nx := max(0, x-1); nx <= min(w-1, x+1); nx++ {
				for ny := max(0, y-1); ny <= min(h-1, y+1); ny++ {
					p := a.point(nx, ny)
					if p[4]&0x40 != 0 && math.Abs(raw(p)-z) >= math.Ldexp(1, -22) {
						clearFlag = true
					}
				}
			}
		}
		if clearFlag {
			q[4] &^= 0x40
			a.write(x, y, q, true)
		}
		return
	}
	var z float64
	found := false
outer:
	for nx := max(0, x-1); nx <= min(w-1, x+1); nx++ {
		for ny := max(0, y-1); ny <= min(h-1, y+1); ny++ {
			p := a.point(nx, ny)
			if p[4]&0x40 != 0 {
				z = raw(p)
				found = true
				break outer
			}
		}
	}
	if !found {
		return
	}
	a.ensureWater(TerrainWaterEnsureRepair, x, y)
	if a.err != nil {
		return
	}
	v, e := nativeBrushInt((z + 2048) * 4)
	if e != nil {
		a.err = e
		return
	}
	waterRaw := uint16(uint32(v) & 0x3fff)
	q[2], q[3] = byte(waterRaw), q[3]&0xc0|byte(waterRaw>>8)
	if z+float64(b.HeightOffset) > float64(g) {
		n, e := nativeBrushInt((z + float64(b.HeightOffset) - float64(g)) / 128)
		if e != nil {
			a.err = e
			return
		}
		layer := max(0, min(a.maxLayer, int(q[6]&15)+n+1))
		q[6] = q[6]&0xf0 | byte(layer)
		if a.typ != -1 {
			q[6] = byte(a.typ<<4) | byte(layer)
		}
		id := y*w + x
		a.stamps[id] = 1
		a.p.setStamp(id, 1)
	}
	a.write(x, y, q, true)
}
func (a *cliffAuthor) clearInvalidRamps() {
	defer a.compositeRole(TerrainCompositeCliffRepair)()
	a.chunkPoints(a.primary, func(x, y int) {
		q := a.point(x, y)
		if q[4]&0x10 == 0 {
			return
		}
		k := newTerrainPathingKernel(&a.p, a.p.d.pathing)
		participates := false
		for nx := x - 1; nx <= x; nx++ {
			for ny := y - 1; ny <= y; ny++ {
				if nx < 0 || ny < 0 || !a.valid(nx+1, ny+1) {
					continue
				}
				any, _ := k.isRampTile(nx, ny)
				participates = participates || any
			}
		}
		if !participates {
			q[4] &^= 0x10
			a.write(x, y, q, true)
		}
	})
}

func (d *Document) planWater(s *brushSession, req BrushStamp, random *kkwerand.Transaction) (*waterAuthor, error) {
	if c := d.compositeCapture; c != nil {
		c.source = TerrainCompositeWaterWrite
		c.origin = TerrainWaterOriginDeepShallow
	}
	d.nativeHeld[0] = d.nativePoints
	startDraw := random.Draws()
	d.nativeHeldCount = 1
	r := d.terrainRuntime
	if r == nil || r.water == nil || d.nativePoints == nil || s.begin.Water == nil {
		return nil, ErrUnsupported
	}
	typ, delta, e := d.cliffCandidate(s.begin.Water.CliffID, s.begin.CliffPrefix)
	if e != nil {
		return nil, e
	}
	w, h := int(d.terrain.Width), int(d.terrain.Height)
	cx, ok := brushPointIndex(req.World[0], d.terrain.CenterX, w)
	cy, oy := brushPointIndex(req.World[1], d.terrain.CenterY, h)
	if !ok || !oy {
		return nil, ErrInvalidEdit
	}
	a := d.newCliffAuthor(random, typ, nil)
	a.waterCreated = r.waterCreated
	anchor := s.waterAnchor
	if !s.hasAnchor {
		q := a.point(cx, cy)
		ground := a.ground(cx, cy)
		anchor.ground = float32(rawHeight(q))
		anchor.water = ground
		offset := -1
		if s.begin.Tool == BrushDeep {
			offset = -2
		}
		if q[4]&0x40 != 0 {
			anchor.water = float32(float64(binary.LittleEndian.Uint16(q[2:4])&0x3fff)*.25 - 2048)
			z := float64(anchor.water) + float64(r.water.HeightOffset)
			if s.begin.Tool == BrushDeep {
				z -= float64(r.water.DeepLevel)
			}
			offset, e = nativeBrushInt((z - float64(ground)) / 128)
			if e != nil {
				return nil, e
			}
			if float64(ground) > z {
				offset--
			}
		}
		anchor.layer = int(q[6]&15) + offset
	}
	if a.err != nil {
		return nil, a.err
	}
	out := &waterAuthor{anchor: anchor, cliffDelta: delta, typ: typ}
	size := int(s.begin.Size)
	v, e := nativeBrushInt((float64(anchor.water) + 2048) * 4)
	if e != nil {
		return nil, e
	}
	raw := uint16(uint32(v) & 0x3fff)
	for x := max(0, cx-size+1); x <= min(w-1, cx+size-1); x++ {
		for y := max(0, cy-size+1); y <= min(h-1, cy+size-1); y++ {
			dx, dy := x-cx, y-cy
			if s.begin.Shape == BrushCircle && size > 1 && dx*dx+dy*dy > (size-1)*(size-1) {
				continue
			}
			q := a.point(x, y)
			q[2], q[3] = byte(raw), q[3]&0xc0|byte(raw>>8)
			q[4] |= 0x40
			a.write(x, y, q, true)
			a.primaryAt(x, y)
		}
	}
	a.ensureWater(TerrainWaterEnsureMain, cx, cy)
	if a.err != nil || a.p.err != nil {
		if a.err != nil {
			return nil, a.err
		}
		return nil, a.p.err
	}
	first := a.p.changes()
	n, e := a.p.nativeAfter()
	if e != nil {
		return nil, e
	}
	work := a.work()
	work.PrimaryDisplayChunks = nil
	work.Water = true
	out.stages = append(out.stages, waterAuthorStage{points: first, native: n, work: work, trace: [32]byte(work.TraceKey), drawStart: startDraw, drawEnd: random.Draws()})
	if t := d.specialPending; t != nil {
		out.stages[len(out.stages)-1].special = t.after
	}
	for _, ev := range a.ensures {
		out.ensures = append(out.ensures, ev)
	}
	out.created = a.waterCreated
	d.nativeHeld[1] = n
	d.nativeHeldCount = 2
	// 内部plateau固定sample0/reverse0，size可达10，不受公网size8门影响。
	if c := d.compositeCapture; c != nil {
		c.source = TerrainCompositeWaterPlateau
	}
	plateau := *s
	plateau.begin = s.begin
	plateau.begin.Tool = BrushPlateau
	plateau.begin.Size = s.begin.Size + 2
	plateau.begin.Water = nil
	plateau.hasAnchor = true
	plateau.anchor = float64(anchor.ground)
	oldNative := d.pendingInputNative
	d.pendingInputNative = n
	if t := d.specialPending; t != nil {
		if e := t.registerPointGroup(); e != nil {
			d.pendingInputNative = oldNative
			return nil, e
		}
	}
	points, _, e := d.planBrush(&plateau, BrushStamp{StrokeID: req.StrokeID, Sequence: req.Sequence, World: req.World}, nil)
	d.pendingInputNative = oldNative
	if e != nil {
		return nil, e
	}
	if d.pendingNativeErr != nil {
		return nil, d.pendingNativeErr
	}
	plateauNative := d.pendingNative
	if plateauNative == nil {
		plateauNative = n
	}
	d.nativeHeld[2] = plateauNative
	d.nativeHeldCount = 3
	ph := d.newCliffAuthor(nil, typ, plateauNative)
	ps := int(plateau.begin.Size)
	for x := max(0, cx-ps+1); x <= min(w-1, cx+ps-1); x++ {
		for y := max(0, cy-ps+1); y <= min(h-1, cy+ps-1); y++ {
			dx, dy := x-cx, y-cy
			if plateau.begin.Shape == BrushCircle && ps > 1 && dx*dx+dy*dy > (ps-1)*(ps-1) {
				continue
			}
			ph.primaryAt(x, y)
		}
	}
	for _, xy := range pointChunks(points, w, h) {
		ph.height[cliff.ChunkID(xy[1]*((w+2)/4)+xy[0])] = true
	}
	pw := ph.work()
	pathingChunks := append([]cliff.ChunkID(nil), ph.primary...)
	pw.PrimaryDisplayChunks = nil
	pw.Water = true
	out.stages = append(out.stages, waterAuthorStage{points: points, native: plateauNative, work: pw, trace: [32]byte(pw.TraceKey), pathing: pathingChunks, drawStart: random.Draws(), drawEnd: random.Draws()})
	if t := d.specialPending; t != nil {
		out.stages[len(out.stages)-1].special = t.after
	}
	child := *s
	child.begin = s.begin
	child.begin.Tool = BrushCliff
	child.begin.Water = nil
	child.begin.Cliff = &CliffBrush{CliffID: s.begin.Water.CliffID, Operation: CliffFlatten}
	child.hasAnchor = true
	child.anchor = float64(anchor.layer)
	if t := d.specialPending; t != nil {
		if e := t.registerPointGroup(); e != nil {
			return nil, e
		}
	}
	if c := d.compositeCapture; c != nil {
		c.source = TerrainCompositeWaterCliffFlatten
	}
	cliffPoints, _, ca, e := d.planCliffAt(&child, req, random, typ, plateauNative, out.created)
	if e != nil {
		return nil, e
	}
	if ca != nil && !ca.invalidTarget {
		cw := ca.work()
		cw.Water = true
		cn, e := ca.p.nativeAfter()
		if e != nil {
			return nil, e
		}
		out.stages = append(out.stages, waterAuthorStage{points: cliffPoints, native: cn, work: cw, trace: [32]byte(cw.TraceKey), drawStart: startDraw, drawEnd: random.Draws()})
		if t := d.specialPending; t != nil {
			out.stages[len(out.stages)-1].special = t.after
			out.stages[len(out.stages)-1].events = t.events
		}
		for _, ev := range ca.ensures {
			ev.Stage = 2
			out.ensures = append(out.ensures, ev)
		}
		out.created = ca.waterCreated
		out.draws = ca.draws
		d.nativeHeld[3] = cn
		d.nativeHeldCount = 4
	}
	final := out.stages[len(out.stages)-1].native
	net := pointPlan{d: d, native: d.nativePoints, values: map[int][7]byte{}}
	for _, stage := range out.stages {
		for _, p := range stage.points {
			slot := p.Y*w + p.X
			v, e := final.AuthorPoint(uint32(slot))
			if e != nil {
				return nil, e
			}
			net.values[slot] = v
		}
	}
	out.points = net.changes()
	d.pendingNative = final
	d.pendingNativeErr = net.err
	if net.err != nil {
		return nil, net.err
	}
	return out, nil
}

func (d *Document) newCliffAuthor(random *kkwerand.Transaction, typ int, native *water.NativePointView) *cliffAuthor {
	a := &cliffAuthor{p: pointPlan{d: d, native: native, values: map[int][7]byte{}}, random: random, typ: typ, maxLayer: int(d.brushRules.Cliff.Height.Info().MaxLayer), stamps: map[int]byte{}, primarySet: map[cliff.ChunkID]bool{}, dirty: map[cliff.ChunkID]bool{}, height: map[cliff.ChunkID]bool{}, reads: map[cliff.PointID]bool{}, pathing: map[cliff.PointID]bool{}, trace: sha256.New()}
	a.trace.Write([]byte("R14/NativeAuthor/1"))
	if d.specialPending != nil {
		a.p.before = a.p.nativeBase()
	}
	if d.terrainRuntime != nil {
		a.waterCreated = d.terrainRuntime.waterCreated
	}
	return a
}
