# doc

[![Ko-fi](https://img.shields.io/badge/Ko--fi-Support%20me-ff5e5b?logo=ko-fi&logoColor=white)](https://ko-fi.com/extrame)

Read the text of Word 97-2003 binary documents (`.doc`) in pure Go.

A `.doc` file is an OLE2 compound file whose `WordDocument` stream carries a
file information block and a piece table. The piece table maps character
positions to the bytes of the stream, so the text is assembled by walking it in
order. This package reads that container with
[ole2](https://github.com/extrame/ole2) and interprets the text part of the
document; it does not interpret formatting.

```go
document, err := doc.Open("in.doc", "utf-8")
if err != nil {
	return err
}
defer document.Close()

fmt.Print(document.String())
```

`Open` owns the file it opens, `OpenReader` leaves the reader to the caller. The
second argument is the charset of the stream names inside the compound file and
can be left empty for `utf-8`.

`document.String()` returns the text of the main document: one line per
paragraph, one tab between the cells of a table row and one line per table row.

# Commands

Both commands are installed from `cmd/`:

```
go install github.com/extrame/doc/cmd/doc2txt@latest
go install github.com/extrame/doc/cmd/doc2md@latest
```

`doc2txt` writes the text of a document:

```
doc2txt report.doc > report.txt
```

`doc2md` writes it as Markdown, with a table for every run of table rows:

```
doc2md -o report.md report.doc
```

```
Quarterly Report

First paragraph with bold and italic text.

| A1 | B1 |
| --- | --- |
| A2 | B2 |

Last paragraph.
```

# What is read

* The text of the main document, in the order it appears. Both character widths
  of the piece table are decoded: single byte Windows-1252 runs and UTF-16 runs.
* The structure the text marks itself: a paragraph end (`\r`), a cell end and a
  row end (`\x07`), a line break, a page break and a field. Of a field only the
  result is kept, the instruction is dropped.

# Known limitations

* Word 6 and Word 95 documents are rejected: their file information block has a
  different layout.
* Encrypted documents are rejected instead of being decrypted.
* Character and paragraph formatting is not interpreted, so bold, italic,
  heading levels, lists and alignment are not part of the output. Only the text
  and the structure its control characters mark are.
* Headers, footers, footnotes, comments and text boxes are not part of the main
  text and are not returned.
* A Markdown table needs a header row. `doc2md` uses the first row of a table for
  it, because a Word table does not mark a header of its own.

# Test data

`testdata/sample.doc` is a small document with a heading, two paragraphs, a
table and Chinese text, written by `textutil` from an HTML file. `go test`
compares the text this package extracts with the text the document holds.

# License

Apache License 2.0, the same license as the rest of the `extrame` packages.