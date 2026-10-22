//go:build windows

package observe

import (
	"strconv"
	"time"

	"golang.org/x/sys/windows"
)

func processIdentity() (string, time.Time, error) {
	var creation, exit, kernel, user windows.Filetime
	if err := windows.GetProcessTimes(windows.CurrentProcess(), &creation, &exit, &kernel, &user); err != nil {
		return "", time.Time{}, err
	}
	raw := uint64(creation.HighDateTime)<<32 | uint64(creation.LowDateTime)
	return strconv.FormatUint(raw, 10), time.Unix(0, creation.Nanoseconds()).UTC(), nil
}
