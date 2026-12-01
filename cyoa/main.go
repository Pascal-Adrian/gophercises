package main

import (
	"embed"
	"flag"
	"fmt"
	html "html/template"
	"net/http"
	"os"
	"slices"
	text "text/template"

	"github.com/Pascal-Adrian/gophercises/cyoa/internal/runner"
	"github.com/Pascal-Adrian/gophercises/cyoa/internal/story"
)

//go:embed internal/templates
var files embed.FS

var gohtml = html.Must(html.ParseFS(
	files,
	"internal/templates/index.gohtml",
	"internal/templates/error.gohtml",
))

var tmpl = text.Must(text.ParseFS(
	files,
	"internal/templates/arc.tmpl",
))

var ValidModes = []string{"web", "console"}

func main() {
	pathname := flag.String("filepath", "gopher.json", "filepath to the JSON file with the story")
	mode := flag.String("mode", "web", "the mode of running the app web/console")

	flag.Parse()

	s, err := story.CreateFromJSON(*pathname)

	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}

	err = s.Validate()

	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}

	if slices.Index(ValidModes, *mode) == -1 {
		fmt.Println("Not a valid mode, running in default (web) mode")
	}

	if *mode == "console" {
		cr := runner.ConsoleRunner{Story: s, Template: tmpl, Writer: os.Stdout, Reader: os.Stdin}

		err = cr.Run()
	} else {
		mux := http.NewServeMux()

		wr := runner.HTTPRunner{Story: s, Template: gohtml}

		mux.Handle("/", wr)

		fmt.Println("Starting the server on :8080")
		err = http.ListenAndServe(":8080", mux)
	}

	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
