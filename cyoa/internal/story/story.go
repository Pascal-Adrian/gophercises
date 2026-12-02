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
	Start   bool     `json:"start"`
}

type Story map[string]Arc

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

	start, err := s.GetStart()

	if err != nil {
		errs = append(errs, err)
	} else {
		if _, err := s.GetArc(start); err != nil {
			errs = append(errs, err)
		}
	}

	return errors.Join(errs...)
}

func (s Story) GetArc(arc string) (Arc, error) {
	a, ok := s[arc]

	if !ok {
		return Arc{}, fmt.Errorf("arc %q not found", arc)
	}

	return a, nil
}

func (s Story) GetStart() (string, error) {
	var starts []string

	for key, arc := range s {
		if arc.Start {
			starts = append(starts, key)
		}
	}

	if len(starts) > 1 {
		return "", errors.New("more than one start arc")
	}

	if len(starts) == 0 {
		return "intro", nil
	}

	return starts[0], nil
}
