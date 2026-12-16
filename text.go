package doc

import (
	"encoding/binary"
	"strings"
	"unicode/utf16"

	"golang.org/x/text/encoding/charmap"
)

// Control characters of a Word document. Paragraphs end with 0x0D, the cells
// and the rows of a table end with 0x07, and a field is written as 0x13, its
// instruction, 0x14, its result and 0x15.
const (
	ctrlCell       = 0x07
	ctrlLineBreak  = 0x0B
	ctrlPageBreak  = 0x0C
	ctrlParagraph  = 0x0D
	ctrlColumn     = 0x0E
	ctrlFieldBegin = 0x13
	ctrlFieldSep   = 0x14
	ctrlFieldEnd   = 0x15
	ctrlNonBreakHy = 0x1E
	ctrlOptionalHy = 0x1F
)

// extractText assembles the text of the main document from its pieces.
func extractText(stream, table []byte, fib *fileInfoBlock) (string, error) {
	pieces, err := parsePieceTable(table, fib)
	if err != nil {
		return "", err
	}
	return buildText(stream, pieces, fib.ccpText)
}

// buildText walks the pieces in order and turns the control characters that
// mark structure into plain text: a line per paragraph and a tab between the
// cells of a table row.
func buildText(stream []byte, pieces []piece, ccpText uint32) (string, error) {
	var b strings.Builder
	b.Grow(int(ccpText))

	// fields holds one entry per open field: false while its instruction is
	// being read, true once its result starts. Only a result is text.
	var fields []bool
	inText := func() bool {
		return len(fields) == 0 || fields[len(fields)-1]
	}

	// A run of cell marks ends a cell or a whole row: one mark closes a cell,
	// two close the last cell of the row. The run is buffered because a row
	// that is the last one of a table ends with two marks.
	pendingCells := 0
	flushCells := func() {
		switch {
		case pendingCells == 0:
		case pendingCells == 1:
			b.WriteByte('\t')
		default:
			b.WriteByte('\n')
		}
		pendingCells = 0
	}

	write := func(r rune) {
		if r == ctrlCell {
			pendingCells++
			return
		}
		flushCells()
		// A field is switched before the text state is read: its own markers
		// open, separate and close it, and only the result between the
		// separator and the end is text.
		switch r {
		case ctrlFieldBegin:
			fields = append(fields, false)
			return
		case ctrlFieldSep:
			if len(fields) > 0 {
				fields[len(fields)-1] = true
			}
			return
		case ctrlFieldEnd:
			if len(fields) > 0 {
				fields = fields[:len(fields)-1]
			}
			return
		}
		if !inText() {
			return
		}
		switch r {
		case ctrlParagraph, ctrlLineBreak, ctrlPageBreak, ctrlColumn:
			b.WriteByte('\n')
		case ctrlNonBreakHy:
			b.WriteByte('-')
		case ctrlOptionalHy:
			// The hyphen is only printed when the word has to be split.
		case '\t':
			b.WriteByte('\t')
		default:
			if r < 0x20 {
				// Object anchors, footnote references and other markers that
				// carry no text of their own.
				return
			}
			b.WriteRune(r)
		}
	}

	for _, p := range pieces {
		if p.cpStart >= ccpText {
			break
		}
		end := p.cpEnd
		if end > ccpText {
			end = ccpText
		}
		count := int(end - p.cpStart)

		if p.compressed {
			if int(p.fc)+count > len(stream) {
				return "", ErrCorruptPieceTable
			}
			for _, c := range stream[p.fc : p.fc+uint32(count)] {
				write(charmap.Windows1252.DecodeByte(c))
			}
			continue
		}

		if int(p.fc)+count*2 > len(stream) {
			return "", ErrCorruptPieceTable
		}
		units := make([]uint16, count)
		for i := 0; i < count; i++ {
			units[i] = binary.LittleEndian.Uint16(stream[int(p.fc)+i*2:])
		}
		for _, r := range utf16.Decode(units) {
			write(r)
		}
	}

	flushCells()
	return b.String(), nil
}
