package observe

import (
	"encoding/json"
	"fmt"
	"terrainstudiokaijuv3/internal/render"
	"testing"
)

func TestR16RibbonPNGUsesFrozenCompletedHash(t *testing.T) {
	for _, expected := range []render.AssetKey{{0x16, 0x17}, {}} {
		s, f := testServer(t)
		acceptCapture(t, s, f, "ribbon-image")
		f.mu.Lock()
		result := f.results["ribbon-image"]
		result.Receipt.RibbonSampleHash = expected
		f.results["ribbon-image"] = result
		f.state.Render.LastPresented = &render.Receipt{RibbonSampleHash: render.AssetKey{0xff}, Identity: render.FrameIdentity{SampleSerial: 999}}
		f.mu.Unlock()
		want := fmt.Sprintf("%x", expected)
		w := call(s, "GET", "/v1/captures/ribbon-image/png", nil)
		if w.Code != 200 || w.Header().Get("X-V3-Ribbon-Sample-Hash") != want || w.Header().Get("X-V3-Sample-Serial") != "1" {
			t.Fatal("PNG改用最新运行摘要", w.Code, w.Header())
		}
		w = call(s, "POST", "/v1/captures/ribbon-image/png", map[string]string{"path": "acceptance/ribbon.png"})
		var receipt PNGReceipt
		if err := json.Unmarshal(w.Body.Bytes(), &receipt); err != nil || w.Code != 201 || receipt.RibbonSampleHash != want || receipt.SampleSerial != 1 {
			t.Fatal("文件回执未绑完成样本", receipt, w.Code, err)
		}
		w = call(s, "GET", "/v1/captures/ribbon-image", nil)
		var capture captureResponse
		if err := json.Unmarshal(w.Body.Bytes(), &capture); err != nil || capture.PNG == nil || capture.PNG.RibbonSampleHash != want || capture.Receipt.RibbonSampleHash != expected {
			t.Fatal("capture与PNG cache样本不同", err)
		}
	}
}
