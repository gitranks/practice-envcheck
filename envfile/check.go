package envfile

import (
	"fmt"
	"sort"
)

// Duplicates finds the names that are set more than once. The last one wins when the file is loaded, so the earlier
// ones are easy to miss.
func Duplicates(entries []Entry) []Problem {
	var problems []Problem
	first := map[string]int{}
	for _, entry := range entries {
		if line, seen := first[entry.Name]; seen {
			problems = append(problems, Problem{line, fmt.Sprintf("%s is set again, first on line %d", entry.Name, line)})
			continue
		}
		first[entry.Name] = entry.Line
	}
	return problems
}

// Compare says what differs between a file and the example that lists what it should have: the names that are missing,
// then the names the example does not know, each in alphabetical order.
func Compare(entries, example []Entry) []Problem {
	has, wants := names(entries), names(example)
	var problems []Problem
	for _, name := range missingFrom(has, wants) {
		problems = append(problems, Problem{Message: name + " is missing"})
	}
	for _, name := range missingFrom(wants, has) {
		problems = append(problems, Problem{Message: name + " is not in the example"})
	}
	return problems
}

func names(entries []Entry) map[string]bool {
	set := map[string]bool{}
	for _, entry := range entries {
		set[entry.Name] = true
	}
	return set
}

// missingFrom answers what is in wanted and not in set, in alphabetical order.
func missingFrom(set, wanted map[string]bool) []string {
	var missing []string
	for name := range wanted {
		if !set[name] {
			missing = append(missing, name)
		}
	}
	sort.Strings(missing)
	return missing
}
