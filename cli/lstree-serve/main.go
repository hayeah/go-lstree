package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/hayeah/go-lstree"
)

func main() {
	bind := flag.String("bind", "0.0.0.0:8080", "Address to bind")
	flag.Parse()

	if flag.NArg() < 1 {
		fmt.Fprintf(os.Stderr, "Usage: lstree-serve [flags] <root>\n\n")
		fmt.Fprintf(os.Stderr, "Serve a directory over HTTP with static files and __tree__ metadata endpoint.\n\n")
		fmt.Fprintf(os.Stderr, "Flags:\n")
		flag.PrintDefaults()
		os.Exit(1)
	}

	root := flag.Arg(0)

	// Verify root exists
	info, err := os.Stat(root)
	if err != nil {
		log.Fatalf("error: %v", err)
	}
	if !info.IsDir() {
		log.Fatalf("error: %s is not a directory", root)
	}

	fsys := os.DirFS(root)
	handler := lstree.NewHTTPHandler(fsys)

	// Override with OS-level ignorer for better nested .gitignore support
	ignorer, err := lstree.NewIgnorer(root)
	if err == nil {
		handler.Ignorer = ignorer
	}

	log.Printf("serving %s on http://%s", root, *bind)
	log.Fatal(http.ListenAndServe(*bind, handler))
}
