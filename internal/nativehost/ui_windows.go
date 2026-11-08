package nativehost

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"
	"unicode/utf16"
	"unsafe"

	"golang.org/x/sys/windows"
	"terrainstudiokaijuv3/internal/app"
	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/sceneimport"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

var user32 = windows.NewLazySystemDLL("user32.dll")
var enumThreadWindows = user32.NewProc("EnumThreadWindows")
var getWindowThreadProcessID = user32.NewProc("GetWindowThreadProcessId")
var getWindowText = user32.NewProc("GetWindowTextW")
var getClientRect = user32.NewProc("GetClientRect")
var createMenu = user32.NewProc("CreateMenu")
var createPopupMenu = user32.NewProc("CreatePopupMenu")
var appendMenu = user32.NewProc("AppendMenuW")
var setMenu = user32.NewProc("SetMenu")
var destroyMenu = user32.NewProc("DestroyMenu")
var drawMenuBar = user32.NewProc("DrawMenuBar")
var checkBlightMenuItem = user32.NewProc("CheckMenuItem")
var enableBlightMenuItem = user32.NewProc("EnableMenuItem")
var createWindowEx = user32.NewProc("CreateWindowExW")
var destroyWindow = user32.NewProc("DestroyWindow")
var showWindow = user32.NewProc("ShowWindow")
var setWindowLong = user32.NewProc("SetWindowLongPtrW")
var callWindowProc = user32.NewProc("CallWindowProcW")
var setWindowText = user32.NewProc("SetWindowTextW")
var sendMessage = user32.NewProc("SendMessageW")
var moveWindow = user32.NewProc("MoveWindow")
var getFocus = user32.NewProc("GetFocus")
var setFocus = user32.NewProc("SetFocus")
var peekMessage = user32.NewProc("PeekMessageW")
var translateMessage = user32.NewProc("TranslateMessage")
var dispatchMessage = user32.NewProc("DispatchMessageW")
var postQuitMessage = user32.NewProc("PostQuitMessage")
var registerClassEx = user32.NewProc("RegisterClassExW")
var defWindowProc = user32.NewProc("DefWindowProcW")
var loadCursor = user32.NewProc("LoadCursorW")
var getStockObject = windows.NewLazySystemDLL("gdi32.dll").NewProc("GetStockObject")
var getModuleHandle = windows.NewLazySystemDLL("kernel32.dll").NewProc("GetModuleHandleW")
var messageBox = user32.NewProc("MessageBoxW")
var comdlg32 = windows.NewLazySystemDLL("comdlg32.dll")
var getOpenFileName = comdlg32.NewProc("GetOpenFileNameW")
var getSaveFileName = comdlg32.NewProc("GetSaveFileNameW")
var commDlgExtendedError = comdlg32.NewProc("CommDlgExtendedError")

const (
	menuOpen = 1001 + iota
	menuSave
	menuExit
	menuUndo
	menuRedo
	menuBrowse
	menuRaise
	menuLower
	menuPlace
	menuModels
	menuRecover
	menuHelp
	menuGame
	menuPlateau
	menuSmooth
	menuSelect
	menuMove
	menuRotate
	menuScale
	menuDelete
	menuCircle
	menuSquare
	menuTexture
	menuTextures
	menuBlight
)
const menuSizeBase = 1100
const menuTextureVariationBase = 1200
const (
	wmCommand          = 0x111
	wmClose            = 0x10
	wmSize             = 5
	gwlpWndProc        = ^uintptr(3)
	wmSetFont          = 0x30
	wmQuit             = 0x12
	wmKeyDown          = 0x100
	ownedMessageBudget = 32
)

type rect struct{ Left, Top, Right, Bottom int32 }
type windowPoint struct{ X, Y int32 }
type windowMessage struct {
	Window         uintptr
	Message        uint32
	WParam, LParam uintptr
	Time           uint32
	Point          windowPoint
	Private        uint32
}
type windowClass struct {
	Size, Style                        uint32
	Procedure                          uintptr
	ClassExtra, WindowExtra            int32
	Instance, Icon, Cursor, Background uintptr
	MenuName, ClassName                *uint16
	SmallIcon                          uintptr
}

var pickerClassOnce sync.Once
var pickerClassError error
var pickerInstance uintptr

const pickerClassName = "TerrainStudioV3ModelPicker"

type windowUI struct {
	c                                                   *app.Controller
	options                                             Options
	quit                                                func()
	hwnd, menu, oldProc, callback                       uintptr
	picker, search, list, pickerOldProc, pickerCallback uintptr
	indices                                             []int
	pickerMode                                          string
	pickerDocID                                         string
	playbackObject                                      app.PlaybackObject
	playbackSequences                                   []mdx.ClassicSequenceInfo
	modal, closed                                       bool
	inputBarrier                                        bool
	lastRefresh                                         time.Time
	lastTitle                                           string
	errors                                              uiErrorState
	resizing                                            bool
	input                                               pointerInput
	commands                                            []int
	captureSet, captureRelease                          func()
	lastPointer                                         time.Time
}

func ensurePickerClass() error {
	pickerClassOnce.Do(func() {
		pickerInstance, _, _ = getModuleHandle.Call(0)
		cursor, _, _ := loadCursor.Call(0, 32512)
		class := windowClass{Procedure: defWindowProc.Addr(), Instance: pickerInstance, Cursor: cursor, Background: 6, ClassName: wide(pickerClassName)}
		class.Size = uint32(unsafe.Sizeof(class))
		atom, _, err := registerClassEx.Call(uintptr(unsafe.Pointer(&class)))
		if atom == 0 {
			pickerClassError = fmt.Errorf("注册普通选择器窗口类：%w", err)
		}
	})
	return pickerClassError
}

// 框架只泵主HWND；自有非模态窗口及其子控件在同owner线程定额派发。
// 窗口关闭后立即停，WM_QUIT原样归还线程，不取主窗口或其它应用的消息。
func drainOwnedMessages(window func() uintptr, pop func(uintptr) (windowMessage, bool), dispatch func(windowMessage), quit func(int32)) int {
	for n := 0; n < ownedMessageBudget; n++ {
		hwnd := window()
		if hwnd == 0 {
			return n
		}
		message, ok := pop(hwnd)
		if !ok {
			return n
		}
		if message.Message == wmQuit {
			quit(int32(message.WParam))
			return n
		}
		dispatch(message)
	}
	return ownedMessageBudget
}

func (u *windowUI) pump() {
	drainOwnedMessages(func() uintptr { return u.picker }, func(hwnd uintptr) (windowMessage, bool) {
		var message windowMessage
		ok, _, _ := peekMessage.Call(uintptr(unsafe.Pointer(&message)), hwnd, 0, 0, 1)
		return message, ok != 0
	}, func(message windowMessage) {
		if message.Message == wmKeyDown && message.WParam == 27 {
			u.closePicker()
			return
		}
		if message.Message == wmKeyDown && message.WParam == 13 && (message.Window == u.list || u.pickerMode == "seek" && message.Window == u.search) {
			u.acceptPicker()
			return
		}
		translateMessage.Call(uintptr(unsafe.Pointer(&message)))
		dispatchMessage.Call(uintptr(unsafe.Pointer(&message)))
	}, func(code int32) { postQuitMessage.Call(uintptr(code)) })
}

func captionText(value string, limit int) string {
	value = strings.NewReplacer("\r", " ", "\n", " ").Replace(value)
	r := []rune(value)
	if len(r) > limit {
		return string(r[:limit]) + "…"
	}
	return value
}
func windowTitle(s app.Snapshot, job *app.Job, localFailure, address string) string {
	tool := map[string]string{"browse": "浏览", "raise": "升高", "lower": "降低", "plateau": "平台", "smooth": "平滑", "texture": "地表纹理", "blight": "荒芜", "place": "摆放", "select": "选择", "move": "移动", "rotate": "旋转", "scale": "缩放"}[s.Tool]
	if tool == "" {
		tool = "浏览"
	}
	title := fmt.Sprintf("地形工作室 V3 %s | FPS %.1f", app.Version, s.Render.RenderFPS)
	if address != "" {
		title += " | MCP " + address
	}
	title += " [" + tool + "]"
	if s.Tool == "raise" || s.Tool == "lower" || s.Tool == "plateau" || s.Tool == "smooth" || s.Tool == "texture" || s.Tool == "blight" {
		shape := "圆"
		if s.Brush.Shape == editdoc.BrushSquare {
			shape = "方"
		}
		title += fmt.Sprintf(" %s形%d", shape, s.Brush.Size)
		if s.Tool == "texture" {
			variation := "自动变化"
			if s.Brush.TextureVariation >= 0 {
				variation = fmt.Sprintf("变化%d", s.Brush.TextureVariation)
			}
			title += fmt.Sprintf(" %s %s", s.Brush.GroundID, variation)
		}
	}
	if s.Document.Dirty {
		title += " *未保存"
	}
	state := s.Stage
	if s.Document.Saving {
		state = "正在后台另存副本"
	}
	if s.Loading {
		state = "后台准备：" + s.Stage
	}
	if job != nil {
		switch job.Status {
		case "queued", "running":
			state = "正在处理操作"
		case "author_committed", "state_accepted":
			state = "修改已接纳，等待画面更新"
		}
	}
	if s.LastError != "" {
		state = "操作失败：" + captionText(s.LastError, 88)
	}
	if job != nil && job.Status == "failed" && job.Error != "" && !strings.Contains(state, job.Error) {
		state += "；作者操作失败：" + captionText(job.Error, 48)
	}
	if localFailure != "" && !strings.Contains(state, localFailure) {
		state += "；操作失败：" + captionText(localFailure, 48)
	}
	if s.HostLifecycle == app.HostSuspended {
		state = "窗口暂停，修改已保留，恢复后更新；" + state
	} else if s.HostLifecycle == app.HostResizing {
		state = "正在调整窗口，画面暂缓；" + state
	} else if s.Render.PresentationPending {
		state = "画面恢复中，修改已保留；" + state
	}
	if s.Playback.DocID != "" {
		title += " [" + previewAnimationTitle(s.Playback) + "]"
	}
	title += " | " + state
	if s.Document.SourcePath != "" {
		title += " | " + captionText(filepath.Base(s.Document.SourcePath), 36)
	}
	return title
}

func wide(s string) *uint16 { p, _ := windows.UTF16PtrFromString(s); return p }
func message(hwnd uintptr, text string) {
	messageBox.Call(hwnd, uintptr(unsafe.Pointer(wide(text))), uintptr(unsafe.Pointer(wide("地形工作室 V3"))), 0x40)
}

func findWindow(title string) (uintptr, error) {
	var found uintptr
	callback := syscall.NewCallback(func(hwnd, lparam uintptr) uintptr {
		var pid uint32
		getWindowThreadProcessID.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
		if pid != uint32(os.Getpid()) {
			return 1
		}
		var text [512]uint16
		getWindowText.Call(hwnd, uintptr(unsafe.Pointer(&text[0])), uintptr(len(text)))
		if windows.UTF16ToString(text[:]) == title {
			found = hwnd
			return 0
		}
		return 1
	})
	enumThreadWindows.Call(uintptr(windows.GetCurrentThreadId()), callback, 0)
	if found == 0 {
		return 0, errors.New("未找到本进程已创建的原生主窗口")
	}
	return found, nil
}

func newWindowUI(c *app.Controller, options Options, quit func()) (*windowUI, error) {
	hwnd, err := findWindow(options.Title)
	if err != nil {
		return nil, err
	}
	u := &windowUI{c: c, options: options, quit: quit, hwnd: hwnd}
	u.menu, _, _ = createMenu.Call()
	if u.menu == 0 {
		return nil, errors.New("创建原生菜单失败")
	}
	section := func(name string, items []struct {
		id   int
		text string
	}) {
		m, _, _ := createPopupMenu.Call()
		for _, item := range items {
			appendMenu.Call(m, 0, uintptr(item.id), uintptr(unsafe.Pointer(wide(item.text))))
		}
		appendMenu.Call(u.menu, 0x10, m, uintptr(unsafe.Pointer(wide(name))))
	}
	section("文件", []struct {
		id   int
		text string
	}{{menuGame, "选择魔兽客户端…"}, {menuOpen, "打开地图…"}, {menuSave, "另存副本…"}, {menuExit, "退出"}})
	section("编辑", []struct {
		id   int
		text string
	}{{menuUndo, "撤销  Ctrl+Z"}, {menuRedo, "重做  Ctrl+Y"}, {menuRecover, "恢复当前画面"}})
	section("工具", []struct {
		id   int
		text string
	}{{menuBrowse, "浏览：左拖旋转，右拖平移，滚轮缩放"}, {menuRaise, "升高：按住连续绘制"}, {menuLower, "降低：按住连续绘制"}, {menuPlateau, "平台：取落笔高度"}, {menuSmooth, "平滑：Shift反向"}, {menuTextures, "选择已载地表纹理…"}, {menuTexture, "涂绘所选地表纹理"}, {menuBlight, "荒芜：涂绘；Shift清除"}, {menuCircle, "笔刷：圆形"}, {menuSquare, "笔刷：方形"}, {menuModels, "选择可编辑的已载装饰物…"}, {menuPlace, "摆放所选装饰物"}, {menuSelect, "选择对象"}, {menuMove, "移动所选对象：单击目标地面"}, {menuRotate, "旋转所选对象：单击+15°，Shift反向"}, {menuScale, "缩放所选对象：单击×1.1，Shift反向"}, {menuDelete, "删除所选对象  Delete"}})
	sizeItems := []struct {
		id   int
		text string
	}{}
	for n := 1; n <= 8; n++ {
		sizeItems = append(sizeItems, struct {
			id   int
			text string
		}{menuSizeBase + n, fmt.Sprintf("大小 %d", n)})
	}
	section("笔刷大小", sizeItems)
	variationItems := []struct {
		id   int
		text string
	}{{menuTextureVariationBase, "自动加权变化"}}
	for n := 0; n <= 31; n++ {
		variationItems = append(variationItems, struct {
			id   int
			text string
		}{menuTextureVariationBase + n + 1, fmt.Sprintf("固定变化 %d", n)})
	}
	section("纹理变化", variationItems)
	section("预览动画", playbackMenuItems())
	section("地表显示", []struct {
		id   int
		text string
	}{{menuShowBlight, "显示荒芜"}})
	section("帮助", []struct {
		id   int
		text string
	}{{menuHelp, "首期范围与操作"}})
	setMenu.Call(hwnd, u.menu)
	drawMenuBar.Call(hwnd)
	u.callback = syscall.NewCallback(func(h, m, w, l uintptr) uintptr {
		u.inputMessage(m, w, l)
		switch m {
		case wmCommand:
			u.queueCommand(int(w & 0xffff))
			return 0
		case wmClose:
			pendingInput := u.input.down || len(u.input.queue) != 0
			u.endNativePointer(true, "窗口关闭", wmClose, 0)
			if u.c.State().Document.Dirty || pendingInput {
				answer, _, _ := messageBox.Call(h, uintptr(unsafe.Pointer(wide("有尚未保存的修改。确认退出并放弃这些修改？"))), uintptr(unsafe.Pointer(wide("退出地形工作室"))), 0x24)
				if answer != 6 {
					return 0
				}
			}
		}
		value, _, _ := callWindowProc.Call(u.oldProc, h, m, w, l)
		return value
	})
	u.oldProc, _, err = setWindowLong.Call(hwnd, gwlpWndProc, u.callback)
	if u.oldProc == 0 {
		u.close()
		return nil, fmt.Errorf("接入原生菜单：%w", err)
	}
	u.refresh(time.Now())
	return u, nil
}

func (u *windowUI) command(id int) {
	u.inputBarrier = true
	u.clearIssue(uiLocalError)
	if err := u.c.EndPointer(false); err != nil {
		u.showError(err)
		return
	}
	if u.playbackCommand(id) {
		return
	}
	if control, ok := blightViewControlForMenu(id, u.c.State().TerrainView); ok {
		if _, err := u.c.MenuTerrainView(*control.ShowBlight); err != nil {
			u.showError(err)
		}
		return
	}
	if tool, ok := nativeToolForMenu(id); ok {
		if err := u.c.SetTool(tool); err != nil {
			u.showError(err)
		}
		return
	}
	if id >= menuTextureVariationBase && id <= menuTextureVariationBase+32 {
		if err := u.c.SetTexture(u.c.State().Brush.GroundID, int32(id-menuTextureVariationBase-1)); err != nil {
			u.showError(err)
		}
		return
	}
	if id > menuSizeBase && id <= menuSizeBase+8 {
		s := u.c.State()
		if err := u.c.SetBrush(uint8(id-menuSizeBase), s.Brush.Shape); err != nil {
			u.showError(err)
		}
		return
	}
	switch id {
	case menuTextures:
		if err := u.openTexturePicker(); err != nil {
			u.showError(err)
		}
	case menuGame:
		dir, err := chooseClient(u.hwnd)
		if err != nil {
			u.showError(err)
		} else if dir != "" {
			u.options.GameDir = dir
		}
	case menuOpen:
		if u.c.State().Document.Dirty {
			answer, _, _ := messageBox.Call(u.hwnd, uintptr(unsafe.Pointer(wide("当前地图有未保存修改。确认打开另一地图并放弃这些修改？"))), uintptr(unsafe.Pointer(wide("打开地图"))), 0x24)
			if answer != 6 {
				return
			}
		}
		path, err := chooseMap(u.hwnd, false, u.options.ProjectDir)
		if err != nil {
			u.showError(err)
			return
		}
		if path == "" {
			return
		}
		gameDir := u.c.ResolveOpenClientDir(path, u.options.GameDir)
		if gameDir == "" {
			gameDir, err = chooseClient(u.hwnd)
			if err != nil {
				u.showError(err)
				return
			}
			if gameDir == "" {
				return
			}
			u.options.GameDir = gameDir
		}
		if _, err = u.c.MenuAction("open", path, gameDir); err != nil {
			u.showError(err)
		}
	case menuSave:
		path, err := chooseMap(u.hwnd, true, u.options.ProjectDir)
		if err != nil {
			u.showError(err)
		} else if path != "" {
			u.authorPath("save", path)
		}
	case menuExit:
		sendMessage.Call(u.hwnd, wmClose, 0, 0)
	case menuUndo:
		u.author("undo")
	case menuRedo:
		u.author("redo")
	case menuRecover:
		u.author("recover")
	case menuBrowse:
		u.c.SetTool("browse")
	case menuRaise:
		u.c.SetTool("raise")
	case menuLower:
		u.c.SetTool("lower")
	case menuPlateau:
		u.c.SetTool("plateau")
	case menuSmooth:
		u.c.SetTool("smooth")
	case menuSelect:
		u.c.SetTool("select")
	case menuMove:
		u.c.SetTool("move")
	case menuRotate:
		u.c.SetTool("rotate")
	case menuScale:
		u.c.SetTool("scale")
	case menuDelete:
		if _, err := u.c.DeleteSelected(); err != nil {
			u.showError(err)
		}
	case menuCircle, menuSquare:
		shape := editdoc.BrushCircle
		if id == menuSquare {
			shape = editdoc.BrushSquare
		}
		if err := u.c.SetBrush(u.c.State().Brush.Size, shape); err != nil {
			u.showError(err)
		}
	case menuPlace:
		if err := u.c.SetTool("place"); err != nil {
			u.showError(err)
		}
	case menuModels:
		if err := u.openPicker(); err != nil {
			u.showError(err)
		}
	case menuHelp:
		message(u.hwnd, "本阶段：普通地表与纹理涂绘、固定正午环境、保存阴影与固定影子；经典主网格与普通水动态预览，暂停冻结场景动画；模型速度和动作定位不改水相位，控制在预览动画菜单。\n普通干陆荒芜可置清；高度闭包含荒芜仍拒绝。水位/深浅水作者工具、岸浪、复杂地形、荒芜puff/完整FX、粒子、附件、局部灯与运行形变仍待后续完整模块。\n\n连续高度：升高/降低/平台/平滑，按住左键绘制；Shift反向，平台取第一笔高度。大小1–8、圆形/方形可选。\n荒芜：选择荒芜工具按住左键置；每次输入以Shift清除，保留底纹；显示荒芜开关只控制显示。\n纹理：先选择已载地表，自动加权或固定变化0–31，再按住左键涂绘。未支持地块或原表不可寻址项明确拒绝。\n一笔手势一次撤销；Esc或失焦结束并保留已修改部分，仍可撤销。\n对象只开放已载且完整派生资源已就绪、没有未支持消费者的类型，可增删移旋缩。\n高度、纹理或对象依赖改变后，阻挡/可通行派生网格按完整地形与对象重新生成，另存可能替换原手工寻路。原地图只读；编辑、历史和另存共用队列。")
	}
}
func (u *windowUI) author(action string) { u.authorPath(action, "") }
func (u *windowUI) authorPath(action, path string) {
	u.endNativePointer(false, "历史或保存结束手势", 0, 0)
	if _, err := u.c.MenuAction(action, path, ""); err != nil {
		u.showError(err)
	}
}
func (u *windowUI) showError(err error) {
	u.showIssue(uiLocalError, err)
}
func (u *windowUI) showIssue(kind int, err error) {
	if err == nil {
		return
	}
	scope, order, _ := u.c.UIErrorScope()
	if !u.errors.set(kind, scope, order, err.Error()) {
		return
	}
	if u.options.Logf != nil {
		u.options.Logf("界面当前失败：域=%d 身份=%s %v", kind, scope, err)
	}
	u.lastRefresh = time.Time{}
	u.refresh(time.Now())
}
func (u *windowUI) clearIssue(kind int) {
	old := u.errors.clear(kind)
	if old.message != "" && u.options.Logf != nil {
		u.options.Logf("界面失败转为历史：域=%d 身份=%s 重复抑制=%d", kind, old.scope, old.suppressed)
	}
}
func (u *windowUI) blocksInput(x, y float64) bool {
	if u.modal || u.picker != 0 {
		return true
	}
	var r rect
	getClientRect.Call(u.hwnd, uintptr(unsafe.Pointer(&r)))
	return x < 0 || y < 0 || x >= float64(r.Right) || y >= float64(r.Bottom)
}
func (u *windowUI) refresh(now time.Time) {
	refreshTitle := now.Sub(u.lastRefresh) >= 200*time.Millisecond
	var s app.Snapshot
	var environmentRevision uint64
	var showBlight bool
	if refreshTitle {
		s = u.c.State()
		environmentRevision, showBlight = s.TerrainView.EnvironmentRevision, s.TerrainView.ShowBlight
	} else {
		environmentRevision, showBlight = u.c.TerrainMenuState()
	}
	checked := uintptr(0)
	if showBlight {
		checked = 8
	}
	checkBlightMenuItem.Call(u.menu, menuShowBlight, checked)
	enabled := uintptr(0)
	if environmentRevision == 0 {
		enabled = 1
	}
	enableBlightMenuItem.Call(u.menu, menuShowBlight, enabled)
	if !refreshTitle {
		return
	}
	u.lastRefresh = now
	scope, _, success := u.c.UIErrorScope()
	u.errors.reconcile(scope, success, s.LastError)
	var job *app.Job
	if s.LastJobID != "" {
		if j, ok := u.c.Job(s.LastJobID); ok {
			job = &j
		}
	}
	title := windowTitle(s, job, u.errors.message(), u.options.MCPAddress)
	if title != u.lastTitle {
		u.lastTitle = title
		setWindowText.Call(u.hwnd, uintptr(unsafe.Pointer(wide(title))))
	}
}

func (u *windowUI) openPicker() error        { return u.openPickerFor("model") }
func (u *windowUI) openTexturePicker() error { return u.openPickerFor("texture") }
func (u *windowUI) openPickerFor(mode string) error {
	u.inputBarrier = true
	if u.picker != 0 {
		if u.pickerMode == mode {
			showWindow.Call(u.picker, 5)
			return nil
		}
		u.closePicker()
	}
	if mode == "texture" && len(u.c.State().Grounds) == 0 {
		return errors.New("尚无已载地表目录")
	}
	if mode == "model" && len(u.c.Profiles()) == 0 {
		return errors.New("尚无已载装饰物目录")
	}
	if mode == "sequence" || mode == "seek" {
		if err := u.preparePlaybackPicker(mode); err != nil {
			return err
		}
	}
	u.pickerMode = mode
	u.pickerDocID = u.c.State().Document.DocID
	if err := ensurePickerClass(); err != nil {
		return err
	}
	title := "选择已载装饰物（双击确认）"
	if mode == "texture" {
		title = "选择已载地表纹理（双击确认）"
	}
	if mode == "sequence" {
		title = "选择所选对象动作（双击确认）"
	}
	if mode == "seek" {
		title = "定位所选动作：输入毫秒后按Enter（并暂停）"
	}
	u.picker, _, _ = createWindowEx.Call(0x80, uintptr(unsafe.Pointer(wide(pickerClassName))), uintptr(unsafe.Pointer(wide(title))), 0x00cf0000|0x10000000|0x02000000|0x04000000, 100, 100, 620, 480, u.hwnd, 0, pickerInstance, 0)
	if u.picker == 0 {
		return errors.New("创建已载模型选择窗失败")
	}
	u.search, _, _ = createWindowEx.Call(0x200, uintptr(unsafe.Pointer(wide("EDIT"))), 0, 0x50000000|0x10000|0x80, 12, 12, 575, 28, u.picker, 2001, 0, 0)
	u.list, _, _ = createWindowEx.Call(0x200, uintptr(unsafe.Pointer(wide("LISTBOX"))), 0, 0x50000000|0x00200000|0x10000|1, 12, 50, 575, 365, u.picker, 2002, 0, 0)
	if u.search == 0 || u.list == 0 {
		u.closePicker()
		return errors.New("创建模型筛选控件失败")
	}
	font, _, _ := getStockObject.Call(17)
	sendMessage.Call(u.search, wmSetFont, font, 1)
	sendMessage.Call(u.list, wmSetFont, font, 1)
	// Go回调槽不能回收，每个宿主只创建一次，反复开关复用同一回调。
	if u.pickerCallback == 0 {
		u.pickerCallback = syscall.NewCallback(func(h, m, w, l uintptr) uintptr {
			if h != u.picker {
				value, _, _ := callWindowProc.Call(u.pickerOldProc, h, m, w, l)
				return value
			}
			if m == wmClose {
				u.closePicker()
				return 0
			}
			if m == wmSize {
				u.layoutPicker()
			}
			if m == 0x82 {
				u.picker, u.search, u.list = 0, 0, 0
				u.inputBarrier = true
			}
			if m == wmCommand {
				code := int(w >> 16)
				if int(w&0xffff) == 2001 && code == 0x300 {
					if err := u.fillPicker(); err != nil {
						u.showError(err)
					}
				}
				if int(w&0xffff) == 2002 && code == 2 {
					u.acceptPicker()
				}
				return 0
			}
			v, _, _ := callWindowProc.Call(u.pickerOldProc, h, m, w, l)
			return v
		})
	}
	var err error
	u.pickerOldProc, _, err = setWindowLong.Call(u.picker, gwlpWndProc, u.pickerCallback)
	if u.pickerOldProc == 0 {
		u.closePicker()
		return fmt.Errorf("接入模型选择器：%w", err)
	}
	u.layoutPicker()
	if mode == "seek" {
		setWindowText.Call(u.search, uintptr(unsafe.Pointer(wide(fmt.Sprintf("%d", u.playbackObject.FrameMS)))))
	}
	if err := u.fillPicker(); err != nil {
		u.closePicker()
		return err
	}
	showWindow.Call(u.picker, 5)
	setFocus.Call(u.search)
	return nil
}
func (u *windowUI) closePicker() {
	h := u.picker
	u.picker, u.search, u.list = 0, 0, 0
	u.indices = nil
	u.playbackSequences = nil
	u.playbackObject = app.PlaybackObject{}
	u.inputBarrier = true
	if h != 0 {
		destroyWindow.Call(h)
	}
}
func (u *windowUI) acceptPicker() {
	if u.pickerMode == "sequence" || u.pickerMode == "seek" {
		if err := u.acceptPlaybackPicker(); err != nil {
			u.showError(err)
		} else {
			u.clearIssue(uiLocalError)
			u.closePicker()
		}
		return
	}
	row, _, _ := sendMessage.Call(u.list, 0x188, 0, 0)
	if int(row) < 0 || int(row) >= len(u.indices) {
		return
	}
	var err error
	index := u.indices[int(row)]
	if u.c.State().Document.DocID != u.pickerDocID {
		err = errors.New("当前地图已改变，请关闭选择器后重新选择")
	} else if u.pickerMode == "texture" {
		state := u.c.State()
		if index < 0 || index >= len(state.Grounds) {
			err = errors.New("地表目录已改变，请重新选择")
		} else if !state.Grounds[index].Editable {
			err = fmt.Errorf("该地表项不可涂绘：%s", state.Grounds[index].Reason)
		} else {
			err = u.c.SetTexture(state.Grounds[index].ID, state.Brush.TextureVariation)
		}
	} else {
		err = u.c.SelectProfile(index)
	}
	if err != nil {
		u.showError(err)
	} else {
		u.clearIssue(uiLocalError)
		u.closePicker()
	}
}
func (u *windowUI) layoutPicker() {
	if u.picker == 0 {
		return
	}
	var r rect
	getClientRect.Call(u.picker, uintptr(unsafe.Pointer(&r)))
	width := uintptr(max(r.Right-24, 1))
	if u.search != 0 {
		moveWindow.Call(u.search, 12, 12, width, 28, 1)
	}
	if u.list != 0 {
		moveWindow.Call(u.list, 12, 50, width, uintptr(max(r.Bottom-62, 1)), 1)
	}
}
func (u *windowUI) fillPicker() error {
	var text [512]uint16
	getWindowText.Call(u.search, uintptr(unsafe.Pointer(&text[0])), uintptr(len(text)))
	query := strings.ToLower(windows.UTF16ToString(text[:]))
	sendMessage.Call(u.list, 0x184, 0, 0)
	u.indices = u.indices[:0]
	if u.pickerMode == "sequence" || u.pickerMode == "seek" {
		return u.fillPlaybackPicker(query)
	}
	if u.pickerMode == "texture" {
		for n, ground := range u.c.State().Grounds {
			label := groundPickerLabel(ground)
			if !strings.Contains(strings.ToLower(label), query) {
				continue
			}
			result, _, _ := sendMessage.Call(u.list, 0x180, 0, uintptr(unsafe.Pointer(wide(label))))
			if result == ^uintptr(0) || result == ^uintptr(1) {
				return errors.New("地表选择器添加条目失败")
			}
			u.indices = append(u.indices, n)
		}
		return nil
	}
	for n, p := range u.c.Profiles() {
		label := fmt.Sprintf("%s / %d  %s  %s", p.TypeID, p.Variation, p.Name, p.Path)
		if !p.Ready || !strings.Contains(strings.ToLower(label), query) {
			continue
		}
		if !p.Editable {
			label += "  [不可编辑：" + p.EditReason + "]"
		}
		result, _, _ := sendMessage.Call(u.list, 0x180, 0, uintptr(unsafe.Pointer(wide(label))))
		if result == ^uintptr(0) || result == ^uintptr(1) {
			return errors.New("模型选择器添加条目失败")
		}
		u.indices = append(u.indices, n)
	}
	return nil
}

func groundPickerLabel(v sceneimport.GroundChoice) string {
	label := fmt.Sprintf("%s  原地表项 %d", v.ID, v.Index+1)
	if !v.Editable {
		label += "  [不可涂绘：" + v.Reason + "]"
	}
	return label
}
func (u *windowUI) close() {
	if u == nil || u.closed {
		return
	}
	u.closed = true
	if u.picker != 0 {
		u.closePicker()
	}
	if u.oldProc != 0 {
		setWindowLong.Call(u.hwnd, gwlpWndProc, u.oldProc)
	}
	if u.menu != 0 {
		setMenu.Call(u.hwnd, 0)
		destroyMenu.Call(u.menu)
	}
}

// OPENFILENAMEW保留平台指针大小对齐；另存最终仍由app和作者层双重核实新路径。
type openFileName struct {
	Size                         uint32
	Owner, Instance              uintptr
	Filter, CustomFilter         *uint16
	MaxCustomFilter, FilterIndex uint32
	File                         *uint16
	MaxFile                      uint32
	FileTitle                    *uint16
	MaxFileTitle                 uint32
	InitialDir, Title            *uint16
	Flags                        uint32
	FileOffset, FileExtension    uint16
	DefaultExt                   *uint16
	CustomData                   uintptr
	Hook                         uintptr
	TemplateName                 *uint16
	Reserved                     uintptr
	Reserved32, FlagsEx          uint32
}

func chooseMap(owner uintptr, save bool, project string) (string, error) {
	var file [32768]uint16
	filter := utf16.Encode([]rune("Warcraft III地图 (*.w3x;*.w3m)\x00*.w3x;*.w3m\x00所有文件\x00*.*\x00\x00"))
	title := "打开地图（原文件只读）"
	initial := project
	flags := uint32(0x80000 | 0x800 | 0x8 | 0x1000)
	if save {
		title = "另存副本到本项目bin新路径"
		initial = filepath.Join(project, "bin")
		if err := os.MkdirAll(initial, 0700); err != nil {
			return "", err
		}
		flags = 0x80000 | 0x800 | 0x8 | 0x2
	}
	opts := openFileName{Owner: owner, Filter: &filter[0], FilterIndex: 1, File: &file[0], MaxFile: uint32(len(file)), InitialDir: wide(initial), Title: wide(title), Flags: flags, DefaultExt: wide("w3x")}
	opts.Size = uint32(unsafe.Sizeof(opts))
	var accepted uintptr
	if save {
		accepted, _, _ = getSaveFileName.Call(uintptr(unsafe.Pointer(&opts)))
	} else {
		accepted, _, _ = getOpenFileName.Call(uintptr(unsafe.Pointer(&opts)))
	}
	if accepted == 0 {
		code, _, _ := commDlgExtendedError.Call()
		if code != 0 {
			return "", fmt.Errorf("系统文件选择器失败：0x%x", code)
		}
		return "", nil
	}
	return windows.UTF16ToString(file[:]), nil
}

func chooseClient(owner uintptr) (string, error) {
	var file [32768]uint16
	filter := utf16.Encode([]rune("经典客户端归档 (war3.mpq)\x00war3.mpq\x00\x00"))
	opts := openFileName{Owner: owner, Filter: &filter[0], FilterIndex: 1, File: &file[0], MaxFile: uint32(len(file)), Title: wide("选择魔兽客户端目录中的war3.mpq"), Flags: 0x80000 | 0x800 | 0x1000 | 0x8}
	opts.Size = uint32(unsafe.Sizeof(opts))
	accepted, _, _ := getOpenFileName.Call(uintptr(unsafe.Pointer(&opts)))
	if accepted == 0 {
		code, _, _ := commDlgExtendedError.Call()
		if code != 0 {
			return "", fmt.Errorf("选择客户端失败：0x%x", code)
		}
		return "", nil
	}
	return filepath.Dir(windows.UTF16ToString(file[:])), nil
}

func nativeToolForMenu(id int) (string, bool) {
	tool, ok := map[int]string{menuBrowse: "browse", menuRaise: "raise", menuLower: "lower", menuPlateau: "plateau", menuSmooth: "smooth", menuTexture: "texture", menuBlight: "blight", menuPlace: "place", menuSelect: "select", menuMove: "move", menuRotate: "rotate", menuScale: "scale"}[id]
	return tool, ok
}
