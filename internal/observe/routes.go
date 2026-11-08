package observe

import (
	"errors"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"terrainstudiokaijuv3/internal/app"
	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/sceneimport"
)

func (s *Server) route(w http.ResponseWriter, r *http.Request) {
	switch r.URL.Path {
	case "/mcp":
		s.mcp(w, r)
	case "/v1/version":
		if !s.method(w, r, http.MethodGet) || !s.query(w, r) {
			return
		}
		s.writeJSON(w, http.StatusOK, versionResponse{Protocol: s.identity.Protocol, Version: app.Version, PID: s.identity.PID,
			ProcessCreatedFileTime: s.identity.ProcessCreatedFileTime, ProcessCreatedUTC: s.identity.ProcessCreatedUTC, SessionID: s.identity.SessionID,
			Limits: limits, Capabilities: []string{"state", "profiles", "object-catalog", "profile.prepare", "model.import", "editor-profile", "placements", "regions", "cameras", "region.edit", "camera.edit", "units", "unit.edit", "map.resize", "map.bounds", "terrain.palette", "terrain.global", "shadow.bake", "terrain", "terrain.view", "pathing", "open", "edit", "brush.begin", "brush.stamp", "brush.end", "brush.stroke", "noise", "deep", "shallow", "texture", "blight", "cliff", "ramp", "composite", "terrain-choices", "special.edit", "special", "special-choices", "mcp", "mcp/2025-11-25", "undo", "redo", "save", "recover", "camera", "capture", "png", "playback", "model-sequences", "weather"}})
	case "/v1/state":
		if !s.method(w, r, http.MethodGet) || !s.query(w, r) {
			return
		}
		state := s.stateForRead()
		result := stateResponse{State: state, UnsupportedTotal: len(state.Unsupported), RenderUnsupportedTotal: len(state.Render.Unsupported)}
		if len(result.State.Unsupported) > limits.PageSize {
			result.State.Unsupported = result.State.Unsupported[:limits.PageSize]
			result.UnsupportedTruncated = true
		}
		if len(result.State.Render.Unsupported) > limits.PageSize {
			result.State.Render.Unsupported = result.State.Render.Unsupported[:limits.PageSize]
			result.RenderUnsupportedTruncated = true
		}
		s.writeJSON(w, http.StatusOK, result)
	case "/v1/profiles":
		if s.method(w, r, http.MethodGet) {
			s.profiles(w, r)
		}
	case "/v1/object-catalog":
		if s.method(w, r, http.MethodGet) {
			s.objectCatalog(w, r)
		}
	case "/v1/placements":
		if s.method(w, r, http.MethodGet) {
			s.placements(w, r)
		}
	case "/v1/terrain":
		if s.method(w, r, http.MethodGet) {
			s.terrain(w, r)
		}
	case "/v1/terrain-choices":
		if s.method(w, r, http.MethodGet) {
			s.terrainChoices(w, r)
		}
	case "/v1/special", "/v1/special/choices":
		if s.method(w, r, http.MethodGet) {
			s.specialRoute(w, r, r.URL.Path == "/v1/special/choices")
		}
	case "/v1/pathing":
		if s.method(w, r, http.MethodGet) {
			s.pathing(w, r)
		}
	case "/v1/playback":
		if s.method(w, r, http.MethodGet) {
			s.playback(w, r)
		}
	case "/v1/model-sequences":
		if s.method(w, r, http.MethodGet) {
			s.modelSequences(w, r)
		}
	case "/v1/commands":
		if !s.method(w, r, http.MethodPost) || !s.query(w, r) {
			return
		}
		cmd, decoded := s.decodeCommand(w, r)
		if !decoded {
			return
		}
		if err := s.validateCommand(cmd); err != nil {
			if errors.Is(err, editdoc.ErrRevisionConflict) {
				s.fail(w, http.StatusConflict, err.Error())
			} else {
				s.fail(w, http.StatusBadRequest, err.Error())
			}
			return
		}
		job, err := s.controller.Submit(cmd)
		if err != nil {
			s.controllerError(w, err)
			return
		}
		s.writeJSON(w, http.StatusAccepted, boundedJob(job))
	case "/v1/units":
		s.unitsRoute(w, r)
	case "/v1/regions", "/v1/cameras":
		if s.method(w, r, http.MethodGet) {
			s.staticMapRoute(w, r, r.URL.Path == "/v1/cameras")
		}
	case "/v1/camera":
		if !s.method(w, r, http.MethodPost) || !s.query(w, r) {
			return
		}
		var camera app.Camera
		if !s.decode(w, r, &camera) {
			return
		}
		if err := s.controller.SetCamera(camera); err != nil {
			s.controllerError(w, err)
			return
		}
		state := s.controller.State()
		// 相机版本由宿主递增；这里不冒充一个接口未提供的原子CAS。
		s.writeJSON(w, http.StatusOK, struct {
			DocID  string     `json:"docId"`
			Camera app.Camera `json:"camera"`
		}{state.Document.DocID, state.Camera})
	case "/v1/captures":
		if s.method(w, r, http.MethodPost) && s.query(w, r) {
			s.requestCapture(w, r)
		}
	default:
		if strings.HasPrefix(r.URL.Path, "/v1/jobs/") {
			if !s.method(w, r, http.MethodGet) || !s.query(w, r) {
				return
			}
			id := strings.TrimPrefix(r.URL.Path, "/v1/jobs/")
			if !safeID(id) {
				s.fail(w, http.StatusBadRequest, "作业标识无效")
				return
			}
			job, ok := s.controller.Job(id)
			if !ok {
				s.fail(w, http.StatusNotFound, "作业不在保留窗口")
				return
			}
			s.writeJSON(w, http.StatusOK, boundedJob(job))
		} else if strings.HasPrefix(r.URL.Path, "/v1/captures/") {
			s.captureRoute(w, r)
		} else {
			s.fail(w, http.StatusNotFound, "没有该观察端点")
		}
	}
}

func (s *Server) method(w http.ResponseWriter, r *http.Request, allowed string) bool {
	if r.Method != allowed {
		w.Header().Set("Allow", allowed)
		s.fail(w, http.StatusMethodNotAllowed, "HTTP方法不支持")
		return false
	}
	return true
}

func (s *Server) query(w http.ResponseWriter, r *http.Request, allowed ...string) bool {
	values, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil {
		s.fail(w, http.StatusBadRequest, "查询参数无效")
		return false
	}
	for key, list := range values {
		known := false
		for _, name := range allowed {
			if key == name {
				known = true
				break
			}
		}
		if !known || len(list) != 1 {
			s.fail(w, http.StatusBadRequest, "查询参数未知或重复")
			return false
		}
	}
	return true
}

func page(values url.Values) (int, int, error) {
	offset, size := 0, 64
	var err error
	if value := values.Get("offset"); value != "" {
		offset, err = strconv.Atoi(value)
		if err != nil || offset < 0 {
			return 0, 0, fmt.Errorf("offset无效")
		}
	}
	if value := values.Get("limit"); value != "" {
		size, err = strconv.Atoi(value)
		if err != nil || size < 1 || size > limits.PageSize {
			return 0, 0, fmt.Errorf("limit需在1..%d", limits.PageSize)
		}
	}
	return offset, size, nil
}

func (s *Server) profiles(w http.ResponseWriter, r *http.Request) {
	if !s.query(w, r, "offset", "limit", "docId") {
		return
	}
	query := r.URL.Query()
	offset, size, err := page(query)
	if err != nil {
		s.fail(w, http.StatusBadRequest, err.Error())
		return
	}
	before := s.controller.State().Document
	if id := query.Get("docId"); id != "" && id != before.DocID {
		s.fail(w, http.StatusConflict, "资源目录目标文档已变化")
		return
	}
	profiles := s.controller.Profiles()
	after := s.controller.State().Document
	if before.DocID != after.DocID || before.Revision != after.Revision {
		s.fail(w, http.StatusConflict, "查询期间文档已变化")
		return
	}
	total := len(profiles)
	start := min(offset, total)
	end := start + min(size, total-start)
	s.writeJSON(w, http.StatusOK, struct {
		DocID    string                `json:"docId"`
		Revision uint64                `json:"revision"`
		Offset   int                   `json:"offset"`
		Limit    int                   `json:"limit"`
		Total    int                   `json:"total"`
		Items    []sceneimport.Profile `json:"items"`
		HasMore  bool                  `json:"hasMore"`
	}{after.DocID, after.Revision, offset, size, total, profiles[start:end], end < total})
}

func (s *Server) placements(w http.ResponseWriter, r *http.Request) {
	if !s.query(w, r, "docId", "revision", "minX", "minY", "maxX", "maxY", "offset", "limit") {
		return
	}
	query := r.URL.Query()
	revision, err := strconv.ParseUint(query.Get("revision"), 10, 64)
	if err != nil || revision == 0 || query.Get("docId") == "" {
		s.fail(w, http.StatusBadRequest, "需要docId和revision")
		return
	}
	var bounds [4]float32
	for index, name := range []string{"minX", "minY", "maxX", "maxY"} {
		value, err := strconv.ParseFloat(query.Get(name), 32)
		if err != nil || math.IsNaN(value) || math.IsInf(value, 0) {
			s.fail(w, http.StatusBadRequest, "空间边界无效")
			return
		}
		bounds[index] = float32(value)
	}
	if bounds[0] > bounds[2] || bounds[1] > bounds[3] {
		s.fail(w, http.StatusBadRequest, "空间边界倒置")
		return
	}
	offset, size, err := page(query)
	if err != nil {
		s.fail(w, http.StatusBadRequest, err.Error())
		return
	}
	before := s.controller.State().Document
	if before.DocID != query.Get("docId") || before.Revision != revision {
		s.fail(w, http.StatusConflict, "空间查询目标文档或版本已变化")
		return
	}
	rows := s.controller.Placements(bounds)
	after := s.controller.State().Document
	if before.DocID != after.DocID || before.Revision != after.Revision {
		s.fail(w, http.StatusConflict, "查询期间文档已变化")
		return
	}
	total := len(rows)
	start := min(offset, total)
	end := start + min(size, total-start)
	s.writeJSON(w, http.StatusOK, struct {
		DocID    string              `json:"docId"`
		Revision uint64              `json:"revision"`
		Offset   int                 `json:"offset"`
		Limit    int                 `json:"limit"`
		Total    int                 `json:"total"`
		Items    []editdoc.Placement `json:"items"`
		HasMore  bool                `json:"hasMore"`
	}{after.DocID, after.Revision, offset, size, total, rows[start:end], end < total})
}

func (s *Server) validateCommand(cmd app.Command) error {
	values := []string{cmd.ID, cmd.DocID, cmd.Path, cmd.GameDir}
	if cmd.ModelImport != nil {
		v := cmd.ModelImport
		values = append(values, v.SourcePath, v.ModelPath, v.DependencyRoot, v.Name)
	}
	for _, value := range values {
		if strings.Contains(value, s.token) {
			return fmt.Errorf("命令字段不得携带会话凭据")
		}
	}
	if !safeID(cmd.ID) {
		return fmt.Errorf("命令ID需为1..128个字母、数字、下划线或连字符")
	}
	if len(cmd.Path) > 4096 || len(cmd.GameDir) > 4096 {
		return fmt.Errorf("路径过长")
	}
	switch cmd.Action {
	case "open", "edit", "region.edit", "camera.edit", "unit.edit", "map.resize", "map.bounds", "terrain.palette", "terrain.global", "shadow.bake", "special.edit", "undo", "redo", "save", "recover", "brush.begin", "brush.stamp", "brush.end", "brush.stroke", "playback", "terrain.view", "weather", "profile.prepare", "model.import":
	default:
		return fmt.Errorf("首期不支持该命令")
	}
	if cmd.Action != "open" {
		if cmd.DocID == "" || len(cmd.DocID) > 128 || cmd.ExpectedRevision == 0 {
			return fmt.Errorf("需要目标DocID与ExpectedRevision")
		}
		if cmd.DocID != s.controller.State().Document.DocID {
			return fmt.Errorf("%w：目标DocID已变化", editdoc.ErrRevisionConflict)
		}
	}
	if cmd.Action == "open" || cmd.Action == "save" {
		if cmd.Path == "" {
			return fmt.Errorf("需要目标路径")
		}
	} else if cmd.Path != "" {
		return fmt.Errorf("该命令不接受路径")
	}
	if cmd.Action != "open" && cmd.GameDir != "" {
		return fmt.Errorf("该命令不接受GameDir")
	}
	if cmd.EditorProfileID != "" && (cmd.Action != "open" || !app.ValidEditorProfileID(cmd.EditorProfileID)) {
		return fmt.Errorf("EditorProfileID只允许open的已登记编辑profile")
	}
	edit := cmd.Edit
	if cmd.Action != "edit" && (len(edit.Add)+len(edit.Remove)+len(edit.Height)+len(edit.Update) != 0) {
		return fmt.Errorf("只有edit接受作者变更")
	}
	if len(edit.Add) > limits.Add || len(edit.Remove) > limits.Remove || len(edit.Update) > limits.Update || len(edit.Height) > limits.HeightEdits {
		return fmt.Errorf("局部编辑条数超过观察上限")
	}
	points := int64(0)
	for _, height := range edit.Height {
		r := height.Rect
		if r[0] < 0 || r[1] < 0 || r[2] < r[0] || r[3] < r[1] || r[2]-r[0] >= limits.HeightPoints || r[3]-r[1] >= limits.HeightPoints {
			return fmt.Errorf("高度区域无效或超过观察上限")
		}
		points += int64(r[2]-r[0]+1) * int64(r[3]-r[1]+1)
		if points > int64(limits.HeightPoints) {
			return fmt.Errorf("高度点数超过观察上限")
		}
	}
	if err := validateBrushCommand(cmd); err != nil {
		return err
	}
	if err := validateBrushStrokeCommand(cmd); err != nil {
		return err
	}
	if err := validateStaticCommand(cmd); err != nil {
		return err
	}
	if err := validateUnitCommand(cmd); err != nil {
		return err
	}
	if err := validateTerrainPaletteCommand(cmd); err != nil {
		return err
	}
	if err := validateTerrainGlobalCommand(cmd); err != nil {
		return err
	}
	if err := validateMapResizeCommand(cmd); err != nil {
		return err
	}
	if err := validateSpecialCommand(cmd); err != nil {
		return err
	}
	if err := validatePlaybackCommand(cmd); err != nil {
		return err
	}
	if err := validateTerrainViewCommand(cmd); err != nil {
		return err
	}
	if err := validateWeatherCommand(cmd); err != nil {
		return err
	}
	if err := validateProfilePrepareCommand(cmd); err != nil {
		return err
	}
	if err := validateModelImportCommand(cmd); err != nil {
		return err
	}
	return nil
}

func safeID(id string) bool {
	if id == "" || len(id) > 128 {
		return false
	}
	for _, c := range []byte(id) {
		if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '_' || c == '-' {
			continue
		}
		return false
	}
	return true
}

func boundedJob(job app.Job) app.Job {
	if job.ModelImport != nil {
		v := *job.ModelImport
		v.Members = append([]string(nil), v.Members...)
		job.ModelImport = &v
	}
	if job.Weather != nil {
		v := *job.Weather
		v.Diagnostics = append([]string(nil), job.Weather.Diagnostics...)
		job.Weather = &v
	}
	if job.TerrainRuntime != nil {
		v := *job.TerrainRuntime
		job.TerrainRuntime = &v
	}
	if job.Playback != nil {
		v := *job.Playback
		job.Playback = &v
	}
	if job.Delta != nil {
		value := *job.Delta
		value.Terrain = nil
		if len(value.Added) > 256 {
			value.Added = value.Added[:256]
			job.DeltaTruncated = true
		}
		if len(value.Removed) > 256 {
			value.Removed = value.Removed[:256]
			job.DeltaTruncated = true
		}
		if len(value.Points) > 256 {
			value.Points = value.Points[:256]
			job.DeltaTruncated = true
		}
		if len(value.Updated) > 256 {
			value.Updated = value.Updated[:256]
			job.DeltaTruncated = true
		}
		if len(value.DirtyChunks) > 256 {
			value.DirtyChunks = value.DirtyChunks[:256]
			job.DeltaTruncated = true
		}
		if len(value.PlacementEvents) > 256 {
			value.PlacementEvents = value.PlacementEvents[:256]
			job.DeltaTruncated = true
		}
		if len(value.Pathing) > 256 {
			value.Pathing = value.Pathing[:256]
			job.DeltaTruncated = true
		}
		value.Added = append([]editdoc.Placement(nil), value.Added...)
		value.Removed = append([]editdoc.Placement(nil), value.Removed...)
		value.Updated = append([]editdoc.PlacementChange(nil), value.Updated...)
		value.Points = append([]editdoc.TerrainPointChange(nil), value.Points...)
		value.DirtyChunks = append([]editdoc.DirtyChunk(nil), value.DirtyChunks...)
		value.Pathing = append([]editdoc.PathingChange(nil), value.Pathing...)
		value.PlacementEvents = append([]editdoc.PlacementEvent(nil), value.PlacementEvents...)
		if len(value.ResourceMembers) > 256 {
			value.ResourceMembers = value.ResourceMembers[:256]
			job.DeltaTruncated = true
		}
		value.ResourceMembers = append([]string(nil), value.ResourceMembers...)
		job.Delta = &value
	}
	if job.Brush != nil {
		brush := *job.Brush
		bounded := boundedJob(app.Job{Delta: &brush.Change})
		brush.Change = *bounded.Delta
		job.Brush = &brush
		job.DeltaTruncated = job.DeltaTruncated || bounded.DeltaTruncated
	}
	return job
}

func (s *Server) controllerError(w http.ResponseWriter, err error) {
	status := http.StatusUnprocessableEntity
	switch {
	case errors.Is(err, editdoc.ErrBusy), errors.Is(err, render.ErrCaptureLimit):
		status = http.StatusTooManyRequests
	case errors.Is(err, editdoc.ErrRevisionConflict), errors.Is(err, editdoc.ErrCommandConflict), errors.Is(err, editdoc.ErrStrokeActive), errors.Is(err, editdoc.ErrStrokeSequence), errors.Is(err, render.ErrConflict):
		status = http.StatusConflict
	case errors.Is(err, editdoc.ErrClosed), errors.Is(err, render.ErrClosed):
		status = http.StatusServiceUnavailable
	case errors.Is(err, editdoc.ErrInvalidEdit), errors.Is(err, render.ErrInvalidInput):
		status = http.StatusBadRequest
	}
	s.fail(w, status, err.Error())
}
