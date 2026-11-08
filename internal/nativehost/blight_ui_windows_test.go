package nativehost

import (
	"strings"
	"testing"

	"terrainstudiokaijuv3/internal/app"
	"terrainstudiokaijuv3/internal/editdoc"
)

func TestR8NativeBlightToolAndShiftInput(t *testing.T) {
	if tool, ok := nativeToolForMenu(menuBlight); !ok || tool != "blight" {
		t.Fatal("中文菜单没有实际工具分派", tool, ok)
	}
	if _, ok := nativeToolForMenu(menuShowBlight); ok {
		t.Fatal("显示开关被当作者工具")
	}
	if tool, ok := nativeToolForMenu(menuTexture); !ok || tool != "texture" {
		t.Fatal("旧纹理菜单退化")
	}
	for _, shape := range []editdoc.BrushShape{editdoc.BrushCircle, editdoc.BrushSquare} {
		for _, size := range []uint8{1, 8} {
			s := app.Snapshot{Tool: "blight", Brush: app.BrushSettings{Size: size, Shape: shape}, TerrainView: app.TerrainViewSnapshot{ShowBlight: false}}
			title := windowTitle(s, nil, "", "")
			want := "圆形"
			if shape == editdoc.BrushSquare {
				want = "方形"
			}
			if !strings.Contains(title, "[荒芜]") || !strings.Contains(title, want) {
				t.Fatal("标题不显示实际工具及复用形状", title)
			}
			s.TerrainView.ShowBlight = true
			if windowTitle(s, nil, "", "") != title {
				t.Fatal("显示开关偷换作者工具")
			}
		}
	}
	// 原生消息单元合同只证明逐事件Shift映射；不冒真实GUI组合键已执行。
	for n, tc := range []struct {
		message, w                     uintptr
		shift, pressed, held, released bool
	}{{0x201, 1, false, true, true, false}, {0x200, 5, true, false, true, false}, {0x200, 1, false, false, true, false}, {0x202, 4, true, false, false, true}} {
		x, y, pressed, held, released, shift := pointerMessage(tc.message, tc.w, uintptr(17)|uintptr(29)<<16)
		if x != 17 || y != 29 || shift != tc.shift || pressed != tc.pressed || held != tc.held || released != tc.released {
			t.Fatal("逐事件Shift／按移放解释错误", n)
		}
	}
}
