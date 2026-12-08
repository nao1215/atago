package assert

import (
	"bytes"
	"compress/zlib"
	"fmt"
	"io"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/nao1215/atago/internal/plural"
	"github.com/nao1215/atago/internal/security"
	"github.com/nao1215/atago/internal/spec"
)

// checkPDF evaluates a PDF assertion (#73). It is deliberately black-box and
// content-oriented: it inspects the page count, the Info-dictionary metadata,
// and the text extracted from content streams — without a layout engine. Every
// set field is an independent constraint; the first failing one is reported. The
// PDF path is confined to the scenario workdir.
func checkPDF(p *spec.PDFAssert, env Env) *CheckResult {
	data, path, rerr := security.ReadWorkdirFile("assert.pdf.path", env.Workdir, p.Path)
	if path == "" {
		return &CheckResult{Desc: fmt.Sprintf("assert pdf %q", p.Path), Hint: rerr.Error()}
	}
	if rerr != nil {
		return &CheckResult{
			Desc:     fmt.Sprintf("assert pdf %q", p.Path),
			Expected: fmt.Sprintf("readable PDF %q", p.Path),
			Actual:   rerr.Error(),
			Hint:     fmt.Sprintf("could not read %q: %v", p.Path, rerr),
		}
	}
	if !bytes.HasPrefix(data, []byte("%PDF-")) {
		return &CheckResult{
			Desc:     fmt.Sprintf("assert pdf %q", p.Path),
			Expected: "a PDF file (%PDF- header)",
			Actual:   "missing %PDF- header",
			Hint:     fmt.Sprintf("%q does not look like a PDF", p.Path),
		}
	}

	doc := parsePDF(data)

	if cr := checkPDFPages(p, doc); cr != nil {
		return cr
	}
	if cr := checkPDFMetadata(p, doc); cr != nil {
		return cr
	}
	if p.Text != nil {
		if len(doc.undecoded) > 0 {
			return &CheckResult{
				Desc:     fmt.Sprintf("assert pdf %q text", p.Path),
				Expected: "text atago can extract from every content stream",
				Actual:   "a content stream encoded with " + strings.Join(doc.undecoded, ", "),
				Hint:     fmt.Sprintf("PDF %q has a content stream encoded with %s, which atago does not decode, so its text is unknown; atago reads uncompressed and FlateDecode content", p.Path, strings.Join(doc.undecoded, ", ")),
			}
		}
		// Reuse the standard stream matchers against the extracted text so pdf text
		// checks share contains/matches/equals/snapshot semantics with every other
		// stream target.
		return checkStream("pdf text", p.Text, []byte(doc.text), true, env)
	}
	return pass(fmt.Sprintf("assert pdf %q", p.Path))
}

func checkPDFPages(p *spec.PDFAssert, doc pdfDoc) *CheckResult {
	if p.Pages == nil && p.MinPages == nil && p.MaxPages == nil {
		return nil
	}
	n := doc.pages
	if n == 0 {
		return &CheckResult{
			Desc:     fmt.Sprintf("assert pdf %q page count", p.Path),
			Expected: "a PDF whose page objects atago can read",
			Actual:   "no page object found",
			Hint:     fmt.Sprintf("found no page object in %q, so its page count is unknown; atago reads page objects in the file and in FlateDecode object streams", p.Path),
		}
	}
	fail := func(want string) *CheckResult {
		return &CheckResult{
			Desc:     fmt.Sprintf("assert pdf %q page count", p.Path),
			Expected: want,
			Actual:   plural.Count(n, "page", "pages"),
			Hint:     fmt.Sprintf("PDF %q has %s, expected %s", p.Path, plural.Count(n, "page", "pages"), want),
		}
	}
	if p.Pages != nil && n != *p.Pages {
		return fail("exactly " + plural.Count(*p.Pages, "page", "pages"))
	}
	if p.MinPages != nil && n < *p.MinPages {
		return fail("at least " + plural.Count(*p.MinPages, "page", "pages"))
	}
	if p.MaxPages != nil && n > *p.MaxPages {
		return fail("at most " + plural.Count(*p.MaxPages, "page", "pages"))
	}
	return nil
}

func checkPDFMetadata(p *spec.PDFAssert, doc pdfDoc) *CheckResult {
	for _, field := range sortedMetadataKeys(p.Metadata) {
		want := p.Metadata[field]
		got, ok := doc.metadata[strings.ToLower(field)]
		if !ok || !strings.Contains(got, want) {
			return &CheckResult{
				Desc:     fmt.Sprintf("assert pdf %q metadata %s", p.Path, field),
				Expected: fmt.Sprintf("%s contains %q", field, want),
				Actual:   metadataActual(got, ok),
				Hint:     fmt.Sprintf("PDF %q metadata %s does not contain %q", p.Path, field, want),
			}
		}
	}
	return nil
}

func metadataActual(got string, ok bool) string {
	if !ok {
		return "field not present"
	}
	return excerpt(got)
}

func sortedMetadataKeys(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	// Deterministic order so a failing metadata check is stable.
	sort.Strings(keys)
	return keys
}

// pdfDoc is the extracted, black-box view of a PDF: its page count, Info
// metadata (lower-cased keys), and concatenated content-stream text.
type pdfDoc struct {
	// pages counts the page objects; 0 means none was found, which a PDF
	// cannot have, so the count is unknown rather than zero.
	pages    int
	metadata map[string]string
	text     string
	// undecoded names the filters of content streams atago could not decode,
	// whose text is therefore missing from text.
	undecoded []string
}

var (
	// A page object is `/Type /Page` not followed by another letter (so it does
	// not match `/Type /Pages`). Whitespace between token parts is flexible.
	rePageObj = regexp.MustCompile(`/Type\s*/Page(?:[^s]|$)`)
	// An indirect object header `N G obj`, which starts the object's
	// dictionary.
	reObjHeader = regexp.MustCompile(`(\d+)\s+(\d+)\s+obj\b`)
	// An indirect reference `N G R`.
	reRef = regexp.MustCompile(`(\d+)\s+(\d+)\s+R\b`)
	// A dictionary key whose value is a reference or an array of references.
	reKeyRef = regexp.MustCompile(`/([^\s/<>\[\]()%{}]+)\s*(\[[\d\sR]*\]|\d+\s+\d+\s+R\b)`)
	// Streams that hold no page content: document objects, cross-reference
	// data, XMP metadata, embedded files, images, and font programs.
	reNotContent = regexp.MustCompile(`/Type\s*/(?:ObjStm|XRef|Metadata|EmbeddedFile)\b|/Subtype\s*/(?:Image|Type1C|CIDFontType0C|OpenType)\b|/Length[123]\b`)
	// A form XObject is content: a page draws it with the Do operator.
	reForm = regexp.MustCompile(`/Subtype\s*/Form\b`)
	// The filters a stream declares: a single name or an array of names.
	reFilter = regexp.MustCompile(`/Filter\s*(\[[^\]]*\]|/[^\s/<>\[\]()%{}]+)`)
	reName   = regexp.MustCompile(`/[^\s/<>\[\]()%{}]+`)
	// A stream's payload starts just after the `stream` keyword and its EOL.
	reStreamStart = regexp.MustCompile(`stream\r?\n`)
	// The EOL before `endstream` is recommended by ISO 32000 but not required,
	// and real producers (Ghostscript) omit it. Requiring it made the scan run
	// past the true end of a stream and swallow the following objects, so a
	// document's later pages contributed no text at all.
	reEndStream = regexp.MustCompile(`\r?\n?endstream`)
	// A direct (non-indirect) stream length: authoritative when present.
	reDirectLength = regexp.MustCompile(`/Length\s+(\d+)\s*(?:/|>>)`)
	// /Type /ObjStm marks a stream that holds document objects (PDF 1.5+), which
	// is where a modern writer puts the Info dictionary.
	reObjStm = regexp.MustCompile(`/Type\s*/ObjStm`)
	// The object count and the offset of the first object of an object stream.
	reObjStmN     = regexp.MustCompile(`/N\s+(\d+)\b`)
	reObjStmFirst = regexp.MustCompile(`/First\s+(\d+)\b`)
	// A metadata value is either a "(…)" literal string or a "<…>" hex string.
	reMetaItem = regexp.MustCompile(`/(Title|Author|Subject|Keywords|Creator|Producer)\s*[(<]`)
)

// pdfRef is an indirect object's number and generation.
type pdfRef struct{ num, gen int }

// refAt reads the reference whose number and generation are the first two
// submatches of m in b.
func refAt(b []byte, m []int) pdfRef {
	num, _ := strconv.Atoi(string(b[m[2]:m[3]]))
	gen, _ := strconv.Atoi(string(b[m[4]:m[5]]))
	return pdfRef{num: num, gen: gen}
}

// objectStream is a decoded /Type /ObjStm stream.
type objectStream struct {
	pdfStream

	decoded []byte
	// blanked is decoded with strings and comments blanked, same length.
	blanked []byte
}

// parsePDF extracts a black-box view of a PDF. It is lenient by design: it reads
// uncompressed and FlateDecode streams with the standard library, which covers
// the common generated-PDF case without a third-party dependency. It reads the
// file's structure rather than its raw bytes: page objects are counted outside
// stream payloads and strings (and inside object streams, where a PDF 1.5
// writer puts them), and text is what the text-showing operators of content
// streams draw.
func parsePDF(data []byte) pdfDoc {
	doc := pdfDoc{metadata: map[string]string{}}

	// A declared object stream holds document objects — since PDF 1.5 the Info
	// dictionary and the page objects may live there — so it is structure,
	// not text.
	streams := pdfStreams(data)
	var objStms []objectStream
	for _, st := range streams {
		if !reObjStm.Match(st.dict) {
			continue
		}
		decoded := st.payload
		if inflated, err := inflate(st.payload); err == nil {
			decoded = inflated
		}
		objStms = append(objStms, objectStream{pdfStream: st, decoded: decoded, blanked: blankStringsAndComments(decoded)})
	}

	// Stream payloads are masked out of the structure. The Info dictionary is
	// never inside a stream that is not an object stream, while page content
	// routinely draws arbitrary text -- so scanning raw bytes let a page that
	// renders the literal "/Title(...)" supply the document's title. That is
	// not hypothetical: a deflate stream small enough to be emitted as a STORED
	// block carries its text verbatim, which is what Go 1.27's compress/flate
	// does where Go 1.26 emitted a compressed block. Strings and comments are
	// blanked too wherever a name or a reference is read, so a title or an
	// annotation that spells `/Type /Page` is not a page.
	structure := maskStreamPayloads(data, streams)
	blanked := blankStringsAndComments(structure)

	doc.text, doc.undecoded = extractText(streams, collectRefs(blanked, objStms))

	// Info metadata: read the value after each known field name. The document
	// structure comes first (a PDF 1.4-style writer leaves the Info dictionary
	// in the clear); anything still missing is looked for in the decompressed
	// object streams, which is where Ghostscript 10, LaTeX, and Word put it.
	readMetadata(doc.metadata, structure, false)
	for _, ostm := range objStms {
		readMetadata(doc.metadata, ostm.decoded, true)
	}

	doc.pages = countPages(blanked, objStms)
	return doc
}

// pdfRefs records how the document structure refers to objects, which is
// what tells a page's content stream from a font's CMap when the stream's
// own dictionary does not say.
type pdfRefs struct {
	// content holds the streams some page lists in /Contents; other holds
	// objects referenced under any other key.
	content, other map[pdfRef]bool
	// sequences are the /Contents arrays of more than one stream, in array
	// order. ISO 32000 §7.8.2 reads such an array as one stream.
	sequences [][]pdfRef
}

// collectRefs reads every `/Key N G R` and `/Key [N G R ...]` of the
// structure and of the object streams. Both must have their strings and
// comments blanked.
func collectRefs(structure []byte, objStms []objectStream) pdfRefs {
	r := pdfRefs{content: map[pdfRef]bool{}, other: map[pdfRef]bool{}}
	seen := map[string]bool{}
	add := func(b []byte) {
		for _, m := range reKeyRef.FindAllSubmatchIndex(b, -1) {
			val := b[m[4]:m[5]]
			var list []pdfRef
			for _, rm := range reRef.FindAllSubmatchIndex(val, -1) {
				list = append(list, refAt(val, rm))
			}
			mark := r.other
			if string(b[m[2]:m[3]]) == "Contents" {
				mark = r.content
				// An incremental update repeats a page's array; read it once.
				if key := fmt.Sprint(list); len(list) > 1 && !seen[key] {
					seen[key] = true
					r.sequences = append(r.sequences, list)
				}
			}
			for _, ref := range list {
				mark[ref] = true
			}
		}
	}
	add(structure)
	for _, ostm := range objStms {
		add(ostm.blanked)
	}
	return r
}

// isContent reports whether st may hold page content. A stream that no page
// lists in /Contents, that is not a form XObject, and that the document
// references only under other keys (a font's /ToUnicode or /FontFile, an
// annotation's data) is not; neither is a stream whose own dictionary says it
// holds document objects, images, fonts, or other data. A stream nothing
// references is read as content, so a PDF with an incomplete structure still
// has text.
func (r pdfRefs) isContent(st pdfStream) bool {
	if reObjStm.Match(st.dict) || reNotContent.Match(st.dict) {
		return false
	}
	if st.hasRef && r.other[st.ref] && !r.content[st.ref] && !reForm.Match(st.dict) {
		return false
	}
	return true
}

// textExtractor decodes content streams and remembers the filters it could
// not decode.
type textExtractor struct {
	streams []pdfStream
	// byRef maps an object to its last definition, the current one.
	byRef     map[pdfRef]int
	undecoded map[string]bool
}

// decode decodes stream i, or records its unsupported filters and reports
// false.
func (x *textExtractor) decode(i int) ([]byte, bool) {
	decoded, unsupported := decodeContent(x.streams[i])
	for _, f := range unsupported {
		x.undecoded[f] = true
	}
	return decoded, len(unsupported) == 0
}

// join decodes the streams of a /Contents array and concatenates them in
// array order. Streams split only at token boundaries, so a newline keeps
// the last token of one apart from the first of the next.
func (x *textExtractor) join(seq []pdfRef) []byte {
	var joined []byte
	for _, ref := range seq {
		j, ok := x.byRef[ref]
		if !ok {
			continue
		}
		if decoded, ok := x.decode(j); ok {
			joined = append(append(joined, decoded...), '\n')
		}
	}
	return joined
}

// extractText returns the text the content streams draw, and the filters of
// content streams atago could not decode. A page whose /Contents is an array
// is scanned as one sequence, so an operand at the end of one stream reaches
// the operator at the start of the next; nothing carries over between pages
// or other streams.
func extractText(streams []pdfStream, refs pdfRefs) (string, []string) {
	x := &textExtractor{streams: streams, byRef: map[pdfRef]int{}, undecoded: map[string]bool{}}
	for i, st := range streams {
		if st.hasRef {
			x.byRef[st.ref] = i
		}
	}
	seqOf := map[int][]int{}
	for si, seq := range refs.sequences {
		for _, ref := range seq {
			if i, ok := x.byRef[ref]; ok {
				seqOf[i] = append(seqOf[i], si)
			}
		}
	}

	var text strings.Builder
	show := func(b []byte) {
		showText(b, &text)
		text.WriteByte(' ')
	}
	shown := make([]bool, len(refs.sequences))
	for i, st := range streams {
		if !refs.isContent(st) {
			continue
		}
		if len(seqOf[i]) == 0 {
			if decoded, ok := x.decode(i); ok {
				show(decoded)
			}
			continue
		}
		// A sequence is shown where its first stream sits in the file.
		for _, si := range seqOf[i] {
			if !shown[si] {
				shown[si] = true
				show(x.join(refs.sequences[si]))
			}
		}
	}
	names := make([]string, 0, len(x.undecoded))
	for f := range x.undecoded {
		names = append(names, f)
	}
	sort.Strings(names)
	return strings.TrimSpace(text.String()), names
}

// decodeContent decodes a content stream through every filter it declares.
// atago decodes /FlateDecode only; when any declared filter is another one,
// the stream is not decoded and the unsupported filters are returned, since
// a partly decoded stream draws nothing and would let not_contains pass. A
// stream that declares no filter is read as it is, or inflated when it is
// zlib data.
func decodeContent(st pdfStream) ([]byte, []string) {
	var filters []string
	if m := reFilter.FindSubmatch(st.dict); m != nil {
		for _, name := range reName.FindAll(m[1], -1) {
			filters = append(filters, string(name))
		}
	}
	if len(filters) == 0 {
		if inflated, err := inflate(st.payload); err == nil {
			return inflated, nil
		}
		return st.payload, nil
	}
	var unsupported []string
	for _, f := range filters {
		if f != "/FlateDecode" {
			unsupported = append(unsupported, f)
		}
	}
	if len(unsupported) > 0 {
		return nil, unsupported
	}
	out := st.payload
	for range filters {
		inflated, err := inflate(out)
		if err != nil {
			return nil, []string{"/FlateDecode data that does not inflate"}
		}
		out = inflated
	}
	return out, nil
}

// countPages counts the page objects of the structure and of the object
// streams. Both must have their strings and comments blanked. An object
// number counts once, as its last definition in the file says: an
// incremental update appends a new definition of a page and leaves the old one
// in place, and the later one is what the current cross-reference selects. A
// page whose object number cannot be read counts on its own.
func countPages(structure []byte, objStms []objectStream) int {
	type def struct {
		ref pdfRef
		pos int
	}
	latest := map[pdfRef]int{}
	define := func(ref pdfRef, pos int) {
		if p, ok := latest[ref]; !ok || pos > p {
			latest[ref] = pos
		}
	}
	var pages []def
	anonymous := 0

	headers := reObjHeader.FindAllSubmatchIndex(structure, -1)
	for _, h := range headers {
		define(refAt(structure, h), h[0])
	}
	for _, p := range rePageObj.FindAllIndex(structure, -1) {
		// A page dictionary belongs to the last object header before it.
		k := sort.Search(len(headers), func(i int) bool { return headers[i][0] > p[0] }) - 1
		if k < 0 {
			anonymous++
			continue
		}
		pages = append(pages, def{ref: refAt(structure, headers[k]), pos: headers[k][0]})
	}
	for _, ostm := range objStms {
		objs, ok := ostm.objects()
		if !ok {
			anonymous += len(rePageObj.FindAll(ostm.blanked, -1))
			continue
		}
		for _, o := range objs {
			define(o.ref, ostm.from)
			if rePageObj.Match(o.body) {
				pages = append(pages, def{ref: o.ref, pos: ostm.from})
			}
		}
	}

	n := anonymous
	counted := map[pdfRef]bool{}
	for _, p := range pages {
		if latest[p.ref] == p.pos && !counted[p.ref] {
			counted[p.ref] = true
			n++
		}
	}
	return n
}

// pdfObject is one object of an object stream, with its strings and
// comments blanked.
type pdfObject struct {
	ref  pdfRef
	body []byte
}

// objects splits the object stream by its index: /N pairs of object number
// and offset before /First (ISO 32000 §7.5.7). It reports false when the
// index cannot be read.
func (o objectStream) objects() ([]pdfObject, bool) {
	n, first := dictInt(o.dict, reObjStmN), dictInt(o.dict, reObjStmFirst)
	if n <= 0 || first < 0 || first > len(o.decoded) {
		return nil, false
	}
	fields := bytes.Fields(o.decoded[:first])
	if len(fields) < 2*n {
		return nil, false
	}
	objs := make([]pdfObject, n)
	starts := make([]int, n+1)
	for k := range n {
		num, err1 := strconv.Atoi(string(fields[2*k]))
		off, err2 := strconv.Atoi(string(fields[2*k+1]))
		if err1 != nil || err2 != nil || off < 0 || first+off > len(o.decoded) || (k > 0 && first+off < starts[k-1]) {
			return nil, false
		}
		objs[k].ref = pdfRef{num: num}
		starts[k] = first + off
	}
	starts[n] = len(o.decoded)
	for k := range objs {
		objs[k].body = o.blanked[starts[k]:starts[k+1]]
	}
	return objs, true
}

// dictInt reads the integer re captures from dict, or -1.
func dictInt(dict []byte, re *regexp.Regexp) int {
	m := re.FindSubmatch(dict)
	if m == nil {
		return -1
	}
	n, err := strconv.Atoi(string(m[1]))
	if err != nil {
		return -1
	}
	return n
}

// blankStringsAndComments returns a copy of b with every literal string, hex
// string, and comment replaced by spaces, leaving names, numbers, and
// dictionaries in place.
func blankStringsAndComments(b []byte) []byte {
	out := make([]byte, len(b))
	copy(out, b)
	for i := 0; i < len(out); {
		var end int
		switch c := out[i]; {
		case c == '(':
			end = literalEnd(out, i)
		case c == '<' && i+1 < len(out) && out[i+1] == '<':
			i += 2
			continue
		case c == '<':
			end = hexEnd(out, i)
		case c == '%':
			end = lineEnd(out, i)
		default:
			i++
			continue
		}
		for j := i; j < end; j++ {
			out[j] = ' '
		}
		i = end
	}
	return out
}

// literalEnd returns the index just past the literal string that opens at
// open, honoring nested parentheses and backslash escapes, or len(b) when it
// is not closed.
func literalEnd(b []byte, open int) int {
	depth := 0
	for i := open; i < len(b); i++ {
		switch b[i] {
		case '\\':
			i++
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 {
				return i + 1
			}
		}
	}
	return len(b)
}

// hexEnd returns the index just past the hex string that opens at open, or
// len(b) when it is not closed.
func hexEnd(b []byte, open int) int {
	if i := bytes.IndexByte(b[open:], '>'); i >= 0 {
		return open + i + 1
	}
	return len(b)
}

// lineEnd returns the index of the end of line that ends the comment at i.
func lineEnd(b []byte, i int) int {
	if j := bytes.IndexAny(b[i:], "\r\n"); j >= 0 {
		return i + j
	}
	return len(b)
}

// showText appends to out the strings a content stream draws: the string
// operand of Tj, ', and ", and the strings of a TJ array (ISO 32000 §9.4.3).
// Strings that are operands of anything else (marked-content properties, an
// inline image's data) are not drawn text.
func showText(b []byte, out *strings.Builder) {
	t := textScanner{out: out}
	for i := 0; i < len(b); {
		i = t.step(b, i)
	}
}

// textScanner holds the operands seen since the last content-stream operator.
type textScanner struct {
	out     *strings.Builder
	last    []byte // the most recent string operand
	array   []byte // the strings of the most recent array operand
	inArray []byte // the strings of the array being read
	depth   int    // array nesting
}

// step consumes the token at i and returns where the next one starts.
func (t *textScanner) step(b []byte, i int) int {
	c := b[i]
	switch {
	case isPDFSpace(c):
		return i + 1
	case c == '%':
		return lineEnd(b, i)
	case c == '(':
		end := literalEnd(b, i)
		t.operand(b[i:end])
		return end
	case c == '<' && (i+1 >= len(b) || b[i+1] != '<'):
		end := hexEnd(b, i)
		t.operand(b[i:end])
		return end
	case c == '[':
		if t.depth == 0 {
			t.inArray = t.inArray[:0]
		}
		t.depth++
		return i + 1
	case c == ']':
		if t.depth > 0 {
			t.depth--
			if t.depth == 0 {
				t.array = append(t.array[:0], t.inArray...)
			}
		}
		return i + 1
	case isPDFDelimiter(c) && c != '/':
		return i + 1
	}
	end := i + 1
	for end < len(b) && !isPDFSpace(b[end]) && !isPDFDelimiter(b[end]) {
		end++
	}
	if c == '/' || isNumberStart(c) {
		return end // a name or a number is an operand
	}
	return t.operator(b, string(b[i:end]), end)
}

// operand records a string operand, inside an array or on its own.
func (t *textScanner) operand(lit []byte) {
	s := decodePDFString(lit)
	if t.depth > 0 {
		t.inArray = append(t.inArray, s...)
		return
	}
	t.last = []byte(s)
}

// operator applies op, which consumes the operands before it, and returns
// where scanning resumes.
func (t *textScanner) operator(b []byte, op string, end int) int {
	switch op {
	case "Tj", "'", "\"":
		t.out.Write(t.last)
	case "TJ":
		t.out.Write(t.array)
	case "ID":
		// Inline image data is binary up to the EI operator.
		end = inlineImageEnd(b, end)
	}
	t.last, t.array = nil, t.array[:0]
	return end
}

// inlineImageEnd returns the index just past the EI that ends the inline
// image data starting at i, or len(b) when there is none.
func inlineImageEnd(b []byte, i int) int {
	for j := i; j+2 <= len(b); j++ {
		if b[j] == 'E' && b[j+1] == 'I' && j > 0 && isPDFSpace(b[j-1]) && (j+2 == len(b) || isPDFSpace(b[j+2])) {
			return j + 2
		}
	}
	return len(b)
}

func isPDFDelimiter(c byte) bool {
	switch c {
	case '(', ')', '<', '>', '[', ']', '{', '}', '/', '%':
		return true
	default:
		return false
	}
}

func isNumberStart(c byte) bool {
	return (c >= '0' && c <= '9') || c == '+' || c == '-' || c == '.'
}

// maskStreamPayloads returns a copy of data with every stream payload blanked,
// leaving the document structure (objects, dictionaries, the trailer) in place.
// Spaces are used rather than deletion so nothing outside a stream shifts and no
// two structural tokens are accidentally joined across a removed payload.
func maskStreamPayloads(data []byte, streams []pdfStream) []byte {
	if len(streams) == 0 {
		return data
	}
	masked := make([]byte, len(data))
	copy(masked, data)
	for _, st := range streams {
		if st.from < 0 || st.to > len(masked) || st.from > st.to {
			continue
		}
		for i := st.from; i < st.to; i++ {
			masked[i] = ' '
		}
	}
	return masked
}

// dictWindow is how far back from a `stream` keyword the object's dictionary is
// looked for. A dictionary is a short header; a window keeps the scan cheap and
// cannot wander into the previous object's payload for any realistic PDF.
const dictWindow = 512

// pdfStream is one stream object: its payload and the dictionary that declared
// it (used to tell an object stream from page content).
type pdfStream struct {
	dict    []byte
	payload []byte
	// from and to bound the payload inside the file, so the raw metadata scan
	// can exclude stream bytes without re-locating them.
	from, to int
	// ref is the stream's object, known when hasRef is set.
	ref    pdfRef
	hasRef bool
}

// pdfStreams walks the file and returns every stream object. The payload's end
// comes from the dictionary's /Length when that is a direct integer, which is
// authoritative and survives a payload that happens to contain the bytes
// "endstream"; otherwise — a producer that writes an indirect length, as
// Ghostscript does for page content — it falls back to the next `endstream`
// keyword. Scanning resumes past each stream, so the keyword search can never
// start inside a payload it has already consumed.
func pdfStreams(data []byte) []pdfStream {
	var out []pdfStream
	for pos := 0; pos < len(data); {
		loc := reStreamStart.FindIndex(data[pos:])
		if loc == nil {
			break
		}
		keywordAt := pos + loc[0]
		payloadAt := pos + loc[1]
		dictFrom := keywordAt - dictWindow
		if dictFrom < 0 {
			dictFrom = 0
		}
		st := pdfStream{dict: data[dictFrom:keywordAt]}
		// The window may reach into the previous object; its dictionary must
		// not describe this stream.
		if at, ref, ok := streamHeader(st.dict); ok {
			st.dict, st.ref, st.hasRef = st.dict[at:], ref, true
		}

		end, resume := streamEnd(data, st.dict, payloadAt)
		if end < 0 {
			break
		}
		st.payload, st.from, st.to = data[payloadAt:end], payloadAt, end
		out = append(out, st)
		pos = resume
	}
	return out
}

// streamHeader finds, in the window that ends at a `stream` keyword, the
// `N G obj` header of the stream's object: the last one followed by a
// dictionary that runs to the end of the window. A later `N G obj` inside a
// comment or a literal string of that dictionary is text, and taking it cut
// the dictionary's /Length away. When no header passes (the dictionary is
// longer than the window), the last one is taken.
func streamHeader(window []byte) (int, pdfRef, bool) {
	hdr := reObjHeader.FindAllSubmatchIndex(window, -1)
	if len(hdr) == 0 {
		return 0, pdfRef{}, false
	}
	for k := len(hdr) - 1; k >= 0; k-- {
		if dictRunsToEnd(window, hdr[k][1]) {
			return hdr[k][0], refAt(window, hdr[k]), true
		}
	}
	last := hdr[len(hdr)-1]
	return last[0], refAt(window, last), true
}

// dictRunsToEnd reports whether b from i holds whitespace, then one
// dictionary whose closing `>>` is followed by nothing but whitespace.
// Strings, hex strings, and comments inside it are skipped, so a `>>` they
// spell does not close it.
func dictRunsToEnd(b []byte, i int) bool {
	for i < len(b) && isPDFSpace(b[i]) {
		i++
	}
	if i+1 >= len(b) || b[i] != '<' || b[i+1] != '<' {
		return false
	}
	depth := 0
	for i < len(b) {
		switch {
		case b[i] == '<' && i+1 < len(b) && b[i+1] == '<':
			depth++
			i += 2
		case b[i] == '>' && i+1 < len(b) && b[i+1] == '>':
			depth--
			i += 2
			if depth == 0 {
				return len(bytes.TrimLeft(b[i:], " \t\r\n\f\x00")) == 0
			}
		case b[i] == '(':
			i = literalEnd(b, i)
		case b[i] == '<':
			i = hexEnd(b, i)
		case b[i] == '%':
			i = lineEnd(b, i)
		default:
			i++
		}
	}
	return false
}

// streamEnd returns where the payload starting at payloadAt ends and where the
// scan should resume. It prefers the declared /Length, verifying that the
// `endstream` keyword really follows, and falls back to the keyword search.
// (-1, 0) means no terminator was found at all.
func streamEnd(data, dict []byte, payloadAt int) (end, resume int) {
	if m := reDirectLength.FindSubmatch(dict); m != nil {
		if n, err := strconv.Atoi(string(m[1])); err == nil && n >= 0 && payloadAt+n <= len(data) {
			if tail := reEndStream.FindIndex(data[payloadAt+n:]); tail != nil && tail[0] == 0 {
				return payloadAt + n, payloadAt + n + tail[1]
			}
		}
	}
	tail := reEndStream.FindIndex(data[payloadAt:])
	if tail == nil {
		return -1, 0
	}
	return payloadAt + tail[0], payloadAt + tail[1]
}

// readMetadata pulls the known Info fields out of buf into meta. When keepFirst
// is set, a field already found is not overwritten, so the uncompressed document
// trailer keeps precedence over whatever a stream repeats.
func readMetadata(meta map[string]string, buf []byte, keepFirst bool) {
	for _, loc := range reMetaItem.FindAllSubmatchIndex(buf, -1) {
		field := strings.ToLower(string(buf[loc[2]:loc[3]]))
		if keepFirst {
			if _, ok := meta[field]; ok {
				continue
			}
		}
		// loc[1] is just past the opening delimiter ("(" or "<") of the value.
		if val, ok := readPDFStringOrHex(buf, loc[1]-1); ok {
			meta[field] = val
		}
	}
}

// maxPDFStreamBytes caps how many bytes a single FlateDecode stream may inflate
// to. atago runs the (untrusted) output of the CLI under test through pdf
// assertions, and a FlateDecode "zip bomb" — a few hundred KB of zeros — inflates
// to hundreds of megabytes, which would OOM-kill atago. The cap keeps a
// malicious or degenerate stream from exhausting memory; genuine generated PDFs
// have content streams far below this ceiling.
const maxPDFStreamBytes = 64 << 20 // 64 MiB

// inflate decompresses a zlib/FlateDecode stream. A non-Flate (raw) stream
// returns an error so the caller keeps the raw bytes. Decompression is bounded
// by maxPDFStreamBytes: a stream that would inflate past the cap returns an
// error rather than allocating unbounded memory.
func inflate(b []byte) ([]byte, error) {
	zr, err := zlib.NewReader(bytes.NewReader(bytes.TrimLeft(b, "\r\n")))
	if err != nil {
		return nil, err
	}
	defer zr.Close()
	// Read one byte past the cap so we can tell "exactly at the cap" from
	// "over the cap".
	out, err := io.ReadAll(io.LimitReader(zr, maxPDFStreamBytes+1))
	if err != nil {
		return nil, err
	}
	if len(out) > maxPDFStreamBytes {
		return nil, fmt.Errorf("decompressed PDF stream exceeds the %d-byte cap", maxPDFStreamBytes)
	}
	return out, nil
}

// readPDFString reads a PDF literal string starting at the opening parenthesis at
// index open, honoring balanced parentheses and backslash escapes.
func readPDFString(data []byte, open int) (string, bool) {
	if open < 0 || open >= len(data) || data[open] != '(' {
		return "", false
	}
	depth := 0
	var b strings.Builder
	for i := open; i < len(data); i++ {
		c := data[i]
		switch c {
		case '\\':
			if i+1 >= len(data) {
				break // trailing backslash: nothing to escape
			}
			nc := data[i+1]
			switch {
			case nc >= '0' && nc <= '7':
				// Octal escape \ddd (1–3 digits): the canonical way PDFs encode a
				// non-ASCII byte in a literal string. Consume up to three octal
				// digits and emit the resulting byte.
				val := 0
				n := 0
				for n < 3 && i+1 < len(data) && data[i+1] >= '0' && data[i+1] <= '7' {
					val = val*8 + int(data[i+1]-'0')
					i++
					n++
				}
				b.WriteByte(byte(val))
			case nc == '\n':
				// Backslash-newline is a line continuation: both bytes are dropped.
				i++
			case nc == '\r':
				// Same, tolerating a CRLF line ending after the backslash.
				i++
				if i+1 < len(data) && data[i+1] == '\n' {
					i++
				}
			default:
				b.WriteByte(unescapePDFByte(nc))
				i++
			}
		case '(':
			if depth > 0 {
				b.WriteByte(c)
			}
			depth++
		case ')':
			depth--
			if depth == 0 {
				return b.String(), true
			}
			b.WriteByte(c)
		default:
			b.WriteByte(c)
		}
	}
	return b.String(), true
}

// decodePDFString decodes a full string operand (including the delimiters):
// either a "(…)" literal or a "<…>" hex string.
func decodePDFString(lit []byte) string {
	if len(lit) > 0 && lit[0] == '<' {
		return decodePDFHexString(lit)
	}
	s, _ := readPDFString(lit, 0)
	return s
}

// readPDFStringOrHex reads a PDF string value starting at the opening delimiter
// at index open: a "(…)" literal or a "<…>" hex string.
func readPDFStringOrHex(data []byte, open int) (string, bool) {
	if open < 0 || open >= len(data) {
		return "", false
	}
	if data[open] == '<' {
		return readPDFHexString(data, open)
	}
	return readPDFString(data, open)
}

// readPDFHexString reads a PDF hex string (ISO 32000 §7.3.4.3) that starts at
// the "<" at index open and ends at the matching ">". A leading "<<" is a
// dictionary opener, not a hex string.
func readPDFHexString(data []byte, open int) (string, bool) {
	if open < 0 || open >= len(data) || data[open] != '<' {
		return "", false
	}
	if open+1 < len(data) && data[open+1] == '<' {
		return "", false
	}
	for i := open + 1; i < len(data); i++ {
		c := data[i]
		if c == '>' {
			return decodePDFHexString(data[open : i+1]), true
		}
		if !isHexDigit(c) && !isPDFSpace(c) {
			return "", false
		}
	}
	return "", false
}

// decodePDFHexString decodes a "<…>" hex string. Per spec, whitespace inside is
// ignored and an odd number of hex digits is padded with a trailing 0.
func decodePDFHexString(lit []byte) string {
	digits := make([]byte, 0, len(lit))
	for _, c := range lit {
		if isHexDigit(c) {
			digits = append(digits, c)
		}
	}
	if len(digits)%2 == 1 {
		digits = append(digits, '0')
	}
	var b strings.Builder
	for i := 0; i+1 < len(digits); i += 2 {
		b.WriteByte(hexNibble(digits[i])<<4 | hexNibble(digits[i+1]))
	}
	return b.String()
}

func isHexDigit(c byte) bool {
	return (c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')
}

func isPDFSpace(c byte) bool {
	switch c {
	case ' ', '\t', '\r', '\n', '\f', 0:
		return true
	default:
		return false
	}
}

func hexNibble(c byte) byte {
	switch {
	case c >= '0' && c <= '9':
		return c - '0'
	case c >= 'a' && c <= 'f':
		return c - 'a' + 10
	default:
		return c - 'A' + 10
	}
}

func unescapePDFByte(c byte) byte {
	switch c {
	case 'n':
		return '\n'
	case 'r':
		return '\r'
	case 't':
		return '\t'
	case 'b':
		return '\b'
	case 'f':
		return '\f'
	default:
		// \( \) \\ and any other escaped byte pass through literally.
		return c
	}
}
