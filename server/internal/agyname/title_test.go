package agyname

import (
	"strings"
	"testing"
)

func TestParseTitle(t *testing.T) {
	for _, tc := range []struct{ text, want string }{
		{`title: "立体维基leader"`, "立体维基leader"},
		{`title: "a | b - c*"`, "a | b - c*"},
		{`title: "\"q\" \\ \n \t \141 \x62 \u4e2d \U0001f680"`, "\"q\" \\ \n \t a b 中 🚀"},
		{`title:""`, ""},
	} {
		got, err := parseTitle([]byte(tc.text))
		if err != nil || got != tc.want {
			t.Errorf("%q: got %q, %v; want %q", tc.text, got, err, tc.want)
		}
	}
}
func TestInvalidTitleFailsClosed(t *testing.T) {
	for _, text := range []string{"", `title:"one" title:"two"`, `title:"one" other:1`, `title:'one'`, `title: "\q"`, `title: "\uD800"`, "title:\"\xff\"", `title:"unterminated`, `title:"` + strings.Repeat("a", maxTitleBytes) + `"`} {
		if value, err := parseTitle([]byte(text)); err == nil {
			t.Errorf("accepted %q as %q", text, value)
		}
	}
}
func FuzzParseTitle(f *testing.F) {
	f.Add([]byte(`title:"项目"`))
	f.Add([]byte(`title:"\000\377"`))
	f.Fuzz(func(t *testing.T, input []byte) { _, _ = parseTitle(input) })
}
