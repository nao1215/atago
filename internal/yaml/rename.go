package yaml

import (
	"fmt"
	"reflect"
	"slices"
	"sync"
)

// A renamed key is a deprecated spelling of a struct field's key. The decoder
// reads it into the same field as the current key, so a document written
// before the rename keeps decoding to the same value, and records on the key
// node that it was used, so the caller can warn about it.

var (
	renameMu sync.RWMutex
	// renames maps a struct type to its deprecated keys, old -> current.
	renames = map[reflect.Type]map[string]string{}
)

// RenameKey declares old as a deprecated spelling of the key current in the
// struct type t (or the struct a pointer type points to). Decoding a document
// that writes old reads it into the field current names and marks the key node
// with [Node.RenamedTo]; a mapping that writes both is an error, since the two
// would set the same field.
//
// The rename applies wherever t is decoded, including where it is inlined into
// another struct. It is meant to be declared once, before anything is decoded;
// the returned function withdraws it again, for a test that declares one of its
// own.
func RenameKey(t reflect.Type, old, current string) (undo func()) {
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if t.Kind() != reflect.Struct {
		panic(fmt.Sprintf("yaml: RenameKey needs a struct type, not %s", t))
	}
	if _, ok := ownFields(t)[current]; !ok {
		panic(fmt.Sprintf("yaml: %s has no key %q to rename %q to", t, current, old))
	}
	if _, ok := ownFields(t)[old]; ok {
		panic(fmt.Sprintf("yaml: %s still has a field for %q, so it cannot be a deprecated spelling", t, old))
	}
	renameMu.Lock()
	m := renames[t]
	if m == nil {
		m = map[string]string{}
		renames[t] = m
	}
	if prev, dup := m[old]; dup {
		renameMu.Unlock()
		panic(fmt.Sprintf("yaml: %s already renames %q to %q", t, old, prev))
	}
	m[old] = current
	renameMu.Unlock()
	fieldCache.Clear()
	return func() {
		renameMu.Lock()
		delete(renames[t], old)
		if len(renames[t]) == 0 {
			delete(renames, t)
		}
		renameMu.Unlock()
		fieldCache.Clear()
	}
}

// ownFields is the key set of t without any rename, for RenameKey's checks.
func ownFields(t reflect.Type) map[string]field {
	m := map[string]field{}
	collectFields(t, nil, m, false)
	return m
}

// renamesOf returns a copy of the deprecated keys of t, old -> current.
func renamesOf(t reflect.Type) map[string]string {
	renameMu.RLock()
	defer renameMu.RUnlock()
	if len(renames[t]) == 0 {
		return nil
	}
	out := make(map[string]string, len(renames[t]))
	for k, v := range renames[t] {
		out[k] = v
	}
	return out
}

// RenamedKeys returns every mapping key under root that Decode read as a
// deprecated spelling, in document order and each once, however many times an
// alias or a merge key reaches it.
func RenamedKeys(root *Node) []*Node {
	var out []*Node
	seen := map[*Node]bool{}
	var walk func(n *Node)
	walk = func(n *Node) {
		if n == nil || seen[n] {
			return
		}
		seen[n] = true
		for _, item := range n.Items {
			walk(item)
		}
		for _, pair := range n.Pairs {
			if pair.Key != nil && pair.Key.RenamedTo != "" && !seen[pair.Key] {
				seen[pair.Key] = true
				out = append(out, pair.Key)
			}
			walk(pair.Value)
		}
	}
	walk(root)
	slices.SortStableFunc(out, func(a, b *Node) int {
		if a.Line != b.Line {
			return a.Line - b.Line
		}
		return a.Col - b.Col
	})
	return out
}
