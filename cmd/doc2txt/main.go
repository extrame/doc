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

	document, err := doc.Open(flag.Arg(0), *charset)
	if err != nil {
		fmt.Fprintf(os.Stderr, "doc2txt: %v\n", err)
		os.Exit(1)
	}
	defer document.Close()

	if _, err := os.Stdout.WriteString(document.String()); err != nil {
		fmt.Fprintf(os.Stderr, "doc2txt: %v\n", err)
		os.Exit(1)
	}
}
