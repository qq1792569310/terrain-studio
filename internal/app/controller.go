package app

import (
	"context"
	"crypto/rand"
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
	"terrainstudiokaijuv3/internal/war3/kkwerand"
)

type work struct {
	job        string
	command    Command
	generation uint64
	ctx        context.Context
	// 整图重排继承上一Prepared的纯计算记录；Open为nil。
	reuse *sceneimport.Prepared
}
type event struct {
	job             string
	generation      uint64
	doc             *editdoc.Document
	prepared        *sceneimport.Prepared
	delta           *editdoc.ChangeSet
	err             error
	playback        *work
	terrainView     *work
	mapWeather      *mapWeatherWork // R85d：terrain.view ShowMapWeather随terrainView同事件
	weather         *weatherWork
	profilePrepare  *profilePrepareWork
	reply           chan error
	modelClock      *playbackClock
	modelRecovery   *render.ModelRecoveryState
	shadowRecovery  *render.FixedShadowState
	cliffRecovery   *render.CliffRecoveryState
	surface         *terrainSurface
	recoveryCapture bool
	recoveryOrder   uint64
	maintenance     bool
	terrainCredit   *terrainWorkspaceCredit
	coldBudget      *terrainColdBudget
	authorPolicy    *sceneimport.PolicyHolder
	historyBinding  *historyBudgetBinding
	modelCredit     *modelColdCredit
}

// Controller的权威正文属于editdoc；互斥锁只保护小状态，不包围文件或GPU操作。
type Controller struct {
	mu                                       sync.RWMutex
	inputMu                                  sync.Mutex
	ctx                                      context.Context
	cancel                                   context.CancelFunc
	opts                                     Options
	queue                                    chan work
	events                                   chan event
	done                                     chan struct{}
	closing                                  sync.WaitGroup
	doc                                      *editdoc.Document
	prepared                                 *sceneimport.Prepared
	renderer                                 *render.Renderer
	host                                     *engine.Host
	scene                                    uint64
	loading, closed                          bool
	generation                               uint64
	loadCancel                               context.CancelFunc
	stage, lastError, tool, lastJob          string
	nextJob, lastSuccess, errorOrder         uint64
	lastPresentedSuccess                     uint64
	errorJob                                 string
	errorNeedsPresentation                   bool
	selected                                 int
	selectedObject                           *editdoc.Handle
	brush                                    BrushSettings
	lifecycle                                HostLifecycle
	mirrorRevision                           uint64
	gesture                                  *pointerGesture
	camera                                   Camera
	cameraPending                            bool
	width, height                            int
	lastFramePoll                            time.Time
	jobs                                     map[string]Job
	jobOrder                                 []string
	goals                                    map[string]frameGoal
	renderTail                               []renderTailEntry
	renderReserved                           int
	renderWake                               chan struct{}
	renderBlocked                            bool
	strokeFeeding                            bool
	strokePending                            []*editdoc.ChangeSet // brush.stroke已提交未入尾的stamp delta（按序），照计地形实例预算
	terrainBudget                            terrainBudgetLedger
	history                                  historyBudgetState
	terrainQueuedOrder, terrainAcceptedOrder uint64
	schedulePending                          *terrainScheduleWork
	scheduleWake                             chan struct{}
	bootstrapJob                             string
	recovery                                 *render.FixedShadowState
	modelRecovery                            *render.ModelRecoveryState
	cliffRecovery                            *render.CliffRecoveryState
	cliffCatalog                             render.AssetKey
	surface, surfaceBase                     *terrainSurface
	playback                                 *playbackClock
	dnc                                      *dncRuntime
	ownerNow                                 time.Time
	playbackMemos                            map[string]playbackMemo
	playbackMemoOrder                        []string
	terrainViewMemos                         map[string]terrainViewMemo
	terrainViewMemoOrder                     []string
	weather                                  WeatherSnapshot
	weatherMemos                             map[string]weatherMemo
	weatherMemoOrder                         []string
	runtime                                  *ProcessRuntime
	fx                                       *effectDocument
	effects                                  EffectSnapshot
	authorPolicy                             *sceneimport.PolicyHolder
	activeModelCredit                        *modelColdCredit
	profilePrepareMemos                      map[string]profilePrepareMemo
	profilePrepareMemoOrder                  []string
}

func New(ctx context.Context, options Options) (*Controller, error) {
	if options.Random == nil || !options.Random.Ready() {
		return nil, fmt.Errorf("启动缺少唯一进程随机对象：%w", kkwerand.ErrUninitialized)
	}
	if options.Runtime == nil {
		var err error
		options.Runtime, err = NewProcessRuntime(options.Random)
		if err != nil {
			return nil, err
		}
	} else if options.Runtime.random != options.Random {
		return nil, errors.New("逻辑owner与作者Process身份不同")
	}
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
	c := &Controller{ctx: ctx, cancel: cancel, opts: options, queue: make(chan work, 64), events: make(chan event, 64), scheduleWake: make(chan struct{}, 1), done: make(chan struct{}), jobs: map[string]Job{}, goals: map[string]frameGoal{}, tool: "browse", selected: -1, brush: BrushSettings{Size: 2, Shape: editdoc.BrushCircle, TextureVariation: -1}, lifecycle: HostActive, stage: "等待打开地图", width: 1280, height: 800}
	c.runtime = options.Runtime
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
	case "open", "edit", "special.edit", "region.edit", "camera.edit", "unit.edit", "map.resize", "map.bounds", "terrain.palette", "terrain.global", "shadow.bake", "undo", "redo", "save", "recover", "brush.begin", "brush.stamp", "brush.end", "brush.stroke", "playback", "terrain.view", "weather", "profile.prepare":
	default:
		return Job{}, errors.New("不支持的作者操作")
	}
	if cmd.Action != "open" && cmd.DocID == "" {
		return Job{}, errors.New("作者操作缺少目标文档身份")
	}
	if cmd.Action != "open" && cmd.EditorProfileID != "" || cmd.EditorProfileID != "" && !ValidEditorProfileID(cmd.EditorProfileID) {
		return Job{}, errors.New("编辑器profile只能在Open选择登记ID")
	}
	cmd.Edit.Add = append([]editdoc.PlacementSpec(nil), cmd.Edit.Add...)
	cmd.Edit.Remove = append([]editdoc.Handle(nil), cmd.Edit.Remove...)
	cmd.Edit.Height = append([]editdoc.HeightEdit(nil), cmd.Edit.Height...)
	cmd.Edit.Update = append([]editdoc.PlacementTransform(nil), cmd.Edit.Update...)
	for index := range cmd.Edit.Update {
		update := &cmd.Edit.Update[index]
		if update.Variation != nil {
			value := *update.Variation
			update.Variation = &value
		}
		if update.Flags != nil {
			value := *update.Flags
			update.Flags = &value
		}
	}
	if err := cloneSpecialCommand(&cmd); err != nil {
		return Job{}, err
	}
	if err := cloneStaticMapCommand(&cmd); err != nil {
		return Job{}, err
	}
	if err := cloneUnitCommand(&cmd); err != nil {
		return Job{}, err
	}
	if err := cloneTerrainPaletteCommand(&cmd); err != nil {
		return Job{}, err
	}
	if err := cloneTerrainGlobalCommand(&cmd); err != nil {
		return Job{}, err
	}
	if err := cloneShadowBakeCommand(&cmd); err != nil {
		return Job{}, err
	}
	if err := cloneMapResizeCommand(&cmd); err != nil {
		return Job{}, err
	}
	if err := cloneProfilePrepareCommand(&cmd); err != nil {
		return Job{}, err
	}
	if err := cloneTerrainViewCommand(&cmd); err != nil {
		return Job{}, err
	}
	if err := cloneWeatherCommand(&cmd); err != nil {
		return Job{}, err
	}
	if err := clonePlaybackCommand(&cmd); err != nil {
		return Job{}, err
	}
	if err := cloneBrushCommand(&cmd); err != nil {
		return Job{}, err
	}
	if err := cloneBrushStrokeCommand(&cmd); err != nil {
		return Job{}, err
	}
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
		if c.jobs[old].Status == "queued" || c.jobs[old].Status == "running" || c.jobs[old].Status == "author_committed" || c.jobs[old].Status == "state_accepted" {
			return Job{}, errors.New("作业保留窗口仍有未完成请求")
		}
		delete(c.jobs, old)
		delete(c.goals, old)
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
		c.wakeRenderLocked()
		generation = c.generation
		ctx, c.loadCancel = context.WithCancel(c.ctx)
		c.loading = true
		c.stage = "等待后台打开地图"
		c.lastError = ""
		c.errorJob, c.errorOrder, c.errorNeedsPresentation = "", 0, false
	}
	if cmd.Action == "recover" {
		c.loading = true
		c.stage = "等待后台冷恢复"
	}
	if mapResizeAction(cmd.Action) {
		c.loading = true
		c.stage = "等待后台整图重排"
	}
	c.nextJob++
	job := Job{ID: NewID(), CommandID: cmd.ID, Action: cmd.Action, Status: "queued", QueuedUTC: time.Now().UTC(), order: c.nextJob, generation: generation}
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
	c.operationSucceededLocked(j)
}
func (c *Controller) fail(id string, err error) {
	c.mu.Lock()
	j, exists := c.jobs[id]
	fresh := exists && (j.Status != "failed" || j.Error != err.Error())
	if exists {
		j.Status, j.Error = "failed", err.Error()
		c.jobs[id] = j
		threshold := c.lastSuccess
		if !j.AuthorCommittedUTC.IsZero() || !j.StateAcceptedUTC.IsZero() {
			threshold = c.lastPresentedSuccess
		}
		if j.generation == c.generation && j.order >= c.errorOrder && j.order >= threshold {
			c.lastError, c.errorJob, c.errorOrder = err.Error(), id, j.order
			c.errorNeedsPresentation = !j.AuthorCommittedUTC.IsZero() || !j.StateAcceptedUTC.IsZero()
		}
	}
	c.mu.Unlock()
	if fresh {
		c.log("操作失败：作业=%s %v", id, err)
	}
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
		case <-c.scheduleWake:
			c.runTerrainSchedule(c.takeTerrainSchedule())
		case item := <-c.queue:
			c.updateJob(item.job, func(j *Job) { j.Status = "running"; j.StartedUTC = time.Now().UTC() })
			if item.command.Action == "open" {
				c.load(item)
				continue
			}
			c.mu.RLock()
			doc, prepared, authorPolicy := c.doc, c.prepared, c.authorPolicy
			c.mu.RUnlock()
			if doc == nil {
				c.rejectWork(item, errors.New("尚未打开地图"))
				continue
			}
			if item.command.Action == "playback" {
				c.queuePlayback(item)
				continue
			}
			if item.command.Action == "terrain.view" {
				c.queueTerrainView(item)
				continue
			}
			if item.command.Action == "weather" {
				c.queueWeather(item)
				continue
			}
			if item.command.Action == "profile.prepare" {
				c.queueProfilePrepare(item)
				continue
			}
			state := doc.State()
			c.mu.RLock()
			cameraRevision := c.camera.Revision
			c.mu.RUnlock()
			bound, bindErr := bindWorkerCommand(item.command, state, cameraRevision)
			if bindErr != nil {
				c.rejectWork(item, bindErr)
				continue
			}
			item.command = bound
			if err := commandDocument(item.command, state); err != nil {
				c.rejectWork(item, err)
				continue
			}
			if item.command.Action == "brush.stroke" {
				c.runBrushStroke(item, doc, prepared, state)
				continue
			}
			if mapResizeAction(item.command.Action) {
				c.resizeDocument(item, doc, prepared)
				continue
			}
			if item.command.Action == "save" {
				if !inside(filepath.Join(c.opts.ProjectDir, "bin"), item.command.Path) {
					c.fail(item.job, errors.New("保存副本必须位于本项目bin新路径"))
					continue
				}
				if err := c.drainSavePathing(item.ctx, doc); err != nil {
					c.fail(item.job, err)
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
				if state.ActiveStrokeID != "" {
					c.rejectWork(item, editdoc.ErrStrokeActive)
					continue
				}
				c.recoverDocument(item, doc, prepared)
				continue
			}
			var delta editdoc.ChangeSet
			var err error
			meta := editdoc.Meta{CommandID: item.command.ID, ExpectedRevision: item.command.ExpectedRevision}
			var brush *editdoc.BrushReceipt
			var global *editdoc.TerrainGlobalReceipt
			var bake *editdoc.ShadowBakeReceipt
			reserved := false
			if renderWritingAction(item.command.Action) {
				if err = c.reserveRenderSlot(item.ctx, state.DocID, item.generation); err != nil {
					c.fail(item.job, err)
					continue
				}
				reserved = true
			} else if item.command.Action == "brush.begin" {
				if err = c.renderWriteAllowed(state.DocID, item.generation); err != nil {
					c.fail(item.job, err)
					continue
				}
			}
			originalCommand := item.command
			var postCommitErr error
			admissionStart := time.Now()
			for attempt := 0; ; attempt++ {
				item.command = originalCommand
				err = cloneBrushCommand(&item.command)
				if err != nil {
					break
				}
				delta, brush, global, bake = editdoc.ChangeSet{}, nil, nil, nil
				var prefixCredit *terrainWorkspaceCredit
				scope, prepareErr := c.beginHistoryAttempt(item, doc, prepared)
				if prepareErr != nil {
					err = prepareErr
				} else {
					err = c.runtime.run(item.ctx, func() error {
						if item.command.Action != "brush.begin" && item.command.Action != "terrain.palette" {
							if err = c.sealHistoryAttempt(scope); err != nil {
								return err
							}
						}
						switch item.command.Action {
						case "special.edit":
							delta, err = doc.ApplySpecial(meta, *item.command.Special)
						case "region.edit":
							delta, err = doc.ApplyRegions(meta, *item.command.Region)
						case "camera.edit":
							delta, err = doc.ApplyCameras(meta, *item.command.MapCamera)
						case "unit.edit":
							if err = resolveUnitEdit(*item.command.Unit, doc, prepared); err == nil {
								delta, err = doc.ApplyUnits(meta, *item.command.Unit)
							}
						case "terrain.palette":
							delta, err = c.applyTerrainPalette(doc, prepared, meta, *item.command.TerrainPalette, &prefixCredit, func() error { return c.sealHistoryAttempt(scope) })
						case "edit":
							err = resolvePlacementAdds(&item.command.Edit, prepared)
							if err == nil {
								apply := func() error { delta, err = doc.Apply(meta, item.command.Edit); return err }
								if len(item.command.Edit.Height) > 0 && authorPolicy != nil {
									err = authorPolicy.WithLegacyHeight(apply)
								} else {
									err = apply()
								}
							}
						case "terrain.global":
							var gate editdoc.TerrainHeightGate
							if authorPolicy != nil {
								gate = authorPolicy.HeightPointsAllowed
							}
							var v editdoc.TerrainGlobalReceipt
							delta, v, err = doc.ApplyTerrainGlobal(meta, *item.command.TerrainGlobal, gate)
							global = &v
						case "shadow.bake":
							var v editdoc.ShadowBakeReceipt
							delta, v, err = doc.ApplyShadowBake(meta, shadowCasters(prepared))
							bake = &v
						case "undo":
							delta, err = doc.Undo(meta)
						case "redo":
							delta, err = doc.Redo(meta)
						case "brush.begin":
							if meta.ExpectedRevision == state.Revision && state.ActiveStrokeID == "" {
								// 热发布会替换Shore/当前目录指针；只借同一短锁下的不可变资源视图，后续Doc读不持c.mu。
								c.mu.RLock()
								resourceView := *prepared
								if prepared.Cliffs != nil {
									cliffs := *prepared.Cliffs
									resourceView.Cliffs = &cliffs
									if cliffs.Topology != nil {
										topology := *cliffs.Topology
										cliffs.Topology = &topology
									}
								}
								c.mu.RUnlock()
								var quote uint64
								quote, err = quoteWaterBeginWorkspace(doc, &resourceView, item.command.BrushBegin, state.Revision)
								if err != nil {
									break
								}
								if quote != 0 {
									prefixCredit, err = c.acquireTerrainWorkspace(quote)
									if err != nil {
										break
									}
								}
								if err = prepareWaterBegin(doc, &resourceView, item.command.BrushBegin, state.Revision); err != nil {
									break
								}
								if err = prepareRampBegin(doc, &resourceView, item.command.BrushBegin, state.Revision); err != nil {
									break
								}
							}
							if err = c.sealHistoryAttempt(scope); err != nil {
								return err
							}
							v, e := doc.BeginBrush(meta, *item.command.BrushBegin)
							brush = &v
							err = e
							delta = v.Change
						case "brush.stamp":
							v, e := doc.StampBrush(meta, *item.command.BrushStamp)
							brush = &v
							err = e
							delta = v.Change
						case "brush.end":
							v, e := doc.EndBrush(meta, *item.command.BrushEnd)
							brush = &v
							err = e
							delta = v.Change
						}
						return err
					})
				}
				if item.command.BrushBegin != nil {
					item.command.BrushBegin.CliffPrefix = nil
					item.command.BrushBegin.MaterialGrant = nil
				}
				cleanupErr := c.finishHistoryAttempt(scope, doc)
				prefixCredit.release()
				if err == nil && cleanupErr != nil {
					postCommitErr = cleanupErr
					break
				}
				err = historyAttemptError(err, cleanupErr)
				if cleanupErr == nil && errors.Is(err, editdoc.ErrHistoryAdmissionBusy) && time.Since(admissionStart) < historyAdmissionWait {
					if err = waitHistoryRetry(item.ctx, attempt); err != nil {
						break
					}
					continue
				}
				break
			}
			if err != nil {
				if reserved {
					c.releaseRenderReservation()
				}
				c.fail(item.job, err)
				continue
			}
			var jobCredit *terrainWorkspaceCredit
			copyDelta := deltaSize(delta) <= 256
			if copyDelta && deltaSize(delta) != 0 && prepared.RampReady() {
				copyBytes, quoteErr := terrainDeltaOwned(&delta)
				if quoteErr == nil {
					jobCredit, quoteErr = c.acquireTerrainWorkspace(copyBytes)
				}
				// 小型公开摘要允许截断，不能为了摘要越预算或丢掉canonical已提交尾。
				copyDelta = quoteErr == nil
			}
			c.updateJob(item.job, func(j *Job) {
				j.TerrainRuntime = terrainRuntimeSummary(delta.Terrain)
				if postCommitErr != nil {
					j.Error = postCommitErr.Error()
				}
				j.DocID = delta.DocID
				j.Revision = delta.Revision
				j.Replayed = delta.Replayed
				j.Noop = delta.Noop
				j.AuthorCommittedUTC = time.Now().UTC()
				j.Status = "author_committed"
				if copyDelta {
					copy := cloneDelta(delta)
					j.Delta = &copy
				} else {
					j.DeltaTruncated = true
				}
				if brush != nil {
					b := *brush
					b.Change = editdoc.ChangeSet{}
					j.Brush = &b
				}
				j.TerrainGlobal = global
				j.ShadowBake = bake
				if !terrainNeedsRender(delta) {
					j.Status = "completed"
					j.CompletedUTC = time.Now().UTC()
				}
			})
			jobCredit.release()
			if item.command.gui && item.command.Action == "brush.end" && brush != nil {
				accepted := uint64(0)
				if brush.NextSequence > 0 {
					accepted = brush.NextSequence - 1
				}
				c.log("GUI笔刷作者终态：输入=%d 文档=%s 手势=%s 接纳stamp=%d 取消=%t 重放=%t", item.command.pointerInput, delta.DocID, brush.StrokeID, accepted, brush.Cancelled, delta.Replayed)
			}
			if terrainNeedsRender(delta) {
				c.queueRenderDelta(item.job, item.generation, &delta, reserved)
				value := event{job: item.job, generation: item.generation, delta: &delta}
				if delta.MetadataChanges&editdoc.MetadataRegions != 0 {
					value.mapWeather, value.err = c.prepareRegionWeather(item, doc, delta.Revision)
					value.reply = make(chan error, 1)
				}
				c.send(value)
				if value.reply != nil {
					select {
					case <-value.reply:
					case <-item.ctx.Done():
						c.fail(item.job, item.ctx.Err())
					}
				}
			} else if reserved {
				c.releaseRenderReservation()
			}
		}
	}
}

// 此函数占有唯一worker直到owner安装/失败清理回执；不等待首present。
func (c *Controller) recoverDocument(item work, doc *editdoc.Document, prepared *sceneimport.Prepared) {
	c.mu.Lock()
	captureOrder := c.terrainQueuedOrder
	reserved := c.renderReserved
	err := c.refreshTerrainDocumentLocked()
	c.mu.Unlock()
	if reserved != 0 || err != nil {
		if err == nil {
			err = errors.New("恢复捕获仍有作者预留")
		}
		c.finishLoadError(item, err)
		return
	}
	seedBytes, err := terrainSeedWorkspace(doc, prepared)
	if err != nil {
		c.finishLoadError(item, err)
		return
	}
	credit, err := c.acquireTerrainWorkspace(seedBytes)
	if err != nil {
		c.finishLoadError(item, fmt.Errorf("恢复InitialScene/fresh镜像预扣失败：%w", err))
		return
	}
	defer credit.release()
	modelCredit, err := c.runtime.newModelColdCredit(item.ctx)
	if err != nil {
		c.finishLoadError(item, err)
		return
	}
	defer modelCredit.release()
	fresh, err := sceneimport.PrepareRecovery(item.ctx, doc, prepared, modelCreditArgs(modelCredit)...)
	if err == nil && !sceneimport.SameResources(prepared, fresh) {
		err = errors.New("冷恢复资源来源已改变，请另行重新打开文档；作者修改保持")
	}
	if err != nil {
		c.finishLoadError(item, err)
		return
	}
	mapWeather, err := c.prepareMapWeatherRefresh(item, doc, fresh)
	if err != nil {
		c.finishLoadError(item, err)
		return
	}
	if mapWeather.addition != nil {
		fresh.Weather = mapWeather.addition.Catalog
	}
	c.sendInstallation(event{job: item.job, generation: item.generation, doc: doc, prepared: fresh, recoveryCapture: true, recoveryOrder: captureOrder, terrainCredit: credit, modelCredit: modelCredit, mapWeather: mapWeather})
}

func (c *Controller) sendInstallation(e event) {
	e.reply = make(chan error, 1)
	e.terrainCredit.retain()
	if err := e.modelCredit.retain(); err != nil {
		e.terrainCredit.release()
		c.finishLoadError(work{job: e.job, generation: e.generation}, err)
		c.closeCandidate(e.doc)
		return
	}
	select {
	case c.events <- e:
		c.wakeOwnerForEvent(e.generation)
		select {
		case <-e.reply:
		case <-c.ctx.Done():
		}
	case <-c.ctx.Done():
		e.modelCredit.release()
		e.terrainCredit.release()
		c.closeCandidate(e.doc)
	}
}

func (c *Controller) finishInstallationEvent(e *event, err error) {
	credit, reply := e.terrainCredit, e.reply
	e.modelCredit.release()
	e.modelCredit = nil
	e.prepared, e.doc, e.modelClock, e.modelRecovery, e.shadowRecovery, e.cliffRecovery, e.surface, e.terrainCredit, e.coldBudget = nil, nil, nil, nil, nil, nil, nil, nil, nil
	credit.release()
	e.authorPolicy, e.historyBinding = nil, nil
	if reply != nil {
		reply <- err
	}
}

func (c *Controller) send(value event) {
	select {
	case c.events <- value:
		c.wakeOwnerForEvent(value.generation)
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

// 只在真实入队后广播；不持控制器锁发送或等待安装reply，旧代仍交原Tick处理。
func (c *Controller) wakeOwnerForEvent(generation uint64) {
	c.mu.Lock()
	if generation == c.generation && c.loading {
		c.wakeRenderLocked()
	}
	c.mu.Unlock()
}

// 所有冷Open共用宿主唯一Process；恢复沿原Document，不能隐式重播种。
func (c *Controller) authorOpenOptions(work string, paths []string, rules *editdoc.BrushRules, policy *sceneimport.PolicyHolder) editdoc.OpenOptions {
	options := editdoc.OpenOptions{WorkDir: work, ProtectedPaths: paths, Logf: c.opts.Logf, BrushRules: rules, Random: c.opts.Random}
	if policy != nil {
		options.TerrainPolicy, options.PlacementPolicy = policy.Terrain, policy.Placement
	}
	return options
}

func (c *Controller) load(item work) {
	profile, err := sceneimport.ResolveEditorProfile(item.command.EditorProfileID)
	if err != nil {
		c.finishLoadError(item, err)
		return
	}
	gameDir := item.command.GameDir
	if gameDir == "" {
		c.mu.RLock()
		gameDir = c.opts.GameDir
		c.mu.RUnlock()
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
	rules, err := sceneimport.ReadOpenRulesWithProfile(item.ctx, item.command.Path, gameDir, private, profile)
	if err != nil {
		c.finishLoadError(item, fmt.Errorf("准备连续工具规则：%w", err))
		return
	}
	policy := &sceneimport.PolicyHolder{}
	doc, err := editdoc.Open(item.command.Path, c.authorOpenOptions(private, paths, &rules, policy))
	if err != nil {
		c.finishLoadError(item, err)
		return
	}
	c.installOpened(item, doc, gameDir, profile, rules.ID, policy)
}

// installOpened 对已冷打开的候选文档做完整冷准备并交owner安装；Open与整图重排共用。
func (c *Controller) installOpened(item work, doc *editdoc.Document, gameDir string, profile sceneimport.EditorProfile, rulesID string, policy *sceneimport.PolicyHolder) {
	seedCredit, err := quoteInitialTerrainSeed(doc)
	if err != nil {
		doc.Close()
		c.finishLoadError(item, fmt.Errorf("首次作者seed导出前预扣：%w", err))
		return
	}
	defer seedCredit.release()
	modelCredit, err := c.runtime.newModelColdCredit(item.ctx)
	if err != nil {
		doc.Close()
		c.finishLoadError(item, err)
		return
	}
	defer modelCredit.release()
	prepared, err := sceneimport.PrepareRebuildWithProfile(item.ctx, doc, gameDir, profile, item.reuse, func(stage string) {
		c.mu.Lock()
		if c.generation == item.generation {
			c.stage = stage
		}
		c.mu.Unlock()
	}, modelCreditArgs(modelCredit)...)
	if err != nil {
		doc.Close()
		c.finishLoadError(item, err)
		return
	}
	if err = seedCredit.finish(doc); err != nil {
		doc.Close()
		c.finishLoadError(item, fmt.Errorf("首次seed准备身份／信用结束：%w", err))
		return
	}
	if prepared.Rules.ID != rulesID {
		doc.Close()
		c.finishLoadError(item, errors.New("打开期间工具配置来源改变"))
		return
	}
	if evidence := prepared.BlightRulesEvidence; evidence != nil {
		c.log("荒芜作者冷规则：文档=%s RulesID=%s GroundCount=%d PriorityHash=%s 五键=%+v", prepared.Scene.DocID, evidence.RulesID, evidence.GroundCount, evidence.PriorityHash, evidence.Fields)
	}
	if err = bindPreparedNative(doc, prepared); err != nil {
		doc.Close()
		c.finishLoadError(item, fmt.Errorf("绑定原Native运行点：%w", err))
		return
	}
	if err = doc.BindPathingRules(prepared.PathingRules); err != nil {
		doc.Close()
		c.finishLoadError(item, fmt.Errorf("绑定完整寻路资源：%w", err))
		return
	}
	if err = bindPreparedTerrain(doc, prepared); err != nil {
		doc.Close()
		c.finishLoadError(item, fmt.Errorf("绑定真实完整地形运行体：%w", err))
		return
	}
	historyBinding, err := c.newHistoryBinding(doc, prepared, item.generation)
	if err != nil {
		doc.Close()
		c.finishLoadError(item, fmt.Errorf("绑定通用历史预算：%w", err))
		return
	}
	if err = policy.Publish(prepared.Manifest); err != nil {
		doc.Close()
		c.finishLoadError(item, err)
		return
	}
	// 完整冷CPU基线仍在后台准备；owner只接纳已冻结值，不在窗口线程复制所有定义。
	c.mu.Lock()
	if c.generation == item.generation {
		c.stage = "准备模型时钟与恢复基线"
	}
	c.mu.Unlock()
	coldBudget, err := quoteColdTerrainBudget(doc, prepared)
	if err != nil {
		doc.Close()
		c.finishLoadError(item, fmt.Errorf("首次三CP/私有场景构造预扣：%w", err))
		return
	}
	clock, modelCP, shadowCP, err := prepareColdModelState(prepared)
	if err != nil {
		doc.Close()
		c.finishLoadError(item, err)
		return
	}
	cliffCP, surface, err := prepareColdCliffState(prepared)
	if err != nil {
		doc.Close()
		c.finishLoadError(item, err)
		return
	}
	c.sendInstallation(event{job: item.job, generation: item.generation, doc: doc, prepared: prepared, modelClock: clock, modelRecovery: modelCP, shadowRecovery: shadowCP, cliffRecovery: cliffCP, surface: surface, coldBudget: coldBudget, authorPolicy: policy, historyBinding: historyBinding, modelCredit: modelCredit})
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
	if item.command.Action == "recover" || mapResizeAction(item.command.Action) {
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
	token, err := c.beginHistoryOwnerWindow(c.ctx)
	if err != nil {
		return err
	}
	defer c.endHistoryOwnerWindow(token)
	if c.host == nil {
		return errors.New("宿主尚未接入")
	}
	now := time.Now()
	c.mu.Lock()
	c.ownerNow = now
	c.mu.Unlock()
	if err := c.runtime.beginHostRound(c.ctx, now); err != nil {
		return err
	}
	if err := c.advanceModels(now); err != nil {
		return err
	}
	for n := 0; n < 64; n++ {
		select {
		case value := <-c.events:
			c.mu.RLock()
			current := c.generation
			currentDoc := c.doc
			c.mu.RUnlock()
			docID := ""
			if currentDoc != nil {
				docID = currentDoc.State().DocID
			}
			if !eventStillCurrent(value, current, docID) {
				if value.profilePrepare != nil {
					value.profilePrepare.close()
				}
				if value.weather != nil {
					value.weather.closeUnused()
				}
				installation := value.doc != nil
				c.closeCandidate(value.doc)
				c.updateJob(value.job, func(j *Job) { j.Status = "failed"; j.Error = "打开结果已过期" })
				if installation {
					c.finishInstallationEvent(&value, errors.New("安装目标已过期"))
				} else if value.reply != nil {
					value.reply <- errors.New("播放目标已过期")
				}
				continue
			}
			if value.playback != nil {
				err := c.acceptPlayback(value)
				if err != nil {
					c.fail(value.job, err)
				}
				value.reply <- err
				continue
			}
			if value.terrainView != nil {
				err := c.acceptTerrainView(value)
				if err != nil {
					c.fail(value.job, err)
				}
				value.reply <- err
				continue
			}
			if value.weather != nil {
				err := c.acceptWeather(value)
				value.weather.closeUnused()
				if err != nil {
					c.fail(value.job, err)
				}
				value.reply <- err
				continue
			}
			if value.profilePrepare != nil {
				err := c.acceptProfilePrepare(value)
				value.profilePrepare.close()
				if err != nil {
					c.fail(value.job, err)
				}
				value.reply <- err
				continue
			}
			if value.doc != nil {
				err := c.install(value)
				if err != nil {
					c.fail(value.job, err)
					c.mu.Lock()
					c.loading = false
					c.stage = "GPU登记失败"
					c.mu.Unlock()
				}
				c.finishInstallationEvent(&value, err)
				continue
			}
			if value.delta != nil {
				err := c.apply(value)
				if err != nil {
					if value.maintenance {
						c.scheduleFailure(err)
					} else {
						c.fail(value.job, err)
					}
				}
				if value.reply != nil {
					value.reply <- err
				}
			}
		default:
			n = 64
		}
	}
	if err := c.tickViewAndJobs(); err != nil {
		return err
	}
	return c.prepareModelFrame()
}

func (c *Controller) install(e event) (result error) {
	c.mu.RLock()
	old, oldDoc := c.renderer, c.doc
	oldModelCredit := c.activeModelCredit
	width, height, lifecycle := c.width, c.height, c.lifecycle
	previous, revision := c.prepared, c.mirrorRevision
	checkpoint := c.recovery
	modelCheckpoint, clock := c.modelRecovery, c.playback
	previousDNC := c.dnc
	oldEffects := c.fx
	cliffCheckpoint, surface, cliffCatalog := c.cliffRecovery, c.surface, c.cliffCatalog
	if surface == nil {
		surface = c.surfaceBase
	}
	tail := append([]renderTailEntry(nil), c.renderTail...)
	previousCamera := c.camera
	previousScene := c.scene
	c.mu.RUnlock()
	var installCredit *terrainWorkspaceCredit
	defer func() { installCredit.release() }()
	prepared := e.prepared
	coldKept := false
	defer func() {
		if coldKept {
			c.mu.RLock()
			installed := c.activeModelCredit == e.modelCredit
			c.mu.RUnlock()
			if !installed {
				e.modelCredit.release()
			}
		}
	}()
	sameDoc := oldDoc != nil && oldDoc == e.doc
	baseMatchesAuthor := false
	camera := fitTerrainCamera(prepared)
	var surfacePlan terrainSurfacePlan
	defer func() { surfacePlan.abort() }()
	if sameDoc && previousCamera.Revision != 0 {
		camera = previousCamera
	}
	defer func() {
		if result == nil {
			return
		}
		if sameDoc {
			c.blockRender()
			return
		}
		if oldDoc == nil && baseMatchesAuthor && c.preserveInitialRenderBase(e, checkpoint, camera) {
			return
		}
		c.closeCandidate(e.doc)
	}()
	if sameDoc {
		c.mu.RLock()
		validCapture := c.recoveryCaptureValidLocked(e)
		c.mu.RUnlock()
		if prepared.TopologyReady() && !validCapture {
			return errors.New("恢复seed/runtime不在原loading/FIFO/job/generation/Q边界")
		}
		var recoveryQuote render.TerrainRecoveryQuote
		if previous.RampReady() {
			var err error
			if old != nil {
				recoveryQuote, err = old.QuoteTerrainRecovery()
				if err == nil {
					err = c.cacheTerrainOwnerQuote(old, recoveryQuote)
				}
			} else {
				recoveryQuote, err = render.QuoteColdTerrainRecovery(previous.Scene)
			}
			if err != nil {
				return fmt.Errorf("恢复真实owner报价：%w", err)
			}
			if previous.Scene.Water != nil && recoveryQuote.Identity.WaterCatalog != previous.Scene.Water.Phase.CatalogHash {
				return errors.New("恢复报价与原WaterCatalog不符")
			}
			comparison, err := terrainRecoveryWorkspace(previous, prepared, len(tail))
			if err != nil {
				return err
			}
			tailWork, err := terrainRecoveryTailWorkspace(previous, tail)
			if err != nil {
				return err
			}
			objects := max(len(previous.Placements), len(prepared.Placements), len(clock.objects), len(prepared.Scene.Objects))
			for _, entry := range tail {
				if entry.delta != nil {
					objects += len(entry.delta.Added)
				}
			}
			clockWork, err := terrainClockWorkspace(previous, objects)
			if err != nil {
				return err
			}
			dncWork, err := dncCloneWorkspace(prepared)
			if err != nil {
				return err
			}
			clockWork, err = terrainMemoryBytes(terrainMemoryPart{1, clockWork}, terrainMemoryPart{1, dncWork})
			if err != nil {
				return err
			}
			oldMirror, err := terrainPreparedResident(previous)
			if err != nil {
				return err
			}
			work, err := terrainMemoryBytes(terrainMemoryPart{1, comparison}, terrainMemoryPart{1, tailWork}, terrainMemoryPart{1, clockWork}, terrainMemoryPart{1, oldMirror}, terrainMemoryPart{1, recoveryQuote.RecoveryPeakBytes})
			if err != nil {
				return err
			}
			c.mu.RLock()
			cpRoot := c.terrainBudget.cpRoot
			c.mu.RUnlock()
			installCredit, err = c.acquireTerrainWorkspace(work, terrainPreparedRoot(previous), cpRoot)
			if err != nil {
				return fmt.Errorf("三CP/比较/候选Open分配前预扣：%w", err)
			}
			if err = c.retainTerrainPrefix(installCredit, tail); err != nil {
				return err
			}
		}
		if err := restoreTerrainView(previous, prepared); err != nil {
			return err
		}
		// 只在恢复时导出完整暖CPU态；不可在热Apply后全图复制，也不从最终集合归一。
		if old != nil {
			value, err := old.ExportFixedShadowState()
			if err != nil {
				return fmt.Errorf("导出原暖影子checkpoint：%w", err)
			}
			modelValue, modelErr := old.ExportModelState()
			if modelErr != nil {
				return fmt.Errorf("导出原模型checkpoint：%w", modelErr)
			}
			if modelValue == nil || modelValue.Info().Revision != value.Revision {
				return errors.New("模型与影子checkpoint作者基底不同")
			}
			if previous.Cliffs != nil {
				cliffValue, cliffErr := old.ExportCliffRecoveryState()
				if cliffErr != nil {
					return fmt.Errorf("导出原崖坡checkpoint：%w", cliffErr)
				}
				cliffCheckpoint = cliffValue
				catalogMatches := cliffValue != nil && cliffValue.Info().CatalogHash == cliffCatalog
				if cliffValue != nil && previous.Scene.Cliffs != nil && previous.Scene.Cliffs.ResourceUniverseKey != (render.AssetKey{}) {
					ci, qi := cliffValue.Info(), recoveryQuote.Identity
					catalogMatches = ci.CatalogHash != (render.AssetKey{}) && ci.StateKey == qi.SurfaceKey && ci.CliffResourceUniverse == qi.CliffResourceUniverse && ci.CliffCatalogKey == qi.CliffCatalogKey && ci.CliffPaletteKey == qi.CliffPaletteKey && ci.NativePointsKey == qi.NativePointsKey && ci.WaterPreparedCatalog == qi.WaterPreparedCatalog && ci.WaterCreated == qi.WaterCreated && ci.WaterCatalog == qi.WaterCatalog
				}
				if cliffValue == nil || cliffValue.Info().Revision != value.Revision || !catalogMatches {
					return errors.New("三checkpoint作者基底/目录不同")
				}
				// 保存真实导出CP自己的完整hash；后续恢复仍校旧头与逐尾前缀，不拿当前头替旧CP。
				cliffCatalog = cliffValue.Info().CatalogHash
			}
			checkpoint, modelCheckpoint = &value, modelValue
			c.mu.Lock()
			c.recovery, c.modelRecovery, c.cliffRecovery = checkpoint, modelCheckpoint, cliffCheckpoint
			c.cliffCatalog = cliffCatalog
			c.mu.Unlock()
			if previous.RampReady() {
				c.checkpointTerrainCredit(installCredit, terrainPreparedRoot(previous), recoveryQuote.RecoveryRetainedBytes)
			}
		}
		prepared.Scene.ModelRecovery, prepared.Scene.CliffRecovery = modelCheckpoint, cliffCheckpoint
		if err := prepareRenderRecovery(previous, prepared, revision, checkpoint, tail, e.recoveryOrder); err != nil {
			return err
		}
		var err error
		clock, err = prepareModelRecovery(clock, modelCheckpoint, prepared, revision)
		if err != nil {
			return err
		}
		surfacePlan, err = prepareCliffRecovery(previous, prepared, revision, cliffCheckpoint, surface, cliffCatalog)
		if err != nil {
			return err
		}
	} else {
		if prepared.RampReady() && e.coldBudget == nil {
			return errors.New("完整冷资源没有三CP/私有构造前置预算")
		}
		if e.modelClock == nil || e.modelRecovery == nil || e.shadowRecovery == nil {
			return errors.New("后台冷模型基线尚未完整准备")
		}
		if !coldCliffBaseMatches(e) {
			return errors.New("后台冷崖坡/地表基线尚未完整准备")
		}
		cliffCheckpoint, surface = e.cliffRecovery, e.surface
		cliffCatalog = render.AssetKey{}
		if cliffCheckpoint != nil {
			cliffCatalog = cliffCheckpoint.Info().CatalogHash
		}
		surfacePlan = terrainSurfacePlan{surface: surface}
		clock, modelCheckpoint, checkpoint = e.modelClock, e.modelRecovery, e.shadowRecovery
		info := modelCheckpoint.Info()
		if info.DocID != prepared.Scene.DocID || info.Revision != prepared.Scene.Revision || info.SimulationRevision != clock.revision || checkpoint.DocID != info.DocID || checkpoint.Revision != info.Revision {
			return errors.New("后台冷基线与候选文档不一致")
		}

	}
	if state := e.doc.State(); state.DocID != prepared.Scene.DocID || state.Revision != prepared.Scene.Revision {
		return errors.New("登记前作者身份改变，恢复尾部未发布")
	}
	var dnc *dncRuntime
	var dncErr error
	if sameDoc {
		dnc, dncErr = previousDNC.cloneFor(prepared)
	} else {
		dnc, dncErr = newDNCRuntime(prepared)
	}
	if dncErr != nil {
		return dncErr
	}
	baseMatchesAuthor = true
	// 候选GPU资源完整登记前，原renderer/作者/checkpoint/tail都保持可重试。
	if previousScene == ^uint64(0) {
		return errors.New("渲染会话版本已用尽")
	}
	nextScene := previousScene + 1
	if err := e.modelCredit.keep(prepared); err != nil {
		return err
	}
	coldKept = e.modelCredit != nil
	r, err := render.New(c.host.Window.GpuInstance.PrimaryDevice(), nextScene)
	if err != nil {
		return err
	}
	view, err := camera.View(max(width, 1), max(height, 1))
	if err == nil {
		err = r.SetView(view)
	}
	if err == nil {
		err = r.Open(prepared.Scene)
	}
	if err != nil {
		r.Close()
		return err
	}
	fxTail := prepared.Scene.PendingShadowChanges
	var installedQuote render.TerrainRecoveryQuote
	if prepared.RampReady() {
		installedQuote, err = r.QuoteTerrainRecovery()
		if err != nil {
			r.Close()
			return err
		}
		root := terrainPreparedRoot(prepared)
		if installedQuote.Identity.DocID != prepared.Scene.DocID || installedQuote.Identity.Revision != prepared.Scene.Revision || installedQuote.Identity.SurfaceKey != render.AssetKey(root.Surface.Info().Key) || installedQuote.Identity.BlightKey != render.AssetKey(root.Blight.Info().Key) || installedQuote.Identity.PaletteKey != render.AssetKey(root.Surface.PaletteKey()) || sameDoc && installedQuote.Identity.Order != e.recoveryOrder {
			r.Close()
			return errors.New("候选Open的实际接纳报价未到完整作者/Q边界")
		}
	}
	// B对checkpoint/tail只读借用；Open成功后不让Prepared长期保留恢复的大正文。
	prepared.Scene.FixedShadowState = nil
	prepared.Scene.ModelRecovery = nil
	prepared.Scene.PendingShadowChanges = nil
	prepared.Scene.CliffRecovery = nil
	prepared.Scene.PendingCliffChanges = nil
	// 新候选尚未发布时旧owner本身就是完整基底；不为切图另造随后立即丢弃的三CP。
	acceptedTerrain := r.TerrainState()
	if prepared.TopologyReady() && (acceptedTerrain == nil || acceptedTerrain.Info().Key != prepared.Cliffs.State.Info().Key) {
		r.Close()
		return errors.New("真实三CP及完整尾未到作者捕获State")
	}
	historyActual, historyErr := e.doc.ReadHistoryBudgetSnapshot(prepared.Scene.DocID)
	if historyErr != nil {
		r.Close()
		return historyErr
	}
	var clockOwned, clockFixed uint64
	documentOwned := historyActual.Costs.DocumentOwnedBytes
	if prepared.RampReady() {
		clockOwned, err = terrainClockWorkspace(prepared, len(clock.objects))
		if err != nil {
			r.Close()
			return err
		}
		objects, countErr := terrainClockObjects(len(clock.objects))
		if countErr != nil || objects > clockOwned {
			r.Close()
			return editdoc.ErrHistoryBudget
		}
		clockFixed = clockOwned - objects
	}
	var restoredWeather *weatherDocument
	commitWeather, abortWeather := func() {}, func() {}
	weatherPublished := false
	defer func() {
		if !weatherPublished && abortWeather != nil {
			abortWeather()
		}
	}()
	commitInstallation := func(effects *effectDocument, commitFX func()) error {
		c.mu.Lock()
		// GPU准备期间Open仍可更代；发布前同锁重核Q，冲突只关闭候选，旧owner保持。
		if e.generation != c.generation || sameDoc && prepared.TopologyReady() && !c.recoveryCaptureValidLocked(e) {
			c.mu.Unlock()
			return errors.New("登记期间generation/恢复实际Q改变，旧owner保持")
		}
		commitFX()
		// 暖恢复只换一次完整checkpoint；旧flight仍持独立冻结正文及资源lease。
		if oldEffects != nil && oldEffects.weather != nil {
			oldEffects.weather.system.Close()
		}
		if effects != nil {
			effects.weather = restoredWeather
		}
		commitWeather()
		weatherPublished = true
		publishTerrainMirror(prepared, surfacePlan, acceptedTerrain)
		c.surface, c.surfaceBase, c.cliffCatalog = surface, nil, cliffCatalog
		// 冷换代后旧scene不再产生结果；保留作者已提交事实，不能永久占住等待窗口或假完成。
		for id, job := range c.jobs {
			if job.Status == "author_committed" || job.Status == "state_accepted" {
				job.Status = "superseded"
				job.Error = "渲染会话已换代，本状态未独立观察"
				c.jobs[id] = job
				delete(c.goals, id)
			}
		}
		c.doc = e.doc
		if !sameDoc {
			c.authorPolicy = e.authorPolicy
			c.installHistoryBindingLocked(e.historyBinding)
		}
		c.history.observed = historyActual
		c.prepared = prepared
		c.activeModelCredit = e.modelCredit
		c.renderer = r
		if !sameDoc {
			c.terrainBudget = terrainBudgetLedger{documentOwned: documentOwned, clockOwned: clockOwned, clockFixed: clockFixed, baseRoot: terrainPreparedRoot(prepared), owner: installedQuote}
			if prepared.TopologyReady() {
				c.terrainBudget.initialCatalog = catalogIdentity(prepared.Cliffs.Topology.Catalog)
				c.terrainBudget.documentCatalog = prepared.Cliffs.Topology.Catalog
				c.terrainBudget.documentNative = prepared.Scene.NativePoints
			}
		} else {
			c.terrainBudget.documentOwned, c.terrainBudget.clockOwned, c.terrainBudget.clockFixed = documentOwned, clockOwned, clockFixed
			if prepared.TopologyReady() {
				c.terrainBudget.documentCatalog = prepared.Cliffs.Topology.Catalog
				c.terrainBudget.documentNative = prepared.Scene.NativePoints
			}
		}
		// 恢复耗时不计入模拟dt，已接纳的动作、暂停、速度与原锚点保持。
		clock.installed(c.ownerNow)
		c.playback = clock
		c.acceptDNCLocked(dnc)
		c.fx = effects
		c.weather = weatherSummary(effects)
		if !sameDoc {
			c.playbackMemos = nil
			c.playbackMemoOrder = nil
			c.terrainViewMemos = nil
			c.terrainViewMemoOrder = nil
			c.weatherMemos = nil
			c.weatherMemoOrder = nil
			c.profilePrepareMemos = nil
			c.profilePrepareMemoOrder = nil
		}
		c.scene = nextScene
		if sameDoc {
			c.cameraPending = c.camera != camera || c.width != width || c.height != height
		} else {
			c.camera = camera
			c.cameraPending = false
		}
		c.loading = prepared.RampReady()
		c.bootstrapJob = ""
		if c.loading {
			c.bootstrapJob = e.job
		}
		c.schedulePending = nil
		c.stage = "已打开：地表与普通模型"
		if prepared.Scene.Water != nil {
			c.stage += "、普通水面"
		}
		if prepared.Cliffs != nil {
			c.stage += "、普通崖坡"
		}
		if prepared.Blight != nil {
			c.stage += "、现存荒芜"
		}
		c.lastError = ""
		c.errorJob, c.errorOrder, c.errorNeedsPresentation = "", 0, false
		if !sameDoc {
			c.selected = -1
			c.selectedObject = nil
		} else if c.selectedObject != nil {
			if _, exists := prepared.Placements[*c.selectedObject]; !exists {
				c.selectedObject = nil
			}
		}
		c.gesture = nil
		c.mirrorRevision = prepared.Scene.Revision
		if !sameDoc {
			c.terrainQueuedOrder, c.terrainAcceptedOrder = 0, 0
		} else {
			c.terrainAcceptedOrder = e.recoveryOrder
		}
		c.renderTail = nil
		c.renderBlocked = false
		c.recovery = nil
		c.modelRecovery = nil
		c.cliffRecovery = nil
		c.wakeRenderLocked()
		c.opts.GameDir = prepared.GameDir
		if !sameDoc {
			c.brush.GroundID = [4]byte{}
			c.brush.TextureVariation = -1
			for _, choice := range prepared.GroundChoices() {
				if choice.Editable {
					c.brush.GroundID = choice.ID
					break
				}
			}
			for n, p := range prepared.Profiles {
				if p.Ready && p.Editable {
					c.selected = n
					break
				}
			}
		}
		c.mu.Unlock()
		return nil
	}
	if c.runtime != nil {
		if sameDoc && oldEffects != nil {
			for _, change := range fxTail {
				if err = c.runtime.maintainEffects(c.ctx, oldEffects, change); err != nil {
					break
				}
			}
		}
		if err == nil {
			restoredWeather, commitWeather, abortWeather, err = c.stageWeatherRecovery(r, oldEffects, prepared, sameDoc, e.generation, e.mapWeather)
		}
		if err == nil {
			_, err = c.runtime.installEffects(c.ctx, prepared, oldEffects, commitInstallation)
		}
	} else {
		err = commitInstallation(nil, func() {})
	}
	if err != nil {
		r.Close()
		return fmt.Errorf("真实FX逻辑安装/暖尾未接纳：%w", err)
	}
	c.commitTerrainCredit(installCredit, prepared, installedQuote)
	c.host.SetSceneFrameSource(&historyFrameSource{Renderer: r, controller: c})
	if old != nil {
		err = old.Close()
		oldModelCredit.release()
		oldModelCredit = nil
		if err != nil {
			return fmt.Errorf("新owner已安装，关闭旧渲染器失败：%w", err)
		}
	}
	oldModelCredit.release()
	if err = r.SetSuspended(lifecycle != HostActive); err != nil {
		return err
	}
	if oldDoc != nil && oldDoc != e.doc {
		c.closeCandidate(oldDoc)
	}
	c.updateJob(e.job, func(j *Job) {
		j.DocID = e.doc.State().DocID
		j.Revision = e.doc.State().Revision
		j.Status = "author_committed"
		j.ApplyAcceptedUTC = time.Now().UTC()
	})
	if !prepared.RampReady() {
		c.markFrameGoal(e.job, r.Status())
	}
	caps := prepared.Manifest.Stats()
	c.log("冷能力清单：支持地块=%d/%d 可编辑profile=%d/%d 拒绝分类=%v", caps.SupportedCells, caps.TotalCells, caps.EditableProfiles, caps.TotalProfiles, caps.Rejected)
	c.log("地图资源登记完成：文档=%s 作者代=%d 普通对象=%d 未支持分类=%d", prepared.Scene.DocID, prepared.Scene.Revision, len(prepared.Scene.Objects), len(prepared.Unsupported))
	c.log("高度规则：ID=%s 最小=%g 最大=%g 坡度=%g 正向平滑=%v 反向平滑=%v", prepared.Rules.ID, prepared.Rules.MinHeight, prepared.Rules.MaxHeight, prepared.Rules.MaxSlope, prepared.Rules.SmoothNormal, prepared.Rules.SmoothReverse)
	for _, source := range prepared.Sources {
		path := strings.ToLower(strings.ReplaceAll(source.Path, `\`, "/"))
		if path == "ui/miscdata.txt" || path == "ui/worldeditdata.txt" || path == "war3mapmisc.txt" || path == "war3map.w3i" || path == "war3map.shd" || strings.HasPrefix(path, "environment/dnc/") {
			c.log("冷资源来源：路径=%s 来源=%s 字节=%d SHA256=%s", source.Path, source.Source, source.Bytes, source.SHA256)
		}
	}
	for _, ground := range prepared.Scene.Ground {
		c.log("地表原级：地表=%08x SourceMip=%d 采样=单层线性clamp", ground.TileID, ground.SourceMip)
	}
	return nil
}

func (c *Controller) State() Snapshot {
	return c.state(false)
}

// 外部HTTP/MCP读头捕获有界special窗口；内部与GUI继续纯State，避免高频挤掉已发头。
func (c *Controller) StateForRead() Snapshot {
	return c.state(true)
}

func (c *Controller) state(forRead bool) Snapshot {
	c.mu.RLock()
	d, r, p := c.doc, c.renderer, c.prepared
	blocked := c.renderBlocked
	s := Snapshot{Playback: c.playback.snapshot(c.renderBlocked || c.playback != nil && (c.playback.dirty || c.playback.readyRevision != c.playback.revision)), Version: Version, Loading: c.loading, LoadGeneration: c.generation, Stage: c.stage, LastError: c.lastError, Camera: c.camera, Tool: c.tool, SelectedProfile: c.selected, Brush: c.brush, HostLifecycle: c.lifecycle, LastJobID: c.lastJob, Closed: c.closed}
	s.Effects = c.effects
	s.Weather = c.weather
	for i, value := range c.effects.ShoreScalars {
		if value != nil {
			copy := *value
			s.Effects.ShoreScalars[i] = &copy
		}
	}
	if len(c.effects.ShoreMaintenance) <= maxShoreMaintenance {
		// 查询只导出最多256个小值；不借可写正文给调用方。
		s.Effects.ShoreMaintenance = append([]ShoreMaintenanceEvent(nil), c.effects.ShoreMaintenance...)
	} else {
		s.Effects.ShoreMaintenance = nil
		s.Effects.ShoreMaintenanceTruncated = true
	}
	if c.playback != nil {
		s.Water = c.playback.water.snapshot()
	}
	if c.selectedObject != nil {
		v := *c.selectedObject
		s.SelectedObject = &v
	}
	if p != nil {
		profile := p.EditorProfile.Info()
		s.EditorProfile = &profile
		if p.Blight != nil {
			s.TerrainView = terrainViewSnapshot(p)
			s.TerrainView.ShowMapWeather = c.weather.MapWeatherShown
		}
		if d != nil {
			if !c.loading && p.Scene.DocID == d.State().DocID && len(p.Rules.ID) <= 128 {
				s.BrushRulesID = p.Rules.ID
			}
			s.CliffCatalog = cliffCatalogSnapshot(p, d.State().DocID, c.loading)
			s.Blight = blightResourceSnapshot(p, d.State().DocID, c.loading)
			if s.Blight != nil && p.TopologyReady() {
				s.Blight.PreparedQuadCount = p.Cliffs.Topology.InitialBlightQuadCount
			}
			s.Special = specialResourceSnapshot(p, d.State().DocID, c.loading)
		}
		s.Profiles = len(p.Profiles)
		s.Grounds = p.GroundChoices()
		if p.Manifest != nil {
			s.Capabilities = p.Manifest.Stats()
		}
		s.Unsupported = append([]sceneimport.Unsupported(nil), p.Unsupported...)
	}
	c.mu.RUnlock()
	if d != nil {
		if forRead {
			s.Document = d.StateForRead()
		} else {
			s.Document = d.State()
		}
	}
	if r != nil {
		s.Render = r.Status()
		s.LastError = snapshotError(s.LastError, s.Render)
	}
	if s.TerrainView.EnvironmentRevision != 0 {
		s.TerrainView.Pending = blocked || !terrainViewPresented(s.TerrainView, s.Render)
	}
	if blocked {
		if s.LastError != "" {
			s.LastError += "；"
		}
		s.LastError += "画面恢复未完成，作者状态已保留"
	}
	return s
}
func (c *Controller) Job(id string) (Job, bool) {
	c.mu.RLock()
	j, ok := c.jobs[id]
	c.mu.RUnlock()
	if j.Delta != nil {
		d := cloneDelta(*j.Delta)
		j.Delta = &d
	}
	if j.Brush != nil {
		v := *j.Brush
		v.Change = cloneDelta(v.Change)
		j.Brush = &v
	}
	if j.Save != nil {
		s := *j.Save
		s.WrittenMembers = append([]string(nil), s.WrittenMembers...)
		j.Save = &s
	}
	if j.Playback != nil {
		v := *j.Playback
		j.Playback = &v
	}
	if j.Weather != nil {
		v := *j.Weather
		v.Diagnostics = append([]string(nil), v.Diagnostics...)
		j.Weather = &v
	}
	if j.TerrainRuntime != nil {
		v := *j.TerrainRuntime
		j.TerrainRuntime = &v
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
	// 调用方的版本不是授权；只有实际姿态或投影参数变化才发布新一代。
	camera.Revision = c.camera.Revision
	if camera == c.camera {
		return nil
	}
	if c.camera.Revision == ^uint64(0) {
		return errors.New("相机版本已用尽")
	}
	camera.Revision = c.camera.Revision + 1
	c.camera = camera
	c.cameraPending = true
	return nil
}
func (c *Controller) RequestCapture(req render.CaptureRequest) error {
	c.mu.RLock()
	defer c.mu.RUnlock()
	r, clock := c.renderer, c.playback
	if r == nil || clock == nil {
		return errors.New("渲染器尚未就绪")
	}
	if req.DocID != clock.docID || req.Revision != c.mirrorRevision || req.CameraRevision != c.camera.Revision || req.SimulationRevision != clock.revision || c.prepared == nil || req.EnvironmentRevision != c.prepared.Scene.Environment.Revision {
		return fmt.Errorf("%w：截图目标不是当前作者/相机/环境/模型控制状态", render.ErrConflict)
	}
	if c.loadingBeforeInstallLocked() {
		return editdoc.ErrBusy
	}
	// RequestCapture仅预订CPU冻结样本，不做GPU调用；短读锁防desired状态在此处被换代。
	// R86c：同锁内把已发布采样序号交给renderer作绑定下限，与观察层按State核回执的边沿一致。
	return r.RequestCaptureAfter(req, clock.lastSerial)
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
	if err := c.EndPointer(false); err != nil {
		return err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.prepared == nil || index < 0 || index >= len(c.prepared.Profiles) {
		return errors.New("所选模型尚未准备")
	}
	if !c.prepared.Profiles[index].Editable {
		return fmt.Errorf("该模型本批不可编辑：%s", c.prepared.Profiles[index].EditReason)
	}
	c.selected = index
	c.tool = "place"
	return nil
}
func (c *Controller) SetTool(tool string) error {
	switch tool {
	case "browse", "raise", "lower", "plateau", "smooth", "texture", "blight", "place", "select", "move", "rotate", "scale":
	default:
		return errors.New("首期不支持该工具")
	}
	if err := c.EndPointer(false); err != nil {
		return err
	}
	c.mu.Lock()
	available := true
	if brushTool(tool) {
		available = false
		if c.prepared != nil && c.prepared.Manifest != nil {
			stats := c.prepared.Manifest.Stats()
			available = terrainToolAvailable(tool, stats.CliffsPrepared, c.prepared.Manifest.BlightReady() && c.prepared.BlightAuthorReady(), stats.SupportedCells, stats.HeightSupportedCells)
		}
	}
	if !available {
		c.mu.Unlock()
		return errors.New("当前资源没有可安全编辑的普通地块，请查看能力拒绝原因")
	}
	if tool == "texture" && !c.prepared.CanPaint(c.brush.GroundID) {
		c.mu.Unlock()
		return errors.New("请先选择原表可寻址的已载地表纹理")
	}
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
	c.wakeHistoryOwnerLocked()
	c.wakeRenderLocked()
	c.cancel()
	r, d := c.renderer, c.doc
	modelCredit := c.activeModelCredit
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
			if e.profilePrepare != nil {
				e.profilePrepare.close()
			}
			if e.weather != nil {
				e.weather.closeUnused()
			}
			if e.doc != nil && e.doc != d {
				err = errors.Join(err, e.doc.Close())
			}
			if e.doc != nil {
				c.finishInstallationEvent(&e, editdoc.ErrClosed)
			}
		default:
			if c.runtime != nil && c.fx != nil {
				err = errors.Join(err, c.runtime.run(context.Background(), func() error {
					// 与在途Host／Native输入共用FIFO，退出正文后才关闭同一System。
					if c.fx.weather != nil {
						c.fx.weather.system.Close()
						c.fx.weather = nil
					}
					return nil
				}))
				err = errors.Join(err, c.runtime.retireEffects(context.Background(), c.fx))
			}
			modelCredit.release()
			if d != nil {
				err = errors.Join(err, d.Close())
			}
			c.closing.Wait()
			c.mu.Lock()
			c.fx = nil
			c.dnc = nil
			c.effects = EffectSnapshot{}
			c.weather = WeatherSnapshot{}
			// worker和安装事件均已退场，才解除完整尾/旧CP/阶段根的最后C持有。
			for _, credit := range c.terrainBudget.work {
				if credit != nil {
					credit.roots = [2]editdoc.TerrainBudgetRoot{}
					credit.retired = [maxRenderTail]renderTailEntry{}
					credit.nextRoot, credit.cpRoot = editdoc.TerrainBudgetRoot{}, editdoc.TerrainBudgetRoot{}
					credit.bytes, credit.holders = 0, 0
				}
			}
			c.terrainBudget = terrainBudgetLedger{}
			c.history = historyBudgetState{}
			if c.prepared != nil && c.prepared.RampReady() {
				c.renderTail, c.renderReserved = nil, 0
				c.recovery, c.modelRecovery, c.cliffRecovery, c.surfaceBase = nil, nil, nil, nil
				c.doc, c.prepared, c.renderer, c.surface, c.playback, c.schedulePending = nil, nil, nil, nil, nil, nil
			}
			c.mu.Unlock()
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
