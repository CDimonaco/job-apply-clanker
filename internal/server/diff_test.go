package server

import (
	"reflect"
	"testing"
)

func lines(ops ...string) []diffLine {
	var out []diffLine
	for _, o := range ops {
		out = append(out, diffLine{Op: rune(o[0]), Text: o[1:]})
	}
	return out
}

func TestLineDiff(t *testing.T) {
	tests := []struct {
		name string
		a, b []string
		want []diffLine
	}{
		{"identical", []string{"a", "b"}, []string{"a", "b"}, lines(" a", " b")},
		{"added", []string{"a", "c"}, []string{"a", "b", "c"}, lines(" a", "+b", " c")},
		{"removed", []string{"a", "b", "c"}, []string{"a", "c"}, lines(" a", "-b", " c")},
		{"changed", []string{"a", "b", "c"}, []string{"a", "x", "c"}, lines(" a", "-b", "+x", " c")},
		{"trailing spaces ignored", []string{"a  ", "b"}, []string{"a", "b\t"}, lines(" a", " b")},
		{"crlf ignored", []string{"a\r", "b"}, []string{"a", "b"}, lines(" a", " b")},
		{"empty base", nil, []string{"a", "b"}, lines("+a", "+b")},
		{"empty tailored", []string{"a"}, nil, lines("-a")},
		{"both empty", nil, nil, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := lineDiff(tt.a, tt.b); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %v\nwant %v", got, tt.want)
			}
		})
	}
}

func TestLineDiffText(t *testing.T) {
	got := diffText("one\r\ntwo\r\n", "one\ntwo\nthree\n")
	if want := lines(" one", " two", "+three"); !reflect.DeepEqual(got, want) {
		t.Errorf("got %v want %v", got, want)
	}
}
