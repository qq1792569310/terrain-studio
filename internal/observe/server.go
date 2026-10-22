package observe

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"mime"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"terrainstudiokaijuv3/internal/app"
	"terrainstudiokaijuv3/internal/pathidentity"
)

type Server struct {
	controller                         app.Observation
	projectDir, binDir, connectionPath string
	identity                           connection
	token                              string
	connectionBytes                    []byte
	connectionInfo                     os.FileInfo
	listener                           net.Listener
	http                               *http.Server
	requests                           chan struct{}
	pngSlots                           chan struct{}
	closed                             atomic.Bool
	closeOnce                          sync.Once
	closeErr                           error
	done                               chan struct{}
	logf                               func(string, ...any)

	connectionMu sync.Mutex
	connections  map[net.Conn]struct{}
	captureMu    sync.Mutex
	captures     map[string]*captureEntry
	usedCaptures map[string]struct{}
	pixelBytes   int
	handlerMu    sync.Mutex
	handlers     sync.WaitGroup
}

// Start 只监听 IPv4 回环随机端口。凭据仅写本会话独立连接文件。
func Start(controller app.Observation, opts Options) (*Server, error) {
	if controller == nil || !filepath.IsAbs(opts.ProjectDir) {
		return nil, fmt.Errorf("本地观察需要控制器和绝对项目目录")
	}
	project, err := pathidentity.Canonical(opts.ProjectDir)
	if err != nil {
		return nil, err
	}
	for _, name := range []string{"tmp", "bin"} {
		if _, err := checkedProjectRoot(project, name); err != nil {
			return nil, err
		}
	}
	connectionDir := opts.ConnectionDir
	if connectionDir == "" {
		connectionDir = filepath.Join(project, "tmp", "observe")
	}
	if !filepath.IsAbs(connectionDir) {
		return nil, fmt.Errorf("连接目录必须是项目 tmp 内的绝对路径")
	}
	inside, err := pathidentity.DirectoryContains(filepath.Join(project, "tmp"), connectionDir)
	if err != nil {
		return nil, err
	}
	if !inside {
		return nil, fmt.Errorf("连接目录必须位于项目 tmp")
	}
	if err := os.MkdirAll(connectionDir, 0o700); err != nil {
		return nil, err
	}
	if _, err := checkedProjectRoot(project, "tmp"); err != nil {
		return nil, err
	}
	if inside, err := pathidentity.DirectoryContains(filepath.Join(project, "tmp"), connectionDir); err != nil || !inside {
		return nil, fmt.Errorf("连接目录身份已变化")
	}
	created, createdUTC, err := processIdentity()
	if err != nil {
		return nil, fmt.Errorf("读取观察进程创建身份：%w", err)
	}
	var tokenBytes [32]byte
	var sessionBytes [16]byte
	if _, err := rand.Read(tokenBytes[:]); err != nil {
		return nil, err
	}
	if _, err := rand.Read(sessionBytes[:]); err != nil {
		return nil, err
	}
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	if opts.Logf == nil {
		opts.Logf = func(string, ...any) {}
	}
	s := &Server{controller: controller, projectDir: project, binDir: filepath.Join(project, "bin"), listener: listener,
		token: base64.RawURLEncoding.EncodeToString(tokenBytes[:]), requests: make(chan struct{}, limits.ConcurrentRequests),
		pngSlots: make(chan struct{}, limits.ConcurrentPNG), done: make(chan struct{}), logf: opts.Logf,
		connections: make(map[net.Conn]struct{}), captures: make(map[string]*captureEntry), usedCaptures: make(map[string]struct{})}
	s.identity = connection{Protocol: "terrain-studio-kaiju-v3-observe/1", Version: app.Version, PID: os.Getpid(), ProcessCreatedFileTime: created,
		ProcessCreatedUTC: createdUTC, SessionID: hex.EncodeToString(sessionBytes[:]), URL: "http://" + listener.Addr().String()}
	s.connectionPath = filepath.Join(connectionDir, "connection-"+strconv.Itoa(os.Getpid())+"-"+s.identity.SessionID+".json")
	fileIdentity := s.identity
	fileIdentity.Token = s.token
	s.connectionBytes, err = json.MarshalIndent(fileIdentity, "", "  ")
	if err != nil {
		listener.Close()
		return nil, fmt.Errorf("生成本地连接文件失败")
	}
	s.connectionBytes = append(s.connectionBytes, '\n')
	file, err := os.OpenFile(s.connectionPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		listener.Close()
		return nil, fmt.Errorf("创建本会话连接文件失败：%w", err)
	}
	_, writeErr := file.Write(s.connectionBytes)
	s.connectionInfo, err = file.Stat()
	closeErr := file.Close()
	if err := errors.Join(writeErr, closeErr, err); err != nil {
		listener.Close()
		_ = os.Remove(s.connectionPath)
		return nil, fmt.Errorf("写出本会话连接文件失败")
	}
	s.http = &http.Server{Handler: http.HandlerFunc(s.serve), ReadHeaderTimeout: 2 * time.Second, ReadTimeout: 10 * time.Second,
		WriteTimeout: 30 * time.Second, IdleTimeout: 15 * time.Second, MaxHeaderBytes: 16 << 10,
		ErrorLog: log.New(io.Discard, "", 0), ConnState: s.connectionState}
	go func() {
		defer close(s.done)
		if err := s.http.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) && !s.closed.Load() {
			s.logf("[V3观察] 本地监听结束")
		}
	}()
	s.logf("[V3观察] 已启动：%s，PID %d", s.identity.URL, s.identity.PID)
	return s, nil
}

func (s *Server) URL() string            { return s.identity.URL }
func (s *Server) ConnectionPath() string { return s.connectionPath }

// 根本身也要核实，不能把已被junction重定向的tmp/bin当作授权根。
func checkedProjectRoot(project, name string) (string, error) {
	root, err := pathidentity.Canonical(filepath.Join(project, name))
	if err != nil {
		return "", err
	}
	rel, err := filepath.Rel(project, root)
	if err != nil || !strings.EqualFold(rel, name) {
		return "", fmt.Errorf("项目%s根被重定向，拒绝输出", name)
	}
	return root, nil
}

func (s *Server) connectionState(conn net.Conn, state http.ConnState) {
	s.connectionMu.Lock()
	defer s.connectionMu.Unlock()
	if state == http.StateNew {
		if len(s.connections) >= limits.Connections {
			_ = conn.Close()
			return
		}
		s.connections[conn] = struct{}{}
	} else if state == http.StateClosed || state == http.StateHijacked {
		delete(s.connections, conn)
	}
}

func (s *Server) Close() error {
	s.closeOnce.Do(func() {
		s.handlerMu.Lock()
		s.closed.Store(true)
		s.handlerMu.Unlock()
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		err := s.http.Shutdown(ctx)
		cancel()
		if err != nil {
			err = errors.Join(err, s.http.Close())
		}
		<-s.done
		s.handlers.Wait()
		s.captureMu.Lock()
		for id, entry := range s.captures {
			s.discardCaptureLocked(id, entry)
		}
		s.captureMu.Unlock()
		info, statErr := os.Lstat(s.connectionPath)
		if statErr == nil {
			if !info.Mode().IsRegular() || info.Size() > 4096 || s.connectionInfo == nil || !os.SameFile(s.connectionInfo, info) {
				err = errors.Join(err, fmt.Errorf("连接文件已被替换，未移除"))
			} else if data, readErr := os.ReadFile(s.connectionPath); readErr != nil {
				err = errors.Join(err, fmt.Errorf("读取本会话连接文件失败"))
			} else if !bytes.Equal(data, s.connectionBytes) {
				err = errors.Join(err, fmt.Errorf("连接文件正文已被替换，未移除"))
			} else {
				err = errors.Join(err, os.Remove(s.connectionPath))
			}
		} else if !os.IsNotExist(statErr) {
			err = errors.Join(err, fmt.Errorf("核实本会话连接文件失败"))
		}
		s.closeErr = err
	})
	return s.closeErr
}

func (s *Server) serve(w http.ResponseWriter, r *http.Request) {
	s.handlerMu.Lock()
	if s.closed.Load() {
		s.handlerMu.Unlock()
		s.fail(w, http.StatusServiceUnavailable, "观察服务已关闭")
		return
	}
	s.handlers.Add(1)
	s.handlerMu.Unlock()
	defer s.handlers.Done()
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	if s.closed.Load() {
		s.fail(w, http.StatusServiceUnavailable, "观察服务已关闭")
		return
	}
	remote, _, err := net.SplitHostPort(r.RemoteAddr)
	ip := net.ParseIP(remote)
	if err != nil || ip == nil || !ip.Equal(net.IPv4(127, 0, 0, 1)) || r.Host != s.listener.Addr().String() {
		s.fail(w, http.StatusForbidden, "只接受本会话回环主机")
		return
	}
	for key := range r.Header {
		if strings.EqualFold(key, "Origin") {
			s.fail(w, http.StatusForbidden, "拒绝浏览器来源请求")
			return
		}
	}
	auth := r.Header.Values("Authorization")
	if len(auth) != 1 || subtle.ConstantTimeCompare([]byte(auth[0]), []byte("Bearer "+s.token)) != 1 {
		s.fail(w, http.StatusUnauthorized, "需要本会话授权")
		return
	}
	select {
	case s.requests <- struct{}{}:
		defer func() { <-s.requests }()
	default:
		s.fail(w, http.StatusTooManyRequests, "观察并发已满")
		return
	}
	if len(r.URL.RawQuery) > 4096 || len(r.URL.Path) > 512 {
		s.fail(w, http.StatusRequestURITooLong, "观察路径过长")
		return
	}
	s.route(w, r)
}

func (s *Server) decode(w http.ResponseWriter, r *http.Request, target any) bool {
	media, params, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || media != "application/json" || (params["charset"] != "" && !strings.EqualFold(params["charset"], "utf-8")) {
		s.fail(w, http.StatusUnsupportedMediaType, "需要UTF-8 application/json")
		return false
	}
	r.Body = http.MaxBytesReader(w, r.Body, int64(limits.RequestBytes))
	defer r.Body.Close()
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			s.fail(w, http.StatusRequestEntityTooLarge, "请求正文超过上限")
		} else {
			s.fail(w, http.StatusBadRequest, "JSON正文无效或含未知字段")
		}
		return false
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			s.fail(w, http.StatusRequestEntityTooLarge, "请求正文超过上限")
		} else {
			s.fail(w, http.StatusBadRequest, "只接受一个JSON对象")
		}
		return false
	}
	return true
}

type boundedBuffer struct {
	bytes.Buffer
	limit int
}

func (b *boundedBuffer) Write(data []byte) (int, error) {
	if len(data) > b.limit-b.Len() {
		return 0, fmt.Errorf("输出超过上限")
	}
	return b.Buffer.Write(data)
}

func (s *Server) writeJSON(w http.ResponseWriter, status int, value any) {
	buffer := boundedBuffer{limit: limits.JSONBytes}
	if err := json.NewEncoder(&buffer).Encode(value); err != nil {
		s.fail(w, http.StatusRequestEntityTooLarge, "观察结果超过JSON上限或包含无效数值")
		return
	}
	data := bytes.ReplaceAll(buffer.Bytes(), []byte(s.token), []byte("[已隐藏]"))
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_, _ = w.Write(data)
}

func (s *Server) fail(w http.ResponseWriter, status int, message string) {
	message = strings.ReplaceAll(message, s.token, "[已隐藏]")
	if len(message) > 2048 {
		message = message[:2048]
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(struct {
		Error string `json:"error"`
	}{message})
}
