package main

import (
	"fmt"
	"html/template"
	"net/http"
	"os"

	"github.com/Pascal-Adrian/gophercises/cyoa/internal/story"
)

func main() {
	stry, err := story.CreateFromJSON("gopher.json")

	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}

	mux := http.NewServeMux()

	tmpl := template.Must(template.ParseFiles("index.gohtml"))

	for path, arc := range stry.StoryLine {
		mux.HandleFunc("/"+path, func(w http.ResponseWriter, r *http.Request) {
			tmpl.Execute(w, arc)
		})
	}

	fmt.Println("Starting the server on :8080")
	err = http.ListenAndServe(":8080", mux)

	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
