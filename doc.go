// Package doc reads the text of Word 97-2003 binary documents.
//
// A .doc file is an OLE2 compound file whose WordDocument stream carries a file
// information block and a piece table. The piece table maps character positions
// to the bytes of the stream, so the text of a document is assembled by walking
// it in order. Formatting is not interpreted: the package returns the
// characters of the document plus the structure its control characters mark.
package doc

import (
	"errors"
	"io"
	"os"

	"github.com/extrame/ole2"
)

var (
	// ErrNotWordDocument reports a WordDocument stream that does not start with
	// the identifier of a Word 97 or later document.
	ErrNotWordDocument = errors.New("doc: not a Word 97-2003 document")
	// ErrUnsupportedVersion reports a document older than Word 97, whose file
	// information block has a different layout.
	ErrUnsupportedVersion = errors.New("doc: Word versions before 97 are not supported")
	// ErrEncrypted reports a document that is encrypted, which has to be
	// decrypted before its text can be read.
	ErrEncrypted = errors.New("doc: encrypted documents are not supported")
	// ErrNoPieceTable reports a document without a piece table, which is the
	// only place its text can be located.
	ErrNoPieceTable = errors.New("doc: document has no piece table")
	// ErrCorruptPieceTable reports a piece table that is truncated or that
	// points outside the document stream.
	ErrCorruptPieceTable = errors.New("doc: corrupt piece table")
	// ErrNoDocumentStream reports a compound file without a WordDocument stream.
	ErrNoDocumentStream = errors.New("doc: compound file has no WordDocument stream")
)

// Document holds the text of one .doc file. The text is extracted when the
// document is opened, so the stream is not needed afterwards.
type Document struct {
	text   string
	closer io.Closer
}

// Open reads the document stored at path.
func Open(path, charset string) (*Document, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	document, err := OpenReader(file, charset)
	if err != nil {
		file.Close()
		return nil, err
	}
	document.closer = file
	return document, nil
}

// OpenReader reads the document from reader, which stays owned by the caller.
func OpenReader(reader io.ReadSeeker, charset string) (*Document, error) {
	if charset == "" {
		charset = "utf-8"
	}
	ole, err := ole2.Open(reader, charset)
	if err != nil {
		return nil, err
	}
	dir, err := ole.ListDir()
	if err != nil {
		return nil, err
	}

	// The directory names the streams, so they are collected first: the piece
	// table lives in 0Table or 1Table, and the information block decides which.
	streams := make(map[string]*ole2.File, len(dir))
	var root *ole2.File
	for _, file := range dir {
		switch name := file.Name(); name {
		case "Root Entry":
			root = file
		default:
			if _, seen := streams[name]; !seen {
				streams[name] = file
			}
		}
	}

	holder, ok := streams["WordDocument"]
	if !ok {
		return nil, ErrNoDocumentStream
	}
	stream, err := readAll(ole.OpenFile(holder, root))
	if err != nil {
		return nil, err
	}
	fib, err := parseFileInfoBlock(stream)
	if err != nil {
		return nil, err
	}

	table, ok := streams["1Table"]
	if !fib.usesOneTable() || !ok {
		if table, ok = streams["0Table"]; !ok {
			table = streams["1Table"]
		}
	}
	if table == nil {
		return nil, ErrNoPieceTable
	}
	tableStream, err := readAll(ole.OpenFile(table, root))
	if err != nil {
		return nil, err
	}

	text, err := extractText(stream, tableStream, fib)
	if err != nil {
		return nil, err
	}
	return &Document{text: text}, nil
}

// Close releases the file of a document opened by Open.
func (d *Document) Close() error {
	if d.closer == nil {
		return nil
	}
	err := d.closer.Close()
	d.closer = nil
	return err
}

// String returns the text of the document, with one line per paragraph and one
// tab between the cells of a table row.
func (d *Document) String() string {
	return d.text
}

// readAll drains a stream, which is read through a File with an unknown length,
// into memory. A document has to be addressable by byte offset, so the bytes are
// kept as a whole.
func readAll(reader io.ReadSeeker) ([]byte, error) {
	if _, err := reader.Seek(0, io.SeekStart); err != nil {
		return nil, err
	}
	return io.ReadAll(reader)
}
