package assert

import (
	"encoding/json"
	"fmt"
	"math/big"
	"sort"
	"strings"
	"time"

	"github.com/nao1215/atago/internal/security"
	"github.com/nao1215/atago/internal/spec"
	"github.com/ohler55/ojg/jp"
)

func checkJSONLines(name string, data []byte, j *spec.JSONLinesAssert, env Env) *CheckResult {
	desc := "assert " + name + " json_lines"
	if j.From != nil {
		data = []byte(joinJSONLines(j.From))
	}
	fail := func(format string, args ...any) *CheckResult {
		return &CheckResult{Desc: desc, Hint: fmt.Sprintf(format, args...), Actual: excerpt(string(data)), ArtifactActual: data}
	}
	var path jp.Expr
	if j.Path != "" {
		var err error
		path, err = jp.ParseString(j.Path)
		if err != nil {
			return fail("invalid JSON path: %v", err)
		}
	}
	seen := map[string]int{}
	var previous any
	for i, line := range splitLines(string(data)) {
		var value any
		dec := json.NewDecoder(strings.NewReader(line))
		dec.UseNumber()
		if !json.Valid([]byte(line)) {
			return fail("line %d is not valid JSON: %q", i+1, line)
		}
		if err := dec.Decode(&value); err != nil {
			return fail("line %d: %v", i+1, err)
		}
		if j.Path == "" {
			continue
		}
		nodes := path.Get(value)
		if len(nodes) != 1 {
			return fail("line %d: path %q selected %d values; expected exactly one", i+1, j.Path, len(nodes))
		}
		orderValue := nodes[0]
		if j.Ordered != nil && j.Ordered.Path != "" {
			var err error
			orderValue, err = selectJSONLine(value, j.Ordered.Path)
			if err != nil {
				return fail("line %d ordering: %v", i+1, err)
			}
		}
		value = nodes[0]
		key := jsonLineKey(value)
		if first, ok := seen[key]; ok && j.Unique {
			return fail("duplicate value %s at lines %d and %d", key, first, i+1)
		}
		if _, ok := seen[key]; !ok {
			seen[key] = i + 1
		}
		if err := checkLineOrder(j.Ordered, previous, orderValue, i+1); err != nil {
			return fail("%v", err)
		}
		previous = orderValue
	}
	if j.Set != nil {
		if err := checkLineSet(j.Set, j.Path, seen, env); err != nil {
			return fail("%v", err)
		}
	}
	return pass(desc)
}

// jsonLineKey preserves JSON types and normalizes numeric spellings without float rounding.
func jsonLineKey(v any) string {
	switch x := v.(type) {
	case json.Number:
		if n, ok := new(big.Rat).SetString(string(x)); ok {
			return n.RatString()
		}
	case []any:
		parts := make([]string, len(x))
		for i, e := range x {
			parts[i] = jsonLineKey(e)
		}
		return "[" + strings.Join(parts, ",") + "]"
	case map[string]any:
		keys := make([]string, 0, len(x))
		for k := range x {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		parts := make([]string, 0, len(keys))
		for _, k := range keys {
			parts = append(parts, jsonLineKey(k)+":"+jsonLineKey(x[k]))
		}
		return "{" + strings.Join(parts, ",") + "}"
	}
	b, err := json.Marshal(v)
	if err != nil {
		return fmt.Sprintf("unencodable value: %v", err)
	}
	return string(b)
}

func compareJSONLine(a, b any, kind string) (int, error) {
	if kind == "number" {
		x, ok := a.(json.Number)
		y, ok2 := b.(json.Number)
		if !ok || !ok2 {
			return 0, fmt.Errorf("ordered number requires JSON numbers")
		}
		xx, ok := new(big.Rat).SetString(string(x))
		yy, ok2 := new(big.Rat).SetString(string(y))
		if !ok || !ok2 {
			return 0, fmt.Errorf("invalid number")
		}
		return xx.Cmp(yy), nil
	}
	x, ok := a.(string)
	y, ok2 := b.(string)
	if !ok || !ok2 {
		return 0, fmt.Errorf("ordered %s requires JSON strings", kind)
	}
	if kind == "time" {
		xx, err := time.Parse(time.RFC3339Nano, x)
		if err != nil {
			return 0, err
		}
		yy, err := time.Parse(time.RFC3339Nano, y)
		if err != nil {
			return 0, err
		}
		return xx.Compare(yy), nil
	}
	return strings.Compare(x, y), nil
}

func jsonLineReference(s *spec.JSONLinesSet, path string, env Env) ([]any, error) {
	if s.JSONLines != nil {
		if s.Path != "" {
			path = s.Path
		}
		var values []any
		for i, line := range splitLines(joinJSONLines(s.JSONLines)) {
			var v any
			dec := json.NewDecoder(strings.NewReader(line))
			dec.UseNumber()
			if !json.Valid([]byte(line)) {
				return nil, fmt.Errorf("line %d is not valid JSON", i+1)
			}
			if err := dec.Decode(&v); err != nil {
				return nil, err
			}
			value, err := selectJSONLine(v, path)
			if err != nil {
				return nil, fmt.Errorf("line %d: %w", i+1, err)
			}
			values = append(values, value)
		}
		return values, nil
	}
	var data []byte
	switch {
	case s.Values != nil:
		var err error
		data, err = json.Marshal(*s.Values)
		if err != nil {
			return nil, err
		}
	case s.File != "":
		path, err := security.ResolveWorkdirPath("json_lines.set.file", env.Workdir, s.File)
		if err != nil {
			return nil, err
		}
		b, cr := readFile("json_lines.set.file", env.Workdir, path)
		if cr != nil {
			return nil, fmt.Errorf("%s", cr.Hint)
		}
		data = b
	default:
		data = []byte(s.From)
	}
	if !json.Valid(data) || !strings.HasPrefix(strings.TrimSpace(string(data)), "[") {
		return nil, fmt.Errorf("expected a JSON array")
	}
	var values []any
	dec := json.NewDecoder(strings.NewReader(string(data)))
	dec.UseNumber()
	if err := dec.Decode(&values); err != nil {
		return nil, err
	}
	return values, nil
}

func checkLineOrder(order *spec.JSONLinesOrder, previous, value any, line int) error {
	if order == nil {
		return nil
	}
	if _, err := compareJSONLine(value, value, order.Type); err != nil {
		return fmt.Errorf("line %d: %w", line, err)
	}
	if line == 1 {
		return nil
	}
	cmp, err := compareJSONLine(previous, value, order.Type)
	if err != nil {
		return fmt.Errorf("lines %d and %d: %w", line-1, line, err)
	}
	if (order.Direction == "ascending" && cmp > 0) || (order.Direction == "descending" && cmp < 0) {
		return fmt.Errorf("out-of-order pair at lines %d and %d: %s then %s (%s %s)", line-1, line, jsonLineKey(previous), jsonLineKey(value), order.Direction, order.Type)
	}
	return nil
}

func checkLineSet(s *spec.JSONLinesSet, path string, seen map[string]int, env Env) error {
	values, err := jsonLineReference(s, path, env)
	if err != nil {
		return fmt.Errorf("reference set: %w", err)
	}
	want := map[string]bool{}
	for _, v := range values {
		want[jsonLineKey(v)] = true
	}
	var missing, extra []string
	for key := range want {
		if _, ok := seen[key]; !ok {
			missing = append(missing, key)
		}
	}
	for key, line := range seen {
		if !want[key] {
			extra = append(extra, fmt.Sprintf("%s (line %d)", key, line))
		}
	}
	sort.Strings(missing)
	sort.Strings(extra)
	if (s.Relation != "subset_of" && len(missing) > 0) || (s.Relation != "contains" && len(extra) > 0) {
		return fmt.Errorf("set %s: missing members [%s]; extra members [%s]", s.Relation, strings.Join(missing, ", "), strings.Join(extra, ", "))
	}
	return nil
}

// joinJSONLines preserves physical blank lines but treats a final newline as
// a terminator, so captures with and without it have the same page boundary.
func joinJSONLines(streams []string) string {
	var lines []string
	for _, stream := range streams {
		lines = append(lines, splitLines(stream)...)
	}
	if len(lines) == 0 {
		return ""
	}
	return strings.Join(lines, "\n") + "\n"
}

func selectJSONLine(value any, path string) (any, error) {
	expr, err := jp.ParseString(path)
	if err != nil {
		return nil, fmt.Errorf("invalid JSON path: %w", err)
	}
	nodes := expr.Get(value)
	if len(nodes) != 1 {
		return nil, fmt.Errorf("path %q selected %d values; expected exactly one", path, len(nodes))
	}
	return nodes[0], nil
}
