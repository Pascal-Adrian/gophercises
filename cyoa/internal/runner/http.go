package runner

import (
	"bytes"
	"fmt"
	"html/template"
	"net/http"
	"strings"

	"github.com/Pascal-Adrian/gophercises/cyoa/internal/story"
)

type HTTPRunner struct {
	Story             story.Story
	Template          *template.Template
	ArcTemplateName   string
	ErrorTemplateName string
	Start             string
}

type HTTPError struct {
	Status int
	Msg    string
}

func (rn HTTPRunner) render(w http.ResponseWriter, name string, data any) {
	buf := &bytes.Buffer{}

	if err := rn.Template.ExecuteTemplate(buf, name, data); err != nil {
		fmt.Println(err)
		rn.renderError(w, "Something Went Wrong", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	buf.WriteTo(w)
}

func (rn HTTPRunner) renderError(w http.ResponseWriter, message string, status int) {
	buf := &bytes.Buffer{}

	if err := rn.Template.ExecuteTemplate(buf, rn.ErrorTemplateName, HTTPError{Status: status, Msg: message}); err != nil {
		fmt.Println(err)
		http.Error(w, "Something Went Terribly Wrong", status)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if _, err := buf.WriteTo(w); err != nil {
		fmt.Println(err)
	}
}

func (rn HTTPRunner) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path
	fmt.Printf("%s %q\n", r.Method, path)
	arc := strings.Trim(path, "/")

	if arc == "" {
		arc = rn.Start
	}

	arcObj, err := rn.Story.GetArc(arc)

	if err != nil {
		fmt.Println(err)
		rn.renderError(w, "Arc Not Found", http.StatusNotFound)
		return
	}

	rn.render(w, rn.ArcTemplateName, arcObj)
}
