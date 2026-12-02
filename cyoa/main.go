package main

import (
	"bufio"
	"embed"
	"errors"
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

var validModes = []string{"web", "console"}

func run() (int, error) {
	pathname := flag.String("filepath", "gopher.json", "filepath to the JSON file with the story")
	mode := flag.String("mode", "web", "the mode of running the app web/console")

	flag.Parse()

	if slices.Index(validModes, *mode) == -1 {
		return 2, errors.New("invalid mode")
	}

	s, err := story.CreateFromJSON(*pathname)

	if err != nil {
		return 2, err
	}

	err = s.Validate()

	if err != nil {
		return 2, err
	}

	start, err := s.GetStart()

	if err != nil {
		return 2, err
	}

	if *mode == "console" {
		cr := runner.ConsoleRunner{
			Story:    s,
			Template: tmpl,
			Writer:   os.Stdout,
			Reader:   bufio.NewReader(os.Stdin),
			Start:    start,
		}

		err = cr.Run()

	} else {
		mux := http.NewServeMux()

		wr := runner.HTTPRunner{
			Story:             s,
			Template:          gohtml,
			ArcTemplateName:   "index.gohtml",
			ErrorTemplateName: "error.gohtml",
			Start:             start,
		}

		mux.Handle("/", wr)

		fmt.Println("Starting the server on :8080")
		err = http.ListenAndServe(":8080", mux)
	}

	if err != nil {
		return 1, err
	}

	return 0, nil
}

func main() {
	code, err := run()

	if err != nil {
		fmt.Fprintln(os.Stderr, err)
	}

	os.Exit(code)
}
