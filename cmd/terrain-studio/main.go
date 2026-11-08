package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"log/slog"
	"os"
	"os/signal"
	"path/filepath"
	"runtime/debug"
	"strings"

	"terrainstudiokaijuv3/internal/app"
	"terrainstudiokaijuv3/internal/nativehost"
	"terrainstudiokaijuv3/internal/observe"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	version := flag.Bool("version", false, "输出版本后退出")
	project := flag.String("project", "", "本项目绝对根目录")
	work := flag.String("work", "", "本项目tmp下新私有工作目录")
	mapPath := flag.String("map", "", "后台打开的地图绝对路径")
	game := flag.String("game", "", "Warcraft III客户端目录")
	width := flag.Int("width", 1280, "窗口宽")
	height := flag.Int("height", 800, "窗口高")
	flag.Parse()
	// CLI版本分支早于控制器、观察服务和DLL提取，不创建任何运行目录。
	if *version {
		fmt.Printf("terrain-studio-kaiju-v3 %s\n", app.Version)
		return nil
	}
	root, err := projectRoot(*project)
	if err != nil {
		return err
	}
	if *work == "" {
		*work = filepath.Join(root, "tmp", "sessions", app.NewID())
	}
	if !filepath.IsAbs(*work) {
		return errors.New("工作目录须为绝对路径")
	}
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()
	random, err := newEditorProcessRandom()
	if err != nil {
		return fmt.Errorf("准备进程共享随机：%w", err)
	}
	logicalOwner, err := app.NewProcessRuntime(random)
	if err != nil {
		return fmt.Errorf("准备唯一进程逻辑owner：%w", err)
	}
	defer logicalOwner.Close()
	controller, err := app.New(ctx, app.Options{ProjectDir: root, WorkDir: *work, GameDir: *game, MapPath: *mapPath, Random: random, Runtime: logicalOwner})
	if err != nil {
		return err
	}
	defer controller.Close()
	logFile, err := os.OpenFile(filepath.Join(*work, "native.log"), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return fmt.Errorf("创建独立原生日志：%w", err)
	}
	defer logFile.Close()
	logger := slog.New(slog.NewTextHandler(io.MultiWriter(logFile, os.Stderr), &slog.HandlerOptions{Level: slog.LevelInfo}))
	slog.SetDefault(logger)
	crashFile, err := os.OpenFile(filepath.Join(*work, "crash.log"), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	defer crashFile.Close()
	if err = debug.SetCrashOutput(crashFile, debug.CrashOptions{}); err != nil {
		return err
	}
	defer debug.SetCrashOutput(nil, debug.CrashOptions{})
	logf := func(format string, args ...any) { logger.Info(fmt.Sprintf(format, args...)) }
	controller.SetLogger(logf)
	server, err := observe.Start(controller, observe.Options{ProjectDir: root, ConnectionDir: filepath.Join(*work, "observe"), Logf: logf})
	if err != nil {
		return err
	}
	defer server.Close()
	logf("V3启动：版本=%s 观察地址=%s 连接文件=%s", app.Version, server.URL(), server.ConnectionPath())
	log.SetOutput(io.MultiWriter(logFile, os.Stderr))
	return nativehost.Run(ctx, controller, nativehost.Options{ProjectDir: root, GameDir: *game, MapPath: *mapPath, MCPAddress: server.URL(), Width: *width, Height: *height, BeforeClose: server.Close, Logf: logf})
}

func projectRoot(value string) (string, error) {
	executable, _ := os.Executable()
	cwd, _ := os.Getwd()
	return chooseProjectRoot(value, executable, cwd, validProject)
}

func chooseProjectRoot(value, executable, cwd string, hasModule func(string) bool) (string, error) {
	if value != "" {
		if !filepath.IsAbs(value) {
			return "", errors.New("项目根须为绝对路径")
		}
		return filepath.Clean(value), nil
	}
	var starts []string
	if filepath.IsAbs(executable) {
		starts = append(starts, filepath.Dir(executable))
	}
	if filepath.IsAbs(cwd) {
		starts = append(starts, cwd)
	}
	for _, start := range starts {
		for current := start; ; current = filepath.Dir(current) {
			if hasModule(current) {
				return current, nil
			}
			if filepath.Dir(current) == current {
				break
			}
		}
	}
	// 独立单EXE不要求携带源码/go.mod；其安装目录就是私有工作根。
	if filepath.IsAbs(executable) {
		return filepath.Dir(executable), nil
	}
	return "", errors.New("无法确定单EXE安装目录，请提供-project")
}
func validProject(path string) bool {
	data, err := os.ReadFile(filepath.Join(path, "go.mod"))
	return err == nil && strings.Contains(string(data), "module terrainstudiokaijuv3")
}
