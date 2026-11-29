package main

import (
	"embed"
	"fmt"
	"html/template"
	"net/http"
	"os"
	"strings"

	"github.com/Pascal-Adrian/gophercises/cyoa/internal/story"
)

//go:embed internal/templates/*.gohtml
var files embed.FS

var tmpl = template.Must(template.ParseFS(
	files,
	"internal/templates/index.gohtml",
	"internal/templates/not-found.gohtml",
))

func handleExecuteError(err error) {
	if err != nil {
		fmt.Println(err)
	}
}

func main() {
	stry, err := story.CreateFromJSON("gopher.json")

	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}

	mux := http.NewServeMux()

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		arc := strings.TrimPrefix(r.URL.Path, "/")

		if arc == "" {
			arc = "intro"
		}

		arcObj, err := stry.GetArc(arc)

		if err != nil {
			fmt.Println(err)
			w.WriteHeader(http.StatusNotFound)
			err = tmpl.ExecuteTemplate(w, "not-found.gohtml", nil)
			handleExecuteError(err)
			return
		}

		err = tmpl.ExecuteTemplate(w, "index.gohtml", arcObj)
		handleExecuteError(err)
	})

	fmt.Println("Starting the server on :8080")
	err = http.ListenAndServe(":8080", mux)

	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
