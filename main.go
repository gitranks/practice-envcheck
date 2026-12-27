// The command practice-envcheck says what is wrong with a .env file.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/gitranks/practice-envcheck/envfile"
)

const usage = `Usage: practice-envcheck [options] <file>

Says what is wrong with a .env file: lines that cannot be read and names that are set twice.

`

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run checks the file the arguments name. It answers 0 when the file is fine, 1 when it has problems, and 2 when the
// check could not be made.
func run(args []string, out, errs io.Writer) int {
	flags := flag.NewFlagSet("practice-envcheck", flag.ContinueOnError)
	flags.SetOutput(errs)
	flags.Usage = func() {
		fmt.Fprint(errs, usage)
		flags.PrintDefaults()
	}
	examplePath := flags.String("example", "", "a `file` with the names there should be, such as .env.example")
	if err := flags.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	if flags.NArg() != 1 {
		flags.Usage()
		return 2
	}

	path := flags.Arg(0)
	entries, problems, err := read(path)
	if err != nil {
		fmt.Fprintln(errs, err)
		return 2
	}
	problems = append(problems, envfile.Duplicates(entries)...)
	if *examplePath != "" {
		example, _, err := read(*examplePath)
		if err != nil {
			fmt.Fprintln(errs, err)
			return 2
		}
		problems = append(problems, envfile.Compare(entries, example)...)
	}

	for _, problem := range problems {
		fmt.Fprintf(out, "%s: %s\n", path, problem)
	}
	if len(problems) > 0 {
		return 1
	}
	fmt.Fprintf(out, "%s: %d variables, no problems\n", path, len(entries))
	return 0
}

func read(path string) ([]envfile.Entry, []envfile.Problem, error) {
	text, err := os.ReadFile(path)
	if err != nil {
		return nil, nil, err
	}
	entries, problems := envfile.Parse(string(text))
	return entries, problems, nil
}
