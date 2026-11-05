package editdoc

import (
	"bytes"
	"strings"
	"testing"
)

const cameraScriptFixture = "function Trig_Cam_Actions takes nothing returns nothing\r\n" +
	"    call SetCameraBounds( -1.0 + GetCameraMargin(CAMERA_MARGIN_LEFT), 2.0, 3.0, 4.0, 5.0, 6.0, 7.0, 8.0 )\r\n" +
	"endfunction\r\n" +
	"function main takes nothing returns nothing\r\n" +
	"    call SetCameraBounds( -7936.0 + GetCameraMargin(CAMERA_MARGIN_LEFT), -8192.0 + GetCameraMargin(CAMERA_MARGIN_BOTTOM), 7936.0 - GetCameraMargin(CAMERA_MARGIN_RIGHT), 7680.0 - GetCameraMargin(CAMERA_MARGIN_TOP), -7936.0 + GetCameraMargin(CAMERA_MARGIN_LEFT), 7680.0 - GetCameraMargin(CAMERA_MARGIN_TOP), 7936.0 - GetCameraMargin(CAMERA_MARGIN_RIGHT), -8192.0 + GetCameraMargin(CAMERA_MARGIN_BOTTOM) )\r\n" +
	"    call SetDayNightModels( \"Environment\\\\DNC\\\\DNCLordaeron\\\\DNCLordaeronTerrain\\\\DNCLordaeronTerrain.mdl\", \"Environment\\\\DNC\\\\DNCLordaeron\\\\DNCLordaeronUnit\\\\DNCLordaeronUnit.mdl\" )\r\n" +
	"endfunction\r\n"

// LostTemple实图：W3I镜头四点外扩512／256即脚本八个数；同边界原样，改边界只换main里的数字。
func TestPatchCameraBoundsRewritesOnlyMainNumbers(t *testing.T) {
	bounds := [4][2]float32{{-7424, -7936}, {7424, 7424}, {-7424, 7424}, {7424, -7936}}
	script := []byte(cameraScriptFixture)
	same, ok := patchCameraBounds(script, bounds)
	if !ok || !bytes.Equal(same, script) {
		t.Fatalf("实图原边界改写后应原样：%v\n%s", ok, same)
	}
	bounds[0][0], bounds[2][0], bounds[1][1] = -6912, -6912, 6911.5
	got, ok := patchCameraBounds(script, bounds)
	want := strings.ReplaceAll(cameraScriptFixture, "-7936.0 + GetCameraMargin(CAMERA_MARGIN_LEFT)", "-7424.0 + GetCameraMargin(CAMERA_MARGIN_LEFT)")
	want = strings.Replace(want, "7680.0 - GetCameraMargin(CAMERA_MARGIN_TOP), -7424.0", "7167.5 - GetCameraMargin(CAMERA_MARGIN_TOP), -7424.0", 1)
	if !ok || string(got) != want {
		t.Fatalf("只应改main调用里对应的数字：\n%s", got)
	}
	for _, bad := range []string{
		strings.Replace(cameraScriptFixture, "function main takes", "function setup takes", 1),
		strings.Replace(cameraScriptFixture, "    call SetCameraBounds( -7936.0", "    call SetCameraBoundz( -7936.0", 1),
		"function main takes nothing returns nothing\n    call SetCameraBounds( GetRectMinX(r), GetRectMinY(r), 1.0, 2.0, 3.0, 4.0, 5.0, 6.0 )\nendfunction\n",
	} {
		if _, ok := patchCameraBounds([]byte(bad), bounds); ok {
			t.Fatalf("找不到WE调用或字面量不足八个时不应改写：\n%s", bad)
		}
	}
}

// DotA写法：括号后不空格，负号与数字隔一个空格。
const dotaCameraScript = "function main takes nothing returns nothing\r\n" +
	"    call SetCameraBounds(- 7552.0 + GetCameraMargin(CAMERA_MARGIN_LEFT), - 7936.0 + GetCameraMargin(CAMERA_MARGIN_BOTTOM), 7552.0 - GetCameraMargin(CAMERA_MARGIN_RIGHT), 7424.0 - GetCameraMargin(CAMERA_MARGIN_TOP), - 7552.0 + GetCameraMargin(CAMERA_MARGIN_LEFT), 7424.0 - GetCameraMargin(CAMERA_MARGIN_TOP), 7552.0 - GetCameraMargin(CAMERA_MARGIN_RIGHT), - 7936.0 + GetCameraMargin(CAMERA_MARGIN_BOTTOM))\r\n" +
	"    call DefineStartLocation(0, - 5760.0, - 6144.0)\r\n" +
	"endfunction\r\n"

// 负号隔空格时连同空格一起算入字面量；值未变的保留原写法，变了的沿用原负号写法；符号翻转仍正确。
func TestPatchCameraBoundsSpacedMinus(t *testing.T) {
	before := [4][2]float32{{-7040, -7680}, {7040, 7168}, {-7040, 7168}, {7040, -7680}}
	script := []byte(dotaCameraScript)
	if same, ok := patchCameraBounds(script, before); !ok || !bytes.Equal(same, script) {
		t.Fatalf("DotA原边界应原样：%v\n%s", ok, same)
	}
	// 根验收m12：左右可玩区各收4格，W3I四点x由±7040变±6528。
	after := [4][2]float32{{-6528, -7680}, {6528, 7168}, {-6528, 7168}, {6528, -7680}}
	got, ok := patchCameraBounds(script, after)
	want := strings.ReplaceAll(dotaCameraScript, "- 7552.0 + GetCameraMargin(CAMERA_MARGIN_LEFT)", "- 7040.0 + GetCameraMargin(CAMERA_MARGIN_LEFT)")
	want = strings.ReplaceAll(want, "7552.0 - GetCameraMargin(CAMERA_MARGIN_RIGHT)", "7040.0 - GetCameraMargin(CAMERA_MARGIN_RIGHT)")
	if !ok || string(got) != want {
		t.Fatalf("DotA左右边界改写错误：\n%s", got)
	}
	compact := strings.ReplaceAll(strings.ReplaceAll(dotaCameraScript, "- 7", "-7"), " + ", "+")
	want = strings.ReplaceAll(strings.ReplaceAll(want, "- 7", "-7"), " + ", "+")
	if got, ok := patchCameraBounds([]byte(compact), after); !ok || string(got) != want {
		t.Fatalf("紧凑写法改写错误：\n%s", got)
	}
	flip := [4][2]float32{{612, -7680}, {-612, 7168}, {612, 7168}, {-612, -7680}}
	got, ok = patchCameraBounds(script, flip)
	want = strings.ReplaceAll(dotaCameraScript, "- 7552.0 + GetCameraMargin(CAMERA_MARGIN_LEFT)", "100.0 + GetCameraMargin(CAMERA_MARGIN_LEFT)")
	want = strings.ReplaceAll(want, "7552.0 - GetCameraMargin(CAMERA_MARGIN_RIGHT)", "-100.0 - GetCameraMargin(CAMERA_MARGIN_RIGHT)")
	if !ok || string(got) != want {
		t.Fatalf("符号翻转改写错误：\n%s", got)
	}
	integer := strings.ReplaceAll(dotaCameraScript, "7424.0 - ", "7424 - ")
	if same, ok := patchCameraBounds([]byte(integer), before); !ok || string(same) != integer {
		t.Fatalf("同值整数写法应保留：%v\n%s", ok, same)
	}
}

// config里按序号找DefineStartLocation；触发器里的同名调用与非字面量写法不改；DotA隔空格负号保原写法。
func TestPatchStartLocationKeepsWriting(t *testing.T) {
	script := "function Trig takes nothing returns nothing\r\n    call DefineStartLocation( 1, 1.0, 2.0 )\r\nendfunction\r\n" +
		"function config takes nothing returns nothing\r\n" +
		"    call DefineStartLocation( 0, 1280.0, -6848.0 )\r\n    call DefineStartLocation( 1, -6784.0, -2752.0 )\r\nendfunction\r\n"
	got, ok := patchStartLocation([]byte(script), 1, -6400, -2752)
	if want := strings.Replace(script, "( 1, -6784.0, -2752.0 )", "( 1, -6400.0, -2752.0 )", 1); !ok || string(got) != want {
		t.Fatalf("WE写法改写错误：\n%s", got)
	}
	if same, ok := patchStartLocation([]byte(script), 0, 1280, -6848); !ok || string(same) != script {
		t.Fatal("同坐标应原样")
	}
	for _, bad := range []string{strings.Replace(script, "function config", "function setup", 1), strings.Replace(script, "( 1, -6784.0", "( 1, GetStartX(1)", 1)} {
		if _, ok := patchStartLocation([]byte(bad), 1, 0, 0); ok {
			t.Fatalf("找不到config或非字面量时不应改写：\n%s", bad)
		}
	}
	dota := "function config takes nothing returns nothing\r\n    call DefineStartLocation(0, - 5760.0, - 6144.0)\r\nendfunction\r\n"
	got, ok = patchStartLocation([]byte(dota), 0, -5760, -6000)
	if want := strings.Replace(dota, "- 6144.0", "- 6000.0", 1); !ok || string(got) != want {
		t.Fatalf("DotA隔空格负号改写错误：\n%s", got)
	}
	got, _ = patchStartLocation([]byte(dota), 0, 100, -6144)
	if want := strings.Replace(dota, "- 5760.0", "100.0", 1); string(got) != want {
		t.Fatalf("符号翻转改写错误：\n%s", got)
	}
}
