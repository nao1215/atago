//go:build linux || darwin

package runner

import (
	"os"
	"runtime"
	"syscall"
)

// PeakRSS returns the kernel high-water RSS from wait4, in bytes.
func PeakRSS(state *os.ProcessState) int64 {
	if state == nil {
		return 0
	}
	usage, ok := state.SysUsage().(*syscall.Rusage)
	if !ok {
		return 0
	}
	rss := usage.Maxrss
	if runtime.GOOS == "linux" {
		rss *= 1024
	}
	return rss
}
