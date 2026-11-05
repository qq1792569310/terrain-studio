package editdoc

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"unsafe"

	"terrainstudiokaijuv3/internal/war3/cliff"
)

// 完整Master不随当前palette增长而换源；所有资源键来自C已准备正文。
type GroundMaterialRule struct {
	ID                                           [4]byte
	Buildable, Walkable, Flyable, BlightPriority int32
	SourceKey, ObjectKey, TextureKey, ProfileKey [32]byte
}

type MaterialUniverseInput struct {
	RulesID       string
	SourceKey     [32]byte
	Rows          []GroundMaterialRule
	MaxOwnedBytes uint64
}

type MaterialUniverseInfo struct {
	Key, SourceKey [32]byte
	RulesID        string
	MaterialCount  uint32
	OwnedBytes     uint64
}

type MaterialUniverse struct {
	info  MaterialUniverseInfo
	rows  []GroundMaterialRule
	index map[[4]byte]uint32
}

func NewMaterialUniverse(in MaterialUniverseInput) (*MaterialUniverse, error) {
	if in.RulesID == "" || in.SourceKey == ([32]byte{}) || len(in.Rows) == 0 || uint64(len(in.Rows)) > uint64(^uint32(0)) || in.MaxOwnedBytes == 0 || in.MaxOwnedBytes > cliff.CatalogBudgetBytes {
		return nil, fmt.Errorf("%w：完整材质目录来源或预算无效", ErrInvalidEdit)
	}
	owned := uint64(unsafe.Sizeof(MaterialUniverse{})) + uint64(len(in.RulesID)) + uint64(len(in.Rows))*(uint64(unsafe.Sizeof(GroundMaterialRule{}))+48)
	if owned > in.MaxOwnedBytes {
		return nil, ErrHistoryBudget
	}
	u := &MaterialUniverse{rows: append([]GroundMaterialRule(nil), in.Rows...), index: make(map[[4]byte]uint32, len(in.Rows))}
	h := sha256.New()
	h.Write([]byte("R11/MaterialUniverse/1"))
	h.Write([]byte(in.RulesID))
	h.Write(in.SourceKey[:])
	for i, row := range u.rows {
		if row.ID == ([4]byte{}) || row.SourceKey == ([32]byte{}) || row.ObjectKey == ([32]byte{}) || row.TextureKey == ([32]byte{}) || row.ProfileKey == ([32]byte{}) {
			return nil, fmt.Errorf("%w：材质目录第%d行未完整准备", ErrInvalidEdit, i)
		}
		if _, exists := u.index[row.ID]; exists {
			return nil, fmt.Errorf("%w：完整Master精确ID重复", ErrInvalidEdit)
		}
		u.index[row.ID] = uint32(i)
		h.Write(row.ID[:])
		for _, n := range []int32{row.Buildable, row.Walkable, row.Flyable, row.BlightPriority} {
			h.Write(binary.LittleEndian.AppendUint32(nil, uint32(n)))
		}
		for _, k := range [][32]byte{row.SourceKey, row.ObjectKey, row.TextureKey, row.ProfileKey} {
			h.Write(k[:])
		}
	}
	u.info = MaterialUniverseInfo{SourceKey: in.SourceKey, RulesID: in.RulesID, MaterialCount: uint32(len(u.rows)), OwnedBytes: owned}
	copy(u.info.Key[:], h.Sum(nil))
	return u, nil
}

func (u *MaterialUniverse) Info() MaterialUniverseInfo {
	if u == nil {
		return MaterialUniverseInfo{}
	}
	return u.info
}

func (u *MaterialUniverse) Rows() []GroundMaterialRule {
	if u == nil {
		return nil
	}
	return append([]GroundMaterialRule(nil), u.rows...)
}

func (u *MaterialUniverse) Rule(id [4]byte) (GroundMaterialRule, bool) {
	if u == nil {
		return GroundMaterialRule{}, false
	}
	i, ok := u.index[id]
	if !ok {
		return GroundMaterialRule{}, false
	}
	return u.rows[i], true
}

type TerrainMaterialGrantInfo struct {
	DocID, RulesID                               string
	UniverseKey, BeforePaletteKey                [32]byte
	GroundID                                     [4]byte
	SourceKey, ObjectKey, TextureKey, ProfileKey [32]byte
}

// 不导出可写授权正文；外部只能借用不可变指针或取得自有Info值。
type TerrainMaterialGrant struct {
	universe *MaterialUniverse
	info     TerrainMaterialGrantInfo
}

func (u *MaterialUniverse) Grant(docID string, beforePalette cliff.Key, id [4]byte) (*TerrainMaterialGrant, error) {
	row, ok := u.Rule(id)
	if !ok || docID == "" || beforePalette == (cliff.Key{}) {
		return nil, fmt.Errorf("%w：材质授信未命中完整冷目录或前驱", ErrInvalidEdit)
	}
	return &TerrainMaterialGrant{universe: u, info: TerrainMaterialGrantInfo{DocID: docID, RulesID: u.info.RulesID, UniverseKey: u.info.Key, BeforePaletteKey: beforePalette, GroundID: id, SourceKey: row.SourceKey, ObjectKey: row.ObjectKey, TextureKey: row.TextureKey, ProfileKey: row.ProfileKey}}, nil
}

func (g *TerrainMaterialGrant) Info() TerrainMaterialGrantInfo {
	if g == nil {
		return TerrainMaterialGrantInfo{}
	}
	return g.info
}

type PaletteAppendReason uint8

const (
	PaletteAppendAuthor PaletteAppendReason = iota + 1
	PaletteAppendDisplay
)

type TerrainPaletteAppend struct {
	FullIndex                                    uint32
	GroundID                                     [4]byte
	Reason                                       PaletteAppendReason
	SourceKey, ObjectKey, TextureKey, ProfileKey [32]byte
}

type TerrainPaletteDelta struct {
	UniverseKey, BeforePaletteKey, AfterPaletteKey [32]byte
	BeforeCount                                    uint32
	AfterGroundIDs                                 [][4]byte
	Appended                                       []TerrainPaletteAppend
	Grants                                         []*TerrainMaterialGrant
	// Rewrite：作者「修改地形设置」整表替换/删除；AfterGroundIDs不是旧表前缀加追加，Appended/Grants为空。
	Rewrite bool
}

type TerrainPaletteSnapshot struct {
	DocID, RulesID                 string
	Revision                       uint64
	UniverseKey, CurrentPaletteKey [32]byte
	GroundIDs                      [][4]byte
	// CliffGroundTiles：当前崖型的GroundTile/UpperTile，terrain.palette不能替换或删除这些行。
	CliffGroundTiles map[[4]byte]bool
}

// 只拒typed ordinary的原整数哨兵，精确字节无大小写或字符集归一。
func RampGroundReserved(id [4]byte) bool {
	switch binary.LittleEndian.Uint32(id[:]) {
	case 0x424c4947, 0x4e4f5448, 0x4e4f5452, 0xdeadbeef:
		return true
	}
	return false
}

func terrainPaletteKey(ids [][4]byte) cliff.Key {
	h := sha256.New()
	h.Write([]byte("R11/Palette/1"))
	h.Write(binary.LittleEndian.AppendUint32(nil, uint32(len(ids))))
	for _, id := range ids {
		h.Write(id[:])
	}
	var key cliff.Key
	copy(key[:], h.Sum(nil))
	return key
}

func TerrainPaletteKey(ids [][4]byte) cliff.Key { return terrainPaletteKey(ids) }

func sameGroundIDs(a, b [][4]byte) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func (d *Document) ReadTerrainPalette(expectedRevision uint64) (TerrainPaletteSnapshot, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()
	if d.dead.Load() {
		return TerrainPaletteSnapshot{}, ErrClosed
	}
	if expectedRevision == 0 || expectedRevision != d.revision {
		return TerrainPaletteSnapshot{}, ErrRevisionConflict
	}
	r := d.terrainRuntime
	if r == nil || r.materials == nil {
		return TerrainPaletteSnapshot{}, ErrUnsupported
	}
	if uint64(len(d.terrain.GroundIDs))*4 > r.limits.MaxExportBytes {
		return TerrainPaletteSnapshot{}, ErrHistoryBudget
	}
	locked := map[[4]byte]bool{}
	for id := range r.surface.TopologyCatalog().CliffGroundTiles() {
		locked[[4]byte(id)] = true
	}
	return TerrainPaletteSnapshot{DocID: d.id, RulesID: r.materials.info.RulesID, Revision: d.revision, UniverseKey: r.materials.info.Key, CurrentPaletteKey: terrainPaletteKey(d.terrain.GroundIDs), GroundIDs: append([][4]byte(nil), d.terrain.GroundIDs...), CliffGroundTiles: locked}, nil
}

func clonePaletteDelta(d TerrainPaletteDelta) TerrainPaletteDelta {
	d.AfterGroundIDs = append([][4]byte(nil), d.AfterGroundIDs...)
	d.Appended = append([]TerrainPaletteAppend(nil), d.Appended...)
	d.Grants = append([]*TerrainMaterialGrant(nil), d.Grants...)
	return d
}
