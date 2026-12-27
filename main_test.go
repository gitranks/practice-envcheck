package main

import (
	"bytes"
	"strings"
	"testing"
)

func runIt(args ...string) (int, string, string) {
	var out, errs bytes.Buffer
	code := run(args, &out, &errs)
	return code, out.String(), errs.String()
}

func TestAFileThatIsFine(t *testing.T) {
	code, out, _ := runIt("-example", "testdata/example.env", "testdata/good.env")
	if want := "testdata/good.env: 3 variables, no problems\n"; code != 0 || out != want {
		t.Errorf("got %d and %q, want 0 and %q", code, out, want)
	}
}

func TestAFileWithProblems(t *testing.T) {
	code, out, _ := runIt("-example", "testdata/example.env", "testdata/bad.env")
	if code != 1 {
		t.Errorf("exit code: got %d, want 1", code)
	}
	for _, want := range []string{`there is no = in "HOST"`, "PORT is set again", "HOST is missing"} {
		if !strings.Contains(out, want) {
			t.Errorf("the output does not say %q:\n%s", want, out)
		}
	}
}

func TestWhatCannotBeChecked(t *testing.T) {
	for _, args := range [][]string{{}, {"a.env", "b.env"}, {"-loud", "a.env"}, {"testdata/nosuch.env"}} {
		if code, out, errs := runIt(args...); code != 2 || out != "" || errs == "" {
			t.Errorf("%q: got %d, %q and %q", args, code, out, errs)
		}
	}
}
