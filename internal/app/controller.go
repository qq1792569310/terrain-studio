package app

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"kaijuengine.com/engine"
	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/gamedata"
	"terrainstudiokaijuv3/internal/pathidentity"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/sceneimport"
)

type work struct {
	job        string
	command    Command
	generation uint64
	ctx        context.Context
}
type event struct {
	job        string
	generation uint64
	doc        *editdoc.Document
	prepared   *sceneimport.Prepared
	delta      *editdoc.ChangeSet
	err        error
}

// Controller的权威正文属于editdoc；互斥锁只保护小状态，不包围文件或GPU操作。
type Controller struct {
	mu                              sync.RWMutex
	ctx                             context.Context
	cancel                          context.CancelFunc
	opts                            Options
	queue                           chan work
	events                          chan event
	done                            chan struct{}
	closing                         sync.WaitGroup
	doc                             *editdoc.Document
	prepared                        *sceneimport.Prepared
	renderer                        *render.Renderer
	host                            *engine.Host
	scene                           uint64
	loading, closed                 bool
	generation                      uint64
	loadCancel                      context.CancelFunc
	stage, lastError, tool, lastJob string
	selected                        int
	camera                          Camera
	cameraPending                   bool
	width, height                   int
	lastFramePoll                   time.Time
	jobs                            map[string]Job
	jobOrder                        []string
}

func New(ctx context.Context, options Options) (*Controller, error) {
	if !filepath.IsAbs(options.ProjectDir) || !filepath.IsAbs(options.WorkDir) {
		return nil, errors.New("项目及工作目录必须是绝对路径")
	}
	rel, err := filepath.Rel(filepath.Join(options.ProjectDir, "tmp"), options.WorkDir)
	if err != nil || rel == ".." || len(rel) > 3 && rel[:3] == ".."+string(filepath.Separator) {
		return nil, errors.New("工作目录必须位于本项目tmp下")
	}
	if !inside(filepath.Join(options.ProjectDir, "tmp"), options.WorkDir) {
		return nil, errors.New("工作目录实际身份不在本项目tmp内")
	}
	if err := os.MkdirAll(options.WorkDir, 0700); err != nil {
		return nil, err
	}
	ctx, cancel := context.WithCancel(ctx)
	c := &Controller{ctx: ctx, cancel: cancel, opts: options, queue: make(chan work, 64), events: make(chan event, 64), done: make(chan struct{}), jobs: map[string]Job{}, tool: "browse", selected: -1, stage: "等待打开地图", width: 1280, height: 800}
	go c.worker()
	return c, nil
}

func NewID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(b[:])
}

func (c *Controller) Submit(cmd Command) (Job, error) {
	if cmd.ID == "" {
		cmd.ID = NewID()
	}
	if len(cmd.ID) > 128 {
		return Job{}, errors.New("命令标识超过128字节")
	}
	switch cmd.Action {
	case "open", "edit", "undo", "redo", "save", "recover":
	default:
		return Job{}, errors.New("不支持的作者操作")
	}
	if cmd.Action != "open" && cmd.DocID == "" {
		return Job{}, errors.New("作者操作缺少目标文档身份")
	}
	cmd.Edit.Add = append([]editdoc.PlacementSpec(nil), cmd.Edit.Add...)
	cmd.Edit.Remove = append([]editdoc.Handle(nil), cmd.Edit.Remove...)
	cmd.Edit.Height = append([]editdoc.HeightEdit(nil), cmd.Edit.Height...)
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return Job{}, editdoc.ErrClosed
	}
	if c.loading && cmd.Action != "open" {
		return Job{}, editdoc.ErrBusy
	}
	if len(c.queue) == cap(c.queue) {
		return Job{}, errors.New("编辑队列已满")
	}
	for len(c.jobOrder) >= 128 {
		old := c.jobOrder[0]
		if c.jobs[old].Status == "queued" || c.jobs[old].Status == "running" || c.jobs[old].Status == "author_committed" {
			return Job{}, errors.New("作业保留窗口仍有未完成请求")
		}
		delete(c.jobs, old)
		c.jobOrder = c.jobOrder[1:]
	}
	ctx := c.ctx
	generation := c.generation
	if cmd.Action == "open" {
		if cmd.Path == "" {
			return Job{}, errors.New("地图路径为空")
		}
		if c.loadCancel != nil {
			c.loadCancel()
		}
		c.generation++
		generation = c.generation
		ctx, c.loadCancel = context.WithCancel(c.ctx)
		c.loading = true
		c.stage = "等待后台打开地图"
		c.lastError = ""
	}
	if cmd.Action == "recover" {
		c.loading = true
		c.stage = "等待后台冷恢复"
	}
	job := Job{ID: NewID(), CommandID: cmd.ID, Action: cmd.Action, Status: "queued", QueuedUTC: time.Now().UTC()}
	// 仅保留128个作业，小型delta最多256项；大变更的作者正文仍完整保存在Document。
	c.jobs[job.ID] = job
	c.jobOrder = append(c.jobOrder, job.ID)
	c.lastJob = job.ID
	c.queue <- work{job: job.ID, command: cmd, generation: generation, ctx: ctx}
	return job, nil
}

func (c *Controller) updateJob(id string, update func(*Job)) {
	c.mu.Lock()
	defer c.mu.Unlock()
	j, ok := c.jobs[id]
	if !ok {
		return
	}
	update(&j)
	c.jobs[id] = j
}
func (c *Controller) fail(id string, err error) {
	c.updateJob(id, func(j *Job) { j.Status = "failed"; j.Error = err.Error() })
	c.mu.Lock()
	c.lastError = err.Error()
	c.mu.Unlock()
	c.log("操作失败：%v", err)
}
func (c *Controller) log(format string, args ...any) {
	if c.opts.Logf != nil {
		c.opts.Logf(format, args...)
	}
}

// SetLogger仅在启动后台操作前调用，避免运行期间更换日志目标。
func (c *Controller) SetLogger(logf func(string, ...any)) {
	c.mu.Lock()
	c.opts.Logf = logf
	c.mu.Unlock()
}

func (c *Controller) worker() {
	defer close(c.done)
	for {
		select {
		case <-c.ctx.Done():
			return
		case item := <-c.queue:
			c.updateJob(item.job, func(j *Job) { j.Status = "running"; j.StartedUTC = time.Now().UTC() })
			if item.command.Action == "open" {
				c.load(item)
				continue
			}
			c.mu.RLock()
			doc, prepared := c.doc, c.prepared
			c.mu.RUnlock()
			if doc == nil {
				c.rejectWork(item, errors.New("尚未打开地图"))
				continue
			}
			state := doc.State()
			if err := commandDocument(item.command, state); err != nil {
				c.rejectWork(item, err)
				continue
			}
			if item.command.Action == "save" {
				if !inside(filepath.Join(c.opts.ProjectDir, "bin"), item.command.Path) {
					c.fail(item.job, errors.New("保存副本必须位于本项目bin新路径"))
					continue
				}
				if err := os.MkdirAll(filepath.Dir(item.command.Path), 0700); err != nil {
					c.fail(item.job, err)
					continue
				}
				receipt, err := doc.SaveAs(item.command.Path)
				if err != nil {
					c.fail(item.job, err)
				} else {
					c.updateJob(item.job, func(j *Job) {
						j.Status = "completed"
						j.DocID = receipt.DocID
						j.Revision = receipt.Revision
						j.Save = &receipt
						j.CompletedUTC = time.Now().UTC()
					})
				}
				continue
			}
			if item.command.Action == "recover" {
				fresh, err := sceneimport.Prepare(item.ctx, doc, prepared.GameDir, nil)
				if err != nil {
					c.finishLoadError(item, err)
				} else {
					c.send(event{job: item.job, generation: item.generation, doc: doc, prepared: fresh})
				}
				continue
			}
			var delta editdoc.ChangeSet
			var err error
			meta := editdoc.Meta{CommandID: item.command.ID, ExpectedRevision: item.command.ExpectedRevision}
			switch item.command.Action {
			case "edit":
				for _, v := range item.command.Edit.Add {
					p, ok := prepared.FindProfile(v.TypeID, v.Variation)
					if !ok || v.Flags != p.Flags || v.Life != p.Life {
						err = fmt.Errorf("%s/%d不是已准备的普通模型或作者profile不符", v.TypeID, v.Variation)
						break
					}
				}
				if err == nil {
					delta, err = doc.Apply(meta, item.command.Edit)
				}
			case "undo":
				delta, err = doc.Undo(meta)
			case "redo":
				delta, err = doc.Redo(meta)
			}
			if err != nil {
				c.fail(item.job, err)
				continue
			}
			c.updateJob(item.job, func(j *Job) {
				j.DocID = delta.DocID
				j.Revision = delta.Revision
				j.Replayed = delta.Replayed
				j.Noop = delta.Noop
				j.AuthorCommittedUTC = time.Now().UTC()
				j.Status = "author_committed"
				if len(delta.Added)+len(delta.Removed)+len(delta.Heights) <= 256 {
					copy := delta
					copy.Added = append([]editdoc.Placement(nil), delta.Added...)
					copy.Removed = append([]editdoc.Placement(nil), delta.Removed...)
					copy.Heights = append([]editdoc.HeightChange(nil), delta.Heights...)
					copy.DirtyChunks = append([][2]int(nil), delta.DirtyChunks...)
					j.Delta = &copy
				} else {
					j.DeltaTruncated = true
				}
				if delta.Noop || delta.Replayed {
					j.Status = "completed"
					j.CompletedUTC = time.Now().UTC()
				}
			})
			if !delta.Noop && !delta.Replayed {
				c.send(event{job: item.job, generation: item.generation, delta: &delta})
			}
		}
	}
}

func (c *Controller) send(value event) {
	select {
	case c.events <- value:
	case <-c.ctx.Done():
		if value.doc != nil {
			c.mu.RLock()
			same := c.doc == value.doc
			c.mu.RUnlock()
			if !same {
				value.doc.Close()
			}
		}
	}
}
func (c *Controller) load(item work) {
	gameDir := item.command.GameDir
	if gameDir == "" {
		gameDir = c.opts.GameDir
	}
	paths, err := gamedata.Discover(gameDir)
	if err != nil {
		c.finishLoadError(item, err)
		return
	}
	private := filepath.Join(c.opts.WorkDir, "documents", NewID())
	if err = os.MkdirAll(private, 0700); err != nil {
		c.finishLoadError(item, err)
		return
	}
	doc, err := editdoc.Open(item.command.Path, editdoc.OpenOptions{WorkDir: private, ProtectedPaths: paths, Logf: c.opts.Logf})
	if err != nil {
		c.finishLoadError(item, err)
		return
	}
	prepared, err := sceneimport.Prepare(item.ctx, doc, gameDir, func(stage string) {
		c.mu.Lock()
		if c.generation == item.generation {
			c.stage = stage
		}
		c.mu.Unlock()
	})
	if err != nil {
		doc.Close()
		c.finishLoadError(item, err)
		return
	}
	c.send(event{job: item.job, generation: item.generation, doc: doc, prepared: prepared})
}
func (c *Controller) finishLoadError(item work, err error) {
	c.mu.Lock()
	current := c.generation == item.generation
	if current {
		c.loading = false
		c.stage = "打开失败"
	}
	c.mu.Unlock()
	if current {
		c.fail(item.job, err)
	} else {
		c.updateJob(item.job, func(j *Job) { j.Status = "failed"; j.Error = err.Error() })
	}
}
func (c *Controller) rejectWork(item work, err error) {
	if item.command.Action == "recover" {
		c.mu.Lock()
		if item.generation == c.generation {
			c.loading = false
		}
		c.mu.Unlock()
	}
	c.fail(item.job, err)
}
func commandDocument(cmd Command, state editdoc.State) error {
	if cmd.DocID == "" || cmd.DocID != state.DocID {
		return errors.New("目标文档已切换，拒绝旧图命令")
	}
	if (cmd.Action == "save" || cmd.Action == "recover") && cmd.ExpectedRevision != state.Revision {
		return editdoc.ErrRevisionConflict
	}
	return nil
}

// Attach/Tick/Close仅宿主owner线程调用；状态查询不等待GPU或后台保存。
func (c *Controller) Attach(host *engine.Host) { c.host = host }
func (c *Controller) Tick() error {
	if c.host == nil {
		return errors.New("宿主尚未接入")
	}
	for n := 0; n < 64; n++ {
		select {
		case value := <-c.events:
			c.mu.RLock()
			current := c.generation
			c.mu.RUnlock()
			if value.generation != current {
				c.closeCandidate(value.doc)
				c.updateJob(value.job, func(j *Job) { j.Status = "failed"; j.Error = "打开结果已过期" })
				continue
			}
			if value.doc != nil {
				if err := c.install(value); err != nil {
					c.fail(value.job, err)
					c.mu.Lock()
					c.loading = false
					c.stage = "GPU登记失败"
					c.mu.Unlock()
				}
				continue
			}
			if value.delta != nil {
				if err := c.apply(value); err != nil {
					c.fail(value.job, err)
				}
			}
		default:
			n = 64
		}
	}
	w, h := c.host.Window.Width(), c.host.Window.Height()
	c.mu.Lock()
	pending := c.cameraPending || c.width != w || c.height != h
	c.width, c.height = w, h
	c.cameraPending = false
	camera := c.camera
	r := c.renderer
	c.mu.Unlock()
	if r != nil && pending {
		view, err := camera.View(w, h)
		if err != nil {
			return err
		}
		if err = r.SetView(view); err != nil {
			return err
		}
	}
	if r != nil && time.Since(c.lastFramePoll) >= 50*time.Millisecond {
		c.lastFramePoll = time.Now()
		status := r.Status()
		if status.LastError != nil {
			c.mu.Lock()
			c.lastError = status.LastError.Message
			c.mu.Unlock()
		}
		if receipt := status.LastPresented; receipt != nil {
			c.mu.Lock()
			for id, j := range c.jobs {
				if j.Status != "author_committed" || j.DocID != receipt.Identity.DocID {
					continue
				}
				if j.Revision == receipt.Identity.Revision {
					j.Status = "completed"
					copy := *receipt
					j.Receipt = &copy
					j.CompletedUTC = receipt.CompletedUTC
					j.PresentedUTC = receipt.PresentedUTC
					c.jobs[id] = j
				} else if j.Revision < receipt.Identity.Revision {
					j.Status = "superseded"
					j.Error = "后续作者版本已呈现，本版本未独立观察"
					c.jobs[id] = j
				}
			}
			c.mu.Unlock()
		}
	}
	return nil
}

func (c *Controller) install(e event) error {
	c.mu.RLock()
	old, oldDoc, oldPrepared := c.renderer, c.doc, c.prepared
	c.mu.RUnlock()
	// 资源和当前作者seed已在后台准备；owner线程只登记GPU并切换完整候选。
	prepared := e.prepared
	c.scene++
	r, err := render.New(c.host.Window.GpuInstance.PrimaryDevice(), c.scene)
	if err != nil {
		if e.doc != oldDoc {
			e.doc.Close()
		}
		return err
	}
	camera := FitCamera(prepared.Terrain)
	view, err := camera.View(c.host.Window.Width(), c.host.Window.Height())
	if err == nil {
		err = r.SetView(view)
	}
	if err == nil {
		err = r.Open(prepared.Scene)
	}
	if err != nil {
		r.Close()
		if e.doc != oldDoc {
			e.doc.Close()
		}
		return err
	}
	c.host.SetSceneFrameSource(nil)
	if old != nil {
		if err = old.Close(); err != nil {
			r.Close()
			c.closeCandidate(e.doc)
			c.mu.Lock()
			c.renderer = nil
			c.mu.Unlock()
			return fmt.Errorf("关闭旧渲染器失败，作者保留、需要冷恢复：%w", err)
		}
	}
	c.mu.Lock()
	c.doc = e.doc
	c.prepared = prepared
	c.renderer = r
	c.camera = camera
	c.cameraPending = false
	c.loading = false
	c.stage = "已打开：首期地表与普通模型"
	c.lastError = ""
	c.selected = -1
	for n, p := range prepared.Profiles {
		if p.Ready {
			c.selected = n
			break
		}
	}
	c.mu.Unlock()
	c.host.SetSceneFrameSource(r)
	if oldDoc != nil && oldDoc != e.doc {
		c.closeCandidate(oldDoc)
	}
	_ = oldPrepared
	c.updateJob(e.job, func(j *Job) {
		j.DocID = e.doc.State().DocID
		j.Revision = e.doc.State().Revision
		j.Status = "author_committed"
		j.ApplyAcceptedUTC = time.Now().UTC()
	})
	c.log("地图资源登记完成：文档=%s 作者代=%d 普通对象=%d 未支持分类=%d", prepared.Scene.DocID, prepared.Scene.Revision, len(prepared.Scene.Objects), len(prepared.Unsupported))
	return nil
}

func (c *Controller) apply(e event) error {
	c.mu.RLock()
	r, p := c.renderer, c.prepared
	c.mu.RUnlock()
	if r == nil || p == nil {
		return errors.New("作者已提交，但渲染器尚未就绪")
	}
	d := *e.delta
	delta := render.ChangeSet{DocID: d.DocID, BaseRevision: d.BaseRevision, Revision: d.Revision}
	for _, v := range d.Heights {
		index := v.Y*p.Terrain.Width + v.X
		if index < 0 || index >= len(p.GroundBytes)/7 {
			return errors.New("作者高度索引越界")
		}
		var before [7]byte
		copy(before[:], p.GroundBytes[index*7:index*7+7])
		point, err := heightPoint(uint32(index), before, v)
		if err != nil {
			return err
		}
		delta.Height = append(delta.Height, point)
	}
	for _, v := range d.Removed {
		if profile, ok := p.FindProfile(v.TypeID, v.Variation); ok && profile.Ready && v.Life != 0 {
			delta.Remove = append(delta.Remove, render.ObjectID{Slot: v.Handle.Slot, Generation: v.Handle.Generation})
		}
	}
	for _, v := range d.Added {
		profile, ok := p.FindProfile(v.TypeID, v.Variation)
		if !ok || v.Life == 0 {
			return errors.New("作者已提交，新增对象不满足当前已准备渲染资源；需要冷恢复")
		}
		delta.Upsert = append(delta.Upsert, sceneimport.ObjectFor(v, profile))
	}
	if err := r.Apply(delta); err != nil {
		return fmt.Errorf("作者版本%d已保留，局部渲染失败：%w", d.Revision, err)
	}
	for _, v := range delta.Height {
		copy(p.GroundBytes[int(v.Index)*7:int(v.Index)*7+7], v.After[:])
	}
	c.updateJob(e.job, func(j *Job) { j.ApplyAcceptedUTC = time.Now().UTC() })
	c.log("局部编辑已接纳：文档=%s 作者代=%d 高度点=%d 新对象=%d 删除=%d", d.DocID, d.Revision, len(delta.Height), len(delta.Upsert), len(delta.Remove))
	return nil
}

func (c *Controller) State() Snapshot {
	c.mu.RLock()
	d, r, p := c.doc, c.renderer, c.prepared
	s := Snapshot{Version: Version, Loading: c.loading, LoadGeneration: c.generation, Stage: c.stage, LastError: c.lastError, Camera: c.camera, Tool: c.tool, SelectedProfile: c.selected, LastJobID: c.lastJob, Closed: c.closed}
	if p != nil {
		s.Profiles = len(p.Profiles)
		s.Unsupported = append([]sceneimport.Unsupported(nil), p.Unsupported...)
	}
	c.mu.RUnlock()
	if d != nil {
		s.Document = d.State()
	}
	if r != nil {
		s.Render = r.Status()
	}
	return s
}
func (c *Controller) Job(id string) (Job, bool) {
	c.mu.RLock()
	j, ok := c.jobs[id]
	c.mu.RUnlock()
	if j.Delta != nil {
		d := *j.Delta
		d.Added = append([]editdoc.Placement(nil), d.Added...)
		d.Removed = append([]editdoc.Placement(nil), d.Removed...)
		d.Heights = append([]editdoc.HeightChange(nil), d.Heights...)
		d.DirtyChunks = append([][2]int(nil), d.DirtyChunks...)
		j.Delta = &d
	}
	if j.Save != nil {
		s := *j.Save
		s.WrittenMembers = append([]string(nil), s.WrittenMembers...)
		j.Save = &s
	}
	if j.Receipt != nil {
		v := *j.Receipt
		j.Receipt = &v
	}
	return j, ok
}
func (c *Controller) Profiles() []sceneimport.Profile {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.prepared == nil {
		return nil
	}
	return append([]sceneimport.Profile(nil), c.prepared.Profiles...)
}
func (c *Controller) Placements(bounds [4]float32) []editdoc.Placement {
	c.mu.RLock()
	d := c.doc
	c.mu.RUnlock()
	if d == nil {
		return nil
	}
	return d.QueryPlacements(bounds)
}
func (c *Controller) SetCamera(camera Camera) error {
	if err := camera.Validate(); err != nil {
		return err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return editdoc.ErrClosed
	}
	camera.Revision = c.camera.Revision + 1
	c.camera = camera
	c.cameraPending = true
	return nil
}
func (c *Controller) RequestCapture(req render.CaptureRequest) error {
	c.mu.RLock()
	r := c.renderer
	c.mu.RUnlock()
	if r == nil {
		return errors.New("渲染器尚未就绪")
	}
	return r.RequestCapture(req)
}
func (c *Controller) CaptureResult(id string) (render.CaptureResult, bool) {
	c.mu.RLock()
	r := c.renderer
	c.mu.RUnlock()
	if r == nil {
		return render.CaptureResult{}, false
	}
	return r.CaptureResult(id)
}
func (c *Controller) ReleaseCapture(id string) {
	c.mu.RLock()
	r := c.renderer
	c.mu.RUnlock()
	if r != nil {
		r.ReleaseCapture(id)
	}
}
func (c *Controller) SelectProfile(index int) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.prepared == nil || index < 0 || index >= len(c.prepared.Profiles) || !c.prepared.Profiles[index].Ready {
		return errors.New("所选模型尚未准备")
	}
	c.selected = index
	c.tool = "place"
	return nil
}
func (c *Controller) SetTool(tool string) error {
	switch tool {
	case "browse", "raise", "lower", "place":
	default:
		return errors.New("首期不支持该工具")
	}
	c.mu.Lock()
	c.tool = tool
	c.mu.Unlock()
	return nil
}
func (c *Controller) Tool() string { c.mu.RLock(); defer c.mu.RUnlock(); return c.tool }
func (c *Controller) Close() error {
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return nil
	}
	c.closed = true
	c.cancel()
	r, d := c.renderer, c.doc
	c.mu.Unlock()
	if c.host != nil {
		c.host.SetSceneFrameSource(nil)
	}
	var err error
	if r != nil {
		err = r.Close()
	}
	<-c.done
	for {
		select {
		case e := <-c.events:
			if e.doc != nil && e.doc != d {
				err = errors.Join(err, e.doc.Close())
			}
		default:
			if d != nil {
				err = errors.Join(err, d.Close())
			}
			c.closing.Wait()
			return err
		}
	}
}
func inside(root, p string) bool {
	if !filepath.IsAbs(p) {
		return false
	}
	rel, e := filepath.Rel(root, p)
	if e != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return false
	}
	if ok, err := pathidentity.DirectoryContains(filepath.Dir(root), root); err != nil || !ok {
		return false
	}
	ok, err := pathidentity.DirectoryContains(root, p)
	return err == nil && ok
}

func (c *Controller) closeCandidate(d *editdoc.Document) {
	if d == nil {
		return
	}
	c.mu.RLock()
	current := c.doc
	c.mu.RUnlock()
	if d == current {
		return
	}
	c.closing.Add(1)
	go func() {
		defer c.closing.Done()
		if err := d.Close(); err != nil {
			c.log("关闭后台候选：%v", err)
		}
	}()
}
func heightPoint(index uint32, before [7]byte, change editdoc.HeightChange) (render.HeightPoint, error) {
	word := binary.LittleEndian.Uint16(before[:2])
	if word&0x3fff != change.Before || change.After > 0x3fff {
		return render.HeightPoint{}, errors.New("渲染高度基底与作者低14位净证不一致")
	}
	after := before
	binary.LittleEndian.PutUint16(after[:2], word&0xc000|change.After)
	return render.HeightPoint{Index: index, Before: before, After: after}, nil
}
