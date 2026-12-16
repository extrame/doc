// Command doc2txt writes the text of a Word 97-2003 document to standard
// output, one line per paragraph and one tab between the cells of a table row.
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/extrame/doc"
)

func main() {
	charset := flag.String("charset", "utf-8", "charset of the stream names inside the compound file")
	flag.Usage = func() {
		fmt.Fprintf(flag.CommandLine.Output(), "usage: doc2txt [flags] file.doc\n")
		flag.PrintDefaults()
	}
	flag.Parse()
	if flag.NArg() != 1 {
		flag.Usage()
		os.Exit(2)
	}

	text, err := convert(flag.Arg(0), *charset)
	if err != nil {
		fmt.Fprintf(os.Stderr, "doc2txt: %v\n", err)
		os.Exit(1)
	}
	if _, err := os.Stdout.WriteString(text); err != nil {
		fmt.Fprintf(os.Stderr, "doc2txt: %v\n", err)
		os.Exit(1)
	}
}

// convert reads the text of the document at path.
func convert(path, charset string) (string, error) {
	document, err := doc.Open(path, charset)
	if err != nil {
		return "", err
	}
	defer document.Close()
	return document.String(), nil
}
