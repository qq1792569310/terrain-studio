// Package thirdparty 保存随程序分发的原生运行库及其原文许可。
package thirdparty

import "embed"

// RuntimeFiles 仅包含运行时需要释放的文件；源码和维护说明不会被打包。
//
//go:embed *.dll licenses/*.txt
var RuntimeFiles embed.FS
