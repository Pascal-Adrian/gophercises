package story

import (
	"encoding/json"
	"errors"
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

type StoryLine map[string]Arc

type Story struct {
	StoryLine StoryLine
}

var ErrArcNotFound = errors.New("no such arc found")

func CreateFromJSON(path string) (*Story, error) {
	file, err := os.ReadFile(path)

	if err != nil {
		return nil, err
	}

	var storyLine StoryLine

	err = json.Unmarshal(file, &storyLine)

	if err != nil {
		return nil, err
	}

	story := Story{StoryLine: storyLine}

	return &story, nil
}

func (s *Story) GetArc(arc string) (Arc, error) {
	a, ok := s.StoryLine[arc]

	if !ok {
		return Arc{}, ErrArcNotFound
	}

	return a, nil
}
