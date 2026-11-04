package render

import (
	"bytes"
	"encoding/binary"
	"math"
	"reflect"
	"testing"
)

func TestR102LocalLightDeviceDirection(t *testing.T) {
	r, _ := testRenderer(t, 9)
	defer r.Close()
	input := []LocalLight{
		{Vector: [3]float32{0, -2, 0}, Diffuse: [3]float32{0, 0, .5}, Intensity: .5},
		{Point: true, Vector: [3]float32{20048, 40056, 30080}, Diffuse: [3]float32{.5, 0, 0}, Intensity: .5},
		{Ambient: [3]float32{0, .5, 0}, AmbientIntensity: .5},
	}
	raw := append([]LocalLight(nil), input...)
	packet := r80Run(t, r, ModelFrameInput{LocalLights: input})
	defer packet.Lease.Release()
	frame := r.modelFrame.lights
	if !reflect.DeepEqual(input, raw) || !reflect.DeepEqual(frame.lights, raw) {
		t.Fatal("设备表归一改写了raw输入或选灯目录")
	}
	var upload []byte
	for _, u := range packet.Uploads {
		if u.Target.Resource == r.localLights {
			upload = u.Source
			if u.Target.Bytes != 3*localLightRecordBytes {
				t.Fatal("GPU表未按三条真实记录上传")
			}
		}
	}
	if len(upload) != 3*localLightRecordBytes {
		t.Fatal("真实packet没有完整三条48B灯表")
	}
	// 独立正文：方向单位化，Point原位，零方向保0且只有ambient；两色与填充均保持。
	wants := [3][12]float32{
		{0, -1, 0, 0, 0, 0, .5, 0, 0, 0, 0, 0},
		{20048, 40056, 30080, 1, .5, 0, 0, 0, 0, 0, 0, 0},
		{0, 0, 0, 0, 0, 0, 0, 0, 0, .5, 0, 0},
	}
	for i, row := range wants {
		for j, want := range row {
			got := math.Float32frombits(binary.LittleEndian.Uint32(upload[i*localLightRecordBytes+j*4:]))
			if got != want {
				t.Fatal("设备灯表不等独立单位方向/Point/ambient正文", i, j, got, want)
			}
		}
	}
	oldUpload := append([]byte(nil), upload...)
	oldPush := append([]byte(nil), packet.Passes[0].Push...)
	nextInput := []LocalLight{{Vector: [3]float32{0, 0, -4}, Diffuse: [3]float32{0, 0, .5}, Intensity: .5}}
	nextRaw := append([]LocalLight(nil), nextInput...)
	// 旧lease仍持有时经同一公开Prepare/capture冻结下一帧，不原地覆盖旧表或旧push。
	next := r80Run(t, r, ModelFrameInput{LocalLights: nextInput})
	defer next.Lease.Release()
	var nextUpload []byte
	for _, u := range next.Uploads {
		if u.Target.Resource == r.localLights {
			nextUpload = u.Source
		}
	}
	if len(nextUpload) != localLightRecordBytes {
		t.Fatal("第二真实packet缺独立48B灯表")
	}
	for i, want := range [4]float32{0, 0, -1, 0} {
		if got := math.Float32frombits(binary.LittleEndian.Uint32(nextUpload[i*4:])); got != want {
			t.Fatal("第二帧方向未单位化", i, got, want)
		}
	}
	if !reflect.DeepEqual(nextInput, nextRaw) || !reflect.DeepEqual(r.modelFrame.lights.lights, nextRaw) || !reflect.DeepEqual(input, raw) || !reflect.DeepEqual(frame.lights, raw) {
		t.Fatal("新帧打包改写新旧raw目录")
	}
	if !bytes.Equal(upload, oldUpload) || !bytes.Equal(frame.bytes, oldUpload) || !bytes.Equal(packet.Passes[0].Push, oldPush) {
		t.Fatal("新帧覆盖仍持lease的旧上传或push")
	}
}
