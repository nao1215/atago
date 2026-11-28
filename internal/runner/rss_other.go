//go:build !linux && !darwin

package runner

import "os"

// PeakRSS is unavailable on this platform.
func PeakRSS(_ *os.ProcessState) int64 { return 0 }
