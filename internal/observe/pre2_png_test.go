package observe

import (
	"encoding/json"
	"fmt"
	"testing"

	"terrainstudiokaijuv3/internal/render"
)

func TestR13PRE2PNGUsesFrozenCompletedHash(t *testing.T) {
	for _, expected := range []render.AssetKey{{0x13, 0x14}, {}} {
		s, f := testServer(t)
		acceptCapture(t, s, f, "pre2-image")
		f.mu.Lock()
		result := f.results["pre2-image"]
		result.Receipt.PRE2SampleHash = expected
		result.Receipt.ModelSampleHash = render.AssetKey{0x31}
		f.results["pre2-image"] = result
		f.state.Render.LastPresented = &render.Receipt{PRE2SampleHash: render.AssetKey{0x99}, Identity: render.FrameIdentity{SampleSerial: 999}}
		f.mu.Unlock()
		want := fmt.Sprintf("%x", expected)
		w := call(s, "GET", "/v1/captures/pre2-image", nil)
		var capture captureResponse
		if err := json.Unmarshal(w.Body.Bytes(), &capture); err != nil || w.Code != 200 || capture.Receipt == nil || capture.Receipt.PRE2SampleHash != expected {
			t.Fatal("capture改用最新逻辑/完成hash", err)
		}
		w = call(s, "GET", "/v1/captures/pre2-image/png", nil)
		if w.Code != 200 || w.Header().Get("X-V3-PRE2-Sample-Hash") != want || w.Header().Get("X-V3-Sample-Serial") != "1" {
			t.Fatal("PNG头未绑旧同flight样本", w.Code, w.Header())
		}
		w = call(s, "POST", "/v1/captures/pre2-image/png", map[string]string{"path": "acceptance/pre2.png"})
		var receipt PNGReceipt
		if err := json.Unmarshal(w.Body.Bytes(), &receipt); err != nil || w.Code != 201 || receipt.PRE2SampleHash != want || receipt.SampleSerial != 1 {
			t.Fatal("PNG文件回执丢失实际完成hash", err, receipt)
		}
		w = call(s, "GET", "/v1/captures/pre2-image", nil)
		if err := json.Unmarshal(w.Body.Bytes(), &capture); err != nil || capture.PNG == nil || capture.PNG.PRE2SampleHash != want || capture.Receipt.PRE2SampleHash != expected {
			t.Fatal("PNG cache与完成样本分叉", err)
		}
	}
}
