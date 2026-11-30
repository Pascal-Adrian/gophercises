package runner

import (
	"bytes"
	"fmt"
	"html/template"
	"net/http"
	"strings"

	"github.com/Pascal-Adrian/gophercises/cyoa/internal/story"
)

type Runner struct {
	Story *story.Story
}

type HTTPRunner struct {
	Runner
	Template *template.Template
}

type HTTPError struct {
	Status int
	Msg    string
}

func (rn HTTPRunner) render(w http.ResponseWriter, name string, data any) {
	buf := &bytes.Buffer{}

	if err := rn.Template.ExecuteTemplate(buf, name, data); err != nil {
		rn.renderError(w, "Something Went Wrong", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	buf.WriteTo(w)
}

func (rn HTTPRunner) renderError(w http.ResponseWriter, message string, status int) {
	buf := &bytes.Buffer{}

	if err := rn.Template.ExecuteTemplate(buf, "error.gohtml", HTTPError{Status: status, Msg: message}); err != nil {
		fmt.Println(err)
		http.Error(w, "Something Went Terribly Wrong", status)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	buf.WriteTo(w)
}

func (rn HTTPRunner) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path
	fmt.Printf("%s %q\n", r.Method, path)
	arc := strings.TrimPrefix(path, "/")

	if arc == "" {
		arc = "intro"
	}

	arcObj, err := rn.Story.GetArc(arc)

	if err != nil {
		fmt.Println(err)
		rn.renderError(w, "Arc Not Found", http.StatusNotFound)
		return
	}

	rn.render(w, "index.gohtml", arcObj)
}
