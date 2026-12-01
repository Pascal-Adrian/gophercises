package story

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
)

type Option struct {
	Text string `json:"text"`
	Arc  string `json:"arc"`
}

type Arc struct {
	Title   string   `json:"title"`
	Story   []string `json:"story"`
	Options []Option `json:"options"`
}

type Story map[string]Arc

var ErrArcNotFound = errors.New("no such arc found")

func CreateFromJSON(path string) (Story, error) {
	file, err := os.ReadFile(path)

	if err != nil {
		return nil, err
	}

	var story Story

	err = json.Unmarshal(file, &story)

	if err != nil {
		return nil, err
	}

	return story, nil
}

func (s Story) Validate() error {
	var errs []error

	for key, arc := range s {
		for i, opt := range arc.Options {
			if _, ok := s[opt.Arc]; !ok {
				errs = append(errs, fmt.Errorf(
					"arc %q, option %d (%q): unknown arc %q",
					key, i, opt.Text, opt.Arc,
				))
			}
		}
	}

	return errors.Join(errs...)
}

func (s Story) GetArc(arc string) (Arc, error) {
	a, ok := s[arc]

	if !ok {
		return Arc{}, ErrArcNotFound
	}

	return a, nil
}
