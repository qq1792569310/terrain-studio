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
