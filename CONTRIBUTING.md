# Contributing

Pull requests are welcome from anyone, and so is work done with AI tools.

- Fix one issue in one pull request, and add a test that fails without your change.
- Run `gofmt -l .`, `go vet ./...` and `go test ./...` first. They need no network and take a few seconds.
- Start the title of the pull request with its kind, as conventional commits do: `fix: `, `feat: `, `docs: ` or
  `test: `. For example: `fix: keep a # inside quotes`.
- Say in the pull request which issue it fixes, for example `Fixes #1`.
