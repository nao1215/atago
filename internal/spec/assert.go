package spec

import (
	"errors"
	"fmt"
	"math"
	"math/big"
	"strconv"
	"strings"

	"github.com/nao1215/atago/internal/yaml"
)

// Assert checks externally observable behavior. Exactly one target family is set.
type Assert struct {
	ExitCode *ExitCode `yaml:"exit_code,omitempty"`
	// TimedOut states whether the run or pty step this assert follows was
	// killed by its timeout. A kill fails the step unless an assert about it
	// says timed_out: true; timed_out: false says the command exited on its
	// own, which a kill already fails without it.
	TimedOut *bool         `yaml:"timed_out,omitempty"`
	Stdout   *StreamAssert `yaml:"stdout,omitempty"`
	Stderr   *StreamAssert `yaml:"stderr,omitempty"`
	File     *FileAssert   `yaml:"file,omitempty"`

	// HTTP assertion targets.
	Status *int          `yaml:"status,omitempty"`
	Header *HeaderMatch  `yaml:"header,omitempty"`
	Body   *StreamAssert `yaml:"body,omitempty"`

	// Rows is the db assertion target: the query result rows as a JSON array,
	// matched with the stream matchers (json path/length, contains, …).
	Rows *StreamAssert `yaml:"rows,omitempty"`

	// gRPC assertion targets: GRPCStatus checks the numeric status
	// code; Message matches the response message (as JSON) with the stream matchers.
	GRPCStatus *int          `yaml:"grpc_status,omitempty"`
	Message    *StreamAssert `yaml:"message,omitempty"`

	// Value is the browser assertion target: the value captured by the
	// last text/eval action, matched with the stream matchers.
	Value *StreamAssert `yaml:"value,omitempty"`

	// Image is the image assertion target: it inspects a generated
	// image file's decoded properties (format, dimensions, alpha) and can compare
	// its pixels against a baseline image.
	Image *ImageAssert `yaml:"image,omitempty"`

	// Dir is the directory/tree assertion target (#74): black-box checks over a
	// generated directory — existence, expected/forbidden children, entry counts,
	// and glob coverage — for multi-file generators (static sites, scaffolds,
	// extracted archives). It is deliberately declarative and non-recursive.
	Dir *DirAssert `yaml:"dir,omitempty"`

	// PDF is the PDF assertion target (#73): a small, black-box, content-oriented
	// surface for generated PDFs — page count, Info metadata fields, and extracted
	// text — without depending on a specific layout engine.
	PDF *PDFAssert `yaml:"pdf,omitempty"`

	// Mock is the mock-server assertion target (#24): what the CLI under test
	// actually sent to a declared mock server — request count, and header/body
	// matchers applied to the last matching recorded request.
	Mock *MockAssert `yaml:"mock,omitempty"`

	// Screen is the rendered-terminal assertion target (#27), valid after a
	// pty step: the transcript replayed through a terminal emulator sized by the
	// step's rows/cols, asserted as plain text with the stream matchers
	// (line.n addresses screen rows 1-based). The raw transcript stays on
	// stdout.
	Screen *ScreenAssert `yaml:"screen,omitempty"`

	// Duration is the wall-clock assertion target (#31), valid after a
	// measurable step (run/http/query/grpc/pty): it bounds how long that step
	// took with lt/lte/gt/gte Go-duration bounds.
	Duration *DurationAssert `yaml:"duration,omitempty"`

	// Changes is the workdir-delta assertion target (#70), valid after an
	// immediately preceding run/pty step: it pins exactly which files that step
	// created, modified, and deleted in the scenario workdir.
	Changes *ChangesAssert `yaml:"changes,omitempty"`
}

// ChangesAssert pins the exact delta the immediately preceding run/pty step
// made to the scenario workdir (#70). An entry is compared by what a step can
// observably change about it — content (hash, not mtime), symlink target, kind,
// and POSIX permission bits — so a chmod counts as a modification and a planted
// FIFO or socket counts as a creation. Directories are not entries of their
// own; the files inside them are. Each set field is EXHAUSTIVE in both directions: every observed path
// must be matched by an entry (an exact workdir-relative path or a /-glob) and
// every entry must match at least one observed path — so `modified: []` asserts
// "modified nothing". An omitted (nil) field is unconstrained.
//
// Entries are doublestar globs, always /-separated (#76): a single `*` matches
// within one path segment, while `**` matches across `/` at any depth
// (`site/**` covers the whole tree under site/, `dist/**/*.css` composes with a
// suffix). A backslash escapes a literal metacharacter — `a\[1\].txt` matches
// the file `a[1].txt`; because entries are always /-separated the escape is
// portable across operating systems.
type ChangesAssert struct {
	Created  *StringList `yaml:"created,omitempty"`
	Modified *StringList `yaml:"modified,omitempty"`
	Deleted  *StringList `yaml:"deleted,omitempty"`
	// Ignore drops matching paths from the observed delta before the categories
	// are compared, so a path the program writes only SOMETIMES does not have to
	// be spelled in a category that is exhaustive in both directions (#327). A
	// tool that starts a background service on some runs, or writes a cache into
	// the sandboxed HOME, otherwise leaves the author no way to keep the
	// exhaustive claim: naming the path fails on the runs that do not write it,
	// and omitting the category asserts nothing. The globs are doublestar
	// patterns, as in DirAssert.Ignore, and an ignore entry that matches nothing
	// is fine — describing what MAY appear is the point.
	Ignore StringList `yaml:"ignore,omitempty"`
}

// DurationAssert bounds a step's measured wall-clock time. At least one bound
// must be set; lt/lte and gt/gte are mutually exclusive. Literal Go durations
// are validated at load time, and variable templates are validated after expansion.
type DurationAssert struct {
	// Sources retains authored locations for runtime expansion diagnostics.
	Sources map[string]string `yaml:"-"`
	// Authored retains non-empty bounds even if expansion produces empty text.
	Authored map[string]string `yaml:"-"`
	// LT / LTE are the upper bound (exclusive / inclusive).
	LT  string `yaml:"lt,omitempty"`
	LTE string `yaml:"lte,omitempty"`
	// GT / GTE are the lower bound (exclusive / inclusive).
	GT  string `yaml:"gt,omitempty"`
	GTE string `yaml:"gte,omitempty"`
}

// DescribeDuration renders a duration assert's bounds as a human phrase (#31),
// shared by explain and doc so the two never drift.
func (d *DurationAssert) DescribeDuration() string {
	var parts []string
	if d.LT != "" {
		parts = append(parts, "in under "+d.LT)
	}
	if d.LTE != "" {
		parts = append(parts, "in at most "+d.LTE)
	}
	if d.GT != "" {
		parts = append(parts, "in over "+d.GT)
	}
	if d.GTE != "" {
		parts = append(parts, "in at least "+d.GTE)
	}
	return strings.Join(parts, " and ")
}

// PDFAssert checks a generated PDF file (#73). Like ImageAssert/DirAssert, every
// set field is an independent constraint and all must hold; at least one (besides
// Path) must be set. The surface is intentionally small and content-oriented:
// page count, Info dictionary metadata, and extracted text — not layout.
type PDFAssert struct {
	// Path is the PDF under test, resolved against the scenario workdir when
	// relative (like FileAssert.Path).
	Path string `yaml:"path"`
	// Pages asserts the exact page count; MinPages/MaxPages assert bounds.
	Pages    *int `yaml:"pages,omitempty"`
	MinPages *int `yaml:"min_pages,omitempty"`
	MaxPages *int `yaml:"max_pages,omitempty"`
	// Metadata maps an Info-dictionary field (title, author, subject, keywords,
	// creator, producer) to a substring the field's value must contain. Keys are
	// matched case-insensitively.
	Metadata map[string]string `yaml:"metadata,omitempty"`
	// Text applies the standard stream matchers (contains/matches/equals/…) to the
	// text extracted from the PDF's content streams (raw and FlateDecode-decoded).
	Text *StreamAssert `yaml:"text,omitempty"`
}

// DirAssert checks a generated directory tree (#74). Like ImageAssert, every
// field that is set is a separate constraint and all of them must hold, because
// a directory has several independent observable properties. At least one
// constraint (besides Path) must be set. Child paths are confined to the
// directory and may not escape it.
type DirAssert struct {
	// Path is the directory under test, resolved against the scenario workdir when
	// relative (like FileAssert.Path).
	Path string `yaml:"path"`
	// Exists asserts the path exists and is a directory (exists:false asserts it
	// is absent).
	Exists *bool `yaml:"exists,omitempty"`
	// Contains lists child paths (relative to Path) that must exist. A child may
	// name a nested path (e.g. "assets/app.css"); it must stay within Path.
	Contains []string `yaml:"contains,omitempty"`
	// NotContains lists child paths (relative to Path) that must NOT exist.
	NotContains []string `yaml:"not_contains,omitempty"`
	// Count asserts the exact number of direct entries in the directory.
	Count *int `yaml:"count,omitempty"`
	// MinCount / MaxCount assert bounds on the number of direct entries.
	MinCount *int `yaml:"min_count,omitempty"`
	MaxCount *int `yaml:"max_count,omitempty"`
	// Glob asserts that at least one direct entry matches this shell glob pattern
	// (filepath.Match semantics, e.g. "*.html").
	Glob string `yaml:"glob,omitempty"`
	// Recursive makes Contains/NotContains accept slash-separated relative
	// paths anywhere in the tree, and Count/MinCount/MaxCount/Glob apply to
	// the whole walk (counts see FILES only; Glob matches each entry's
	// relative path, or its basename for patterns without "/") (#25).
	Recursive bool `yaml:"recursive,omitempty"`
	// Snapshot compares the whole tree against a golden manifest (#25):
	// sorted /-separated relative paths, one line per entry — `dir <path>`,
	// `file <path> sha256:<hash>` (hashed byte-exact: CRLF is NOT normalized
	// inside file content), or `link <path> -> <target>` (not traversed).
	// No mode/mtime (not portable). Refresh with --update-snapshots.
	Snapshot string `yaml:"snapshot,omitempty"`
	// Ignore lists glob patterns excluded from the recursive walk and the
	// snapshot manifest ("*.log", ".git/**"). A pattern without "/" also
	// matches basenames at any depth; a "<dir>/**" pattern prunes the whole
	// subtree.
	Ignore []string `yaml:"ignore,omitempty"`
}

// ImageAssert checks a generated image file. Unlike the one-of
// stream/file targets, every field that is set is a separate constraint and all
// of them must hold, because an image has several independent observable
// attributes. At least one constraint must be set.
type ImageAssert struct {
	// Path is the image file under test, resolved against the scenario workdir
	// when relative and confined to it (like FileAssert.Path).
	Path string `yaml:"path"`
	// Format asserts the encoded image format, detected from the file's content:
	// png, jpeg, gif, webp, bmp, tiff, avif, or svg.
	Format string `yaml:"format,omitempty"`
	// Width / Height assert the exact pixel dimensions.
	Width  *int `yaml:"width,omitempty"`
	Height *int `yaml:"height,omitempty"`
	// MinWidth / MaxWidth / MinHeight / MaxHeight assert dimension bounds.
	MinWidth  *int `yaml:"min_width,omitempty"`
	MaxWidth  *int `yaml:"max_width,omitempty"`
	MinHeight *int `yaml:"min_height,omitempty"`
	MaxHeight *int `yaml:"max_height,omitempty"`
	// Alpha asserts whether the image actually carries transparency (any
	// non-opaque pixel). It scans decoded pixels rather than the in-memory color
	// model, so an opaque truecolor PNG/BMP correctly reports alpha=false.
	Alpha *bool `yaml:"alpha,omitempty"`
	// SimilarTo compares the decoded pixels against a baseline image. A relative
	// path resolves against the spec file's directory (like a committed
	// snapshot); when no file is there, it resolves against the scenario workdir
	// instead, so two images the run produced — the two ends of a round trip —
	// compare with a plain relative name. An absolute path is used as given.
	// Both images must share dimensions.
	SimilarTo string `yaml:"similar_to,omitempty"`
	// MaxDiff is the maximum allowed normalized mean per-pixel difference (0..1)
	// for SimilarTo. It defaults to 0 (an exact pixel match); lossy formats need a
	// small tolerance such as 0.02.
	MaxDiff *float64 `yaml:"max_diff,omitempty"`
}

// ExitCode accepts a bare integer, {not: <int>}, or {in: [<int>, ...]} (#19).
// The `in` set is the contract shape real CLIs document (grep's 0/1,
// terraform plan -detailed-exitcode's 0/2): membership in an accepted set.
type ExitCode struct {
	Equals *int
	Not    *int
	In     []int
}

// UnmarshalYAML decodes exit_code as a scalar int, a {not: int} map, or an
// {in: [int, ...]} map. It takes the AST node (not raw bytes) so a wrong shape
// gets a purpose-built error POSITIONED at the offending value — the loader's
// formatter then renders the same [line:col] + source excerpt a typo'd key
// gets, instead of a message the author must hunt for across the spec. A
// quoted integer (exit_code: "0") is still an integer to the author; the plain
// int decode unquotes it.
func (e *ExitCode) UnmarshalYAML(node *yaml.Node) error {
	var n int
	if node.Kind == yaml.ScalarNode && yaml.Decode(node, &n, true) == nil {
		e.Equals = &n
		return nil
	}
	var m struct {
		Not *int  `yaml:"not"`
		In  []int `yaml:"in"`
	}
	// Decode strictly so an unknown key (a typo like {not: 0, bogus: 5}) is
	// rejected here too, with its own position; the did-you-mean comes from the
	// loader, which sees the key the error names.
	if err := yaml.Decode(node, &m, true); err != nil {
		var ye *yaml.Error
		if errors.As(err, &ye) && ye.Key != "" {
			return err
		}
		return fmt.Errorf("exit_code must be an integer (exit_code: 0), a negation (exit_code: {not: 0}), or a set (exit_code: {in: [0, 2]}), got %s", nodeText(node))
	}
	e.Not = m.Not
	e.In = m.In
	return nil
}

// MarshalYAML emits the same shape UnmarshalYAML accepts — a bare integer, a
// {not: <int>} map, or an {in: [<int>, ...]} map — so a loaded exit_code
// round-trips. The default struct marshal writes all three fields at once
// (equals/not/in), and the unmarshaler's inner mapping decode then silently
// drops `equals` and rejects the empty `in`, losing the assertion.
func (e ExitCode) MarshalYAML() (any, error) {
	switch {
	case e.Equals != nil:
		return *e.Equals, nil
	case e.Not != nil:
		return map[string]int{"not": *e.Not}, nil
	case len(e.In) > 0:
		return map[string][]int{"in": e.In}, nil
	default:
		//nolint:nilnil // yaml.Marshaler's way of saying "no value": nil emits null rather
		// than the bogus three-field map the default struct marshal would write. The loader
		// rejects a matcher-less exit_code (ATG-2104), so this is unreachable for any spec
		// that was parsed, and TestExitCode_MarshalYAML_AllShapes pins the shape.
		return nil, nil
	}
}

// StreamAssert matches a captured text stream (stdout/stderr/body). One matcher.
//
// Line is an optional 1-based selector: when set, the matcher is
// applied to that single line of the stream instead of the whole stream. It is
// not itself a matcher, so exactly one of empty/contains/matches/equals must
// still be set. Line does not compose with json/snapshot (those operate on the
// whole document).
type StreamAssert struct {
	JSONLines   *JSONLinesAssert `yaml:"json_lines,omitempty"`
	Line        *int             `yaml:"line,omitempty"`
	Empty       *bool            `yaml:"empty,omitempty"`
	Contains    StringList       `yaml:"contains,omitempty"`
	NotContains StringList       `yaml:"not_contains,omitempty"`
	Matches     *string          `yaml:"matches,omitempty"`
	NotMatches  *string          `yaml:"not_matches,omitempty"`
	// Equals compares with CRLF read as LF and one trailing newline ignored on
	// both sides; EqualsBytes compares the bytes as captured.
	Equals      *string `yaml:"equals,omitempty"`
	EqualsBytes *string `yaml:"equals_bytes,omitempty"`
	// NotEquals fails on text equal after the same normalization as Equals;
	// NotEqualsBytes fails only on identical bytes.
	NotEquals      *string `yaml:"not_equals,omitempty"`
	NotEqualsBytes *string `yaml:"not_equals_bytes,omitempty"`
	// PermutationOf and SubsetOf are the line relations (#658): they compare the
	// stream's LINES against a reference as multisets rather than its bytes
	// against a text. `equals` is the only relation a spec could state before,
	// and it is the wrong one wherever order is not part of the contract — a
	// listing that comes back in map order, a parallel run, `ls` against `ls -r`
	// — or where the output is a filtered view of the reference. Both are
	// ported from metamon's relation module, which names the same two.
	//
	// Multisets, not sets: a line printed twice needs two in the reference. That
	// is what makes permutation_of an equality, and what keeps subset_of from
	// accepting output that duplicated a line it should have printed once.
	PermutationOf *string    `yaml:"permutation_of,omitempty"`
	SubsetOf      *string    `yaml:"subset_of,omitempty"`
	JSON          JSONChecks `yaml:"json,omitempty"`
	YAML          JSONChecks `yaml:"yaml,omitempty"`
	Snapshot      string     `yaml:"snapshot,omitempty"`

	// Count, MinCount, and MaxCount bound how MANY times the `contains` or
	// `matches` matcher next to them occurs (#396). They are modifiers, not
	// matchers: without one, `contains` asks "is it there at all", which cannot
	// express the duplicate-output bug class — an error the library logs once and
	// main logs again, a warning emitted per row instead of per file. The
	// vocabulary is the one DirAssert already uses for entry counts, deliberately.
	Count    *int `yaml:"count,omitempty"`
	MinCount *int `yaml:"min_count,omitempty"`
	MaxCount *int `yaml:"max_count,omitempty"`

	// Trim is the store selector (#158) written where it means nothing: a
	// store reads it through StoreStream, and an assertion has no use for it.
	// It is decoded here only so the loader can refuse it with a message that
	// points at the store, rather than as an unknown key.
	Trim *bool `yaml:"trim,omitempty"`
}

// HasCount reports whether any occurrence-count bound is set (#396).
func (s *StreamAssert) HasCount() bool {
	return s != nil && (s.Count != nil || s.MinCount != nil || s.MaxCount != nil)
}

// StringList is a matcher argument that accepts either a single YAML scalar
// string or a sequence of strings. It backs the `contains` / `not_contains`
// matchers on stream and file assertions so one matcher can require (or forbid)
// several substrings without repeating the assert block. A scalar decodes to a
// one-element list and keeps byte-identical behavior with the pre-list format;
// a sequence decodes to its elements. `contains` requires every element to be
// present, `not_contains` requires every element to be absent, and either way
// the whole list counts as a single matcher (the one-of matcher rule is
// unchanged).
type StringList []string

// Quoted renders the list the way atago talks about it in prose: each element
// quoted, joined with ", ". A single element therefore reads exactly like the
// pre-list scalar form did. Assertion failures and `atago explain` both need
// this rendering, and each used to carry its own copy.
func (l StringList) Quoted() string {
	parts := make([]string, len(l))
	for i, s := range l {
		parts[i] = strconv.Quote(s)
	}
	return strings.Join(parts, ", ")
}

// UnmarshalYAML accepts a scalar string or a sequence of strings.
func (l *StringList) UnmarshalYAML(node *yaml.Node) error {
	if node.Kind == yaml.ScalarNode {
		var one string
		if err := yaml.Decode(node, &one, true); err != nil {
			return err
		}
		*l = StringList{one}
		return nil
	}
	var many []string
	if err := yaml.Decode(node, &many, true); err != nil {
		return err
	}
	*l = StringList(many)
	return nil
}

// FileAssert checks a generated file.
//
// The content matchers are the stream matchers (line, empty, contains,
// not_contains, matches, not_matches, equals, not_equals, permutation_of,
// subset_of, json_lines, json, yaml, snapshot, and the count bounds), applied
// to the file's bytes; Stream projects them onto a StreamAssert so the loader
// and the describers share the stream rules. As on a stream, the text matchers
// (contains/not_contains/matches/not_matches) combine and the others stand
// alone. exists and executable are attributes rather than content, so they
// combine with a content matcher; the size bounds compose with everything.
//
// A file is compared as written: equals, not_equals, contains, not_contains,
// matches, and not_matches see the bytes without the CRLF or trailing-newline
// normalization the stream matchers apply. Equals and EqualsFile are therefore
// byte-exact content matchers for round-trip and idempotence tests (#155):
// Equals compares the file's bytes to an inline literal, EqualsFile compares
// two runtime-produced files to each other — the point is to prove two files
// are byte-identical (matching the `dir` snapshot hashing semantics), which
// `cmp` cannot express portably. The line relations (permutation_of,
// subset_of) split lines exactly as they do on a stream.
type FileAssert struct {
	JSONLines *JSONLinesAssert `yaml:"json_lines,omitempty"`
	Path      string           `yaml:"path"`
	// Exists asserts a FILE is (or is not) at the path. A directory there fails
	// either way and points at DirAssert: counting one as a file let a tool that
	// produced a directory satisfy the assertion meant to catch exactly that.
	Exists *bool `yaml:"exists,omitempty"`
	// Line narrows the content matchers to one 1-based line of the file, as on
	// a stream.
	Line        *int       `yaml:"line,omitempty"`
	Empty       *bool      `yaml:"empty,omitempty"`
	Contains    StringList `yaml:"contains,omitempty"`
	NotContains StringList `yaml:"not_contains,omitempty"`
	Matches     *string    `yaml:"matches,omitempty"`
	NotMatches  *string    `yaml:"not_matches,omitempty"`
	// Executable asserts the POSIX execute bit. A directory fails: every
	// directory has that bit, and it means "can be entered", not "is a program".
	Executable *bool `yaml:"executable,omitempty"`
	// Mode asserts the file's permission bits exactly, as an octal string
	// ("0644", or four digits with setuid/setgid/sticky). POSIX only: Windows
	// keeps no permission bits, so there the check fails and says so.
	Mode *string `yaml:"mode,omitempty"`
	// Equals on a file still compares the bytes exactly, which the loader
	// warns about (ATG2109): at v1.0.0 it normalizes as on a stream, and
	// EqualsBytes is the byte-exact comparison that stays.
	Equals      *string `yaml:"equals,omitempty"`
	EqualsBytes *string `yaml:"equals_bytes,omitempty"`
	// NotEquals on a file, like Equals, still compares bytes and warns; at
	// v1.0.0 it normalizes, and NotEqualsBytes keeps the byte comparison.
	NotEquals      *string    `yaml:"not_equals,omitempty"`
	NotEqualsBytes *string    `yaml:"not_equals_bytes,omitempty"`
	PermutationOf  *string    `yaml:"permutation_of,omitempty"`
	SubsetOf       *string    `yaml:"subset_of,omitempty"`
	EqualsFile     *string    `yaml:"equals_file,omitempty"`
	JSON           JSONChecks `yaml:"json,omitempty"`
	YAML           JSONChecks `yaml:"yaml,omitempty"`
	Snapshot       string     `yaml:"snapshot,omitempty"`

	// Count, MinCount, and MaxCount bound how many times the `contains` or
	// `matches` matcher next to them occurs in the file (#396), with the same
	// meaning they have on a StreamAssert.
	Count    *int `yaml:"count,omitempty"`
	MinCount *int `yaml:"min_count,omitempty"`
	MaxCount *int `yaml:"max_count,omitempty"`

	// Size, MinSize, and MaxSize bound the file's length in bytes (#397). Unlike
	// the content matchers they COMPOSE with everything and can also stand alone,
	// because the interesting value is sometimes only the byte count: `size: 0`
	// is "the failed run left the file empty rather than half-written", and a
	// max_size bound is the regression shape of a compression bug, where the
	// output's size IS the product. Bytes are counted as written — no CRLF or
	// trailing-newline normalization, matching equals/equals_file.
	Size    *int64 `yaml:"size,omitempty"`
	MinSize *int64 `yaml:"min_size,omitempty"`
	MaxSize *int64 `yaml:"max_size,omitempty"`

	// Text is the store selector (#158) written where it means nothing: a
	// store reads it through StoreFile. It is decoded here only so the loader
	// can refuse it with a message that points at the store.
	Text *bool `yaml:"text,omitempty"`
}

// Stream projects the file's content matchers onto a StreamAssert: the same
// keys, so the stream rules for which matchers combine, the regexp and count
// checks, and the matcher phrasing apply to a file without a copy of each.
// equals_file, exists, executable, and the size bounds are the file's own and
// are not part of it.
func (f *FileAssert) Stream() *StreamAssert {
	if f == nil {
		return nil
	}
	return &StreamAssert{
		JSONLines: f.JSONLines, Line: f.Line, Empty: f.Empty,
		Contains: f.Contains, NotContains: f.NotContains,
		Matches: f.Matches, NotMatches: f.NotMatches,
		Equals: f.Equals, EqualsBytes: f.EqualsBytes, NotEquals: f.NotEquals, NotEqualsBytes: f.NotEqualsBytes,
		PermutationOf: f.PermutationOf, SubsetOf: f.SubsetOf,
		JSON: f.JSON, YAML: f.YAML, Snapshot: f.Snapshot,
		Count: f.Count, MinCount: f.MinCount, MaxCount: f.MaxCount,
	}
}

// HasCount reports whether any occurrence-count bound is set (#396).
func (f *FileAssert) HasCount() bool {
	return f != nil && (f.Count != nil || f.MinCount != nil || f.MaxCount != nil)
}

// HasSize reports whether any byte-size bound is set (#397).
func (f *FileAssert) HasSize() bool {
	return f != nil && (f.Size != nil || f.MinSize != nil || f.MaxSize != nil)
}

// HasContentMatcher reports whether the assert sets a matcher other than the
// size bounds that compose with them (#397).
func (f *FileAssert) HasContentMatcher() bool {
	if f == nil {
		return false
	}
	return f.Exists != nil || f.Executable != nil || f.Mode != nil || f.EqualsFile != nil || f.HasStreamMatcher()
}

// HasStreamMatcher reports whether the assert sets one of the content
// matchers it shares with a stream.
func (f *FileAssert) HasStreamMatcher() bool {
	return f != nil && len(f.Stream().SetMatchers()) > 0
}

// JSONAssert matches a value selected by a JSONPath. One matcher, except that
// a lower bound (gt or gte) and an upper bound (lt or lte) may be set together
// to bound a range.
//
// Gt/Gte/Lt/Lte assert a numeric bound on the selected value (which must be a
// number, or a numeric string). They exist because tools routinely emit
// non-deterministic-but-bounded metrics — a processed-record count, a coverage
// figure, a duration — where an exact `equals` is impossible but "at least N"
// or "below N" is exactly the contract worth pinning (surfaced dogfooding runn's
// coverage/loadt metrics).
type JSONAssert struct {
	Path    string   `yaml:"path"`
	Equals  any      `yaml:"equals,omitempty"`
	Matches *string  `yaml:"matches,omitempty"`
	Length  *int     `yaml:"length,omitempty"`
	Gt      *float64 `yaml:"gt,omitempty"`
	Gte     *float64 `yaml:"gte,omitempty"`
	Lt      *float64 `yaml:"lt,omitempty"`
	Lte     *float64 `yaml:"lte,omitempty"`
	// Exists asserts presence rather than a value: false passes only when the
	// path selects nothing, the one contract no value matcher can state because
	// each of them first requires a selected value. true accepts any selected
	// value, JSON null included.
	Exists *bool `yaml:"exists,omitempty"`

	// EqualsSet records that the `equals` key was written, which is the only way
	// to tell `equals: null` (assert the value IS JSON null) from an omitted key
	// (no matcher set): both decode Equals to a nil interface (#309). It is set
	// by UnmarshalYAML and carries no YAML key of its own; read it through
	// HasEquals so a spec built in Go — a test, a generator — needs no extra
	// bookkeeping.
	EqualsSet bool `yaml:"-"`

	// boundText holds each bound as the spec wrote it (gt, gte, lt, lte), set by
	// UnmarshalYAML. The float64 fields cannot hold 9007199254740993 or keep 0.1
	// exact, so the comparison reads the digits from here (see JSONBound.Rat).
	// Empty for a check built in Go, which then compares by the float.
	boundText [4]string
}

// boundKeys are the bound keys in boundText order.
var boundKeys = [4]string{"gt", "gte", "lt", "lte"}

// boundValue is what MarshalYAML writes for bound i: the authored integer
// when it is one a float64 cannot hold exactly, so a written spec reads back
// with the same digits; the float otherwise, whose shortest form already
// reads back as itself.
func (j *JSONAssert) boundValue(i int, v float64) any {
	text := j.boundText[i]
	if f, err := strconv.ParseFloat(text, 64); err != nil || f != v {
		return v
	}
	if n, err := strconv.ParseInt(text, 10, 64); err == nil {
		return n
	}
	if n, err := strconv.ParseUint(text, 10, 64); err == nil {
		return n
	}
	return v
}

// HasEquals reports whether the check sets an `equals` matcher. A non-nil value
// counts on its own so a JSONAssert constructed in Go behaves like a decoded
// one, and EqualsSet covers the null case, whose value is indistinguishable
// from absence.
func (j *JSONAssert) HasEquals() bool {
	return j.Equals != nil || j.EqualsSet
}

// UnmarshalYAML decodes the mapping with the plain struct rules and then records
// whether `equals` was present. It decodes strictly so an unknown key inside a
// check is still rejected: a custom unmarshaler bypasses the loader's
// document-wide yaml.Strict(), the same trap ExitCode and PTYSend document.
// Presence is read from the node's entries, which already hold what a merge
// key brought in.
func (j *JSONAssert) UnmarshalYAML(node *yaml.Node) error {
	type plain JSONAssert // no UnmarshalYAML, so the default decode applies
	var p plain
	if err := yaml.Decode(node, &p, true); err != nil {
		return err
	}
	*j = JSONAssert(p)
	if node.Kind == yaml.MappingNode {
		for _, pair := range node.Pairs {
			if pair.Key.Value == "equals" {
				j.EqualsSet = true
			}
			for i, k := range boundKeys {
				if pair.Key.Value == k && pair.Value != nil && pair.Value.Kind == yaml.ScalarNode {
					j.boundText[i] = strings.TrimSpace(pair.Value.Value)
				}
			}
		}
	}
	return nil
}

// MarshalYAML writes the keys in the order the struct declares them, emitting
// `equals` whenever HasEquals reports it set. The default struct marshal drops
// an `equals: null` (omitempty cannot see the difference), which would turn a
// null assertion into a matcher-less check the loader then rejects — the same
// asymmetry ExitCode.MarshalYAML exists to avoid.
func (j JSONAssert) MarshalYAML() (any, error) {
	out := yaml.MapSlice{{Key: "path", Value: j.Path}}
	if j.HasEquals() {
		out = append(out, yaml.MapItem{Key: "equals", Value: j.Equals})
	}
	if j.Matches != nil {
		out = append(out, yaml.MapItem{Key: "matches", Value: *j.Matches})
	}
	if j.Length != nil {
		out = append(out, yaml.MapItem{Key: "length", Value: *j.Length})
	}
	for i, v := range []*float64{j.Gt, j.Gte, j.Lt, j.Lte} {
		if v != nil {
			out = append(out, yaml.MapItem{Key: boundKeys[i], Value: j.boundValue(i, *v)})
		}
	}
	if j.Exists != nil {
		out = append(out, yaml.MapItem{Key: "exists", Value: *j.Exists})
	}
	return out, nil
}

// JSONChecks is the argument to a `json:` (and `yaml:`) matcher (#156). It
// accepts EITHER a single mapping (one JSONPath check) OR a sequence of mappings
// (several independent checks that must ALL hold) — the same "every set
// constraint must hold" model ImageAssert/DirAssert use for multi-attribute
// targets. The single-mapping form decodes to a one-element list and keeps
// byte-identical behavior with the pre-list format, so existing specs are
// unaffected.
type JSONChecks []JSONAssert

// UnmarshalYAML accepts a single mapping or a sequence of mappings, rejecting an
// empty sequence. It decodes from the AST node (not re-tokenized bytes) so
// every error — a strict unknown-key rejection inside a check, or the
// empty-list message — carries the ORIGINAL document's [line:col] instead of a
// position relative to a detached snippet.
func (c *JSONChecks) UnmarshalYAML(node *yaml.Node) error {
	if node.Kind == yaml.SequenceNode {
		var many []JSONAssert
		if err := yaml.Decode(node, &many, true); err != nil {
			return err
		}
		if len(many) == 0 {
			return errors.New("a json/yaml matcher list must have at least one check")
		}
		*c = JSONChecks(many)
		return nil
	}
	var one JSONAssert
	if err := yaml.Decode(node, &one, true); err != nil {
		return err
	}
	*c = JSONChecks{one}
	return nil
}

// MarshalYAML emits the single-mapping form for a one-element list and the
// sequence form otherwise, so a loaded json/yaml matcher round-trips to the
// shape it was written in (a lone check stays a mapping, not a one-item list).
func (c JSONChecks) MarshalYAML() (any, error) {
	if len(c) == 1 {
		return c[0], nil
	}
	return []JSONAssert(c), nil
}

// HeaderMatch checks an HTTP header (response headers on the `header` target,
// recorded request headers on the `mock` target). Exactly one matcher.
type HeaderMatch struct {
	Name     string  `yaml:"name"`
	Contains *string `yaml:"contains,omitempty"`
	Equals   *string `yaml:"equals,omitempty"`
	// Matches applies a regexp — the natural shape for auth headers
	// ("^Bearer ") (#24).
	Matches *string `yaml:"matches,omitempty"`
}

// Store captures a value into the variable store (post-MVP).
type Store struct {
	Name string     `yaml:"name"`
	From *StoreFrom `yaml:"from"`
}

// StoreFrom selects where a stored value comes from. Exactly one source is set.
// Stdout/Body/Rows/Message/Value extract via a json path, a matches regexp, or
// trim; File reads a generated file via a json path or text; Header captures
// an HTTP response header value by name.
type StoreFrom struct {
	Stdout  *StoreStream `yaml:"stdout,omitempty"`
	Body    *StoreStream `yaml:"body,omitempty"`
	File    *StoreFile   `yaml:"file,omitempty"`
	Header  string       `yaml:"header,omitempty"`
	Rows    *StoreStream `yaml:"rows,omitempty"`
	Message *StoreStream `yaml:"message,omitempty"`
	Value   *StoreStream `yaml:"value,omitempty"`
}

// StoreStream selects the value a store captures from a stream: exactly one of
// a json path, a matches regexp (its first match), or trim (the whole stream).
//
// It is its own type rather than the StreamAssert a stream assertion uses, so
// the selector keys and the assertion matchers cannot be confused for each
// other: trim means nothing to an assertion, and contains means nothing to a
// store. A store source has always been written with the stream keys, though,
// so it still reads every one of them; an assertion matcher written there
// selects nothing, and Ignored records which ones were.
type StoreStream struct {
	JSON    JSONChecks
	Matches *string
	Trim    *bool
	// Ignored names the assertion matchers written next to the selector, in
	// key order. They have no effect.
	Ignored []string
}

// UnmarshalYAML reads the stream keys a store source has always accepted —
// exactly StreamAssert's — and keeps the selectors. It decodes strictly, so an
// unknown key is rejected with its position as before.
func (s *StoreStream) UnmarshalYAML(node *yaml.Node) error {
	var a StreamAssert
	if err := yaml.Decode(node, &a, true); err != nil {
		return err
	}
	*s = StoreStream{JSON: a.JSON, Matches: a.Matches, Trim: a.Trim}
	for _, m := range a.SetMatchers() {
		if m != "json" && m != "matches" {
			s.Ignored = append(s.Ignored, m)
		}
	}
	if a.Line != nil {
		s.Ignored = append(s.Ignored, "line")
	}
	if a.HasCount() {
		s.Ignored = append(s.Ignored, "count")
	}
	return nil
}

// MarshalYAML writes the selector, in the keys UnmarshalYAML reads.
func (s StoreStream) MarshalYAML() (any, error) {
	return StreamAssert{JSON: s.JSON, Matches: s.Matches, Trim: s.Trim}, nil
}

// StoreFile selects the value a store captures from a generated file: a json
// path, or text (the whole file). Like StoreStream it is separate from the
// FileAssert an assertion uses, and it reads exactly the keys store.from.file
// has always accepted; the assertion matchers among them select nothing.
type StoreFile struct {
	Path string
	JSON JSONChecks
	Text *bool
	// Ignored names the assertion matchers written next to the selector, in
	// key order. They have no effect.
	Ignored []string
}

// StoreFileKeys is the key set store.from.file has always accepted: the file
// assertion's keys from before files took the stream matchers. A store reads
// no matcher, so the ones files gained since are not store keys. StoreFile
// decodes through it; it is exported for the schema drift test, which holds
// $defs/storeFile to it.
type StoreFileKeys struct {
	JSONLines   *JSONLinesAssert `yaml:"json_lines,omitempty"`
	Path        string           `yaml:"path"`
	Exists      *bool            `yaml:"exists,omitempty"`
	Contains    StringList       `yaml:"contains,omitempty"`
	NotContains StringList       `yaml:"not_contains,omitempty"`
	Executable  *bool            `yaml:"executable,omitempty"`
	Equals      *string          `yaml:"equals,omitempty"`
	EqualsFile  *string          `yaml:"equals_file,omitempty"`
	JSON        JSONChecks       `yaml:"json,omitempty"`
	Snapshot    string           `yaml:"snapshot,omitempty"`
	Count       *int             `yaml:"count,omitempty"`
	MinCount    *int             `yaml:"min_count,omitempty"`
	MaxCount    *int             `yaml:"max_count,omitempty"`
	Size        *int64           `yaml:"size,omitempty"`
	MinSize     *int64           `yaml:"min_size,omitempty"`
	MaxSize     *int64           `yaml:"max_size,omitempty"`
	Text        *bool            `yaml:"text,omitempty"`
}

// UnmarshalYAML reads the keys store.from.file has always accepted and keeps
// the selectors, strictly, like StoreStream.
func (f *StoreFile) UnmarshalYAML(node *yaml.Node) error {
	var k StoreFileKeys
	if err := yaml.Decode(node, &k, true); err != nil {
		return err
	}
	*f = StoreFile{Path: k.Path, JSON: k.JSON, Text: k.Text}
	for _, ign := range []struct {
		name string
		set  bool
	}{
		{"json_lines", k.JSONLines != nil}, {"exists", k.Exists != nil},
		{"contains", k.Contains != nil}, {"not_contains", k.NotContains != nil},
		{"executable", k.Executable != nil}, {"equals", k.Equals != nil},
		{"equals_file", k.EqualsFile != nil}, {"snapshot", k.Snapshot != ""},
		{"count", k.Count != nil || k.MinCount != nil || k.MaxCount != nil},
		{"size", k.Size != nil || k.MinSize != nil || k.MaxSize != nil},
	} {
		if ign.set {
			f.Ignored = append(f.Ignored, ign.name)
		}
	}
	return nil
}

// MarshalYAML writes the selector, in the keys UnmarshalYAML reads.
func (f StoreFile) MarshalYAML() (any, error) {
	return StoreFileKeys{Path: f.Path, JSON: f.JSON, Text: f.Text}, nil
}

// JSONBound is one numeric comparison a json check makes.
type JSONBound struct {
	// Op is the key that set it: gt, gte, lt, or lte.
	Op string
	// Symbol is the operator as it is displayed: >, >=, <, or <=.
	Symbol string
	Value  float64
	// Text is the bound as the spec wrote it, when those digits name the same
	// float as Value (so a YAML spelling the float decoder read differently,
	// such as a hex or octal integer, is not trusted). Empty otherwise.
	Text string
}

// Rat returns the bound as an exact rational: the authored digits when there
// are some, otherwise the shortest decimal that reads back as Value. It
// reports false for NaN and the infinities, which no value can be compared
// with. Comparing in rationals is what keeps `gte: 9007199254740993` from
// becoming 9007199254740992 and `gt: 0.1` from meaning the binary float just
// above 0.1.
func (b JSONBound) Rat() (*big.Rat, bool) {
	if math.IsNaN(b.Value) || math.IsInf(b.Value, 0) {
		return nil, false
	}
	if b.Text != "" {
		if r, ok := ExactDecimal(b.Text); ok {
			return r, true
		}
	}
	return ExactDecimal(strconv.FormatFloat(b.Value, 'g', -1, 64))
}

// String renders the bound's value for a message: the authored digits when
// known, so a failure names the bound the spec wrote rather than its float.
func (b JSONBound) String() string {
	if b.Text != "" {
		return b.Text
	}
	return fmt.Sprintf("%v", b.Value)
}

// Bounds returns the numeric bounds the check sets, the upper bound first and
// then the lower, in the order a duration assertion lists its bounds.
func (j *JSONAssert) Bounds() []JSONBound {
	var out []JSONBound
	for _, b := range []struct {
		op, sym string
		v       *float64
		text    string
	}{{"lt", "<", j.Lt, j.boundText[2]}, {"lte", "<=", j.Lte, j.boundText[3]}, {"gt", ">", j.Gt, j.boundText[0]}, {"gte", ">=", j.Gte, j.boundText[1]}} {
		if b.v == nil {
			continue
		}
		jb := JSONBound{Op: b.op, Symbol: b.sym, Value: *b.v}
		// Trust the text only when it reads back as the same float: then it is
		// the same number, written with the digits the float lost.
		if f, err := strconv.ParseFloat(b.text, 64); err == nil && f == *b.v {
			if _, ok := ExactDecimal(b.text); ok {
				jb.Text = b.text
			}
		}
		out = append(out, jb)
	}
	return out
}

// maxDecimalExponent caps the exponent ExactDecimal accepts. A rational with
// a huge exponent costs memory in proportion to it, and no float64 bound comes
// near: every finite one is below 1e309 and above 1e-324 in magnitude.
const maxDecimalExponent = 400

// ExactDecimal parses a plain decimal number — an optional sign, digits with
// an optional fraction, and an optional exponent — into an exact rational. It
// refuses every other spelling (hex, underscores, NaN, Inf, a/b fractions,
// leading or trailing junk) and an exponent beyond maxDecimalExponent, so the
// caller falls back to a float for anything that is not plainly a decimal.
func ExactDecimal(s string) (*big.Rat, bool) {
	i := 0
	if i < len(s) && (s[i] == '+' || s[i] == '-') {
		i++
	}
	digits := 0
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		i++
		digits++
	}
	if i < len(s) && s[i] == '.' {
		i++
		for i < len(s) && s[i] >= '0' && s[i] <= '9' {
			i++
			digits++
		}
	}
	if digits == 0 {
		return nil, false
	}
	if i < len(s) && (s[i] == 'e' || s[i] == 'E') {
		i++
		if i < len(s) && (s[i] == '+' || s[i] == '-') {
			i++
		}
		start := i
		for i < len(s) && s[i] >= '0' && s[i] <= '9' {
			i++
		}
		if i == start {
			return nil, false
		}
		exp, err := strconv.Atoi(s[start:i])
		if err != nil || exp > maxDecimalExponent {
			return nil, false
		}
	}
	if i != len(s) {
		return nil, false
	}
	r, ok := new(big.Rat).SetString(s)
	return r, ok
}
