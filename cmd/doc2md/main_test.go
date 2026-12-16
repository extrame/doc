package main

import "testing"

// A paragraph becomes its own block, and the run of table rows that follows it
// becomes one table whose first row is the header.
func TestToMarkdownWritesParagraphsAndTable(t *testing.T) {
	text := "Heading\n\nA1\tB1\nA2\tB2\n"

	const want = "Heading\n\n| A1 | B1 |\n| --- | --- |\n| A2 | B2 |\n"
	if got := toMarkdown(text); got != want {
		t.Errorf("markdown = %q, want %q", got, want)
	}
}

// A cell that holds a pipe must not end its column, and a short row is padded to
// the width of the table.
func TestToMarkdownEscapesPipesAndPadsRows(t *testing.T) {
	text := "a|b\tb\tc\nd\t\n"

	const want = "| a\\|b | b | c |\n| --- | --- | --- |\n| d |  |  |\n"
	if got := toMarkdown(text); got != want {
		t.Errorf("markdown = %q, want %q", got, want)
	}
}

// The sample document is a heading, two paragraphs and a table, and the table of
// its text is written as one table.
func TestConvertSample(t *testing.T) {
	const want = "Quarterly Report\n\n" +
		"First paragraph with bold and italic text.\n\n" +
		"中文段落：你好，世界。\n\n" +
		"| A1 | B1 |\n| --- | --- |\n| A2 | B2 |\n\n" +
		"Last paragraph.\n"

	got, err := convert("../../testdata/sample.doc", "utf-8")
	if err != nil {
		t.Fatalf("convert: %v", err)
	}
	if got != want {
		t.Errorf("markdown = %q, want %q", got, want)
	}
}
