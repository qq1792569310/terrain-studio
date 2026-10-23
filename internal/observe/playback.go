package observe

import (
	"encoding/hex"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"strconv"

	"terrainstudiokaijuv3/internal/app"
	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
)

func validatePlaybackCommand(cmd app.Command) error {
	if cmd.Action != "playback" {
		if cmd.Playback != nil {
			return fmt.Errorf("只有playback接受播放参数")
		}
		return nil
	}
	p := cmd.Playback
	if p == nil || p.ExpectedSimulationRevision == 0 {
		return fmt.Errorf("播放需要typed正文及ExpectedSimulationRevision")
	}
	if len(p.Objects) > limits.PlaybackObjects {
		return fmt.Errorf("播放目标超过256项")
	}
	if p.Speed != nil && (math.IsNaN(*p.Speed) || math.IsInf(*p.Speed, 0) || *p.Speed <= 0 || *p.Speed > 8) {
		return fmt.Errorf("播放速度必须有限且在(0,8]")
	}
	seen := make(map[editdoc.Handle]bool, len(p.Objects))
	for _, o := range p.Objects {
		if o.Handle.Generation == 0 || o.Asset == (render.AssetKey{}) || seen[o.Handle] {
			return fmt.Errorf("播放目标身份为空或重复")
		}
		seen[o.Handle] = true
		if o.Sequence != nil && *o.Sequence < -1 {
			return fmt.Errorf("播放序列索引无效")
		}
	}
	return nil
}

func playbackPage(q url.Values) (offset, limit int, err error) {
	limit = limits.PlaybackPage
	if text := q.Get("offset"); text != "" {
		offset, err = strconv.Atoi(text)
		if err != nil || offset < 0 {
			return 0, 0, fmt.Errorf("播放分页offset无效")
		}
	}
	if text := q.Get("limit"); text != "" {
		limit, err = strconv.Atoi(text)
		if err != nil || limit < 1 || limit > limits.PlaybackPage {
			return 0, 0, fmt.Errorf("播放分页limit必须1..128")
		}
	}
	return offset, limit, nil
}

func (s *Server) playback(w http.ResponseWriter, r *http.Request) {
	if !s.query(w, r, "docId", "revision", "simulationRevision", "offset", "limit") {
		return
	}
	q := r.URL.Query()
	id := q.Get("docId")
	revision, e1 := strconv.ParseUint(q.Get("revision"), 10, 64)
	simulation, e2 := strconv.ParseUint(q.Get("simulationRevision"), 10, 64)
	if id == "" || len(id) > 128 || revision == 0 || simulation == 0 || e1 != nil || e2 != nil {
		s.fail(w, 400, "播放查询需要文档、作者和运行态身份")
		return
	}
	offset, limit, err := playbackPage(q)
	if err != nil {
		s.fail(w, 400, err.Error())
		return
	}
	page, err := s.controller.ReadPlayback(id, revision, simulation, offset, limit)
	if err != nil {
		s.controllerError(w, err)
		return
	}
	if page.State.DocID != id || page.Revision != revision || page.State.SimulationRevision != simulation || page.Offset != offset || page.Total < 0 || len(page.Objects) > limit || len(page.Objects) > max(0, page.Total-offset) {
		s.fail(w, 409, "播放页身份或容量不匹配")
		return
	}
	s.writeJSON(w, 200, page)
}

func (s *Server) modelSequences(w http.ResponseWriter, r *http.Request) {
	if !s.query(w, r, "docId", "asset", "source", "offset", "limit") {
		return
	}
	q := r.URL.Query()
	id := q.Get("docId")
	assetBytes, e1 := hex.DecodeString(q.Get("asset"))
	sourceBytes, e2 := hex.DecodeString(q.Get("source"))
	if id == "" || len(id) > 128 || e1 != nil || e2 != nil || len(assetBytes) != 32 || len(sourceBytes) != 32 {
		s.fail(w, 400, "序列查询需要文档与64字符十六进制asset/source")
		return
	}
	var asset render.AssetKey
	var source render.LogicalSourceKey
	copy(asset[:], assetBytes)
	copy(source[:], sourceBytes)
	if asset == (render.AssetKey{}) || source == (render.LogicalSourceKey{}) {
		s.fail(w, 400, "模型源身份不能为零")
		return
	}
	offset, limit, err := playbackPage(q)
	if err != nil {
		s.fail(w, 400, err.Error())
		return
	}
	page, err := s.controller.ReadModelSequences(id, asset, source, offset, limit)
	if err != nil {
		s.controllerError(w, err)
		return
	}
	if page.DocID != id || page.Asset != asset || page.SourceKey != source || page.Offset != offset || page.Total < 0 || len(page.Sequences) > limit || len(page.Sequences) > max(0, page.Total-offset) {
		s.fail(w, 409, "模型序列页身份或容量不匹配")
		return
	}
	s.writeJSON(w, 200, page)
}
