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
