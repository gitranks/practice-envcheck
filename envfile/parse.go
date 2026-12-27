// Package envfile reads .env files and says what is wrong with them.
package envfile

import (
	"fmt"
	"regexp"
	"strings"
)

// Entry is one variable of a file.
type Entry struct {
	Name  string
	Value string
	// Line is where the entry stands, counted from 1.
	Line int
}

// Problem is something a person should look at.
type Problem struct {
	// Line is where the problem is, counted from 1; 0 when it is about the whole file.
	Line    int
	Message string
}

func (p Problem) String() string {
	if p.Line == 0 {
		return p.Message
	}
	return fmt.Sprintf("line %d: %s", p.Line, p.Message)
}

var validName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// Parse reads the text of a .env file. It goes on after a line it cannot read, so that one run shows every problem.
func Parse(text string) ([]Entry, []Problem) {
	var entries []Entry
	var problems []Problem
	for i, line := range strings.Split(text, "\n") {
		number := i + 1
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		name, value, found := strings.Cut(line, "=")
		if !found {
			problems = append(problems, Problem{number, fmt.Sprintf("there is no = in %q", line)})
			continue
		}
		name = strings.TrimSpace(name)
		if !validName.MatchString(name) {
			problems = append(problems, Problem{number, fmt.Sprintf("%q is not a name of a variable", name)})
			continue
		}
		value, err := cleanValue(value)
		if err != nil {
			problems = append(problems, Problem{number, fmt.Sprintf("%s: %v", name, err)})
			continue
		}
		entries = append(entries, Entry{Name: name, Value: value, Line: number})
	}
	return entries, problems
}

// cleanValue takes a comment off the end of a value, then the quotes around it.
func cleanValue(value string) (string, error) {
	if at := strings.Index(value, " #"); at >= 0 {
		value = value[:at]
	}
	value = strings.TrimSpace(value)
	if value == "" {
		return "", nil
	}
	quote := value[0]
	if quote != '"' && quote != '\'' {
		return value, nil
	}
	if len(value) < 2 || value[len(value)-1] != quote {
		return "", fmt.Errorf("the quote is never closed")
	}
	return value[1 : len(value)-1], nil
}
