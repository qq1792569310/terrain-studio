//go:build !windows

package observe

import (
	"fmt"
	"time"
)

func processIdentity() (string, time.Time, error) {
	return "", time.Time{}, fmt.Errorf("首期本地观察只支持 Windows 进程创建身份")
}
