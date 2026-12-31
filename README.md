# practice-envcheck

**This is a practice project of [GitRanks](https://gitranks.com). It is used to try GitRanks Contribute, and its
issues are real but small.** Most pull requests are closed after two days so that the next person can work on the same
issue.

A command that says what is wrong with a `.env` file: lines that cannot be read, names that are set twice, and names
that differ from an example file.

```
$ go run . -example testdata/example.env testdata/good.env
testdata/good.env: 3 variables, no problems
```

## Use

It needs Go 1.23 or newer and nothing else. `go install github.com/gitranks/practice-envcheck@latest` installs it, or
clone it and run it as above.

| Option | What it does |
| --- | --- |
| `-example <file>` | Also says which names of the example are missing, and which the example does not have |

## Exit status

- `0`: the file has no problems. A successful `-help` request also exits with `0`.
- `1`: the file was read and has at least one problem, reported on standard output.
- `2`: the check could not be made, because an option is wrong or a file cannot be read. The reason is reported on
  standard error.

A build script can stop when the check finds problems or cannot be made:

```sh
practice-envcheck -example .env.example .env || exit 1
```

What the file can hold:

- `NAME=value`, with spaces around the name and the value left out;
- a value in single or double quotes, which keeps the spaces inside them;
- a comment: a line that starts with `#`, or a `#` after a space behind a value.

From code, `envfile.Parse` reads the text of a file, and `envfile.Duplicates` and `envfile.Compare` check what it found.

## Work on it

`go test ./...` runs the tests. See [CONTRIBUTING.md](CONTRIBUTING.md) before you open a pull request.

## License

MIT
