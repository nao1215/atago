package cmd

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// UseEnvPath resolves a bare program name against the PATH in the child's own
// environment. exec.Command looks the name up when the Cmd is built, on
// atago's PATH, before the step's env has been applied, so `env: {PATH:
// "${workdir}/bin:${env:PATH}"}` put a stub in front of the real tool for a
// shell: true step but not for the same command written in argv form. Call it
// after cmd.Env is set.
//
// Only a hit changes anything: when the child's PATH does not hold the
// program, the lookup exec.Command already did on atago's PATH stands, so a
// spec that sets PATH for some other reason keeps running what it ran before.
func UseEnvPath(c *exec.Cmd) {
	if c.Env == nil || len(c.Args) == 0 {
		return
	}
	name := c.Args[0]
	if name == "" || strings.ContainsAny(name, `/\`) {
		return
	}
	pathList, ok := envValue(c.Env, "PATH")
	if !ok {
		return
	}
	pathext, _ := envValue(c.Env, "PATHEXT")
	if p := findIn(name, pathList, pathext); p != "" {
		c.Path = p
		c.Err = nil
	}
}

// envValue returns the last value of key in env, which is the one a child
// sees: buildEnv appends overrides after the inherited environment. Windows
// names are case-insensitive, so PATH may arrive as Path.
func envValue(env []string, key string) (string, bool) {
	for i := len(env) - 1; i >= 0; i-- {
		k, v, ok := strings.Cut(env[i], "=")
		if !ok {
			continue
		}
		if k == key || (runtime.GOOS == "windows" && strings.EqualFold(k, key)) {
			return v, true
		}
	}
	return "", false
}

// findIn searches each directory of pathList for name, the way the platform's
// own lookup does: an executable regular file on POSIX, and on Windows the
// name itself when it carries an extension, otherwise the name with each
// PATHEXT extension.
func findIn(name, pathList, pathext string) string {
	for _, dir := range filepath.SplitList(pathList) {
		if dir == "" || !filepath.IsAbs(dir) {
			// A relative entry would resolve against atago's cwd rather than
			// the child's, and Go's own lookup refuses it for the same reason.
			continue
		}
		for _, cand := range candidates(filepath.Join(dir, name), pathext) {
			if isExecutable(cand) {
				return cand
			}
		}
	}
	return ""
}

func candidates(base, pathext string) []string {
	if runtime.GOOS != "windows" {
		return []string{base}
	}
	if filepath.Ext(base) != "" {
		return []string{base}
	}
	if pathext == "" {
		pathext = ".COM;.EXE;.BAT;.CMD"
	}
	var out []string
	for _, ext := range strings.Split(pathext, ";") {
		if ext != "" {
			out = append(out, base+strings.ToLower(ext))
		}
	}
	return out
}

func isExecutable(p string) bool {
	fi, err := os.Stat(p)
	if err != nil || !fi.Mode().IsRegular() {
		return false
	}
	if runtime.GOOS == "windows" {
		return true
	}
	return fi.Mode().Perm()&0o111 != 0
}
