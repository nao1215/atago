package assert

import (
	"bytes"
	"compress/zlib"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/nao1215/atago/internal/security/securitytest"
	"github.com/nao1215/atago/internal/spec"
)

// minimalPDF is a hand-written, uncompressed 1-page PDF with an Info dictionary
// and a text-showing content stream. The atago PDF inspector is lenient (it does
// not require a valid xref table), so this is enough to exercise page count,
// metadata, and text extraction.
const minimalPDF = `%PDF-1.4
1 0 obj
<< /Type /Catalog /Pages 2 0 R >>
endobj
2 0 obj
<< /Type /Pages /Kids [3 0 R] /Count 1 >>
endobj
3 0 obj
<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] /Contents 4 0 R >>
endobj
4 0 obj
<< /Length 46 >>
stream
BT /F1 24 Tf 72 700 Td (Hello atago report) Tj ET
endstream
endobj
6 0 obj
<< /Title (Resume of Ada) /Author (Ada Lovelace) >>
endobj
trailer
<< /Root 1 0 R /Info 6 0 R >>
%%EOF
`

// twoPagePDF has two page objects.
const twoPagePDF = `%PDF-1.4
1 0 obj
<< /Type /Catalog /Pages 2 0 R >>
endobj
2 0 obj
<< /Type /Pages /Kids [3 0 R 4 0 R] /Count 2 >>
endobj
3 0 obj
<< /Type /Page /Parent 2 0 R >>
endobj
4 0 obj
<< /Type /Page /Parent 2 0 R >>
endobj
%%EOF
`

// hexStringPDF is a 1-page PDF whose /Title and content-stream text-showing
// operator use PDF hex-string literals (<...>) instead of (...): a form written
// by LibreOffice/Word/wkhtmltopdf for Unicode. /Title <5265706F7274> is
// "Report" and <48656C6C6F> Tj is "Hello".
const hexStringPDF = `%PDF-1.4
1 0 obj
<< /Type /Catalog /Pages 2 0 R >>
endobj
2 0 obj
<< /Type /Pages /Kids [3 0 R] /Count 1 >>
endobj
3 0 obj
<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] /Contents 4 0 R >>
endobj
4 0 obj
<< /Length 40 >>
stream
BT /F1 24 Tf 72 700 Td <48656C6C6F> Tj ET
endstream
endobj
6 0 obj
<< /Title <5265706F7274> /Author (Ada Lovelace) >>
endobj
trailer
<< /Root 1 0 R /Info 6 0 R >>
%%EOF
`

func writePDF(t *testing.T, body string) string {
	t.Helper()
	wd := t.TempDir()
	if err := os.WriteFile(filepath.Join(wd, "doc.pdf"), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return wd
}

func checkPDFOK(t *testing.T, wd string, p *spec.PDFAssert) *CheckResult {
	t.Helper()
	return Check(&spec.Assert{PDF: p}, nil, Env{Workdir: wd})
}

func TestParsePDF_Basics(t *testing.T) {
	doc := parsePDF([]byte(minimalPDF))
	if doc.pages != 1 {
		t.Errorf("pages = %d, want 1", doc.pages)
	}
	if doc.metadata["title"] != "Resume of Ada" {
		t.Errorf("title = %q, want %q", doc.metadata["title"], "Resume of Ada")
	}
	if doc.metadata["author"] != "Ada Lovelace" {
		t.Errorf("author = %q", doc.metadata["author"])
	}
	if got := doc.text; got == "" || !contains(got, "Hello atago report") {
		t.Errorf("text = %q, want it to contain the shown string", got)
	}
}

func TestCheckPDF_Pages(t *testing.T) {
	wd1 := writePDF(t, minimalPDF)
	if cr := checkPDFOK(t, wd1, &spec.PDFAssert{Path: "doc.pdf", Pages: ptrInt(1)}); !cr.OK {
		t.Errorf("pages 1 should pass: %+v", cr)
	}
	if cr := checkPDFOK(t, wd1, &spec.PDFAssert{Path: "doc.pdf", Pages: ptrInt(2)}); cr.OK {
		t.Error("pages 2 should fail on a 1-page PDF")
	}
	wd2 := writePDF(t, twoPagePDF)
	if cr := checkPDFOK(t, wd2, &spec.PDFAssert{Path: "doc.pdf", Pages: ptrInt(2)}); !cr.OK {
		t.Errorf("pages 2 should pass on 2-page PDF: %+v", cr)
	}
	if cr := checkPDFOK(t, wd2, &spec.PDFAssert{Path: "doc.pdf", MinPages: ptrInt(1), MaxPages: ptrInt(3)}); !cr.OK {
		t.Errorf("page bounds should pass: %+v", cr)
	}
}

func TestCheckPDF_MetadataAndText(t *testing.T) {
	wd := writePDF(t, minimalPDF)
	if cr := checkPDFOK(t, wd, &spec.PDFAssert{Path: "doc.pdf", Metadata: map[string]string{"title": "Resume"}}); !cr.OK {
		t.Errorf("metadata title contains should pass: %+v", cr)
	}
	if cr := checkPDFOK(t, wd, &spec.PDFAssert{Path: "doc.pdf", Metadata: map[string]string{"author": "Nobody"}}); cr.OK {
		t.Error("wrong author should fail")
	}
	if cr := checkPDFOK(t, wd, &spec.PDFAssert{Path: "doc.pdf", Text: &spec.StreamAssert{Contains: spec.StringList{"Hello atago"}}}); !cr.OK {
		t.Errorf("text contains should pass: %+v", cr)
	}
	if cr := checkPDFOK(t, wd, &spec.PDFAssert{Path: "doc.pdf", Text: &spec.StreamAssert{Contains: spec.StringList{"Goodbye"}}}); cr.OK {
		t.Error("absent text should fail")
	}
}

// TestParsePDF_HexStrings pins decoding of PDF hex-string literals (ISO 32000
// §7.3.4.3) in both the metadata and the text-operator path. A PDF that encodes
// its /Title and shown text as <...> hex must still satisfy metadata and text
// assertions; otherwise a valid PDF reports a misleading "field not present".
func TestParsePDF_HexStrings(t *testing.T) {
	doc := parsePDF([]byte(hexStringPDF))
	if doc.metadata["title"] != "Report" {
		t.Errorf("title = %q, want %q", doc.metadata["title"], "Report")
	}
	if !contains(doc.text, "Hello") {
		t.Errorf("text = %q, want it to contain %q", doc.text, "Hello")
	}
}

func TestCheckPDF_HexStrings(t *testing.T) {
	wd := writePDF(t, hexStringPDF)
	if cr := checkPDFOK(t, wd, &spec.PDFAssert{Path: "doc.pdf", Metadata: map[string]string{"title": "Report"}}); !cr.OK {
		t.Errorf("hex-string metadata title should match: %+v", cr)
	}
	if cr := checkPDFOK(t, wd, &spec.PDFAssert{Path: "doc.pdf", Text: &spec.StreamAssert{Contains: spec.StringList{"Hello"}}}); !cr.OK {
		t.Errorf("hex-string text should contain Hello: %+v", cr)
	}
}

func TestCheckPDF_NotAPDF(t *testing.T) {
	wd := t.TempDir()
	if err := os.WriteFile(filepath.Join(wd, "doc.pdf"), []byte("not a pdf"), 0o600); err != nil {
		t.Fatal(err)
	}
	if cr := checkPDFOK(t, wd, &spec.PDFAssert{Path: "doc.pdf", Pages: ptrInt(1)}); cr.OK {
		t.Error("a non-PDF file should fail")
	}
}

func TestCheckPDF_PathConfinement(t *testing.T) {
	wd := writePDF(t, minimalPDF)
	if cr := checkPDFOK(t, wd, &spec.PDFAssert{Path: "../escape.pdf", Pages: ptrInt(1)}); cr.OK {
		t.Error("a path escaping the workdir must be rejected")
	}
}

// TestInflate_DecompressionBombCapped proves the FlateDecode inflate path
// refuses a decompression bomb: a tiny zlib stream that would inflate past the
// cap returns an error instead of allocating unbounded memory (atago runs
// untrusted CLI output through pdf assertions). A normal small stream still
// inflates correctly.
func TestInflate_DecompressionBombCapped(t *testing.T) {
	t.Parallel()

	// A highly compressible zero buffer that inflates well beyond the cap.
	var buf bytes.Buffer
	zw := zlib.NewWriter(&buf)
	zeros := make([]byte, maxPDFStreamBytes+(1<<20)) // cap + 1 MiB
	if _, err := zw.Write(zeros); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := inflate(buf.Bytes()); err == nil {
		t.Errorf("inflate should reject a stream that inflates past the %d-byte cap", maxPDFStreamBytes)
	}

	// A normal small stream still round-trips.
	var small bytes.Buffer
	sw := zlib.NewWriter(&small)
	if _, err := sw.Write([]byte("hello pdf stream")); err != nil {
		t.Fatal(err)
	}
	if err := sw.Close(); err != nil {
		t.Fatal(err)
	}
	got, err := inflate(small.Bytes())
	if err != nil {
		t.Fatalf("inflate of a small stream should succeed: %v", err)
	}
	if string(got) != "hello pdf stream" {
		t.Errorf("inflate = %q, want %q", got, "hello pdf stream")
	}
}

func contains(s, sub string) bool {
	return len(s) >= len(sub) && (indexOf(s, sub) >= 0)
}

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}

// TestDecodePDFString_Escapes pins PDF literal-string decoding (ISO 32000
// §7.3.4.2) as used by the `pdf: {text: {...}}` assertion. Beyond the \n \r \t
// already handled, PDFs written by common generators (pandoc, LaTeX, wkhtmltopdf)
// escape non-ASCII bytes as octal \ddd and use \b \f and backslash-newline line
// continuations. Decoding those wrong makes a valid pdf text assertion silently
// fail to match, so each case here is a correctness guard, not cosmetics.
func TestDecodePDFString_Escapes(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		lit  string
		want string
	}{
		{"plain", "(hello)", "hello"},
		{"newline-tab", "(a\\nb\\tc)", "a\nb\tc"},
		// \351 is octal for 0xE9 — 'é' in Latin-1/PDFDocEncoding. It must decode to
		// that single byte, not the literal text "351".
		{"octal-latin1", "(caf\\351)", "caf\xe9"},
		{"octal-short", "(\\7a)", "\x07a"},
		{"octal-three", "(\\101\\102\\103)", "ABC"},
		// \b and \f are defined escapes.
		{"backspace-formfeed", "(x\\by\\fz)", "x\by\fz"},
		// Escaped parentheses and backslash pass through literally.
		{"escaped-parens", "(a\\(b\\)c\\\\d)", "a(b)c\\d"},
		// A backslash immediately before a newline is a line continuation: it and
		// the newline vanish, joining the two source lines.
		{"line-continuation", "(line1\\\nline2)", "line1line2"},
	}
	for _, c := range cases {
		if got := decodePDFString([]byte(c.lit)); got != c.want {
			t.Errorf("%s: decodePDFString(%q) = %q, want %q", c.name, c.lit, got, c.want)
		}
	}
}

// TestParsePDF_MetadataInsideObjectStream pins that Info metadata is found when
// the producer packs it into a compressed object stream, which every PDF 1.5+
// writer does by default — Ghostscript 10, LaTeX, Word. The parser only scanned
// the raw bytes, so `metadata:` reported "field not present" for a perfectly
// ordinary PDF while page count and text (which go through the decompressed
// streams) worked.
func TestParsePDF_MetadataInsideObjectStream(t *testing.T) {
	t.Parallel()
	payload := []byte("<</Title(Compressed Title)/Author(Stream Author)>>")
	var buf bytes.Buffer
	zw := zlib.NewWriter(&buf)
	if _, err := zw.Write(payload); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	var pdf bytes.Buffer
	pdf.WriteString("%PDF-1.5\n1 0 obj\n<< /Type /Page >>\nendobj\n")
	pdf.WriteString("2 0 obj\n<< /Type /ObjStm /Filter /FlateDecode >>\nstream\n")
	pdf.Write(buf.Bytes())
	pdf.WriteString("\nendstream\nendobj\ntrailer\n<< /Root 1 0 R >>\n%%EOF\n")

	doc := parsePDF(pdf.Bytes())
	if got := doc.metadata["title"]; got != "Compressed Title" {
		t.Errorf("title = %q, want %q", got, "Compressed Title")
	}
	if got := doc.metadata["author"]; got != "Stream Author" {
		t.Errorf("author = %q, want %q", got, "Stream Author")
	}
}

// TestParsePDF_UncompressedMetadataWins pins the precedence: a value in the
// clear (the classic trailer layout) is not overwritten by whatever a stream
// happens to repeat.
func TestParsePDF_UncompressedMetadataWins(t *testing.T) {
	t.Parallel()
	payload := []byte("<</Title(From The Stream)>>")
	var buf bytes.Buffer
	zw := zlib.NewWriter(&buf)
	if _, err := zw.Write(payload); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	var pdf bytes.Buffer
	pdf.WriteString("%PDF-1.5\n1 0 obj\n<< /Type /Page >>\nendobj\n")
	pdf.WriteString("2 0 obj\n<< /Type /ObjStm /Filter /FlateDecode >>\nstream\n")
	pdf.Write(buf.Bytes())
	pdf.WriteString("\nendstream\nendobj\n")
	pdf.WriteString("3 0 obj\n<< /Title (From The Trailer) >>\nendobj\ntrailer\n<< /Info 3 0 R >>\n%%EOF\n")

	doc := parsePDF(pdf.Bytes())
	if got := doc.metadata["title"]; got != "From The Trailer" {
		t.Errorf("title = %q, want the uncompressed value", got)
	}
}

// TestParsePDF_PageContentIsNotMetadata pins that only a declared object stream
// can supply metadata: a page whose drawn text happens to contain "/Title(...)"
// must not be mistaken for the document's Info dictionary.
func TestParsePDF_PageContentIsNotMetadata(t *testing.T) {
	t.Parallel()
	payload := []byte("BT (/Title(Drawn On The Page)) Tj ET")
	var buf bytes.Buffer
	zw := zlib.NewWriter(&buf)
	if _, err := zw.Write(payload); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	var pdf bytes.Buffer
	pdf.WriteString("%PDF-1.5\n1 0 obj\n<< /Type /Page /Contents 2 0 R >>\nendobj\n")
	pdf.WriteString("2 0 obj\n<< /Filter /FlateDecode >>\nstream\n")
	pdf.Write(buf.Bytes())
	pdf.WriteString("\nendstream\nendobj\ntrailer\n<< /Root 1 0 R >>\n%%EOF\n")

	doc := parsePDF(pdf.Bytes())
	if got, ok := doc.metadata["title"]; ok {
		t.Errorf("title = %q, want no metadata from a page content stream", got)
	}
	if !strings.Contains(doc.text, "Drawn On The Page") {
		t.Errorf("text = %q, want the drawn text to still be extracted", doc.text)
	}
}

// TestParsePDF_StoredDeflateBlockIsNotMetadata is the deterministic form of the
// scenario above. TestParsePDF_PageContentIsNotMetadata compresses its payload
// with zlib and so depends on what compress/flate decides to emit: through Go
// 1.26 that was a compressed block, which hid the bug because the literal
// "/Title(" never appeared in the file; Go 1.27 emits a STORED block for a
// payload this short, putting the drawn text in the file verbatim and letting
// the raw scan read it as the document's title.
//
// A real producer can emit a stored block at any time, so the toolchain must not
// be what decides whether this is caught. Here the stream is stored explicitly:
// a zlib header, a final stored block, and the Adler-32 checksum, which inflates
// to the same bytes on every Go release.
func TestParsePDF_StoredDeflateBlockIsNotMetadata(t *testing.T) {
	t.Parallel()

	payload := []byte("BT (/Title(Drawn On The Page)) Tj ET")
	var stream bytes.Buffer
	stream.Write([]byte{0x78, 0x01}) // zlib header, no preset dictionary
	stream.WriteByte(0x01)           // final block, stored
	n := uint16(len(payload))
	stream.WriteByte(byte(n))
	stream.WriteByte(byte(n >> 8))
	stream.WriteByte(byte(^n))
	stream.WriteByte(byte(^n >> 8))
	stream.Write(payload)
	var a, b uint32 = 1, 0
	for _, c := range payload {
		a = (a + uint32(c)) % 65521
		b = (b + a) % 65521
	}
	adler := b<<16 | a
	stream.Write([]byte{byte(adler >> 24), byte(adler >> 16), byte(adler >> 8), byte(adler)})

	var pdf bytes.Buffer
	pdf.WriteString("%PDF-1.5\n1 0 obj\n<< /Type /Page /Contents 2 0 R >>\nendobj\n")
	pdf.WriteString("2 0 obj\n<< /Filter /FlateDecode >>\nstream\n")
	pdf.Write(stream.Bytes())
	pdf.WriteString("\nendstream\nendobj\ntrailer\n<< /Root 1 0 R >>\n%%EOF\n")

	// The premise of the test: the drawn text really is in the file verbatim.
	if !bytes.Contains(pdf.Bytes(), []byte("/Title(Drawn On The Page)")) {
		t.Fatal("the stored block did not carry the payload verbatim; the test no longer covers what it claims")
	}

	doc := parsePDF(pdf.Bytes())
	if got, ok := doc.metadata["title"]; ok {
		t.Errorf("title = %q, want no metadata from a page content stream", got)
	}
	if !strings.Contains(doc.text, "Drawn On The Page") {
		t.Errorf("text = %q, want the drawn text to still be extracted", doc.text)
	}
}

// TestParsePDF_TrailerMetadataSurvivesMasking pins the other side of the mask:
// blanking stream payloads must not cost the Info dictionary that sits outside
// them, which is where a PDF 1.4-style writer leaves it.
func TestParsePDF_TrailerMetadataSurvivesMasking(t *testing.T) {
	t.Parallel()

	payload := []byte("BT (some drawn words) Tj ET")
	var buf bytes.Buffer
	zw := zlib.NewWriter(&buf)
	if _, err := zw.Write(payload); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}

	var pdf bytes.Buffer
	pdf.WriteString("%PDF-1.5\n1 0 obj\n<< /Type /Page /Contents 2 0 R >>\nendobj\n")
	pdf.WriteString("2 0 obj\n<< /Filter /FlateDecode >>\nstream\n")
	pdf.Write(buf.Bytes())
	pdf.WriteString("\nendstream\nendobj\n")
	pdf.WriteString("3 0 obj\n<< /Title (The Real Title) /Author (A Person) >>\nendobj\n")
	pdf.WriteString("trailer\n<< /Root 1 0 R /Info 3 0 R >>\n%%EOF\n")

	doc := parsePDF(pdf.Bytes())
	if got := doc.metadata["title"]; got != "The Real Title" {
		t.Errorf("title = %q, want the trailer value", got)
	}
	if got := doc.metadata["author"]; got != "A Person" {
		t.Errorf("author = %q, want the trailer value", got)
	}
	if !strings.Contains(doc.text, "some drawn words") {
		t.Errorf("text = %q, want the drawn text to still be extracted", doc.text)
	}
}

// TestParsePDF_StreamWithoutTrailingNewline is a regression: ISO 32000
// recommends an EOL before `endstream` but does not require one, and
// Ghostscript omits it. Requiring the newline made the scan run past the true
// end of a stream, swallow the objects that followed, and silently drop their
// text — a two-page document reported only its first page's words.
func TestParsePDF_StreamWithoutTrailingNewline(t *testing.T) {
	t.Parallel()
	deflate := func(payload string) []byte {
		var buf bytes.Buffer
		zw := zlib.NewWriter(&buf)
		if _, err := zw.Write([]byte(payload)); err != nil {
			t.Fatal(err)
		}
		if err := zw.Close(); err != nil {
			t.Fatal(err)
		}
		return buf.Bytes()
	}

	var pdf bytes.Buffer
	pdf.WriteString("%PDF-1.5\n")
	pdf.WriteString("1 0 obj\n<< /Type /Page >>\nendobj\n")
	// First page content: no EOL between the payload and `endstream`.
	pdf.WriteString("2 0 obj\n<< /Filter /FlateDecode >>\nstream\n")
	pdf.Write(deflate("BT (First page words) Tj ET"))
	pdf.WriteString("endstream\nendobj\n")
	pdf.WriteString("3 0 obj\n<< /Type /Page >>\nendobj\n")
	pdf.WriteString("4 0 obj\n<< /Filter /FlateDecode >>\nstream\n")
	pdf.Write(deflate("BT (Second page words) Tj ET"))
	pdf.WriteString("\nendstream\nendobj\n")
	pdf.WriteString("trailer\n<< /Root 1 0 R >>\n%%EOF\n")

	doc := parsePDF(pdf.Bytes())
	if doc.pages != 2 {
		t.Errorf("pages = %d, want 2", doc.pages)
	}
	for _, want := range []string{"First page words", "Second page words"} {
		if !strings.Contains(doc.text, want) {
			t.Errorf("text = %q, want it to contain %q", doc.text, want)
		}
	}
}

// TestParsePDF_LengthWinsOverEndstreamInPayload pins that a declared /Length is
// authoritative: a payload that itself contains the bytes "endstream" — drawn
// text, or compressed data that happens to spell it — must not truncate the
// stream.
func TestParsePDF_LengthWinsOverEndstreamInPayload(t *testing.T) {
	t.Parallel()
	payload := "BT (endstream is drawn here) Tj ET BT (after the trap) Tj ET"
	var pdf bytes.Buffer
	pdf.WriteString("%PDF-1.4\n1 0 obj\n<< /Type /Page >>\nendobj\n")
	fmt.Fprintf(&pdf, "2 0 obj\n<< /Length %d >>\nstream\n", len(payload))
	pdf.WriteString(payload)
	pdf.WriteString("\nendstream\nendobj\ntrailer\n<< /Root 1 0 R >>\n%%EOF\n")

	doc := parsePDF(pdf.Bytes())
	for _, want := range []string{"endstream is drawn here", "after the trap"} {
		if !strings.Contains(doc.text, want) {
			t.Errorf("text = %q, want it to contain %q", doc.text, want)
		}
	}
}

// TestCheckPDF_RefusesNamedPipeAndLeafSymlink pins the PDF target to the file
// assertion's read rule: a named pipe at the path blocked os.ReadFile forever,
// and a symlink the program under test planted was followed to a host PDF whose
// text then appeared in the failure output.
func TestCheckPDF_RefusesNamedPipeAndLeafSymlink(t *testing.T) {
	t.Parallel()
	host := filepath.Join(writePDF(t, minimalPDF), "doc.pdf")
	for _, tt := range []struct {
		name  string
		plant func(t *testing.T, p string)
		want  string
	}{
		{name: "named pipe", plant: securitytest.Mkfifo, want: "named pipe"},
		{name: "leaf symlink", plant: func(t *testing.T, p string) { t.Helper(); securitytest.Symlink(t, host, p) }, want: "symlink"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			wd := t.TempDir()
			tt.plant(t, filepath.Join(wd, "doc.pdf"))
			cr := securitytest.Bounded(t, 5*time.Second, "assert.pdf", func() *CheckResult {
				return checkPDFOK(t, wd, &spec.PDFAssert{Path: "doc.pdf", Pages: ptrInt(1)})
			})
			if cr.OK {
				t.Fatal("the pdf assertion read a file the workdir cannot vouch for")
			}
			if msg := cr.Hint + " " + cr.Actual; !strings.Contains(msg, tt.want) {
				t.Errorf("failure %q should say %q", msg, tt.want)
			}
		})
	}
}

// zlibBytes deflates payload for a FlateDecode stream.
func zlibBytes(t *testing.T, payload string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zlib.NewWriter(&buf)
	if _, err := zw.Write([]byte(payload)); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// TestParsePDF_DrawnPageTokenIsNotAPage is a regression: the page count
// searched every byte of the file for `/Type /Page`, so a one-page PDF that
// draws that text, or carries it in its title, counted two or three pages.
func TestParsePDF_DrawnPageTokenIsNotAPage(t *testing.T) {
	t.Parallel()
	content := "BT /F1 12 Tf (/Type /Page) Tj ET"
	var pdf bytes.Buffer
	pdf.WriteString("%PDF-1.4\n1 0 obj\n<< /Type /Catalog /Pages 2 0 R >>\nendobj\n")
	pdf.WriteString("2 0 obj\n<< /Type /Pages /Kids [3 0 R] /Count 1 >>\nendobj\n")
	pdf.WriteString("3 0 obj\n<< /Type /Page /Parent 2 0 R /Contents 4 0 R >>\nendobj\n")
	fmt.Fprintf(&pdf, "4 0 obj\n<< /Length %d >>\nstream\n%s\nendstream\nendobj\n", len(content), content)
	pdf.WriteString("5 0 obj\n<< /Title (/Type /Page) >>\nendobj\n")
	pdf.WriteString("trailer\n<< /Root 1 0 R /Info 5 0 R >>\n%%EOF\n")

	doc := parsePDF(pdf.Bytes())
	if doc.pages != 1 {
		t.Errorf("pages = %d, want 1: drawn text and a title are not page objects", doc.pages)
	}
	if !strings.Contains(doc.text, "/Type /Page") {
		t.Errorf("text = %q, want the drawn string still extracted", doc.text)
	}
}

// TestParsePDF_ObjectStreamIsNotText is a regression: every string literal of
// every stream counted as page text, object streams included, so a string that
// is document structure (an annotation, a title) satisfied a text assertion
// without ever being drawn. Only the operands of the text-showing operators
// (Tj, TJ, ', ") in content streams are text.
func TestParsePDF_ObjectStreamIsNotText(t *testing.T) {
	t.Parallel()
	objStm := zlibBytes(t, "3 0 << /Type /Page /Contents 4 0 R >> << /Subject (Never drawn) >>")
	content := zlibBytes(t, "BT [(Vis) -20 (ible)] TJ /Span << /MCID 0 >> BDC (Shown) Tj EMC (ignored operand) /F1 12 Tf ET")
	var pdf bytes.Buffer
	pdf.WriteString("%PDF-1.5\n")
	pdf.WriteString("2 0 obj\n<< /Type /ObjStm /N 2 /First 4 /Filter /FlateDecode >>\nstream\n")
	pdf.Write(objStm)
	pdf.WriteString("\nendstream\nendobj\n")
	pdf.WriteString("4 0 obj\n<< /Filter /FlateDecode >>\nstream\n")
	pdf.Write(content)
	pdf.WriteString("\nendstream\nendobj\ntrailer\n<< /Root 1 0 R >>\n%%EOF\n")

	doc := parsePDF(pdf.Bytes())
	if strings.Contains(doc.text, "Never drawn") {
		t.Errorf("text = %q, want no string from an object stream", doc.text)
	}
	if strings.Contains(doc.text, "ignored operand") {
		t.Errorf("text = %q, want no string that is not a text-showing operand", doc.text)
	}
	for _, want := range []string{"Visible", "Shown"} {
		if !strings.Contains(doc.text, want) {
			t.Errorf("text = %q, want it to contain %q", doc.text, want)
		}
	}
	// The page object lives in the object stream, as a PDF 1.5 writer puts it.
	if doc.pages != 1 {
		t.Errorf("pages = %d, want 1 (the page object inside the object stream)", doc.pages)
	}
}

// TestCheckPDF_UnreadableStructureFailsExplicitly pins the other half of the
// fix: when the file holds no page object atago can read, or a content stream
// in an encoding atago does not decode, the page and text checks fail naming
// the reason instead of inventing a count or judging partial text.
func TestCheckPDF_UnreadableStructureFailsExplicitly(t *testing.T) {
	t.Parallel()
	noPages := "%PDF-1.4\n1 0 obj\n<< /Type /Catalog >>\nendobj\ntrailer\n<< /Root 1 0 R >>\n%%EOF\n"
	cr := checkPDFOK(t, writePDF(t, noPages), &spec.PDFAssert{Path: "doc.pdf", MaxPages: ptrInt(5)})
	if cr.OK || !strings.Contains(cr.Hint, "no page object") {
		t.Errorf("a PDF without a readable page object passed or kept quiet: %+v", cr)
	}

	var pdf bytes.Buffer
	pdf.WriteString("%PDF-1.4\n1 0 obj\n<< /Type /Page /Contents 2 0 R >>\nendobj\n")
	pdf.WriteString("2 0 obj\n<< /Filter /ASCII85Decode /Length 10 >>\nstream\n87cURD]i,\"~>\nendstream\nendobj\n%%EOF\n")
	cr = checkPDFOK(t, writePDF(t, pdf.String()), &spec.PDFAssert{Path: "doc.pdf", Text: &spec.StreamAssert{NotContains: spec.StringList{"secret"}}})
	if cr.OK || !strings.Contains(cr.Hint, "ASCII85Decode") {
		t.Errorf("text of an undecoded content stream was judged: %+v", cr)
	}
}
