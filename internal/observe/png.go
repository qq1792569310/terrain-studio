package observe

import (
	"crypto/sha256"
	"fmt"
	"image"
	"image/png"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"terrainstudiokaijuv3/internal/pathidentity"
	"terrainstudiokaijuv3/internal/render"
)

func encodePNG(result render.CaptureResult) ([]byte, error) {
	buffer := boundedBuffer{limit: limits.PNGBytes}
	encoder := png.Encoder{CompressionLevel: png.BestSpeed}
	pixels := image.NRGBA{Pix: result.RGBA, Stride: int(result.Width) * 4, Rect: image.Rect(0, 0, int(result.Width), int(result.Height))}
	if err := encoder.Encode(&buffer, &pixels); err != nil {
		return nil, fmt.Errorf("PNG编码失败或超预算")
	}
	return buffer.Bytes(), nil
}

func pngReceipt(entry *captureEntry, result render.CaptureResult, data []byte) PNGReceipt {
	return PNGReceipt{CaptureID: entry.request.ID, DocID: entry.request.DocID, Revision: entry.request.Revision, Camera: entry.request.CameraRevision,
		Environment:        entry.request.EnvironmentRevision,
		SimulationRevision: result.Receipt.Identity.SimulationRevision, SampleSerial: result.Receipt.Identity.SampleSerial,
		WaterSampleHash:    fmt.Sprintf("%x", result.Receipt.WaterSampleHash),
		CliffSampleHash:    fmt.Sprintf("%x", result.Receipt.CliffSampleHash),
		BlightSampleHash:   fmt.Sprintf("%x", result.Receipt.BlightSampleHash),
		PRE2SampleHash:     fmt.Sprintf("%x", result.Receipt.PRE2SampleHash),
		RibbonSampleHash:   fmt.Sprintf("%x", result.Receipt.RibbonSampleHash),
		TerrainDerivedHash: fmt.Sprintf("%x", result.Receipt.TerrainDerivedHash),
		SHA256:             fmt.Sprintf("%x", sha256.Sum256(data)), Bytes: len(data), Width: result.Width, Height: result.Height}
}

func (s *Server) pngSlot(w http.ResponseWriter) bool {
	select {
	case s.pngSlots <- struct{}{}:
		return true
	default:
		s.fail(w, http.StatusTooManyRequests, "PNG编码并发已满")
		return false
	}
}

func (s *Server) pngHTTP(w http.ResponseWriter, r *http.Request, id string) {
	if !s.pngSlot(w) {
		return
	}
	defer func() { <-s.pngSlots }()
	entry, result, err := s.borrowPixels(id)
	if err != nil {
		s.fail(w, http.StatusConflict, err.Error())
		return
	}
	defer s.returnPixels(entry)
	data, err := encodePNG(result)
	if err != nil {
		s.fail(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	if r.Context().Err() != nil {
		return
	}
	receipt := pngReceipt(entry, result, data)
	s.captureMu.Lock()
	if !entry.deleted {
		value := receipt
		entry.png = &value
	}
	s.captureMu.Unlock()
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Content-Length", strconv.Itoa(len(data)))
	w.Header().Set("X-V3-PNG-SHA256", receipt.SHA256)
	w.Header().Set("X-V3-Revision", strconv.FormatUint(receipt.Revision, 10))
	w.Header().Set("X-V3-Camera-Revision", strconv.FormatUint(receipt.Camera, 10))
	w.Header().Set("X-V3-Environment-Revision", strconv.FormatUint(receipt.Environment, 10))
	w.Header().Set("X-V3-Simulation-Revision", strconv.FormatUint(receipt.SimulationRevision, 10))
	w.Header().Set("X-V3-Sample-Serial", strconv.FormatUint(receipt.SampleSerial, 10))
	w.Header().Set("X-V3-Water-Sample-Hash", receipt.WaterSampleHash)
	w.Header().Set("X-V3-Cliff-Sample-Hash", receipt.CliffSampleHash)
	w.Header().Set("X-V3-Blight-Sample-Hash", receipt.BlightSampleHash)
	w.Header().Set("X-V3-PRE2-Sample-Hash", receipt.PRE2SampleHash)
	w.Header().Set("X-V3-Ribbon-Sample-Hash", receipt.RibbonSampleHash)
	w.Header().Set("X-V3-Terrain-Derived-Hash", receipt.TerrainDerivedHash)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}

func (s *Server) pngPath(path string) (string, error) {
	if _, err := checkedProjectRoot(s.projectDir, "bin"); err != nil {
		return "", err
	}
	if path == "" || len(path) > 4096 || strings.Contains(path, s.token) || !strings.EqualFold(filepath.Ext(path), ".png") {
		return "", fmt.Errorf("需要bin内的新PNG路径")
	}
	if !filepath.IsAbs(path) {
		path = filepath.Join(s.binDir, path)
	}
	inside, err := pathidentity.DirectoryContains(s.binDir, path)
	if err != nil {
		return "", err
	}
	if !inside {
		return "", fmt.Errorf("PNG路径必须位于本项目bin")
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	return abs, nil
}

func (s *Server) pngFile(w http.ResponseWriter, r *http.Request, id string) {
	var request struct {
		Path string `json:"path"`
	}
	if !s.decode(w, r, &request) {
		return
	}
	path, err := s.pngPath(request.Path)
	if err != nil {
		s.fail(w, http.StatusBadRequest, err.Error())
		return
	}
	if !s.pngSlot(w) {
		return
	}
	defer func() { <-s.pngSlots }()
	entry, result, err := s.borrowPixels(id)
	if err != nil {
		s.fail(w, http.StatusConflict, err.Error())
		return
	}
	defer s.returnPixels(entry)
	data, err := encodePNG(result)
	if err != nil {
		s.fail(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	if r.Context().Err() != nil {
		return
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		s.fail(w, http.StatusUnprocessableEntity, "无法创建PNG目录")
		return
	}
	if _, err := s.pngPath(path); err != nil {
		s.fail(w, http.StatusBadRequest, "PNG目录身份已变化")
		return
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		s.fail(w, http.StatusConflict, "PNG目的地已存在或无法新建")
		return
	}
	info, statErr := file.Stat()
	_, writeErr := file.Write(data)
	closeErr := file.Close()
	if statErr != nil || writeErr != nil || closeErr != nil {
		// 只清理仍对应本次创建身份的半成品，不删除后来替换的用户文件。
		if current, err := os.Stat(path); err == nil && info != nil && os.SameFile(info, current) {
			_ = os.Remove(path)
		}
		s.fail(w, http.StatusUnprocessableEntity, "PNG写入失败")
		return
	}
	receipt := pngReceipt(entry, result, data)
	receipt.Path = path
	s.captureMu.Lock()
	if !entry.deleted {
		value := receipt
		entry.png = &value
	}
	s.captureMu.Unlock()
	s.writeJSON(w, http.StatusCreated, receipt)
}
