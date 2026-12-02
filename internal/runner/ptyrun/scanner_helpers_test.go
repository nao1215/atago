package ptyrun

// The whole-chunk helpers below drive the byte-at-a-time scanners in tests.
// Production code feeds these scanners one byte at a time through step, so
// the helpers live with the tests that use them.

// consume scans a whole chunk.
func (g *kittyGraphics) consume(chunk []byte) {
	for _, b := range chunk {
		g.step(b)
	}
}

// consume scans a whole chunk and returns every probe in it, in order.
func (s *probeScanner) consume(chunk []byte) []queryKind {
	var matched []queryKind
	for _, b := range chunk {
		if q, ok := s.step(b); ok {
			matched = append(matched, q)
		}
	}
	return matched
}
