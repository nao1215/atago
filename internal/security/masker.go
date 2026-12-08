// Package security implements atago's security model: masking
// secret values in reports and logs, and the safe defaults enabled by --ci.
package security

import (
	"fmt"
	"net"
	"os"
	"sort"
	"strings"
	"sync"

	"github.com/nao1215/atago/internal/diag"
	"github.com/nao1215/atago/internal/spec"
)

// PolicyError reports a network egress that permissions.network.allow does not
// permit. It is returned by CheckHost and lets the engine flag a
// security-policy violation for grpc/ssh steps, mirroring the HTTP runner.
type PolicyError struct {
	Host  string
	Allow []string
}

func (e *PolicyError) Error() string {
	return diag.NetworkPolicyDenied.Annotate(fmt.Sprintf("network policy denies host %q (allowed: %s)", e.Host, strings.Join(e.Allow, ", ")))
}

// CheckHost reports whether hostport (a "host" or "host:port") is permitted by
// the allowlist, returning a *PolicyError otherwise. An empty allowlist means no
// network policy is configured and everything is permitted.
func CheckHost(allow []string, hostport string) error {
	if len(allow) == 0 {
		return nil
	}
	host := hostport
	if h, _, err := net.SplitHostPort(hostport); err == nil {
		host = h
	}
	for _, a := range allow {
		if a == host || a == hostport {
			return nil
		}
	}
	return &PolicyError{Host: host, Allow: allow}
}

// minSecretLen avoids masking very short values that would garble unrelated
// output (e.g. a one-character token would replace every occurrence of it).
const minSecretLen = 4

// Masker replaces known secret values with a fixed placeholder.
//
// A Masker built by NewMaskerForSpec also knows the secret NAMES, so the engine
// can register a value that only exists at run time — a secret-named env var
// whose value comes from ${name} expansion of a captured token — through
// AddFromEnv. One Masker is shared by every scenario of a spec, which run in
// parallel, so its value set is guarded.
type Masker struct {
	names []string

	mu     sync.RWMutex
	seen   map[string]bool
	values []string
}

// NewMasker builds a Masker from literal secret values. Empty or very short
// values are ignored. For a multi-line secret, both line-ending forms are masked:
// a value stored with LF also masks its CRLF variant (and vice versa), so a
// multi-line credential — a PEM private key is the common case — cannot leak into
// a report or --verbose dump just because the program under test emitted it with
// the other line ending than the one the secret was declared with.
func NewMasker(values []string) *Masker {
	m := &Masker{seen: map[string]bool{}}
	m.add(values)
	return m
}

// add registers values (and their alternate line-ending forms). The caller
// holds m.mu for writing, or owns m exclusively. It builds a new slice instead
// of growing and re-sorting the old one in place, because Mask iterates the
// slice it read under the read lock after releasing it.
func (m *Masker) add(values []string) {
	next := append([]string(nil), m.values...)
	put := func(x string) {
		if len(x) >= minSecretLen && !m.seen[x] {
			m.seen[x] = true
			next = append(next, x)
		}
	}
	for _, x := range values {
		if len(x) < minSecretLen {
			continue
		}
		put(x)
		// Mask the alternate line-ending form too. Normalize to LF first so a
		// value with mixed or CRLF endings still yields a stable LF and CRLF pair.
		lf := strings.ReplaceAll(strings.ReplaceAll(x, "\r\n", "\n"), "\r", "\n")
		if lf != x {
			put(lf)
		}
		if crlf := strings.ReplaceAll(lf, "\n", "\r\n"); crlf != x {
			put(crlf)
		}
	}
	// Order the values longest-first for deterministic, stable output. Mask now
	// unions the byte ranges of every occurrence over the original string, so
	// correctness no longer depends on order (a substring or an overlapping
	// secret is masked regardless), but a stable order keeps output reproducible.
	sort.SliceStable(next, func(i, j int) bool { return len(next[i]) > len(next[j]) })
	m.values = next
}

// AddFromEnv registers the values of the secret-named entries of env, the
// environment a command, service, or pty session is about to receive after
// ${name} expansion. NewMaskerForSpec can only see the authored text, so a
// `API_TOKEN: "${captured}"` entry contributed the literal "${captured}" while
// the process got the real token, and its output, the checks, the failure
// artifacts, and updated snapshots carried it verbatim. Call it before the
// process starts so everything it produces is masked. Safe for concurrent use.
func (m *Masker) AddFromEnv(env map[string]string) {
	if m == nil || len(m.names) == 0 || len(env) == 0 {
		return
	}
	var vals []string
	for _, name := range m.names {
		if v, ok := env[name]; ok && len(v) >= minSecretLen {
			vals = append(vals, v)
		}
	}
	if len(vals) == 0 {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.add(vals)
}

// NewMaskerForSpec collects secret values for a spec from the process
// environment and from EVERY env-bearing location that can inject one of the
// names listed under `secrets:`: suite.env, defaults.scenario.env, scenario and
// service env, and the env of every run/pty step in suite.setup, suite.teardown,
// a scenario's steps, and a scenario's teardown. A secret that reaches any of
// these places can surface in a report or log, so all of them must feed the
// masker — collecting only run-step and scenario/service env leaks the rest.
func NewMaskerForSpec(s *spec.Spec) *Masker {
	if len(s.Secrets) == 0 {
		return NewMasker(nil)
	}

	var vals []string
	for _, name := range s.Secrets {
		if v := os.Getenv(name); v != "" {
			vals = append(vals, v)
		}
	}
	collect := func(env map[string]string) {
		for _, name := range s.Secrets {
			if v, ok := env[name]; ok && v != "" {
				vals = append(vals, v)
			}
		}
	}
	collectSteps := func(steps []spec.Step) {
		for i := range steps {
			st := &steps[i]
			if st.Run != nil {
				collect(st.Run.Env)
			}
			if st.PTY != nil {
				collect(st.PTY.Env)
			}
			if st.Service != nil {
				collect(st.Service.Env)
			}
		}
	}
	// Suite-wide env is exported to every scenario, setup, and teardown step.
	collect(s.Suite.Env)
	// defaults.scenario.env is merged into each scenario by the loader, but
	// collect it directly so masking does not depend on that merge order.
	if s.Defaults != nil && s.Defaults.Scenario != nil {
		collect(s.Defaults.Scenario.Env)
	}
	collectSteps(s.Suite.Setup)
	collectSteps(s.Suite.Teardown)
	for i := range s.Scenarios {
		sc := &s.Scenarios[i]
		// Scenario-level env is a first-class secret source (#38).
		collect(sc.Env)
		// Service env can carry credentials the service needs (#38).
		for k := range sc.Services {
			collect(sc.Services[k].Env)
		}
		collectSteps(sc.Steps)
		collectSteps(sc.Teardown)
	}
	m := NewMasker(vals)
	m.names = append([]string(nil), s.Secrets...)
	return m
}

// Empty reports whether the masker has nothing to mask.
func (m *Masker) Empty() bool {
	if m == nil {
		return true
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	return len(m.values) == 0
}

// Mask replaces every known secret value in s with "***". It marks the byte
// ranges of every secret occurrence over the ORIGINAL string in one pass, then
// collapses each maximal covered run to a single placeholder. Scanning the
// original (rather than a sequence of ReplaceAll that mutates s) is what keeps
// two overlapping secrets — one ending with the bytes the next begins with, e.g.
// "abcXYZ" and "XYZdef" in "abcXYZdef" — both masked; a sequential replace would
// consume the shared bytes and leak the second secret's tail.
func (m *Masker) Mask(s string) string {
	if m.Empty() {
		return s
	}
	m.mu.RLock()
	values := m.values
	m.mu.RUnlock()
	covered := make([]bool, len(s))
	masked := false
	for _, v := range values {
		for i := 0; ; {
			j := strings.Index(s[i:], v)
			if j < 0 {
				break
			}
			start := i + j
			for k := start; k < start+len(v); k++ {
				covered[k] = true
			}
			masked = true
			// Advance by one, not len(v), so overlapping occurrences of the same
			// secret are all covered — "aaaa" occurs three times in "aaaaaa".
			i = start + 1
		}
	}
	if !masked {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); {
		if covered[i] {
			b.WriteString("***")
			for i < len(s) && covered[i] {
				i++
			}
			continue
		}
		b.WriteByte(s[i])
		i++
	}
	return b.String()
}

// MaskBytes is Mask for byte slices, returning the input unchanged when there is
// nothing to mask.
func (m *Masker) MaskBytes(b []byte) []byte {
	if m.Empty() {
		return b
	}
	return []byte(m.Mask(string(b)))
}
