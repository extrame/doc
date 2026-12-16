package doc

import (
	"strings"
	"testing"
)

// The expected text of testdata/sample.doc: a heading, two paragraphs, a two by
// two table and a last paragraph. The table is written with one tab between the
// cells of a row.
const sampleText = "Quarterly Report\n" +
	"First paragraph with bold and italic text.\n" +
	"中文段落：你好，世界。\n" +
	"A1\tB1\n" +
	"A2\tB2\n" +
	"Last paragraph.\n"

func TestOpenSample(t *testing.T) {
	document, err := Open("testdata/sample.doc", "utf-8")
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer document.Close()

	if got := document.String(); got != sampleText {
		t.Errorf("text = %q, want %q", got, sampleText)
	}
}

// Close is safe to call twice: the second call has nothing left to release.
func TestCloseIsIdempotent(t *testing.T) {
	document, err := Open("testdata/sample.doc", "")
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	document.Close()
	if err := document.Close(); err != nil {
		t.Errorf("second Close = %v, want nil", err)
	}
}

// The control characters of a document mark its structure: a paragraph, a cell,
// a line break and a field.
func TestBuildTextMapsControlCharacters(t *testing.T) {
	stream := []byte("a\x07b\x07\x07c\rd\x0be\x13INSTR\x14result\x15f")
	pieces := []piece{{cpStart: 0, cpEnd: uint32(len(stream)), compressed: true}}

	got, err := buildText(stream, pieces, uint32(len(stream)))
	if err != nil {
		t.Fatalf("buildText: %v", err)
	}
	const want = "a\tb\nc\nd\neresultf"
	if got != want {
		t.Errorf("text = %q, want %q", got, want)
	}
}

// A compressed piece stores one character per byte in the Windows-1252 code
// page instead of UTF-16.
func TestBuildTextDecodesCompressedText(t *testing.T) {
	stream := []byte{0xE9, 0x20, 0x80}
	pieces := []piece{{cpStart: 0, cpEnd: uint32(len(stream)), compressed: true}}

	got, err := buildText(stream, pieces, uint32(len(stream)))
	if err != nil {
		t.Fatalf("buildText: %v", err)
	}
	if want := "é €"; got != want {
		t.Errorf("text = %q, want %q", got, want)
	}
}

// A piece of an uncompressed run stores two bytes per character, little endian.
func TestBuildTextDecodesUTF16(t *testing.T) {
	stream := []byte{0x2D, 0x4E, 0x87, 0x65}
	pieces := []piece{{cpStart: 0, cpEnd: 2}}

	got, err := buildText(stream, pieces, 2)
	if err != nil {
		t.Fatalf("buildText: %v", err)
	}
	if want := "中文"; got != want {
		t.Errorf("text = %q, want %q", got, want)
	}
}

// The main text ends at ccpText: the footnotes and the headers that follow it in
// the stream are not part of the body.
func TestBuildTextStopsAtMainText(t *testing.T) {
	stream := []byte("body\rfootnote\r")
	pieces := []piece{{cpStart: 0, cpEnd: 15, compressed: true}}

	got, err := buildText(stream, pieces, 5)
	if err != nil {
		t.Fatalf("buildText: %v", err)
	}
	if want := "body\n"; got != want {
		t.Errorf("text = %q, want %q", got, want)
	}
}

// A piece that points past the end of the stream is a corrupt document, not a
// reason to panic.
func TestBuildTextRejectsPieceOutOfRange(t *testing.T) {
	pieces := []piece{{cpStart: 0, cpEnd: 10}}

	if _, err := buildText([]byte("short"), pieces, 10); err != ErrCorruptPieceTable {
		t.Errorf("err = %v, want %v", err, ErrCorruptPieceTable)
	}
}

// The text of the sample ends with the newline of its last paragraph and holds
// no other trailing whitespace.
func TestSampleTextHasNoTrailingBlankLines(t *testing.T) {
	document, err := Open("testdata/sample.doc", "utf-8")
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer document.Close()

	if got := document.String(); strings.HasSuffix(got, "\n\n") {
		t.Errorf("text ends with a blank line: %q", got)
	}
}
