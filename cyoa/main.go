package main

import (
	"embed"
	"flag"
	"fmt"
	"html/template"
	"net/http"
	"os"

	"github.com/Pascal-Adrian/gophercises/cyoa/internal/runner"
	"github.com/Pascal-Adrian/gophercises/cyoa/internal/story"
)

//go:embed internal/templates/*.gohtml
var files embed.FS

var tmpl = template.Must(template.ParseFS(
	files,
	"internal/templates/index.gohtml",
	"internal/templates/error.gohtml",
))

func main() {
	pathname := flag.String("filepath", "gopher.json", "filepath to the JSON file with the story")

	flag.Parse()

	s, err := story.CreateFromJSON(*pathname)

	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}

	mux := http.NewServeMux()

	wr := runner.HTTPRunner{Story: s, Template: tmpl}

	mux.Handle("/", wr)

	fmt.Println("Starting the server on :8080")
	err = http.ListenAndServe(":8080", mux)

	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
