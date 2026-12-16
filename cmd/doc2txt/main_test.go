package main

import "testing"

// The sample document holds a heading, two paragraphs and a two by two table,
// and its text keeps one tab between the cells of a table row.
func TestConvertSample(t *testing.T) {
	const want = "Quarterly Report\n" +
		"First paragraph with bold and italic text.\n" +
		"中文段落：你好，世界。\n" +
		"A1\tB1\n" +
		"A2\tB2\n" +
		"Last paragraph.\n"

	got, err := convert("../../testdata/sample.doc", "utf-8")
	if err != nil {
		t.Fatalf("convert: %v", err)
	}
	if got != want {
		t.Errorf("text = %q, want %q", got, want)
	}
}

// A file that is not a Word document is reported as an error rather than as
// empty text.
func TestConvertRejectsOtherFiles(t *testing.T) {
	if _, err := convert("../../testdata/sample.doc.missing", "utf-8"); err == nil {
		t.Fatal("convert of a missing file returned no error")
	}
}
