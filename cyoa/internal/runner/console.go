package runner

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"strconv"
	"strings"
	"text/template"

	"github.com/Pascal-Adrian/gophercises/cyoa/internal/story"
)

type ConsoleRunner struct {
	Story    story.Story
	Template *template.Template
	Writer   io.Writer
	Reader   *bufio.Reader
	Start    string
}

func (rn ConsoleRunner) render(name string, data any) error {
	buf := &bytes.Buffer{}

	if err := rn.Template.ExecuteTemplate(buf, name, data); err != nil {
		return err
	}

	if _, err := buf.WriteTo(rn.Writer); err != nil {
		return err
	}

	return nil
}

func (rn ConsoleRunner) scanNumber(maxVal int) (int, error) {
	for {
		input, err := rn.Reader.ReadString('\n')

		if err != nil {
			return -1, err
		}

		input = strings.TrimSpace(input)

		number, err := strconv.Atoi(input)

		if err != nil || number < 0 || number >= maxVal {
			fmt.Fprintf(rn.Writer, "Not a valid option, please try again: ")
			continue
		}

		return number, nil
	}
}

func (rn ConsoleRunner) Run() error {
	currentArc := rn.Start

	for {
		arc, err := rn.Story.GetArc(currentArc)

		if err != nil {
			return err
		}

		err = rn.render("arc.tmpl", arc)

		if err != nil {
			return err
		}

		if len(arc.Options) == 0 {
			break
		}

		fmt.Fprint(rn.Writer, "\nEnter option number: ")
		number, err := rn.scanNumber(len(arc.Options))

		if err != nil {
			return err
		}

		option := arc.Options[number]

		currentArc = option.Arc
	}

	return nil
}
