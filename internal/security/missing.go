package security

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// The two directories a relative path in a spec resolves against.
const (
	WorkdirBase = "the scenario workdir"
	SpecDirBase = "the spec's directory"
)

// MissingFileError is a relative path that named no file. It says which
// directory the key resolves against and the absolute path atago tried, and,
// when the other directory holds a file of that name, where it is and how to
// use it from here: a key reads beside the spec or in the workdir, never both,
// and picking the wrong one is the common way to get here.
type MissingFileError struct {
	// Field is the key ("http.body_file"); Path is the value as written.
	Field, Path string
	// Base is WorkdirBase or SpecDirBase; Tried is the absolute path read.
	Base, Tried string
	// Found is the file of that name in the other directory, when there is
	// one, and Fix says how to use it.
	Found, Fix string
}

func (e *MissingFileError) Error() string {
	msg := fmt.Sprintf("%s %q: no such file; %s resolves a relative path against %s, so atago tried %s", e.Field, e.Path, e.Field, e.Base, filepath.ToSlash(e.Tried))
	if e.Found != "" {
		msg += fmt.Sprintf(". A file of that name is at %s. %s", filepath.ToSlash(e.Found), e.Fix)
	}
	return msg
}

// Missing returns a *MissingFileError for a read of tried that failed because
// the file does not exist, and err unchanged otherwise.
func Missing(field, p, base, tried string, err error) error {
	if !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return &MissingFileError{Field: field, Path: p, Base: base, Tried: tried}
}

// LookInOtherBase returns err with the *MissingFileError inside it naming the
// file of that name in the other directory, when there is one, and err as it
// is otherwise. workdir and specDir may be empty when one is unknown.
func LookInOtherBase(err error, workdir, specDir string) error {
	var m *MissingFileError
	if !errors.As(err, &m) || filepath.IsAbs(m.Path) || m.Found != "" {
		return err
	}
	other, fix := specDir, fmt.Sprintf("To use a file that sits beside the spec, copy it into the workdir first: fixture: {path: %s, from: %s}.", m.Path, m.Path)
	if m.Base == SpecDirBase {
		other, fix = workdir, fmt.Sprintf("%s reads beside the spec, not the workdir; commit the file next to the spec.", m.Field)
		if m.Field == "fixture.from" {
			fix = "fixture.from copies a file from beside the spec; a file a step already wrote in the workdir needs no fixture."
		}
	}
	if other == "" {
		return err
	}
	cand := filepath.Join(other, m.Path)
	info, statErr := os.Stat(cand)
	if statErr != nil || info.IsDir() {
		return err
	}
	// A wrapping error has already rendered its text, so the new sentence is
	// put into that text and the chain is kept for errors.Is and errors.As.
	text, before := err.Error(), m.Error()
	m.Found, m.Fix = cand, fix
	return &rewordedError{msg: strings.Replace(text, before, m.Error(), 1), err: err}
}

// rewordedError is err with its text replaced.
type rewordedError struct {
	msg string
	err error
}

func (e *rewordedError) Error() string { return e.msg }
func (e *rewordedError) Unwrap() error { return e.err }
