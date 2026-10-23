package app

import (
	"errors"
	"math"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/sceneimport"
)

type pointerGesture struct {
	DocID, StrokeID   string
	InputID           uint64
	NextSequence      uint64
	Ending, Cancelled bool
}

// SamplePointer在收到输入的owner帧立即求交并冻结世界坐标，后续排队不重新投射旧事件。
func (c *Controller) SamplePointer(x, y float64) PointerSample {
	c.mu.RLock()
	defer c.mu.RUnlock()
	s := PointerSample{X: x, Y: y, Revision: c.mirrorRevision, CameraRevision: c.camera.Revision, tool: c.tool}
	if c.prepared == nil || c.loading || c.renderBlocked || c.lifecycle != HostActive || x < 0 || y < 0 || x >= float64(c.width) || y >= float64(c.height) {
		return s
	}
	s.DocID = c.prepared.Scene.DocID
	view, err := c.camera.View(c.width, c.height)
	if err != nil {
		return s
	}
	inv, err := inverse(multiply(view.Projection, view.View))
	if err != nil {
		return s
	}
	nx, ny := 2*x/float64(c.width)-1, 2*y/float64(c.height)-1
	near, far := swap(unproject(inv, nx, ny, 0)), swap(unproject(inv, nx, ny, 1))
	direction := normalize(sub(far, near))
	if c.prepared.Cliffs != nil {
		if c.surface == nil || c.surface.checkStamp(s.DocID, s.Revision) != nil {
			return s
		}
		if hit, ok := c.surface.ray(near, direction, c.camera.Far); ok {
			s.world, s.authorWorld, s.hit = hit.world, hit.author, true
		}
	} else {
		s.world, s.hit = pickGround(c.prepared, near, direction, c.camera.Far)
		s.authorWorld = [2]float64{s.world[0], s.world[1]}
	}
	return s
}
func (c *Controller) Pointer(s PointerSample) error {
	c.inputMu.Lock()
	defer c.inputMu.Unlock()
	return c.pointer(s)
}
func (c *Controller) pointer(s PointerSample) error {
	if s.Cancelled || s.Released {
		c.mu.RLock()
		gesture := c.gesture
		matches := s.InputID == 0 || gesture != nil && gesture.InputID == s.InputID
		c.mu.RUnlock()
		if !matches {
			return nil
		}
		return c.endPointer(s.Cancelled)
	}
	c.mu.RLock()
	tool, p, selected := c.tool, c.prepared, c.selected
	camera := c.camera.Revision
	state := c.lifecycle
	gesture := c.gesture
	c.mu.RUnlock()
	if !s.Pressed && !s.Held {
		return nil
	}
	if s.tool != tool {
		return c.endPointer(true)
	}
	if state != HostActive || p == nil || s.DocID != p.Scene.DocID || s.CameraRevision != camera {
		return errors.New("指针所属文档/相机或窗口状态已改变")
	}
	if !s.hit {
		return nil
	}
	if brushTool(tool) {
		if gesture != nil && gesture.InputID != s.InputID {
			if !s.Pressed {
				return nil
			}
			if err := c.endPointer(true); err != nil {
				return err
			}
			gesture = nil
		}
		if gesture == nil {
			if !s.Pressed {
				return nil
			}
			c.mu.RLock()
			settings := c.brush
			c.mu.RUnlock()
			id := NewID()
			begin := editdoc.BrushBegin{StrokeID: id, Tool: editdoc.BrushTool(tool), Size: settings.Size, Shape: settings.Shape, RulesID: p.Rules.ID}
			if tool == "texture" {
				if !p.CanPaint(settings.GroundID) {
					return errors.New("请先选择原表中可寻址的已载地表")
				}
				begin.Texture = &editdoc.TextureBrush{GroundID: settings.GroundID, Variation: settings.TextureVariation}
			}
			if _, err := c.SubmitGUI(Command{ID: NewID(), DocID: s.DocID, Action: "brush.begin", BrushBegin: &begin, cameraRevision: camera, pointerInput: s.InputID}); err != nil {
				return err
			}
			gesture = &pointerGesture{DocID: s.DocID, StrokeID: id, InputID: s.InputID, NextSequence: 1}
			c.mu.Lock()
			c.gesture = gesture
			c.mu.Unlock()
		}
		if gesture.Ending {
			return nil
		}
		authorWorld := s.authorWorld
		if p.Cliffs == nil {
			authorWorld = [2]float64{s.world[0], s.world[1]}
		}
		stamp := editdoc.BrushStamp{StrokeID: gesture.StrokeID, Sequence: gesture.NextSequence, World: authorWorld, Shift: s.Shift}
		if _, err := c.SubmitGUI(Command{ID: NewID(), DocID: s.DocID, Action: "brush.stamp", BrushStamp: &stamp, cameraRevision: camera, pointerInput: s.InputID}); err != nil {
			gesture.Ending, gesture.Cancelled = true, true
			return err
		}
		gesture.NextSequence++
		return nil
	}
	if !s.Pressed {
		return nil
	}
	if tool == "select" {
		return c.selectAt(s.world)
	}
	if tool == "browse" {
		return nil
	}
	cmd := Command{ID: NewID(), DocID: s.DocID, Action: "edit", cameraRevision: camera}
	if tool == "place" {
		if selected < 0 || selected >= len(p.Profiles) || !p.Profiles[selected].Editable {
			return errors.New("请先选择当前能力支持的已载对象")
		}
		profile := p.Profiles[selected]
		cmd.Edit.Add = []editdoc.PlacementSpec{{TypeID: profile.TypeID, Variation: profile.Variation, Position: [3]float32{float32(s.world[0]), float32(s.world[1]), float32(s.world[2])}, Scale: [3]float32{1, 1, 1}, Flags: profile.Flags, Life: profile.Life}}
	} else {
		c.mu.RLock()
		handle := c.selectedObject
		var before editdoc.Placement
		var ok bool
		if handle != nil {
			before, ok = p.Placements[*handle]
		}
		c.mu.RUnlock()
		if !ok {
			return errors.New("请先用选择工具点选可编辑对象")
		}
		after, err := placementTransform(before, tool, s.world, s.Shift)
		if err != nil {
			return err
		}
		cmd.Edit.Update = []editdoc.PlacementTransform{after}
	}
	_, err := c.SubmitGUI(cmd)
	return err
}

// 移动/缩放保作者raw Angle及已有运行姿态；旋转显式从当前运行角按热弧度赋值。
func placementTransform(before editdoc.Placement, tool string, world [3]float64, reverse bool) (editdoc.PlacementTransform, error) {
	after := editdoc.PlacementTransform{Handle: before.Handle, Position: before.Position, Angle: before.Angle, Scale: before.Scale}
	switch tool {
	case "move":
		after.Position = [3]float32{float32(world[0]), float32(world[1]), float32(world[2])}
	case "rotate":
		step := float32(math.Pi / 12)
		if reverse {
			step = -step
		}
		after.Angle, after.SetAngle = before.RuntimeAngle+step, true
	case "scale":
		factor := float32(1.1)
		if reverse {
			factor = 1 / factor
		}
		for n := range after.Scale {
			after.Scale[n] *= factor
		}
	default:
		return editdoc.PlacementTransform{}, errors.New("工具没有对应的已实现操作")
	}
	return after, nil
}
func brushTool(tool string) bool {
	return tool == "raise" || tool == "lower" || tool == "plateau" || tool == "smooth" || tool == "texture" || tool == "blight"
}

// SubmitGUI只供原生宿主使用；Observation仅暴露严格CAS的Submit，无自动授权字段。
func (c *Controller) SubmitGUI(cmd Command) (Job, error) {
	cmd.gui = true
	if cmd.Action != "open" && cmd.DocID == "" {
		c.mu.RLock()
		d := c.doc
		c.mu.RUnlock()
		if d == nil {
			return Job{}, errors.New("尚未打开文档")
		}
		cmd.DocID = d.State().DocID
	}
	return c.Submit(cmd)
}
func (c *Controller) EndPointer(cancelled bool) error {
	c.inputMu.Lock()
	defer c.inputMu.Unlock()
	return c.endPointer(cancelled)
}
func (c *Controller) endPointer(cancelled bool) error {
	c.mu.Lock()
	g := c.gesture
	if g == nil {
		c.mu.Unlock()
		return nil
	}
	g.Ending = true
	g.Cancelled = g.Cancelled || cancelled
	docID, id, last, cancel := g.DocID, g.StrokeID, g.NextSequence-1, g.Cancelled
	c.mu.Unlock()
	end := editdoc.BrushEnd{StrokeID: id, LastSequence: last, Cancelled: cancel}
	if _, err := c.SubmitGUI(Command{ID: NewID(), DocID: docID, Action: "brush.end", BrushEnd: &end, pointerInput: g.InputID}); err != nil {
		return err
	}
	c.mu.Lock()
	if c.gesture == g {
		c.gesture = nil
	}
	c.mu.Unlock()
	return nil
}
func (c *Controller) pumpGesture() error {
	c.mu.RLock()
	g := c.gesture
	ending := g != nil && g.Ending
	c.mu.RUnlock()
	if ending {
		if err := c.EndPointer(true); err != nil {
			return err
		}
	}
	return nil
}

// MenuAction先排End再排后续写入；同worker保证历史/保存/Open不会越过未结束笔刷。
func (c *Controller) MenuAction(action, path, gameDir string) (Job, error) {
	if err := c.EndPointer(false); err != nil {
		return Job{}, err
	}
	return c.SubmitGUI(Command{ID: NewID(), Action: action, Path: path, GameDir: gameDir})
}
func (c *Controller) SetBrush(size uint8, shape editdoc.BrushShape) error {
	if size < 1 || size > 8 || (shape != editdoc.BrushCircle && shape != editdoc.BrushSquare) {
		return errors.New("笔刷大小需1..8且形状有效")
	}
	if err := c.EndPointer(false); err != nil {
		return err
	}
	c.mu.Lock()
	c.brush.Size, c.brush.Shape = size, shape
	c.mu.Unlock()
	return nil
}

func (c *Controller) SetTexture(id [4]byte, variation int32) error {
	if variation < -1 || variation > 31 {
		return errors.New("地表变体需自动或0..31")
	}
	if err := c.EndPointer(false); err != nil {
		return err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.prepared == nil || !c.prepared.CanPaint(id) {
		return errors.New("地表不在原palette可寻址的首个匹配项")
	}
	c.brush.GroundID, c.brush.TextureVariation = id, variation
	c.tool = "texture"
	return nil
}
func (c *Controller) selectAt(world [3]float64) error {
	c.mu.RLock()
	d, p := c.doc, c.prepared
	c.mu.RUnlock()
	if d == nil || p == nil {
		return errors.New("尚无可选对象")
	}
	const radius = float32(192)
	rows := d.QueryPlacements([4]float32{float32(world[0]) - radius, float32(world[1]) - radius, float32(world[0]) + radius, float32(world[1]) + radius})
	best := math.Inf(1)
	var selected *editdoc.Handle
	for _, row := range rows {
		profile, ok := p.FindProfile(row.TypeID, row.Variation)
		if !ok || !profile.Ready || row.Life == 0 {
			continue
		}
		dx, dy := float64(row.Position[0])-world[0], float64(row.Position[1])-world[1]
		distance := dx*dx + dy*dy
		if distance < best || (distance == best && selected != nil && row.Handle.Slot < selected.Slot) {
			best = distance
			h := row.Handle
			selected = &h
		}
	}
	if selected == nil {
		return errors.New("此处没有可预览的已载普通对象")
	}
	c.mu.Lock()
	c.selectedObject = selected
	c.mu.Unlock()
	return nil
}
func (c *Controller) DeleteSelected() (Job, error) {
	if err := c.EndPointer(false); err != nil {
		return Job{}, err
	}
	c.mu.RLock()
	handle := c.selectedObject
	p := c.prepared
	var v editdoc.Handle
	if handle != nil {
		v = *handle
	}
	c.mu.RUnlock()
	if handle == nil || p == nil {
		return Job{}, errors.New("尚未选中可编辑对象")
	}
	return c.SubmitGUI(Command{ID: NewID(), DocID: p.Scene.DocID, Action: "edit", Edit: editdoc.Edit{Remove: []editdoc.Handle{v}}})
}

// 地表拾取沿实际格网DDA，只检射线经过的两三角；不把峰谷近似为平面。
func rayTriangle(origin, direction, a, b, c [3]float64) (float64, bool) {
	e1, e2 := sub(b, a), sub(c, a)
	p := cross(direction, e2)
	det := dot(e1, p)
	if math.Abs(det) < 1e-12 {
		return 0, false
	}
	inv := 1 / det
	t := sub(origin, a)
	u := dot(t, p) * inv
	if u < 0 || u > 1 {
		return 0, false
	}
	q := cross(t, e1)
	v := dot(direction, q) * inv
	if v < 0 || u+v > 1 {
		return 0, false
	}
	distance := dot(e2, q) * inv
	return distance, distance >= 0
}
func pickGrid(p *sceneimport.Prepared, origin, direction [3]float64, far float64) ([3]float64, bool) {
	t := p.Terrain
	enter, exit := 0.0, far
	for axis := 0; axis < 2; axis++ {
		lo, size := float64(t.CenterX), t.Width
		if axis == 1 {
			lo, size = float64(t.CenterY), t.Height
		}
		hi := lo + float64(size-1)*128
		if math.Abs(direction[axis]) < 1e-12 {
			if origin[axis] < lo || origin[axis] > hi {
				return [3]float64{}, false
			}
			continue
		}
		a, b := (lo-origin[axis])/direction[axis], (hi-origin[axis])/direction[axis]
		if a > b {
			a, b = b, a
		}
		enter = max(enter, a)
		exit = min(exit, b)
	}
	if enter > exit {
		return [3]float64{}, false
	}
	start := [2]float64{origin[0] + direction[0]*(enter+1e-8), origin[1] + direction[1]*(enter+1e-8)}
	x, y := min(t.Width-2, max(0, int(math.Floor((start[0]-float64(t.CenterX))/128)))), min(t.Height-2, max(0, int(math.Floor((start[1]-float64(t.CenterY))/128))))
	at := func(x, y int) [3]float64 {
		off := (y*t.Width + x) * 7
		raw := (int(p.GroundBytes[off]) | int(p.GroundBytes[off+1])<<8) & 0x3fff
		return [3]float64{float64(t.CenterX) + float64(x)*128, float64(t.CenterY) + float64(y)*128, float64(raw-8192) / 4}
	}
	for visits := 0; visits < t.Width+t.Height+2 && x >= 0 && y >= 0 && x < t.Width-1 && y < t.Height-1; visits++ {
		a, b, c, d := at(x, y), at(x+1, y), at(x, y+1), at(x+1, y+1)
		nearest := math.Inf(1)
		for _, tri := range [][3][3]float64{{a, b, c}, {c, b, d}} {
			if distance, hit := rayTriangle(origin, direction, tri[0], tri[1], tri[2]); hit && distance >= enter-1e-7 && distance <= exit {
				nearest = min(nearest, distance)
			}
		}
		tx, ty := math.Inf(1), math.Inf(1)
		sx, sy := 0, 0
		if direction[0] > 1e-12 {
			sx = 1
			tx = (float64(t.CenterX) + float64(x+1)*128 - origin[0]) / direction[0]
		} else if direction[0] < -1e-12 {
			sx = -1
			tx = (float64(t.CenterX) + float64(x)*128 - origin[0]) / direction[0]
		}
		if direction[1] > 1e-12 {
			sy = 1
			ty = (float64(t.CenterY) + float64(y+1)*128 - origin[1]) / direction[1]
		} else if direction[1] < -1e-12 {
			sy = -1
			ty = (float64(t.CenterY) + float64(y)*128 - origin[1]) / direction[1]
		}
		if !math.IsInf(nearest, 1) && nearest <= min(tx, ty)+1e-7 {
			return [3]float64{origin[0] + direction[0]*nearest, origin[1] + direction[1]*nearest, origin[2] + direction[2]*nearest}, true
		}
		if math.IsInf(min(tx, ty), 1) || min(tx, ty) > exit {
			break
		}
		if tx <= ty {
			x += sx
		}
		if ty <= tx {
			y += sy
		}
	}
	return [3]float64{}, false
}
