package spec

import (
	"strings"

	"github.com/nao1215/atago/internal/yaml"
)

// Service is a background process started before a scenario's steps run and
// terminated (with its whole process group) when the scenario ends.
// It runs in the scenario workdir and gets the same ${name} expansion and
// scenario-env layering as a run step.
type Service struct {
	// Name identifies the service in diagnostics; it must be unique per scenario.
	Name string `yaml:"name"`
	// Command is the program to run. Like a run step it is tokenized and exec'd
	// directly unless Shell is set.
	Command string `yaml:"command"`
	// Shell runs Command through the POSIX shell (pipes/redirects/${}), matching
	// run.shell semantics. A pointer so an authored `shell: false` is
	// distinguishable from "unset" when `defaults.service.shell` is layered in.
	Shell *bool `yaml:"shell,omitempty"`
	// Cwd is the working directory relative to the scenario workdir (default: the
	// workdir itself).
	Cwd string `yaml:"cwd,omitempty"`
	// CwdSet records that the spec wrote cwd, even as "": an authored empty
	// cwd keeps the workdir instead of taking defaults.service.cwd. Set by
	// the loader from the document, never authored.
	CwdSet bool `yaml:"-"`
	// Env sets process environment variables (layered over the scenario env and
	// the inherited host environment), with ${name} expansion on the values.
	Env map[string]string `yaml:"env,omitempty"`
	// ClearEnv starts the service from an empty environment instead of
	// inheriting the host environment (#16). A pointer so an authored
	// `clear_env: false` is distinguishable from "unset" when
	// `defaults.service.clear_env` is layered in.
	ClearEnv *bool `yaml:"clear_env,omitempty"`
	// PassEnv copies the listed host variables into the cleared environment
	// (#16). Only meaningful with ClearEnv; unset host variables are skipped.
	PassEnv []string `yaml:"pass_env,omitempty"`
	// SandboxHome gives the service the isolated home a run step's
	// sandbox_home does (${workdir}/.atago-home, the XDG directories, its own
	// runtime directory, no inherited DBUS_SESSION_BUS_ADDRESS), so a server started for a scenario
	// does not read or write the user's own configuration. A pointer so an
	// authored `sandbox_home: false` beats a defaulted true.
	SandboxHome *bool `yaml:"sandbox_home,omitempty"`
	// Ready declares how to wait until the service is accepting work before the
	// steps run. When omitted, the steps start as soon as the process is spawned.
	Ready *Ready `yaml:"ready,omitempty"`
	// MaxLogBytes caps how much combined stdout/stderr atago retains for this
	// service (readiness excerpts and preserved log artifacts only ever need
	// the tail). Zero/omitted applies the 8 MiB default; the oldest bytes are
	// dropped first and the retained log says so.
	MaxLogBytes int `yaml:"max_log_bytes,omitempty"`
}

// MockServer listens on an ephemeral loopback port and records every request.
// It serves canned Routes or forwards to Upstream for the mock assertion target.
type MockServer struct {
	// Upstream switches from canned routes to an observing HTTP proxy.
	Upstream string `yaml:"upstream,omitempty"`
	// AllowRemote permits upstream connections outside loopback.
	AllowRemote    bool   `yaml:"allow_remote,omitempty"`
	UpstreamSource string `yaml:"-"`
	// Name identifies the server for ${<name>.url} seeding and mock asserts;
	// unique per scenario (and among suite-wide mock servers).
	Name string `yaml:"name"`
	// Routes are the canned responses, matched top-down on exact method+path
	// (query string excluded; deliberately no patterns).
	Routes []MockRoute `yaml:"routes,omitempty"`
}

// MockRoute is one canned response (#24). At most one of JSON/Body/BodyFile
// supplies the payload; Status defaults to 200.
type MockRoute struct {
	// Method is the HTTP method to match (case-insensitive).
	Method string `yaml:"method"`
	// Path is the exact request path to match (query string excluded).
	Path string `yaml:"path"`
	// Status is the response status (default 200).
	Status int `yaml:"status,omitempty"`
	// JSON is an inline response document, marshaled with
	// Content-Type: application/json.
	JSON any `yaml:"json,omitempty"`
	// JSONSet records that the `json` key was written, so `json: null`
	// answers the JSON document null instead of an empty body. Read it
	// through HasJSON.
	JSONSet bool `yaml:"-"`
	// Body is an inline text response body.
	Body string `yaml:"body,omitempty"`
	// BodyFile reads the response body from a spec-relative file (confined to
	// the spec directory, like snapshot goldens), read at request time.
	BodyFile string `yaml:"body_file,omitempty"`
	// Header sets extra response headers.
	Header map[string]string `yaml:"header,omitempty"`
	// Delay sleeps this Go duration before responding — for retry testing.
	Delay string `yaml:"delay,omitempty"`
}

// HasJSON reports whether the route answers a `json:` payload, `json: null`
// included.
func (r *MockRoute) HasJSON() bool { return r.JSON != nil || r.JSONSet }

// UnmarshalYAML decodes the mapping strictly with the plain struct rules and
// records whether `json` was present.
func (r *MockRoute) UnmarshalYAML(node *yaml.Node) error {
	type plain MockRoute // no UnmarshalYAML, so the default decode applies
	var p plain
	if err := yaml.Decode(node, &p, true); err != nil {
		return err
	}
	*r = MockRoute(p)
	r.JSONSet = hasKey(node, "json")
	return nil
}

// MarshalYAML writes `json: null` when the key was set to null.
func (r MockRoute) MarshalYAML() (any, error) {
	type plain MockRoute
	p := plain(r)
	if r.JSONSet && r.JSON == nil {
		p.JSON = yamlNull{}
	}
	return p, nil
}

// MockAssert checks what the CLI under test actually sent to a mock server
// (#24). Records are filtered by the optional Path/Method and Where, then
// Count pins the exact number of matching requests, or MinCount/MaxCount
// bound it (with none of them, at least one must exist); Header, Query, and
// Body apply to the LAST matching request.
type MockAssert struct {
	// Name references a declared mock server.
	Name string `yaml:"name"`
	// Path filters recorded requests by exact path.
	Path string `yaml:"path,omitempty"`
	// Method filters recorded requests by method (case-insensitive).
	Method string `yaml:"method,omitempty"`
	// Where narrows the matching requests further by what they carried, so
	// the count sees only the requests the spec is about. A client that also
	// sends background requests to the same route (a prefetch, a poll, a
	// read-ahead whose timing depends on the machine) otherwise shifts both
	// the count and which request is "last".
	Where *MockWhere `yaml:"where,omitempty"`
	// Count asserts the exact number of matching requests.
	Count *int `yaml:"count,omitempty"`
	// MinCount / MaxCount bound the number of matching requests, with the
	// vocabulary DirAssert and StreamAssert use for their counts.
	MinCount *int `yaml:"min_count,omitempty"`
	MaxCount *int `yaml:"max_count,omitempty"`
	// Header matches a header of the last matching request.
	Header *HeaderMatch `yaml:"header,omitempty"`
	// Query matches one query-string parameter of the last matching request,
	// by name, with the same matchers as Header. Routes match on the path
	// alone, so this is where what the client asked FOR is checked: the search
	// term, the page cursor, the filter.
	Query *HeaderMatch `yaml:"query,omitempty"`
	// Body matches the body of the last matching request with the stream
	// matchers (json path, contains, ...).
	Body *StreamAssert `yaml:"body,omitempty"`
}

// HasCount reports whether any request-count bound is set.
func (m *MockAssert) HasCount() bool {
	return m != nil && (m.Count != nil || m.MinCount != nil || m.MaxCount != nil)
}

// MockWhere is the request filter of a MockAssert. Each set matcher must hold
// for a recorded request to count as matching; the matchers are the ones
// MockAssert applies to the last request, used here as a predicate instead.
type MockWhere struct {
	// Header keeps requests whose named header matches.
	Header *HeaderMatch `yaml:"header,omitempty"`
	// Query keeps requests whose named query-string parameter matches.
	Query *HeaderMatch `yaml:"query,omitempty"`
	// Body keeps requests whose body matches the stream matchers.
	Body *StreamAssert `yaml:"body,omitempty"`
}

// Label lists the matchers the filter sets ("header Authorization, body"),
// or "" for a nil filter, so a failure message, the generated docs, and
// `atago explain` name the filter alike.
func (w *MockWhere) Label() string {
	if w == nil {
		return ""
	}
	var parts []string
	if w.Header != nil {
		parts = append(parts, "header "+w.Header.Name)
	}
	if w.Query != nil {
		parts = append(parts, "query "+w.Query.Name)
	}
	if w.Body != nil {
		parts = append(parts, "body")
	}
	return strings.Join(parts, ", ")
}

// Ready is a service readiness probe. Exactly one of File/Port/Log/
// Delay decides when the service is considered up; Timeout bounds the wait.
type Ready struct {
	// File waits until this workdir-relative path is a non-empty regular file — the
	// canonical pattern for a server that publishes its (ephemeral) listen address
	// to a file once bound.
	File string `yaml:"file,omitempty"`
	// Port waits until this TCP address (host:port) accepts a connection.
	Port string `yaml:"port,omitempty"`
	// Log waits until the service's combined stdout/stderr matches this regexp.
	Log string `yaml:"log,omitempty"`
	// Delay simply waits this Go duration (e.g. "200ms") — a last resort when no
	// observable readiness signal exists.
	Delay string `yaml:"delay,omitempty"`
	// Timeout bounds the readiness wait as a Go duration (default "5s").
	Timeout string `yaml:"timeout,omitempty"`
	// Store, used with File, captures the ready file's trimmed content into
	// ${<Store>} so steps can reference a dynamically-chosen address or port.
	Store string `yaml:"store,omitempty"`
}

// ShellEnabled reports whether the service opts into shell execution.
func (s *Service) ShellEnabled() bool { return s.Shell != nil && *s.Shell }

// ClearEnvEnabled reports whether the service opts into a cleared environment (#16).
func (s *Service) ClearEnvEnabled() bool { return s.ClearEnv != nil && *s.ClearEnv }

// SandboxHomeEnabled reports whether the service opts into an isolated home.
func (s *Service) SandboxHomeEnabled() bool { return s.SandboxHome != nil && *s.SandboxHome }
