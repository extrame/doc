// Command doc2md writes a Word 97-2003 document as Markdown: one paragraph per
// line and one table per run of table rows.
//
// The text of a document marks a table with the cell marks of its rows, which is
// what this command follows. Character formatting is not part of the text, so
// bold and italic runs are written as plain text.
package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/extrame/doc"
)

func main() {
	charset := flag.String("charset", "utf-8", "charset of the stream names inside the compound file")
	output := flag.String("o", "", "write to this file instead of standard output")
	flag.Usage = func() {
		fmt.Fprintf(flag.CommandLine.Output(), "usage: doc2md [flags] file.doc\n")
		flag.PrintDefaults()
	}
	flag.Parse()
	if flag.NArg() != 1 {
		flag.Usage()
		os.Exit(2)
	}

	markdown, err := convert(flag.Arg(0), *charset)
	if err != nil {
		fmt.Fprintf(os.Stderr, "doc2md: %v\n", err)
		os.Exit(1)
	}
	if *output == "" {
		if _, err := os.Stdout.WriteString(markdown); err != nil {
			fmt.Fprintf(os.Stderr, "doc2md: %v\n", err)
			os.Exit(1)
		}
		return
	}
	if err := os.WriteFile(*output, []byte(markdown), 0o644); err != nil {
		fmt.Fprintf(os.Stderr, "doc2md: %v\n", err)
		os.Exit(1)
	}
}

// convert reads the document at path and returns it as Markdown.
func convert(path, charset string) (string, error) {
	document, err := doc.Open(path, charset)
	if err != nil {
		return "", err
	}
	defer document.Close()
	return toMarkdown(document.String()), nil
}

// toMarkdown turns the text of a document into Markdown. A line holding a tab is
// a table row, and a run of such lines becomes one table whose first row is the
// header, because Markdown has no table without one.
func toMarkdown(text string) string {
	lines := strings.Split(text, "\n")
	var b strings.Builder
	for i := 0; i < len(lines); {
		if strings.Contains(lines[i], "\t") {
			var rows [][]string
			for i < len(lines) && strings.Contains(lines[i], "\t") {
				rows = append(rows, strings.Split(lines[i], "\t"))
				i++
			}
			writeTable(&b, rows)
			continue
		}
		if line := strings.TrimSpace(lines[i]); line != "" {
			b.WriteString(line)
			b.WriteString("\n\n")
		}
		i++
	}
	return strings.TrimRight(b.String(), "\n") + "\n"
}

// writeTable writes the rows as a Markdown table, padding the shorter rows so
// every row has the width of the widest one.
func writeTable(b *strings.Builder, rows [][]string) {
	width := 0
	for _, row := range rows {
		if len(row) > width {
			width = len(row)
		}
	}
	for i, row := range rows {
		b.WriteString("|")
		for c := 0; c < width; c++ {
			b.WriteString(" ")
			if c < len(row) {
				b.WriteString(escapeCell(row[c]))
			}
			b.WriteString(" |")
		}
		b.WriteString("\n")
		if i == 0 {
			b.WriteString("|")
			for c := 0; c < width; c++ {
				b.WriteString(" --- |")
			}
			b.WriteString("\n")
		}
	}
	b.WriteString("\n")
}

// escapeCell keeps the text of a cell from ending the column it is written in.
func escapeCell(text string) string {
	return strings.ReplaceAll(strings.TrimSpace(text), "|", "\\|")
}
