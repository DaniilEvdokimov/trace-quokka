# Contributing

Use Go 1.23 or newer. Keep fixtures synthetic and free of personal data.
Run these checks from the repository root before opening a pull request.

```sh
gofmt -l cmd internal testdata/shop
go test -count=1 ./...
go vet ./...
go -C testdata/shop test -count=1 ./...
```

Run `go test -race ./...` on supported platforms. Use `go test -short ./...`
to skip the real Go module experiment during development. The shop is a nested
module, so the root package pattern excludes its packages.

Include a regression test for changes to freshness rules. Explain any change
to the expected CLI output in the pull request.
