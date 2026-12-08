package cmd

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/nao1215/atago/internal/diag"
	"github.com/nao1215/atago/internal/security"
)

// SandboxHomeDirName is the fixed directory created inside the scenario workdir
// to hold the isolated home (#71). Its path is deterministic
// (`${workdir}/.atago-home`), so a spec can inspect files the CLI wrote there
// with ordinary file: asserts — no new builtin variable is needed.
const SandboxHomeDirName = ".atago-home"

// SandboxRuntimeDirName is the directory beside the isolated home that a
// sandboxed child gets as XDG_RUNTIME_DIR, so the sockets and locks a program
// keeps there (a keyring daemon, a single-instance lock) are the scenario's
// own rather than the user's session's. It is created mode 0700, as the XDG
// base directory spec requires.
const SandboxRuntimeDirName = ".atago-runtime"

// sandboxDroppedVars are host variables a sandboxed child does not inherit.
// DBUS_SESSION_BUS_ADDRESS is the user's session bus: through it a keyring
// write (Secret Service), a desktop notification or a single-instance
// hand-off reaches the user's own session however well the home is isolated.
// Withholding it is not a wall around the bus: a client on X11 can read the
// address from the display, and on macOS ask launchd, which the reference
// documents. DISPLAY and WAYLAND_DISPLAY are deliberately kept, for specs that
// exercise a clipboard or a window; a spec can give them empty values in env.
var sandboxDroppedVars = []string{"DBUS_SESSION_BUS_ADDRESS"}

// SandboxHomeVars returns the environment variables that redirect a child
// process's home and per-OS config/cache/data/state directories at home, plus
// the concrete directories that must exist under it (#71). goos selects the
// variable family so the mapping is unit-testable off-platform; separators are
// chosen from goos too, which is correct on the host because goos == GOOS in
// real use.
func SandboxHomeVars(goos, home string) (vars map[string]string, dirs []string) {
	sep := "/"
	if goos == "windows" {
		sep = `\`
	}
	join := func(parts ...string) string { return strings.Join(parts, sep) }

	if goos == "windows" {
		appdata := join(home, "AppData", "Roaming")
		local := join(home, "AppData", "Local")
		vars = map[string]string{
			"USERPROFILE":  home,
			"APPDATA":      appdata,
			"LOCALAPPDATA": local,
		}
		// HOMEDRIVE/HOMEPATH split the home path the way cmd.exe expects. Derive
		// the drive from the path itself (not filepath.VolumeName, which is a
		// no-op off Windows) so the mapping is deterministic in tests.
		if len(home) >= 2 && home[1] == ':' {
			vars["HOMEDRIVE"] = home[:2]
			vars["HOMEPATH"] = home[2:]
		}
		return vars, []string{home, appdata, local}
	}

	// Unix and macOS: HOME plus the XDG base-directory family. macOS derives its
	// ~/Library paths from HOME, so setting HOME plus the XDG vars covers both.
	// XDG_RUNTIME_DIR sits beside the home rather than in it, which keeps a
	// socket path short; EnsureSandboxHome creates it with its own mode.
	parent := home[:max(strings.LastIndex(home, sep), 0)]
	config := join(home, ".config")
	cache := join(home, ".cache")
	data := join(home, ".local", "share")
	state := join(home, ".local", "state")
	vars = map[string]string{
		"HOME":            home,
		"XDG_CONFIG_HOME": config,
		"XDG_CACHE_HOME":  cache,
		"XDG_DATA_HOME":   data,
		"XDG_STATE_HOME":  state,
		"XDG_RUNTIME_DIR": join(parent, SandboxRuntimeDirName),
	}
	return vars, []string{home, config, cache, data, state}
}

// EnsureSandboxHome creates `${workdir}/.atago-home` and its per-OS subdirectories
// and returns the environment overlay redirecting the child's home there (#71).
// The directory path is deterministic and reused across steps within a scenario:
// MkdirAll is idempotent, so a CLI can write config in one step and read it back
// in the next.
func EnsureSandboxHome(workdir string) (map[string]string, error) {
	home := filepath.Join(workdir, SandboxHomeDirName)
	vars, dirs := SandboxHomeVars(runtime.GOOS, home)
	for _, d := range dirs {
		if err := os.MkdirAll(d, 0o755); err != nil { // #nosec G301 -- the sandbox home lives inside the scenario workdir
			return nil, diag.SandboxSetupFailed.Errorf("sandbox_home: %w", err)
		}
	}
	if _, ok := vars["XDG_RUNTIME_DIR"]; ok {
		// The directory is created and its mode set through the workdir's
		// root, so a link a program left at .atago-runtime cannot carry
		// either out of the workdir. The mode is set again because the one
		// given at creation is filtered by the umask, and a directory left by
		// an earlier step keeps whatever it had.
		run := filepath.Join(workdir, SandboxRuntimeDirName)
		if err := security.MkdirConfined(workdir, run); err != nil {
			return nil, diag.SandboxSetupFailed.Errorf("sandbox_home: %w", err)
		}
		if err := security.ChmodConfined(workdir, run, 0o700); err != nil {
			return nil, diag.SandboxSetupFailed.Errorf("sandbox_home: %w", err)
		}
	}
	return vars, nil
}

// sandboxDropped reports whether name is one of sandboxDroppedVars. Windows
// reads environment names without regard to case, so the comparison does too
// there.
func sandboxDropped(name string) bool {
	for _, v := range sandboxDroppedVars {
		if v == name || (runtime.GOOS == "windows" && strings.EqualFold(v, name)) {
			return true
		}
	}
	return false
}
