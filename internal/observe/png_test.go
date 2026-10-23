package observe

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"terrainstudiokaijuv3/internal/render"
)

func TestObservePNGHTTPFileAndLease(t *testing.T) {
	s, f := testServer(t)
	acceptCapture(t, s, f, "image")
	w := call(s, "GET", "/v1/captures/image/png", nil)
	if w.Code != 200 || w.Header().Get("Content-Type") != "image/png" {
		t.Fatal("PNG二进制请求失败")
	}
	image, err := png.Decode(bytes.NewReader(w.Body.Bytes()))
	if err != nil || image.Bounds().Dx() != 2 || image.Bounds().Dy() != 2 {
		t.Fatal("PNG尺寸或编码无效")
	}
	r, g, b, a := image.At(0, 0).RGBA()
	if r != 65535 || g != 0 || b != 0 || a != 65535 {
		t.Fatal("PNG顶部首行或通道不正确")
	}
	if w.Header().Get("X-V3-PNG-SHA256") != fmt.Sprintf("%x", sha256.Sum256(w.Body.Bytes())) {
		t.Fatal("PNG响应身份不匹配")
	}
	w = call(s, "POST", "/v1/captures/image/png", map[string]string{"path": "acceptance/new.png"})
	var receipt PNGReceipt
	if err := json.Unmarshal(w.Body.Bytes(), &receipt); err != nil || w.Code != 201 || receipt.Revision != 2 || receipt.Camera != 3 || receipt.DocID != "doc-1" {
		t.Fatal("PNG文件回执失败")
	}
	data, err := os.ReadFile(receipt.Path)
	if err != nil || fmt.Sprintf("%x", sha256.Sum256(data)) != receipt.SHA256 {
		t.Fatal("PNG文件字节与回执不符")
	}
	if w := call(s, "POST", "/v1/captures/image/png", map[string]string{"path": receipt.Path}); w.Code != 409 {
		t.Fatal("PNG目的地被覆盖")
	}
	if w := call(s, "POST", "/v1/captures/image/png", map[string]string{"path": filepath.Join(s.projectDir, "tmp", "escape.png")}); w.Code != 400 {
		t.Fatal("PNG逃出bin未拒绝")
	}
	if w := call(s, "POST", "/v1/captures/image/png", map[string]string{"path": "../outside.png"}); w.Code != 400 {
		t.Fatal("PNG相对越界未拒绝")
	}
	entry, pixels, err := s.borrowPixels("image")
	if err != nil || len(pixels.RGBA) != 16 {
		t.Fatal("像素借用失败")
	}
	if w := call(s, "DELETE", "/v1/captures/image", nil); w.Code != 204 {
		t.Fatal("借用期间释放失败")
	}
	s.captureMu.Lock()
	retained := s.pixelBytes
	s.captureMu.Unlock()
	if retained != 16 {
		t.Fatal("编码借用未结束就退还像素预算")
	}
	s.returnPixels(entry)
	s.captureMu.Lock()
	retained = s.pixelBytes
	s.captureMu.Unlock()
	if retained != 0 {
		t.Fatal("最后借用结束后没有退还预算")
	}
}

func TestR5WaterPNGReceiptUsesCompletedHash(t *testing.T) {
	for _, tc := range []struct {
		name string
		hash render.AssetKey
	}{
		{"water", render.AssetKey{0xab, 0xcd, 0x01, 0xfe}},
		{"no-water", render.AssetKey{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, f := testServer(t)
			acceptCapture(t, s, f, "water-image")
			f.mu.Lock()
			result := f.results["water-image"]
			result.Receipt.WaterSampleHash = tc.hash
			result.Receipt.ModelSampleHash = render.AssetKey{0x32}
			f.results["water-image"] = result
			f.state.Render.LastPresented = &render.Receipt{WaterSampleHash: render.AssetKey{0x99}, Identity: render.FrameIdentity{SampleSerial: 200}}
			f.mu.Unlock()
			want := fmt.Sprintf("%x", tc.hash)
			w := call(s, "GET", "/v1/captures/water-image", nil)
			var capture captureResponse
			if err := json.Unmarshal(w.Body.Bytes(), &capture); err != nil || w.Code != 200 || capture.Receipt == nil || capture.Receipt.WaterSampleHash != tc.hash {
				t.Fatal("capture没有透传实际完成水hash")
			}
			w = call(s, "GET", "/v1/captures/water-image/png", nil)
			if w.Code != 200 || w.Header().Get("X-V3-Water-Sample-Hash") != want || len(want) != 64 {
				t.Fatal("PNG头使用latest/model或省略无水零域", w.Code, w.Header())
			}
			w = call(s, "POST", "/v1/captures/water-image/png", map[string]string{"path": "acceptance/water.png"})
			var receipt PNGReceipt
			if err := json.Unmarshal(w.Body.Bytes(), &receipt); err != nil || w.Code != 201 || receipt.WaterSampleHash != want || receipt.SampleSerial != 1 {
				t.Fatal("PNG文件回执不是同包实际完成状态")
			}
			var fields map[string]json.RawMessage
			if err := json.Unmarshal(w.Body.Bytes(), &fields); err != nil || string(fields["waterSampleHash"]) != fmt.Sprintf("%q", want) {
				t.Fatal("JSON水hash字段缺失或格式不符")
			}
			w = call(s, "GET", "/v1/captures/water-image", nil)
			if err := json.Unmarshal(w.Body.Bytes(), &capture); err != nil || capture.PNG == nil || capture.PNG.WaterSampleHash != want {
				t.Fatal("缓存PNG元数据丢失实际hash")
			}
		})
	}
}
