//go:build windows

package cmd

import "os"

// isExecutable reports whether p is a regular file. Windows has no execute
// bit; whether a file runs is decided by its extension, which candidates
// already checked.
func isExecutable(p string) bool {
	fi, err := os.Stat(p)
	return err == nil && fi.Mode().IsRegular()
}
