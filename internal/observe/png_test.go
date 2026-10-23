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

func TestR6CliffPNGReceiptUsesCompletedHashes(t *testing.T) {
	for _, tc := range []struct {
		name           string
		cliff, derived render.AssetKey
	}{{"prepared", render.AssetKey{0xa1}, render.AssetKey{0xb2}}, {"prepared-empty-draw", render.AssetKey{0xe1}, render.AssetKey{0xe2}}, {"no-prepared-scene", render.AssetKey{}, render.AssetKey{}}} {
		t.Run(tc.name, func(t *testing.T) {
			s, f := testServer(t)
			acceptCapture(t, s, f, "cliff-image")
			f.mu.Lock()
			result := f.results["cliff-image"]
			result.Receipt.CliffSampleHash = tc.cliff
			result.Receipt.TerrainDerivedHash = tc.derived
			result.Receipt.ModelSampleHash = render.AssetKey{0x31}
			result.Receipt.WaterSampleHash = render.AssetKey{0x41}
			f.results["cliff-image"] = result
			f.state.Render.LastPresented = &render.Receipt{CliffSampleHash: render.AssetKey{0x99}, TerrainDerivedHash: render.AssetKey{0x98}, Identity: render.FrameIdentity{SampleSerial: 200}}
			f.mu.Unlock()
			wantCliff, wantDerived := fmt.Sprintf("%x", tc.cliff), fmt.Sprintf("%x", tc.derived)
			w := call(s, "GET", "/v1/captures/cliff-image/png", nil)
			if w.Code != 200 || w.Header().Get("X-V3-Cliff-Sample-Hash") != wantCliff || w.Header().Get("X-V3-Terrain-Derived-Hash") != wantDerived {
				t.Fatal("PNG头未取实际完成包", w.Code, w.Header())
			}
			w = call(s, "POST", "/v1/captures/cliff-image/png", map[string]string{"path": "acceptance/cliff.png"})
			var receipt PNGReceipt
			if e := json.Unmarshal(w.Body.Bytes(), &receipt); e != nil || w.Code != 201 || receipt.CliffSampleHash != wantCliff || receipt.TerrainDerivedHash != wantDerived || receipt.SampleSerial != 1 {
				t.Fatal("PNG文件回执错误", receipt, e)
			}
			var fields map[string]json.RawMessage
			if e := json.Unmarshal(w.Body.Bytes(), &fields); e != nil || string(fields["cliffSampleHash"]) != fmt.Sprintf("%q", wantCliff) || string(fields["terrainDerivedHash"]) != fmt.Sprintf("%q", wantDerived) {
				t.Fatal("JSON完成hash丢失", e)
			}
			w = call(s, "GET", "/v1/captures/cliff-image", nil)
			var capture captureResponse
			if e := json.Unmarshal(w.Body.Bytes(), &capture); e != nil || capture.PNG == nil || capture.PNG.CliffSampleHash != wantCliff || capture.PNG.TerrainDerivedHash != wantDerived || capture.Receipt.CliffSampleHash != tc.cliff || capture.Receipt.TerrainDerivedHash != tc.derived {
				t.Fatal("PNG缓存/capture不是同包身份", e)
			}
		})
	}
}

func TestR7BlightPNGReceiptUsesCompletedHash(t *testing.T) {
	for _, tc := range []struct {
		name string
		hash render.AssetKey
	}{
		{"prepared", render.AssetKey{0xa7}},
		{"prepared-empty", render.AssetKey{0xe7}},
		{"prepared-closed", render.AssetKey{0xd7}},
		{"no-prepared-scene", render.AssetKey{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, f := testServer(t)
			acceptCapture(t, s, f, "blight-image")
			f.mu.Lock()
			result := f.results["blight-image"]
			result.Receipt.BlightSampleHash = tc.hash
			result.Receipt.CliffSampleHash = render.AssetKey{0xc1}
			result.Receipt.TerrainDerivedHash = render.AssetKey{0xc2}
			result.Receipt.WaterSampleHash = render.AssetKey{0xc3}
			f.results["blight-image"] = result
			f.state.Render.LastPresented = &render.Receipt{BlightSampleHash: render.AssetKey{0x99}, TerrainDerivedHash: render.AssetKey{0x98}, Identity: render.FrameIdentity{EnvironmentRevision: 99, SampleSerial: 200}}
			f.mu.Unlock()
			want := fmt.Sprintf("%x", tc.hash)
			w := call(s, "GET", "/v1/captures/blight-image", nil)
			var capture captureResponse
			if e := json.Unmarshal(w.Body.Bytes(), &capture); e != nil || w.Code != 200 || capture.Receipt == nil || capture.Receipt.BlightSampleHash != tc.hash {
				t.Fatal("capture不是同completed荒芜hash", e)
			}
			w = call(s, "GET", "/v1/captures/blight-image/png", nil)
			if w.Code != 200 || w.Header().Get("X-V3-Blight-Sample-Hash") != want || w.Header().Get("X-V3-Terrain-Derived-Hash") != fmt.Sprintf("%x", render.AssetKey{0xc2}) || w.Header().Get("X-V3-Sample-Serial") != "1" || w.Header().Get("X-V3-Environment-Revision") != "5" {
				t.Fatal("PNG头取了latest或篡改R6域", w.Code, w.Header())
			}
			w = call(s, "POST", "/v1/captures/blight-image/png", map[string]string{"path": "acceptance/r7-" + tc.name + ".png"})
			var receipt PNGReceipt
			if e := json.Unmarshal(w.Body.Bytes(), &receipt); e != nil || w.Code != 201 || receipt.BlightSampleHash != want || receipt.SampleSerial != 1 || receipt.Environment != 5 {
				t.Fatal("PNG文件回执未透传同包荒芜身份", e, receipt)
			}
			var fields map[string]json.RawMessage
			if e := json.Unmarshal(w.Body.Bytes(), &fields); e != nil || string(fields["blightSampleHash"]) != fmt.Sprintf("%q", want) {
				t.Fatal("JSON荒芜hash缺失或格式错误", e)
			}
			w = call(s, "GET", "/v1/captures/blight-image", nil)
			if e := json.Unmarshal(w.Body.Bytes(), &capture); e != nil || capture.PNG == nil || capture.PNG.BlightSampleHash != want || capture.Receipt.BlightSampleHash != tc.hash || capture.PNG.TerrainDerivedHash != fmt.Sprintf("%x", render.AssetKey{0xc2}) {
				t.Fatal("PNG cache/JSON/header分属不同完成包", e)
			}
		})
	}
}
