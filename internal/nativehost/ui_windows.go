package nativehost

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unicode/utf16"
	"unsafe"

	"golang.org/x/sys/windows"
	"terrainstudiokaijuv3/internal/app"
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
var createWindowEx = user32.NewProc("CreateWindowExW")
var destroyWindow = user32.NewProc("DestroyWindow")
var showWindow = user32.NewProc("ShowWindow")
var setWindowLong = user32.NewProc("SetWindowLongPtrW")
var callWindowProc = user32.NewProc("CallWindowProcW")
var setWindowText = user32.NewProc("SetWindowTextW")
var sendMessage = user32.NewProc("SendMessageW")
var moveWindow = user32.NewProc("MoveWindow")
var getFocus = user32.NewProc("GetFocus")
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
)
const (
	wmCommand   = 0x111
	wmClose     = 0x10
	wmSize      = 5
	gwlpWndProc = ^uintptr(3)
	wmSetFont   = 0x30
)

type rect struct{ Left, Top, Right, Bottom int32 }
type windowUI struct {
	c                                                   *app.Controller
	options                                             Options
	quit                                                func()
	hwnd, menu, status, oldProc, callback               uintptr
	picker, search, list, pickerOldProc, pickerCallback uintptr
	indices                                             []int
	modal, closed                                       bool
	lastRefresh                                         time.Time
	lastState, lastFailure                              string
	profileCount                                        int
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
	}{{menuBrowse, "浏览：左拖旋转，右拖平移，滚轮缩放"}, {menuRaise, "升高：单击地表格点"}, {menuLower, "降低：单击地表格点"}, {menuModels, "选择已载装饰物…"}, {menuPlace, "摆放所选装饰物"}})
	section("帮助", []struct {
		id   int
		text string
	}{{menuHelp, "首期范围与操作"}})
	setMenu.Call(hwnd, u.menu)
	drawMenuBar.Call(hwnd)
	u.status, _, _ = createWindowEx.Call(0, uintptr(unsafe.Pointer(wide("STATIC"))), uintptr(unsafe.Pointer(wide("等待打开地图"))), 0x50000000|0x200, 0, 0, 100, 24, hwnd, 0, 0, 0)
	if u.status == 0 {
		u.close()
		return nil, errors.New("创建中文状态栏失败")
	}
	u.callback = syscall.NewCallback(func(h, m, w, l uintptr) uintptr {
		switch m {
		case wmCommand:
			u.command(int(w & 0xffff))
			return 0
		case wmSize:
			u.layout()
		case wmClose:
			if u.c.State().Document.Dirty {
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
	u.layout()
	return u, nil
}

func (u *windowUI) command(id int) {
	switch id {
	case menuGame:
		dir, err := chooseClient(u.hwnd)
		if err != nil {
			u.showError(err)
		} else if dir != "" {
			u.options.GameDir = dir
		}
	case menuOpen:
		if u.options.GameDir == "" {
			dir, err := chooseClient(u.hwnd)
			if err != nil {
				u.showError(err)
				return
			}
			if dir == "" {
				return
			}
			u.options.GameDir = dir
		}
		if u.c.State().Document.Dirty {
			answer, _, _ := messageBox.Call(u.hwnd, uintptr(unsafe.Pointer(wide("当前地图有未保存修改。确认打开另一地图并放弃这些修改？"))), uintptr(unsafe.Pointer(wide("打开地图"))), 0x24)
			if answer != 6 {
				return
			}
		}
		path, err := chooseMap(u.hwnd, false, u.options.ProjectDir)
		if err != nil {
			u.showError(err)
		} else if path != "" {
			if _, err = u.c.Submit(app.Command{Action: "open", Path: path, GameDir: u.options.GameDir}); err != nil {
				u.showError(err)
			}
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
	case menuPlace:
		if err := u.c.SetTool("place"); err != nil {
			u.showError(err)
		}
	case menuModels:
		if err := u.openPicker(); err != nil {
			u.showError(err)
		}
	case menuHelp:
		message(u.hwnd, "首期：W3E普通地表与DOO装饰物/可破坏物固定Stand主网格。\n基础光照；水、悬崖专用几何、动态骨骼和复杂效果尚未接入。\n\n浏览：左拖旋转，右/中拖平移，滚轮缩放。\n选择升高/降低后单击格点；选择已载模型后单击地表摆放。\n编辑与另存均后台执行；错误会保留作者修改，可恢复当前画面。")
	}
}
func (u *windowUI) author(action string) { u.authorPath(action, "") }
func (u *windowUI) authorPath(action, path string) {
	s := u.c.State().Document
	if _, err := u.c.Submit(app.Command{ID: app.NewID(), DocID: s.DocID, ExpectedRevision: s.Revision, Action: action, Path: path}); err != nil {
		u.showError(err)
	}
}
func (u *windowUI) showError(err error) {
	if err == nil {
		return
	}
	u.lastFailure = err.Error()
	if u.options.Logf != nil {
		u.options.Logf("界面操作失败：%v", err)
	}
	setWindowText.Call(u.status, uintptr(unsafe.Pointer(wide("操作失败："+err.Error()))))
}
func (u *windowUI) layout() {
	var r rect
	getClientRect.Call(u.hwnd, uintptr(unsafe.Pointer(&r)))
	moveWindow.Call(u.status, 0, uintptr(max(r.Bottom-26, 0)), uintptr(max(r.Right, 1)), 26, 1)
}
func (u *windowUI) blocksInput(x, y float64) bool {
	if u.modal || u.picker != 0 {
		return true
	}
	var r rect
	getClientRect.Call(u.hwnd, uintptr(unsafe.Pointer(&r)))
	return x < 0 || y < 0 || x >= float64(r.Right) || y >= float64(r.Bottom-26)
}
func (u *windowUI) refresh(now time.Time) {
	if now.Sub(u.lastRefresh) < 200*time.Millisecond {
		return
	}
	u.lastRefresh = now
	u.layout()
	s := u.c.State()
	tool := map[string]string{"browse": "浏览", "raise": "升高", "lower": "降低", "place": "摆放"}[s.Tool]
	text := fmt.Sprintf("%s | %s | 对象%d | 已载目录%d | 未支持分类%d | 基础光照，复杂效果未接入", s.Stage, tool, s.Document.PlacementCount, s.Profiles, len(s.Unsupported))
	if s.Document.Saving {
		text = "正在后台另存副本… | " + text
	}
	if s.Loading {
		text = s.Stage + "…（后台准备，可继续移动窗口）"
	}
	if s.LastError != "" {
		text = "操作失败：" + s.LastError + " | " + tool
	}
	if s.LastJobID != "" {
		if j, ok := u.c.Job(s.LastJobID); ok {
			switch j.Status {
			case "queued", "running":
				text = "正在处理操作… | " + text
			case "author_committed":
				text = "修改已接纳，等待画面更新… | " + text
			case "failed":
				text = "操作失败：" + j.Error
			}
		}
	}
	if text != u.lastState {
		u.lastState = text
		setWindowText.Call(u.status, uintptr(unsafe.Pointer(wide(text))))
	}
	dirty := ""
	if s.Document.Dirty {
		dirty = " *"
	}
	title := "地形工作室 V3 " + app.Version + dirty
	if s.Document.SourcePath != "" {
		title += " — " + filepath.Base(s.Document.SourcePath)
	}
	setWindowText.Call(u.hwnd, uintptr(unsafe.Pointer(wide(title))))
}

func (u *windowUI) openPicker() error {
	if u.picker != 0 {
		showWindow.Call(u.picker, 5)
		return nil
	}
	if len(u.c.Profiles()) == 0 {
		return errors.New("尚无已载装饰物目录")
	}
	u.picker, _, _ = createWindowEx.Call(0, uintptr(unsafe.Pointer(wide("STATIC"))), uintptr(unsafe.Pointer(wide("选择已载装饰物（双击确认）"))), 0x00cf0000|0x10000000, 100, 100, 620, 480, u.hwnd, 0, 0, 0)
	if u.picker == 0 {
		return errors.New("创建已载模型选择窗失败")
	}
	u.search, _, _ = createWindowEx.Call(0x200, uintptr(unsafe.Pointer(wide("EDIT"))), 0, 0x50000000|0x10000|0x80, 12, 12, 575, 28, u.picker, 2001, 0, 0)
	u.list, _, _ = createWindowEx.Call(0x200, uintptr(unsafe.Pointer(wide("LISTBOX"))), 0, 0x50000000|0x00200000|0x10000|1, 12, 50, 575, 365, u.picker, 2002, 0, 0)
	if u.search == 0 || u.list == 0 {
		destroyWindow.Call(u.picker)
		u.picker = 0
		return errors.New("创建模型筛选控件失败")
	}
	u.pickerCallback = syscall.NewCallback(func(h, m, w, l uintptr) uintptr {
		if m == wmClose {
			destroyWindow.Call(h)
			u.picker, u.search, u.list = 0, 0, 0
			return 0
		}
		if m == wmCommand {
			code := int(w >> 16)
			if int(w&0xffff) == 2001 && code == 0x300 {
				u.fillPicker()
			}
			if int(w&0xffff) == 2002 && code == 2 {
				row, _, _ := sendMessage.Call(u.list, 0x188, 0, 0)
				if int(row) >= 0 && int(row) < len(u.indices) {
					if err := u.c.SelectProfile(u.indices[int(row)]); err != nil {
						u.showError(err)
					} else {
						destroyWindow.Call(u.picker)
						u.picker, u.search, u.list = 0, 0, 0
					}
				}
			}
			return 0
		}
		v, _, _ := callWindowProc.Call(u.pickerOldProc, h, m, w, l)
		return v
	})
	u.pickerOldProc, _, _ = setWindowLong.Call(u.picker, gwlpWndProc, u.pickerCallback)
	u.fillPicker()
	showWindow.Call(u.picker, 5)
	return nil
}
func (u *windowUI) fillPicker() {
	var text [512]uint16
	getWindowText.Call(u.search, uintptr(unsafe.Pointer(&text[0])), uintptr(len(text)))
	query := strings.ToLower(windows.UTF16ToString(text[:]))
	sendMessage.Call(u.list, 0x184, 0, 0)
	u.indices = u.indices[:0]
	for n, p := range u.c.Profiles() {
		label := fmt.Sprintf("%s / %d  %s  %s", p.TypeID, p.Variation, p.Name, p.Path)
		if !p.Ready || !strings.Contains(strings.ToLower(label), query) {
			continue
		}
		sendMessage.Call(u.list, 0x180, 0, uintptr(unsafe.Pointer(wide(label))))
		u.indices = append(u.indices, n)
	}
}
func (u *windowUI) close() {
	if u == nil || u.closed {
		return
	}
	u.closed = true
	if u.picker != 0 {
		destroyWindow.Call(u.picker)
	}
	if u.oldProc != 0 {
		setWindowLong.Call(u.hwnd, gwlpWndProc, u.oldProc)
	}
	if u.status != 0 {
		destroyWindow.Call(u.status)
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
