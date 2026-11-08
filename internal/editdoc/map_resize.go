package editdoc

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"slices"
	"strings"

	"terrainstudiokaijuv3/internal/mpq"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/doo"
	"terrainstudiokaijuv3/internal/war3/units"
	"terrainstudiokaijuv3/internal/war3/w3c"
	"terrainstudiokaijuv3/internal/war3/w3i"
	"terrainstudiokaijuv3/internal/war3/w3r"
)

// MapEdges 是四边格数，字段名即方向；W3I补边盘序为左、右、下、上。
type MapEdges struct {
	Left, Right, Bottom, Top int32
}

// MapInfo 是当前地图尺寸与可玩区摘要；Tiles为格数（角点数减一），Center为角点(0,0)世界坐标。
// BoundsKnown为false表示W3I缺失或布局未支持，尺寸命令会被拒绝。
type MapInfo struct {
	Tiles        [2]int32
	Center       [2]float32
	Unplayable   MapEdges
	PlayableSize [2]int32
	CameraBounds [4][2]float32
	BoundsKnown  bool
}

// MapResize 是map.resize/map.bounds作者命令：Edges为四边扩（正）缩（负）格数；
// Playable省略时四边不可玩宽度随边增量平移（可玩区世界范围不变，越界处钳为0），给出时按绝对值设置。
type MapResize struct {
	Edges    MapEdges
	Playable *MapEdges `json:"Playable,omitempty"`
}

// ResizeReceipt 报告一次整图重排；新文档另起DocID与空历史，旧文档在宿主安装前保持不变。
type ResizeReceipt struct {
	DocID            string
	BaseRevision     uint64
	NewDocID         string
	Noop             bool
	Before, After    MapInfo
	RemovedDoodads   int
	RemovedSpecial   int
	RemovedUnits     int
	RemovedRegions   int
	ClippedRegions   int
	RemovedCameras   int
	RewrittenMembers []string
	// CameraScripts 是SetCameraBounds八个数实际改变的脚本成员；为空时ScriptNote说明脚本为何未改。
	CameraScripts []string
	ScriptNote    string
}

// resizeState 只在重排得到的新文档上存在：members为替换原包副本的成员正文，saved为是否已另存过。
type resizeState struct {
	members map[string][]byte
	saved   bool
}

// 冷Open时读一次W3I边界；缺失或坏布局只关闭尺寸命令，不阻断打开。
func (d *Document) loadMapInfo() {
	d.mapInfo = MapInfo{Tiles: [2]int32{d.terrain.Width - 1, d.terrain.Height - 1}, Center: [2]float32{d.terrain.CenterX, d.terrain.CenterY}}
	raw, err := d.reader.read("war3map.w3i")
	if err != nil {
		return
	}
	env, err := w3i.ParseEnvironment(raw)
	if err != nil {
		return
	}
	c := env.CameraBoundsComplements
	d.mapInfo.Unplayable = MapEdges{c[0], c[1], c[2], c[3]}
	d.mapInfo.PlayableSize, d.mapInfo.CameraBounds, d.mapInfo.BoundsKnown = env.PlayableSize, env.CameraBounds, true
}

func resizeFingerprint(meta Meta, spec MapResize) [32]byte {
	h := sha256.New()
	var b [8]byte
	put := func(v int64) { binary.LittleEndian.PutUint64(b[:], uint64(v)); h.Write(b[:]) }
	h.Write([]byte{'z'})
	put(int64(meta.ExpectedRevision))
	for _, e := range []*MapEdges{&spec.Edges, spec.Playable} {
		if e == nil {
			put(-1)
			continue
		}
		put(1)
		for _, v := range []int32{e.Left, e.Right, e.Bottom, e.Top} {
			put(int64(v))
		}
	}
	return [32]byte(h.Sum(nil))
}

// ResizeRules 由宿主按新成员（读口已含替换正文）重算工具规则；规则身份依赖W3E来源，不能沿用原图规则。
type ResizeRules func(read func(string) ([]byte, error)) (BrushRules, error)

// Resize 由当前作者正文整图重排出新文档（新DocID、空历史，同原图与基底身份），原文档不变；
// 宿主冷安装成功后才替换并关闭旧文档。可玩区设置同走此路，按经典WE清空作者历史。
func (d *Document) Resize(meta Meta, spec MapResize, opts OpenOptions, rules ResizeRules) (*Document, ResizeReceipt, error) {
	if d.dead.Load() {
		return nil, ResizeReceipt{}, ErrClosed
	}
	if !d.opMu.TryLock() {
		return nil, ResizeReceipt{}, ErrBusy
	}
	defer d.opMu.Unlock()
	d.mu.RLock()
	_, _, _, err := d.beginFingerprint(meta, resizeFingerprint(meta, spec))
	active := d.stroke != nil
	d.mu.RUnlock()
	if err != nil {
		return nil, ResizeReceipt{}, err
	}
	if active {
		return nil, ResizeReceipt{}, ErrStrokeActive
	}
	members, receipt, err := d.planResize(spec)
	if err != nil {
		return nil, ResizeReceipt{}, err
	}
	receipt.DocID, receipt.BaseRevision = d.id, d.revision
	if receipt.Noop {
		return nil, receipt, nil
	}
	if rules != nil {
		overlay := &resizeState{members: members}
		value, err := rules(func(name string) ([]byte, error) {
			if body, ok := overlay.lookup(name); ok {
				return bytes.Clone(body), nil
			}
			return d.ReadOriginalMember(name)
		})
		if err != nil {
			return nil, ResizeReceipt{}, err
		}
		opts.BrushRules = &value
	}
	next, err := openDocument(d.sourcePath, opts, members)
	if err != nil {
		return nil, ResizeReceipt{}, err
	}
	if next.baseSHA != d.baseSHA {
		next.Close()
		return nil, ResizeReceipt{}, mpq.ErrBaseChanged
	}
	receipt.NewDocID = next.id
	return next, receipt, nil
}

// planResize 只读当前作者正文与原包副本，产出新文档的替换成员；不改本文档。
func (d *Document) planResize(spec MapResize) (map[string][]byte, ResizeReceipt, error) {
	before := d.mapInfo
	r := ResizeReceipt{Before: before}
	if !before.BoundsKnown {
		return nil, r, fmt.Errorf("%w：W3I缺失或布局未支持，不能改尺寸与可玩区", ErrUnsupported)
	}
	e := spec.Edges
	tiles := [2]int64{int64(before.Tiles[0]) + int64(e.Left) + int64(e.Right), int64(before.Tiles[1]) + int64(e.Bottom) + int64(e.Top)}
	u := before.Unplayable
	shift := func(v, delta int32) int32 { return int32(max(int64(v)+int64(delta), 0)) }
	comp := MapEdges{shift(u.Left, e.Left), shift(u.Right, e.Right), shift(u.Bottom, e.Bottom), shift(u.Top, e.Top)}
	if spec.Playable != nil {
		comp = *spec.Playable
	}
	// 经典WE：宽高各32..480格；可玩区至少9×5格，保证镜头四点不倒置。
	if tiles[0] < 32 || tiles[0] > 480 || tiles[1] < 32 || tiles[1] > 480 || comp.Left < 0 || comp.Right < 0 || comp.Bottom < 0 || comp.Top < 0 ||
		tiles[0]-int64(comp.Left)-int64(comp.Right) < 9 || tiles[1]-int64(comp.Bottom)-int64(comp.Top) < 5 {
		return nil, r, fmt.Errorf("%w：新尺寸%d×%d格或不可玩宽度%v超出经典WE范围", ErrInvalidEdit, tiles[0], tiles[1], comp)
	}
	data, err := d.serialize()
	if err != nil {
		return nil, r, err
	}
	// 当前正文优先：sloc移动已派生的W3I与脚本在写集里，其余读原包（含前次重排覆盖层）。
	current := func(name string) ([]byte, error) {
		if body, ok := data.expected[name]; ok {
			return body, nil
		}
		return d.ReadOriginalMember(name)
	}
	terrain, offset, err := parseTerrainEnvelope(data.expected["war3map.w3e"])
	if err != nil {
		return nil, r, err
	}
	tail := data.expected["war3map.w3e"][offset+len(terrain.Points):]
	next := terrain.Resize(int(e.Left), int(e.Right), int(e.Bottom), int(e.Top))
	next.SetMapEdges(int(comp.Left), int(comp.Right), int(comp.Bottom), int(comp.Top))
	if _, err := cliff.CompileLayout(cliff.GridInput{Width: uint32(next.Width), Height: uint32(next.Height), AuthorOrigin: cliff.Vec2{next.CenterX, next.CenterY}}); err != nil {
		return nil, r, fmt.Errorf("%w：新地图世界范围超出原生打包坐标：%v", ErrInvalidEdit, err)
	}
	final := map[string][]byte{"war3map.w3e": append(next.Build(), tail...)}
	source := map[string][]byte{"war3map.w3e": data.expected["war3map.w3e"]}
	x0, y0 := next.CenterX, next.CenterY
	x1, y1 := x0+float32(next.Width-1)*128, y0+float32(next.Height-1)*128
	inside := func(x, y float32) bool { return x >= x0 && x <= x1 && y >= y0 && y <= y1 }
	// 起始位置政策：V3不移动起点，W3I玩家起点或sloc落到新可玩区外即拒绝并写明玩家；
	// 通过时起点世界坐标不变，W3I、脚本DefineStartLocation与sloc保持原有一致。
	px0, py0 := x0+float32(comp.Left)*128, y0+float32(comp.Bottom)*128
	px1, py1 := x0+float32(next.Width-1-comp.Right)*128, y0+float32(next.Height-1-comp.Top)*128
	startOutside := func(what string, player int32, x, y float32) error {
		if x >= px0 && x <= px1 && y >= py0 && y <= py1 {
			return nil
		}
		return fmt.Errorf("%w：%s玩家%d的起始位置(%g,%g)不在新可玩区x[%g,%g] y[%g,%g]内；V3不移动起始位置，请少缩或另设可玩区", ErrInvalidEdit, what, player+1, x, y, px0, px1, py0, py1)
	}
	if raw, ok := data.expected[doo.FileName]; ok {
		f, err := doo.Parse(raw)
		if err != nil {
			return nil, r, err
		}
		kept := f.Entries[:0]
		for _, entry := range f.Entries {
			if inside(entry.X, entry.Y) {
				kept = append(kept, entry)
			}
		}
		r.RemovedDoodads, f.Entries = len(f.Entries)-len(kept), kept
		// 特殊地形装饰物按格存放：随左／下边平移，起点落到新图外的删除。
		if len(f.Special) != 0 {
			special, err := doo.ParseSpecial(f.Special)
			if err != nil {
				return nil, r, fmt.Errorf("%w：特殊装饰物尾：%v", ErrUnsupported, err)
			}
			keep := special[:0]
			for _, s := range special {
				s.X, s.Y = s.X+e.Left, s.Y+e.Bottom
				if s.X >= 0 && s.Y >= 0 && s.X < next.Width-1 && s.Y < next.Height-1 {
					keep = append(keep, s)
				}
			}
			r.RemovedSpecial = len(special) - len(keep)
			if f.Special, err = doo.BuildSpecial(keep); err != nil {
				return nil, r, err
			}
		}
		if final[doo.FileName], err = f.Build(); err != nil {
			return nil, r, err
		}
		source[doo.FileName] = raw
	}
	if raw, ok := data.expected[units.FileName]; ok {
		t, err := units.ParseTable(raw)
		if err != nil {
			return nil, r, err
		}
		kept := t.Records[:0]
		for _, record := range t.Records {
			if record.TypeID == [4]byte{'s', 'l', 'o', 'c'} {
				if err := startOutside("Units.doo起始位置单位：", record.Owner, record.X, record.Y); err != nil {
					return nil, r, err
				}
			}
			if inside(record.X, record.Y) {
				kept = append(kept, record)
			}
		}
		r.RemovedUnits, t.Records = len(t.Records)-len(kept), kept
		if final[units.FileName], err = t.Build(); err != nil {
			return nil, r, err
		}
		source[units.FileName] = raw
	}
	if raw, ok := data.expected["war3map.w3r"]; ok {
		f, err := w3r.ParseFile(raw)
		if err != nil {
			return nil, r, err
		}
		kept := f.Regions[:0]
		for _, g := range f.Regions {
			c := [4]float32{max(g.Rect[0], x0), max(g.Rect[1], y0), min(g.Rect[2], x1), min(g.Rect[3], y1)}
			if c[0] >= c[2] || c[1] >= c[3] {
				continue
			}
			if c != g.Rect {
				r.ClippedRegions++
			}
			g.Rect = c
			kept = append(kept, g)
		}
		r.RemovedRegions, f.Regions = len(f.Regions)-len(kept), kept
		if final["war3map.w3r"], err = f.Build(); err != nil {
			return nil, r, err
		}
		source["war3map.w3r"] = raw
	}
	if raw, ok := data.expected["war3map.w3c"]; ok {
		f, err := w3c.Parse(raw)
		if err != nil {
			return nil, r, err
		}
		kept := f.Cameras[:0]
		for _, c := range f.Cameras {
			if inside(c.Target[0], c.Target[1]) {
				kept = append(kept, c)
			}
		}
		r.RemovedCameras, f.Cameras = len(f.Cameras)-len(kept), kept
		if final["war3map.w3c"], err = f.Build(); err != nil {
			return nil, r, err
		}
		source["war3map.w3c"] = raw
	}
	r.After = MapInfo{Tiles: [2]int32{next.Width - 1, next.Height - 1}, Center: [2]float32{next.CenterX, next.CenterY}, Unplayable: comp, BoundsKnown: true}
	r.After.CameraBounds, r.After.PlayableSize = w3i.MapBounds(next.Width, next.Height, next.CenterX, next.CenterY, [4]int32{comp.Left, comp.Right, comp.Bottom, comp.Top})
	raw, err := current("war3map.w3i")
	if err != nil {
		return nil, r, err
	}
	starts, err := w3i.StartLocations(raw)
	if err != nil {
		return nil, r, err
	}
	for _, s := range starts {
		if err := startOutside("W3I", s.Player, s.X, s.Y); err != nil {
			return nil, r, err
		}
	}
	if final["war3map.w3i"], err = w3i.PatchBounds(raw, r.After.CameraBounds, [4]int32{comp.Left, comp.Right, comp.Bottom, comp.Top}, r.After.PlayableSize); err != nil {
		return nil, r, err
	}
	source["war3map.w3i"] = raw
	// WE生成的SetCameraBounds八个数随W3I新镜头四点改写，其余脚本字节不动；缺脚本或找不到调用时不改。
	var scripts, found []string
	for _, name := range cameraScriptMembers {
		raw, err := current(name)
		if errors.Is(err, ErrMemberNotFound) {
			continue
		}
		if err != nil {
			return nil, r, err
		}
		scripts = append(scripts, name)
		if body, ok := patchCameraBounds(raw, r.After.CameraBounds); ok {
			final[name], source[name] = body, raw
			found = append(found, name)
			if !bytes.Equal(body, raw) {
				r.CameraScripts = append(r.CameraScripts, name)
			}
		}
	}
	switch {
	case len(scripts) == 0:
		r.ScriptNote = `地图没有war3map.j（含scripts\war3map.j），脚本未改`
	case len(found) == 0:
		r.ScriptNote = strings.Join(scripts, "、") + "里找不到WE生成的SetCameraBounds调用，脚本未改"
	case len(r.CameraScripts) == 0:
		r.ScriptNote = strings.Join(found, "、") + "的SetCameraBounds已与新镜头边界一致，脚本未改"
	}
	// SHD按4×格分辨率平移当前作者内容（显式烘焙后取烘焙结果）：新区域无阴影，移出新图的删除。
	original, err := d.ReadOriginalMember("war3map.shd")
	baseSHD, baked := data.writes["war3map.shd"]
	if baked && errors.Is(err, ErrMemberNotFound) {
		original, err = make([]byte, len(baseSHD)), nil
	}
	if !baked {
		baseSHD = original
	}
	if err == nil {
		ow, oh, nw, nh := int(before.Tiles[0])*4, int(before.Tiles[1])*4, int(next.Width-1)*4, int(next.Height-1)*4
		shd := make([]byte, nw*nh)
		dx, dy := int(e.Left)*4, int(e.Bottom)*4
		for y := max(0, dy); y < min(nh, oh+dy); y++ {
			x := max(0, dx)
			end := min(nw, ow+dx)
			if x < end {
				copy(shd[y*nw+x:y*nw+end], baseSHD[(y-dy)*ow+x-dx:])
			}
		}
		final["war3map.shd"], source["war3map.shd"] = shd, original
	} else if !errors.Is(err, ErrMemberNotFound) {
		return nil, r, err
	}
	// 放入与当前保存结果不同、或本文档已改写（含前一次重排替换）的成员；WPM在新文档上由完整寻路重生成。
	members := map[string][]byte{}
	// 非几何资源同样随新Doc保留；连续重排还需保留此前已进入原始读面的覆盖正文。
	if d.resize != nil {
		for name, body := range d.resize.members {
			members[name] = body
		}
	}
	if d.resources != nil {
		for name, body := range d.resources.members {
			members[name] = body
		}
	}
	for name, body := range final {
		_, written := data.writes[name]
		changed := !bytes.Equal(body, source[name])
		if changed || written {
			members[name] = body
		}
		if changed {
			r.RewrittenMembers = append(r.RewrittenMembers, name)
		}
	}
	slices.Sort(r.RewrittenMembers)
	r.Noop = len(r.RewrittenMembers) == 0
	return members, r, nil
}

func (s *resizeState) lookup(name string) ([]byte, bool) {
	if s == nil {
		return nil, false
	}
	for key, body := range s.members {
		if strings.EqualFold(key, name) {
			return body, true
		}
	}
	return nil, false
}

// overlayReader 让重排得到的新文档以原包副本为基底，替换成员优先；每次读取返回独占副本。
type overlayReader struct {
	base    archiveReader
	overlay *resizeState
}

func (r overlayReader) read(name string) ([]byte, error) {
	if body, ok := r.overlay.lookup(name); ok {
		return bytes.Clone(body), nil
	}
	return r.base.read(name)
}

func (r overlayReader) close() error { return r.base.close() }

func (r overlayReader) has(name string) (bool, error) {
	if _, ok := r.overlay.lookup(name); ok {
		return true, nil
	}
	return r.base.has(name)
}

func (r overlayReader) size(name string) (uint64, error) {
	if body, ok := r.overlay.lookup(name); ok {
		return uint64(len(body)), nil
	}
	return r.base.size(name)
}

// 替换成员未被其它作者域重写时按替换正文写出，使保存写集始终含重排成员且与原包副本一致。
func (d *Document) serializeResize(out *saveData) {
	if d.resize == nil {
		return
	}
	for name, body := range d.resize.members {
		if _, written := out.writes[name]; !written {
			out.writes[name], out.expected[name] = body, body
		}
	}
}
