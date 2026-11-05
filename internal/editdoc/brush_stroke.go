package editdoc

import (
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/water"
)

// BrushStrokePoint是一笔中的一次stamp；Sequence由点列下标决定。
type BrushStrokePoint struct {
	World [2]float64
	Shift bool `json:"Shift,omitempty"`
}

// BrushStroke是一次调用完成的整笔：笔刷参数同BrushBegin（无StrokeID，手势身份即命令ID），加有序点列。
type BrushStroke struct {
	Composite *CompositeBrush `json:"Composite,omitempty"`
	Water     *WaterBrush     `json:"Water,omitempty"`
	Tool      BrushTool
	Size      uint8      `json:"Size,omitempty"`
	Shape     BrushShape `json:"Shape,omitempty"`
	RulesID   string
	Texture   *TextureBrush `json:"Texture,omitempty"`
	Cliff     *CliffBrush   `json:"Cliff,omitempty"`
	Ramp      *RampBrush    `json:"Ramp,omitempty"`
	Points    []BrushStrokePoint
}

const BrushStrokeMaxPoints = 256

func (s BrushStroke) Begin(strokeID string) BrushBegin {
	return BrushBegin{Composite: s.Composite, Water: s.Water, StrokeID: strokeID, Tool: s.Tool, Size: s.Size, Shape: s.Shape, RulesID: s.RulesID, Texture: s.Texture, Cliff: s.Cliff, Ramp: s.Ramp}
}

// brushStrokeBatch保存整笔开始前会被begin/stamp/end原地改写的全部作者状态；
// 中途失败时按它回到笔前，成功时丢弃。不可变对象（Surface/Blight/Native/目录）只记指针。
type brushStrokeBatch struct {
	fingerprint                  [32]byte
	revision                     uint64
	cursor                       int
	redo                         []historyEntry
	historyUsed                  int64
	budget                       historyBudgetState
	free, regionFree, cameraFree int
	unitFree                     int
	runtime                      *terrainRuntime
	runtimeValue                 terrainRuntime
	pathing                      *pathingState
	pathingValue                 pathingState
	native                       *water.NativePointView
	groundIDs, cliffIDs          [][4]byte
	brushRules                   *BrushRules
	cliffCatalog                 cliff.Key
	blightGround                 byte
	specialCanonical             bool
}

// BeginBrushStroke只做幂等/CAS检查并保存笔前状态；随后的begin/stamp/end照常执行，
// 但不各自留memo、不各自发布State，直到CommitBrushStroke或AbortBrushStroke。
func (d *Document) BeginBrushStroke(meta Meta, request BrushStroke) (BrushReceipt, bool, error) {
	if err := d.lockWrite(); err != nil {
		return BrushReceipt{}, false, err
	}
	defer d.unlockWrite()
	receipt, f, replay, err := d.beginBrushCommand(meta, 'k', request)
	if err != nil || replay {
		return receipt, replay, err
	}
	if d.stroke != nil || d.strokeBatch != nil {
		return BrushReceipt{}, false, ErrStrokeActive
	}
	b := &brushStrokeBatch{fingerprint: f, revision: d.revision, cursor: d.cursor, historyUsed: d.historyUsed, budget: d.historyBudget,
		free: len(d.free), regionFree: len(d.regions.free), cameraFree: len(d.cameras.free), unitFree: len(d.units.table.free),
		runtime: d.terrainRuntime, pathing: d.pathing, native: d.nativePoints, groundIDs: d.terrain.GroundIDs, cliffIDs: d.terrain.CliffIDs,
		brushRules: d.brushRules, blightGround: d.blightGround, specialCanonical: d.specialCanonical}
	b.redo = append([]historyEntry(nil), d.history[d.cursor:]...)
	if d.terrainRuntime != nil {
		b.runtimeValue = *d.terrainRuntime
	}
	if d.pathing != nil {
		b.pathingValue = *d.pathing
		b.pathingValue.pages = append([][]pathingCell(nil), d.pathing.pages...)
	}
	if d.brushRules != nil && d.brushRules.Cliff != nil {
		b.cliffCatalog = d.brushRules.Cliff.CatalogKey
	}
	d.strokeBatch = b
	return receipt, false, nil
}

// CommitBrushStroke在End成功后登记整笔memo并一次发布State。
func (d *Document) CommitBrushStroke(meta Meta, end BrushReceipt) (BrushReceipt, error) {
	if err := d.lockWrite(); err != nil {
		return BrushReceipt{}, err
	}
	defer d.unlockWrite()
	b := d.strokeBatch
	d.strokeBatch = nil
	end.Change = ChangeSet{DocID: d.id, CommandID: meta.CommandID, BaseRevision: b.revision, Revision: d.revision, Noop: d.revision == b.revision}
	d.rememberBrush(end, b.fingerprint)
	d.publishState()
	return end, nil
}

// AbortBrushStroke把已执行的begin/stamp按保存的笔前状态逐项退回：作者点、Z跟随、
// 派生寻路页、运行时指针、调色板、被丢弃的Redo分支、历史预算与revision；不进历史、不留memo。
func (d *Document) AbortBrushStroke() error {
	if err := d.lockWrite(); err != nil {
		return err
	}
	defer d.unlockWrite()
	b := d.strokeBatch
	d.strokeBatch = nil
	if s := d.stroke; s != nil {
		for _, change := range s.points {
			change.Before, change.After = change.After, change.Before
			d.setPoint(change)
			if r := d.terrainRuntime; r != nil {
				if index := change.Y*int(d.terrain.Width) + change.X; index < len(r.author) {
					r.author[index] = change.After
				}
			}
		}
		for _, change := range s.follow {
			d.setPlacement(change.Before)
		}
	}
	d.terrainRuntime = b.runtime
	if b.runtime != nil {
		*b.runtime = b.runtimeValue
	}
	d.pathing = b.pathing
	if b.pathing != nil {
		*b.pathing = b.pathingValue
	}
	d.nativePoints = b.native
	d.terrain.GroundIDs, d.terrain.CliffIDs = b.groundIDs, b.cliffIDs
	d.brushRules, d.blightGround, d.specialCanonical = b.brushRules, b.blightGround, b.specialCanonical
	if b.brushRules != nil && b.brushRules.Cliff != nil {
		b.brushRules.Cliff.CatalogKey = b.cliffCatalog
	}
	// 首个有变化的stamp会丢弃笔前Redo分支；按原序接回并恢复引用计数与空闲槽。
	if len(b.redo) > 0 && len(d.history) == b.cursor {
		for _, entry := range b.redo {
			d.history = append(d.history, entry)
			d.retainHistory(entry)
		}
		d.free = d.free[:b.free]
		d.regions.free = d.regions.free[:b.regionFree]
		d.cameras.free = d.cameras.free[:b.cameraFree]
		d.units.table.free = d.units.table.free[:b.unitFree]
	}
	d.historyUsed = b.historyUsed
	epoch := d.historyBudget.epoch
	d.historyBudget = b.budget
	d.historyBudget.epoch = epoch
	d.revision = b.revision
	d.stroke = nil
	d.publishState()
	return nil
}
