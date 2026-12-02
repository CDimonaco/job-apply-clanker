package job

import (
	"bytes"
	"errors"
	"fmt"

	"go.yaml.in/yaml/v3"
)

var delim = []byte("---\n")

// Parse splits a job file into its frontmatter and body. Unknown keys are
// an error, so they never get dropped silently by a later Encode.
func Parse(data []byte) (Job, string, error) {
	if !bytes.HasPrefix(data, delim) {
		return Job{}, "", errors.New("missing frontmatter: file must start with ---")
	}
	rest := data[len(delim):]
	if bytes.HasSuffix(rest, []byte("\n---")) {
		rest = append(rest[:len(rest):len(rest)], '\n')
	}
	var front, body []byte
	if bytes.HasPrefix(rest, delim) {
		front, body = nil, rest[len(delim):]
	} else {
		i := bytes.Index(rest, []byte("\n---\n"))
		if i < 0 {
			return Job{}, "", errors.New("missing frontmatter: no closing ---")
		}
		front, body = rest[:i+1], rest[i+len("\n---\n"):]
	}
	var j Job
	dec := yaml.NewDecoder(bytes.NewReader(front))
	dec.KnownFields(true)
	if err := dec.Decode(&j); err != nil {
		return Job{}, "", fmt.Errorf("frontmatter: %w", err)
	}
	return j, string(body), nil
}

// Encode writes the canonical form described in contracts/job-file.md.
func Encode(j Job, body string) ([]byte, error) {
	var buf bytes.Buffer
	buf.Write(delim)
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(j); err != nil {
		return nil, err
	}
	if err := enc.Close(); err != nil {
		return nil, err
	}
	buf.Write(delim)
	buf.WriteString(body)
	return buf.Bytes(), nil
}
