// Package importer turns the markdown tracker table into job files.
package importer

import (
	"bufio"
	"bytes"
	"fmt"
	"slices"
	"strings"
)

// Columns is the header the tracker table must have, in order.
var Columns = []string{"Azienda", "Fonte", "Ruolo", "Dove", "IT", "Range", "Link", "STATUS", "Note"}

// Row is one tracker row, cells in the order of Columns.
type Row struct {
	Line  int
	Cells []string
}

func (r Row) cell(name string) string { return r.Cells[slices.Index(Columns, name)] }

// ParseTable finds the first table whose header is Columns and returns its
// rows. Any malformed row is an error, so the caller can refuse to write.
func ParseTable(data []byte) ([]Row, error) {
	sc := bufio.NewScanner(bytes.NewReader(data))
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	var (
		rows   []Row
		line   int
		inside bool
	)
	for sc.Scan() {
		line++
		text := strings.TrimSpace(sc.Text())
		isRow := strings.HasPrefix(text, "|")
		if !inside {
			if isRow && slices.Equal(splitRow(text), Columns) {
				inside = true
				if !sc.Scan() {
					return nil, fmt.Errorf("line %d: header without separator row", line)
				}
				line++
				if sep := strings.TrimSpace(sc.Text()); !isSeparator(sep, len(Columns)) {
					return nil, fmt.Errorf("line %d: expected the separator row after the header", line)
				}
			}
			continue
		}
		if !isRow {
			break
		}
		cells := splitRow(text)
		if len(cells) != len(Columns) {
			return nil, fmt.Errorf("line %d: row has %d cells, header has %d", line, len(cells), len(Columns))
		}
		rows = append(rows, Row{Line: line, Cells: cells})
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	if !inside {
		return nil, fmt.Errorf("no table with columns %s", strings.Join(Columns, " | "))
	}
	return rows, nil
}

func splitRow(line string) []string {
	line = strings.TrimSuffix(strings.TrimPrefix(line, "|"), "|")
	cells := strings.Split(line, "|")
	for i := range cells {
		cells[i] = strings.TrimSpace(cells[i])
	}
	return cells
}

func isSeparator(line string, n int) bool {
	cells := splitRow(line)
	if len(cells) != n {
		return false
	}
	for _, c := range cells {
		if strings.Trim(c, ":-") != "" || !strings.Contains(c, "-") {
			return false
		}
	}
	return true
}
