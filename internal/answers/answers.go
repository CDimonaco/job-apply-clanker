// Package answers is the format of applications/<id>/answers.yaml, shared by
// the CLI that checks it and the server that edits it.
package answers

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"
)

var kinds = []string{"text", "textarea", "choice", "multichoice", "boolean", "file"}

// Question is one form question with its answer. Answer is a string, or a
// []string for a multichoice.
type Question struct {
	ID       string   `yaml:"id"`
	Question string   `yaml:"question"`
	Kind     string   `yaml:"kind"`
	Options  []string `yaml:"options,omitempty,flow"`
	Required bool     `yaml:"required"`
	Answer   any      `yaml:"answer"`
	By       string   `yaml:"by"`
}

type rawQuestion struct {
	ID       string    `yaml:"id"`
	Question string    `yaml:"question"`
	Kind     string    `yaml:"kind"`
	Options  []string  `yaml:"options"`
	Required bool      `yaml:"required"`
	Answer   yaml.Node `yaml:"answer"`
	By       string    `yaml:"by"`
}

// Parse reads the file and normalizes every answer: scalars become strings
// (true is "Yes", false "No", null ""), a sequence of scalars a []string.
// Unknown keys are refused so a typo is caught before it is lost.
func Parse(data []byte) ([]Question, error) {
	var raw []rawQuestion
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(&raw); err != nil && !errors.Is(err, io.EOF) {
		return nil, err
	}
	var qs []Question
	seen := map[string]bool{}
	for i, r := range raw {
		switch {
		case r.ID == "":
			return nil, fmt.Errorf("question %d has no id", i+1)
		case seen[r.ID]:
			return nil, fmt.Errorf("question id %q is used twice", r.ID)
		case !slices.Contains(kinds, r.Kind):
			return nil, fmt.Errorf("question %s: kind %q is not one of %s", r.ID, r.Kind, strings.Join(kinds, ", "))
		}
		seen[r.ID] = true
		answer, err := normalize(&r.Answer)
		if err != nil {
			return nil, fmt.Errorf("question %s: %w", r.ID, err)
		}
		qs = append(qs, Question{r.ID, r.Question, r.Kind, r.Options, r.Required, answer, r.By})
	}
	return qs, nil
}

func normalize(n *yaml.Node) (any, error) {
	switch n.Kind {
	case 0:
		return "", nil
	case yaml.ScalarNode:
		return scalar(n), nil
	case yaml.SequenceNode:
		list := []string{}
		for _, item := range n.Content {
			if item.Kind != yaml.ScalarNode {
				return nil, errors.New("the answer list holds something that is not text")
			}
			list = append(list, scalar(item))
		}
		return list, nil
	}
	return nil, errors.New("the answer is neither text nor a list")
}

func scalar(n *yaml.Node) string {
	switch n.Tag {
	case "!!null":
		return ""
	case "!!bool":
		var b bool
		if n.Decode(&b) == nil {
			if b {
				return "Yes"
			}
			return "No"
		}
	}
	return n.Value
}

// Encode writes the questions in order, with options in flow style.
func Encode(qs []Question) ([]byte, error) {
	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(qs); err != nil {
		return nil, err
	}
	if err := enc.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// Version identifies the exact bytes of a file.
func Version(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// Problem says why the answer cannot be approved, or returns "".
func (q Question) Problem() string {
	if q.Kind == "file" {
		return ""
	}
	var values []string
	switch a := q.Answer.(type) {
	case []string:
		if q.Kind != "multichoice" {
			return "a list is not a valid answer to a single choice"
		}
		values = a
	case string:
		if strings.TrimSpace(a) != "" {
			values = []string{a}
		}
	}
	if len(values) == 0 {
		if q.Required {
			return "required answer missing"
		}
		return ""
	}
	if len(q.Options) > 0 && q.Kind != "text" && q.Kind != "textarea" {
		for _, v := range values {
			if !slices.Contains(q.Options, v) {
				return "answer is not one of the options"
			}
		}
	}
	return ""
}
