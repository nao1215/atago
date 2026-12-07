//go:build windows

package fsread

// Windows has neither flag; os.OpenFile there does not follow a symlink's
// target for a plain read open any differently, and its named pipes are not in
// the filesystem namespace.
const (
	openNonblock = 0
	openNoFollow = 0
)
