package nativehost

import (
	"strings"
	"testing"

	"terrainstudiokaijuv3/internal/app"
	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/sceneimport"
)

func TestR2NativeUITextureChoiceAndActualBrushStayVisible(t *testing.T) {
	ground := sceneimport.GroundChoice{Index: 16, ID: [4]byte{'O', 's', 'm', 'b'}, Reason: "原v11低4位无法寻址此项"}
	label := groundPickerLabel(ground)
	for _, part := range []string{"Osmb", "17", "不可涂绘", "低4位"} {
		if !strings.Contains(label, part) {
			t.Fatalf("完整原表项没有显示拒绝原因：%s", label)
		}
	}
	ground.Index = 1
	ground.Editable = true
	if strings.Contains(groundPickerLabel(ground), "不可涂绘") {
		t.Fatal("可用纹理仍被旧原因文案禁用")
	}
	s := app.Snapshot{Tool: "texture", Brush: app.BrushSettings{Size: 4, Shape: editdoc.BrushSquare, GroundID: ground.ID, TextureVariation: -1}}
	title := windowTitle(s, nil, "", "")
	for _, part := range []string{"地表纹理", "Osmb", "方形4", "自动变化"} {
		if !strings.Contains(title, part) {
			t.Fatalf("纹理手势实际设置不可见：%s", title)
		}
	}
	s.Brush.TextureVariation = 31
	if !strings.Contains(windowTitle(s, nil, "", ""), "变化31") {
		t.Fatal("固定变化与自动变化不能区分")
	}
}
