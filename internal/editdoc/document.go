package editdoc

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"unsafe"

	"terrainstudiokaijuv3/internal/mpq"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/doo"
	"terrainstudiokaijuv3/internal/war3/kkwerand"
	"terrainstudiokaijuv3/internal/war3/special"
	"terrainstudiokaijuv3/internal/war3/w3c"
	"terrainstudiokaijuv3/internal/war3/w3e"
	"terrainstudiokaijuv3/internal/war3/w3r"
	"terrainstudiokaijuv3/internal/war3/water"
)

const (
	defaultHistoryBytes int64 = 64 << 20
	defaultCacheBytes   int64 = 64 << 20
	commandMemoLimit          = 1024
	heightPagePoints          = 1024
)

// originalReader隔离原生归档与纯CPU合同，只提供原包读取能力。
// read成功必须返回独占Go正文，不保外部可写别名，也不由后续read/close覆写；Doc可接管入缓存。
type originalReader interface {
	read(string) ([]byte, error)
	close() error
}

type archiveReader struct{ archive mpq.Archive }

func (r archiveReader) read(name string) ([]byte, error) {
	found, err := mpq.HasNamedMember(r.archive, name)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, fmt.Errorf("%w：%s", ErrMemberNotFound, name)
	}
	return r.archive.Read(name)
}

func (r archiveReader) close() error { return r.archive.Close() }

type placementSlot struct {
	entry         doo.Entry
	placement     Placement
	stableID      uint64
	order         uint64
	alive         bool
	original      bool
	originalValue Placement
	historyRef    uint32
}

type bucketKey struct{ x, y int64 }

type documentStateView struct {
	state   State
	special specialReadHead
}

type Document struct {
	regions       staticTable[w3r.Region]
	cameras       staticTable[w3c.Camera]
	pendingStatic *staticPlan
	// 写事务、保存与关闭串行；已发布状态读取不等待文档写锁或保存磁盘操作。
	opMu sync.Mutex
	mu   sync.RWMutex
	view atomic.Pointer[documentStateView]
	dead atomic.Bool

	id, sourcePath, basePath, baseSHA string
	workDir, ownedDir                 string
	protected                         []string
	logf                              func(string, ...any)
	revision, savedRevision           uint64
	saving                            bool

	terrain                           *w3e.Terrain
	pointOffset                       int
	pointPages                        [][]byte
	rawTerrain                        []byte
	rawDoodads                        []byte
	dooPresent                        bool
	dooVersion                        int32
	dooSub                            int32
	dooSpecial                        []byte
	savedPoints                       [][7]byte
	heightDiff                        int
	originalDiff                      int
	originalGroundIDs, savedGroundIDs [][4]byte
	originalCliffIDs, savedCliffIDs   [][4]byte

	slots                                         []placementSlot
	free                                          []uint32
	displayReserved                               bool
	displayHandles                                []Handle
	buckets                                       map[bucketKey]map[Handle]struct{}
	nextCreation                                  int64
	nextStableID                                  uint64
	nextOrder                                     uint64
	aliveCount                                    int
	savedAlive                                    map[Handle]struct{}
	savedValues                                   map[Handle]Placement
	placementDiff                                 int
	originalRemoved                               int
	newAlive                                      int
	originalUpdated                               int
	history                                       []historyEntry
	cursor                                        int
	historyUsed                                   int64
	historyLimit                                  int64
	historyBudget                                 historyBudgetState
	historyAttempt                                *historyBudgetAttempt
	memos                                         map[string]commandMemo
	memoOrder                                     []string
	memoHead                                      int
	brushRules                                    *BrushRules
	terrainPolicy                                 TerrainPolicy
	placementPolicy                               PlacementPolicy
	stroke                                        *brushSession
	pathing                                       *pathingState
	random                                        *kkwerand.Process
	blightGround                                  byte
	terrainRuntime                                *terrainRuntime
	specialUniverse                               *special.ResourceUniverse
	specialCatalogs                               SpecialCatalogProvider
	specialCanonical                              bool
	specialSavedTailKey                           [32]byte
	specialOriginalTailKey                        [32]byte
	specialOriginalTail                           []byte
	specialPending                                *specialTransaction
	specialReadMu                                 sync.Mutex
	specialReads                                  specialReadWindow
	batchRetained                                 uint64
	compositeCapture                              *compositeWriteCapture
	compositeReplay                               *compositeHistorySeal
	compositeGroundIndex                          *int
	nativeCompleted                               []*water.NativePointView
	nativeHeld                                    [4]*water.NativePointView
	nativeHeldCount                               int
	nativePoints                                  *water.NativePointView
	nativeOriginalAuthorKey, nativeSavedAuthorKey [32]byte
	pendingNative                                 *water.NativePointView
	pendingInputNative                            *water.NativePointView
	terrainBatch                                  *cliff.AuthorBatch
	terrainBatchNext                              cliff.GroundStamp
	pendingCliff                                  TerrainCliffPaletteDelta
	pendingNativeErr                              error

	readMu sync.Mutex
	reader originalReader
	cache  memberCache
	saver  saveFunction
}

func normalizeOptions(opts OpenOptions) (OpenOptions, error) {
	if opts.HistoryBytes < 0 || opts.ReadCacheBytes < 0 {
		return opts, fmt.Errorf("%w：容量不能为负数", ErrInvalidEdit)
	}
	if opts.HistoryBytes == 0 {
		opts.HistoryBytes = defaultHistoryBytes
	}
	if opts.ReadCacheBytes == 0 {
		opts.ReadCacheBytes = defaultCacheBytes
	}
	if opts.DocumentID == "" {
		var id [16]byte
		if _, err := rand.Read(id[:]); err != nil {
			return opts, fmt.Errorf("生成文档身份：%w", err)
		}
		opts.DocumentID = hex.EncodeToString(id[:])
	}
	if opts.Logf == nil {
		opts.Logf = func(string, ...any) {}
	}
	if opts.BrushRules != nil {
		copyRules := *opts.BrushRules
		if err := validateBrushRules(copyRules); err != nil {
			return opts, err
		}
		var err error
		copyRules.Blight, err = cloneBlightRules(copyRules.Blight)
		if err != nil {
			return opts, err
		}
		opts.BrushRules = &copyRules
	}
	return opts, nil
}

// Open 只在冷加载时复制原包到私有目录，之后原资源读取使用该不可变副本。
// 外部原图被改动时仍可观察当前文档，但 SaveAs 会拒绝冒用旧基底身份。
func Open(path string, opts OpenOptions) (*Document, error) {
	opts, err := normalizeOptions(opts)
	if err != nil {
		return nil, err
	}
	if !filepath.IsAbs(opts.WorkDir) || strings.TrimSpace(path) == "" {
		return nil, fmt.Errorf("%w：需要地图路径和私有绝对工作目录", ErrInvalidEdit)
	}
	source, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(opts.WorkDir, 0o755); err != nil {
		return nil, fmt.Errorf("创建文档工作目录：%w", err)
	}
	directory, err := os.MkdirTemp(opts.WorkDir, "editdoc-")
	if err != nil {
		return nil, err
	}
	base := filepath.Join(directory, "base.w3x")
	digest, err := copyOriginal(source, base)
	if err != nil {
		_ = removeOwnedDirectory(opts.WorkDir, directory)
		return nil, err
	}
	archive, err := mpq.OpenWithTemporaryDirectory(base, directory)
	if err != nil {
		_ = removeOwnedDirectory(opts.WorkDir, directory)
		return nil, err
	}
	r := archiveReader{archive}
	rawTerrain, err := r.read("war3map.w3e")
	if err != nil {
		_ = archive.Close()
		_ = removeOwnedDirectory(opts.WorkDir, directory)
		return nil, fmt.Errorf("读取地形：%w", err)
	}
	rawDoodads, err := r.read(doo.FileName)
	present := err == nil
	if err != nil && !errors.Is(err, ErrMemberNotFound) {
		_ = archive.Close()
		_ = removeOwnedDirectory(opts.WorkDir, directory)
		return nil, fmt.Errorf("读取摆放表：%w", err)
	}
	d, err := newFromMembers(rawTerrain, rawDoodads, present, opts)
	if err != nil {
		_ = archive.Close()
		_ = removeOwnedDirectory(opts.WorkDir, directory)
		return nil, err
	}
	d.sourcePath, d.basePath, d.baseSHA = source, base, digest
	d.workDir, d.ownedDir = opts.WorkDir, directory
	d.reader = r
	d.loadStaticMembers()
	d.protected = append([]string{source, base, archive.Path()}, opts.ProtectedPaths...)
	d.publishState()
	opts.Logf("[V3文档] 已常驻：地形%d×%d，摆放%d，原包副本只读", d.terrain.Width, d.terrain.Height, d.aliveCount)
	return d, nil
}

// newFromMembers 仅用于冷导入及同包纯 CPU 合同，不公开任意成员写入口。
func newFromMembers(rawTerrain, rawDoodads []byte, dooPresent bool, opts OpenOptions) (*Document, error) {
	opts, err := normalizeOptions(opts)
	if err != nil {
		return nil, err
	}
	terrain, offset, err := parseTerrainEnvelope(rawTerrain)
	if err != nil {
		return nil, err
	}
	blightGround, err := blightPalette(opts.BrushRules, terrain.GroundIDs)
	if err != nil {
		return nil, err
	}
	f := &doo.File{Version: doo.DefaultVersion, SubVersion: doo.DefaultSubVersion}
	if dooPresent {
		f, err = doo.Parse(rawDoodads)
		if err != nil {
			return nil, fmt.Errorf("%w：摆放表：%v", ErrUnsupported, err)
		}
	} else {
		f.Special, err = doo.BuildSpecial(nil)
		if err != nil {
			return nil, err
		}
	}
	d := &Document{
		regions: newStaticTable[w3r.Region](5), cameras: newStaticTable[w3c.Camera](0),
		id: opts.DocumentID, revision: 1, savedRevision: 1,
		terrain: terrain, pointOffset: offset, rawTerrain: bytes.Clone(rawTerrain),
		rawDoodads: bytes.Clone(rawDoodads), dooPresent: dooPresent,
		dooVersion: f.Version, dooSub: f.SubVersion, dooSpecial: bytes.Clone(f.Special),
		buckets: make(map[bucketKey]map[Handle]struct{}), savedAlive: make(map[Handle]struct{}), savedValues: make(map[Handle]Placement),
		historyLimit: opts.HistoryBytes, memos: make(map[string]commandMemo),
		logf: opts.Logf, saver: saveArchive,
		brushRules: opts.BrushRules, terrainPolicy: opts.TerrainPolicy, placementPolicy: opts.PlacementPolicy,
		random: opts.Random, blightGround: blightGround,
		originalGroundIDs: append([][4]byte(nil), terrain.GroundIDs...), savedGroundIDs: append([][4]byte(nil), terrain.GroundIDs...),
		originalCliffIDs: append([][4]byte(nil), terrain.CliffIDs...), savedCliffIDs: append([][4]byte(nil), terrain.CliffIDs...),
	}
	d.historyBudget.epoch = 1
	if dooPresent {
		d.specialOriginalTail = bytes.Clone(f.Special)
	}
	d.specialOriginalTailKey = sha256.Sum256(d.specialOriginalTail)
	d.specialSavedTailKey = d.specialOriginalTailKey
	for start := 0; start < len(terrain.Points); {
		end := min(start+heightPagePoints*w3e.TPBytes, len(terrain.Points))
		d.pointPages = append(d.pointPages, terrain.Points[start:end:end])
		start = end
	}
	d.savedPoints = make([][7]byte, len(terrain.Points)/w3e.TPBytes)
	for index := range d.savedPoints {
		copy(d.savedPoints[index][:], terrain.Points[index*w3e.TPBytes:])
	}
	// 常驻点页是唯一可写正文，元数据不保留另一条可写入口。
	d.terrain.Points = nil
	d.nextCreation = 0
	for index, entry := range f.Entries {
		if int64(index) >= int64(math.MaxUint32) {
			return nil, fmt.Errorf("%w：摆放槽数量溢出", ErrUnsupported)
		}
		h := Handle{Slot: uint32(index), Generation: 1}
		p := placementValue(h, entry)
		p.RuntimeAngle = nativePlacementAngle(entry.Angle, true)
		d.nextStableID++
		d.nextOrder++
		d.slots = append(d.slots, placementSlot{entry: entry, placement: p, originalValue: p, stableID: d.nextStableID, order: d.nextOrder, alive: true, original: true})
		d.savedAlive[h] = struct{}{}
		d.savedValues[h] = p
		d.addBucket(p)
		if int64(entry.UniqueID) >= d.nextCreation {
			d.nextCreation = int64(entry.UniqueID) + 1
		}
	}
	d.aliveCount = len(d.slots)
	d.cache.init(opts.ReadCacheBytes)
	d.publishState()
	return d, nil
}

func (d *Document) publishState() {
	state := State{DocID: d.id, Revision: d.revision, SavedRevision: d.savedRevision,
		SourcePath: d.sourcePath, BaseSHA256: d.baseSHA, Dirty: d.terrainAuthorDirty() || d.placementDiff != 0 || d.regions.diff != 0 || d.cameras.diff != 0 || d.derivedDirty() || d.specialDirty() || !sameGroundIDs(d.terrain.GroundIDs, d.savedGroundIDs) || !sameGroundIDs(d.terrain.CliffIDs, d.savedCliffIDs),
		CanUndo: d.cursor > 0, CanRedo: d.cursor < len(d.history), Closed: d.dead.Load(), Saving: d.saving,
		PlacementCount: d.aliveCount, TerrainWidth: int(d.terrain.Width), TerrainHeight: int(d.terrain.Height), HistoryBytes: d.historyUsed}
	state.PathingReady = d.pathing != nil
	state.PathingTouched = d.pathing != nil && d.pathing.touched
	state.DerivedDirty = d.derivedDirty()
	if d.terrainRuntime != nil {
		state.TerrainOrder = d.terrainRuntime.surface.ScheduleInfo().Order
	}
	if d.stroke != nil {
		state.ActiveStrokeID, state.StrokeSequence = d.stroke.begin.StrokeID, d.stroke.sequence
		state.HistoryBytes += d.stroke.cost
		state.CanUndo, state.CanRedo = false, false
	}
	view := &documentStateView{state: state}
	if !state.Closed {
		view.special = d.specialReadHeadLocked()
	}
	d.view.Store(view)
}

func (d *Document) State() State { return d.view.Load().state }

// StateForRead只供对外bootstrap捕获有限读头；内部及GUI State不占用读窗口。
func (d *Document) StateForRead() State {
	d.specialReadMu.Lock()
	view := d.view.Load()
	state := view.state
	if d.dead.Load() {
		state.Closed = true
	} else if !state.Closed {
		d.captureSpecialReadLocked(view.special)
	}
	d.specialReadMu.Unlock()
	return state
}

func (d *Document) InitialScene() (SceneSeed, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()
	if d.dead.Load() {
		return SceneSeed{}, ErrClosed
	}
	s := SceneSeed{DocID: d.id, Revision: d.revision,
		Terrain: TerrainSeed{Version: d.terrain.Version, MainTileset: d.terrain.MainTileset,
			Width: int(d.terrain.Width), Height: int(d.terrain.Height), CenterX: d.terrain.CenterX, CenterY: d.terrain.CenterY,
			GroundIDs: append([][4]byte(nil), d.terrain.GroundIDs...), CliffIDs: append([][4]byte(nil), d.terrain.CliffIDs...)}}
	for _, page := range d.pointPages {
		s.Terrain.Points = append(s.Terrain.Points, page...)
	}
	s.Placements = make([]Placement, 0, d.aliveCount)
	for _, slot := range d.orderedSlots() {
		s.Placements = append(s.Placements, slot.placement)
	}
	return s, nil
}

// DisplayHandlesReserveBytes 只报价首次预留的精确新分配；同数量重试不再分配。
// 冷准备队列在报价与预留之间保持作者串行，并沿现workspace信用持有此峰值。
func (d *Document) DisplayHandlesReserveBytes(count int) (uint64, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()
	if d.dead.Load() {
		return 0, ErrClosed
	}
	return d.displayHandlesReserveBytes(count)
}

func (d *Document) displayHandlesReserveBytes(count int) (uint64, error) {
	if count < 0 {
		return 0, fmt.Errorf("%w：显示句柄数量不能为负数", ErrInvalidEdit)
	}
	if d.displayReserved {
		if count != len(d.displayHandles) {
			return 0, fmt.Errorf("%w：显示句柄数量已固定为%d，不能改为%d", ErrInvalidEdit, len(d.displayHandles), count)
		}
		return 0, nil
	}
	end := uint64(len(d.slots)) + uint64(count)
	if end > uint64(math.MaxUint32)+1 {
		return 0, fmt.Errorf("%w：显示预留超出对象槽容量", ErrInvalidEdit)
	}
	if count == 0 {
		return 0, nil
	}
	return end*uint64(unsafe.Sizeof(placementSlot{})) + uint64(count)*uint64(unsafe.Sizeof(Handle{})), nil
}

// ReserveDisplayHandles 在作者槽尾永久预留显示身份，返回的memo只读借用。
// 预留槽保持全零，不进入作者、历史、free或保存；原文件创建号不参与分配。
func (d *Document) ReserveDisplayHandles(count int) ([]Handle, error) {
	if err := d.lockWrite(); err != nil {
		return nil, err
	}
	defer d.unlockWrite()
	if _, err := d.displayHandlesReserveBytes(count); err != nil {
		return nil, err
	}
	if d.displayReserved {
		return d.displayHandles, nil
	}
	if count != 0 {
		start := len(d.slots)
		slots := make([]placementSlot, start+count)
		copy(slots, d.slots)
		handles := make([]Handle, count)
		for ordinal := range handles {
			handles[ordinal] = Handle{Slot: uint32(start + ordinal), Generation: 1}
		}
		d.slots, d.displayHandles = slots, handles
	}
	d.displayReserved = true
	return d.displayHandles, nil
}

func (d *Document) Close() error {
	d.opMu.Lock()
	defer d.opMu.Unlock()
	if d.dead.Swap(true) {
		return nil
	}
	d.mu.Lock()
	d.publishState()
	d.mu.Unlock()
	d.readMu.Lock()
	var err error
	if d.reader != nil {
		err = d.reader.close()
		d.reader = nil
	}
	d.cache.clear()
	d.rawTerrain, d.rawDoodads = nil, nil
	d.readMu.Unlock()
	d.mu.Lock()
	d.pointPages, d.slots, d.free, d.history = nil, nil, nil, nil
	d.regions, d.cameras, d.pendingStatic = staticTable[w3r.Region]{}, staticTable[w3c.Camera]{}, nil
	d.displayHandles, d.displayReserved = nil, false
	d.stroke, d.brushRules = nil, nil
	d.pathing = nil
	// 仅解除Doc私有根；已发布的不可变Plan/State仍由原持有者保活。
	d.terrainRuntime = nil
	d.specialUniverse = nil
	d.specialCatalogs = nil
	d.specialPending = nil
	d.specialReadMu.Lock()
	d.specialReads = specialReadWindow{}
	d.specialReadMu.Unlock()
	d.specialOriginalTail = nil
	d.savedPoints, d.savedValues = nil, nil
	d.originalGroundIDs, d.savedGroundIDs = nil, nil
	d.originalCliffIDs, d.savedCliffIDs = nil, nil
	d.nativePoints = nil
	d.resetNativeCandidate()
	d.pendingInputNative = nil
	d.terrainBatch = nil
	d.batchRetained = 0
	d.nativeOriginalAuthorKey = [32]byte{}
	d.nativeSavedAuthorKey = [32]byte{}
	d.savedAlive, d.buckets, d.memos, d.memoOrder = nil, nil, nil, nil
	d.cursor, d.historyUsed = 0, 0
	d.historyBudget, d.historyAttempt = historyBudgetState{}, nil
	d.publishState()
	d.mu.Unlock()
	if d.ownedDir != "" {
		err = errors.Join(err, removeOwnedDirectory(d.workDir, d.ownedDir))
	}
	return err
}

func copyOriginal(source, target string) (string, error) {
	in, err := os.Open(source)
	if err != nil {
		return "", err
	}
	defer in.Close()
	info, err := in.Stat()
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() {
		return "", fmt.Errorf("地图来源必须是普通文件")
	}
	out, err := os.OpenFile(target, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return "", err
	}
	h := sha256.New()
	_, copyErr := io.Copy(io.MultiWriter(out, h), in)
	closeErr := out.Close()
	if err := errors.Join(copyErr, closeErr); err != nil {
		return "", err
	}
	digest := hex.EncodeToString(h.Sum(nil))
	current, err := fileDigest(source)
	if err != nil {
		return "", err
	}
	if current != digest {
		return "", mpq.ErrBaseChanged
	}
	return digest, nil
}

func fileDigest(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err = io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func removeOwnedDirectory(root, target string) error {
	root, err := filepath.Abs(root)
	if err != nil {
		return err
	}
	target, err = filepath.Abs(target)
	if err != nil {
		return err
	}
	rel, err := filepath.Rel(root, target)
	if err != nil || filepath.Dir(rel) != "." || !strings.HasPrefix(filepath.Base(rel), "editdoc-") {
		return fmt.Errorf("拒绝清理非文档自有目录 %s", target)
	}
	return os.RemoveAll(target)
}
