package envfile

import (
	"reflect"
	"testing"
)

func TestParse(t *testing.T) {
	text := "# the server\nHOST=localhost\nPORT = 8080\n\nNAME=\"my app\" # shown to people\nEMPTY=\nQUOTE='a \"b\"'\n"
	entries, problems := Parse(text)
	want := []Entry{
		{"HOST", "localhost", 2},
		{"PORT", "8080", 3},
		{"NAME", "my app", 5},
		{"EMPTY", "", 6},
		{"QUOTE", `a "b"`, 7},
	}
	if !reflect.DeepEqual(entries, want) {
		t.Errorf("entries: got %v, want %v", entries, want)
	}
	if len(problems) != 0 {
		t.Errorf("problems: got %v, want none", problems)
	}
}

func TestParseKeepsAHashThatStartsNoComment(t *testing.T) {
	entries, _ := Parse("COLOR=#ff0000\nCHANNEL=team#1\n")
	want := []Entry{{"COLOR", "#ff0000", 1}, {"CHANNEL", "team#1", 2}}
	if !reflect.DeepEqual(entries, want) {
		t.Errorf("got %v, want %v", entries, want)
	}
}

func TestParseGoesOnAfterAProblem(t *testing.T) {
	entries, problems := Parse("HOST\n2FAST=yes\nNAME=\"open\nPORT=1\n")
	if want := []Entry{{"PORT", "1", 4}}; !reflect.DeepEqual(entries, want) {
		t.Errorf("entries: got %v, want %v", entries, want)
	}
	var got []string
	for _, problem := range problems {
		got = append(got, problem.String())
	}
	want := []string{
		`line 1: there is no = in "HOST"`,
		`line 2: "2FAST" is not a name of a variable`,
		"line 3: NAME: the quote is never closed",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("problems: got %q, want %q", got, want)
	}
}
