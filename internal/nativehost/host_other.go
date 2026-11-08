//go:build !windows

package nativehost

import (
	"context"
	"errors"
	"terrainstudiokaijuv3/internal/app"
)

type Options struct {
	Title, ProjectDir, GameDir, MapPath string
	MCPAddress                          string
	Width, Height                       int
	BeforeClose                         func() error
	Logf                                func(string, ...any)
}

func Run(context.Context, *app.Controller, Options) error {
	return errors.New("首期原生宿主仅实现Windows")
}
func PrepareRuntime() error { return errors.New("首期内嵌Vulkan加载器仅适用Windows") }
