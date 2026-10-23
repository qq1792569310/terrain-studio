package main

import (
	"fmt"

	"golang.org/x/sys/windows"
	"terrainstudiokaijuv3/internal/war3/kkwerand"
)

type tickCountProcedure interface {
	Find() error
	Call(...uintptr) (uintptr, uintptr, error)
}

// 来源仅在run的版本快速分支之后调用，不能在包初始化时触时钟或加载DLL。
var editorSeedSource kkwerand.SeedSource = processSeedFromGetTickCount

func processSeedFromGetTickCount() (uint32, error) {
	return tickCountDWORD(windows.NewLazySystemDLL("kernel32.dll").NewProc("GetTickCount"))
}

func tickCountDWORD(proc tickCountProcedure) (uint32, error) {
	if err := proc.Find(); err != nil {
		return 0, fmt.Errorf("解析GetTickCount：%w", err)
	}
	// GetTickCount没有以返回零表示失败的合同；Call的lastError可为旧值。
	value, _, _ := proc.Call()
	return uint32(value), nil
}

func newEditorProcessRandom() (*kkwerand.Process, error) {
	return kkwerand.NewProcess(editorSeedSource)
}
