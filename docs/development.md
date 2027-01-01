# Development guide

## Set up

You need the version of [Go](https://go.dev/dl/) in `go.mod`, or any later one.

```sh
go run ./cmd/my-project Ada
```

## Checks

| Command | What it does |
| --- | --- |
| `go test ./...` | Tests |
| `go vet ./...` | Suspicious code |
| `golangci-lint run` | Lint and format, with [golangci-lint](https://golangci-lint.run/) 2 |

Before opening a pull request, run them all:

```sh
go vet ./... && go test ./... && golangci-lint run
```

## Layout

| Path | What it is |
| --- | --- |
| `cmd/my-project/main.go` | The command. Move code to `internal/` when this file gets hard to read |
| `cmd/my-project/main_test.go` | Arguments, output and exit status |
| `.goreleaser.yaml` | Binaries of a release |

## Releases

Maintainers do not edit versions by hand. After each merge, [Release Please](https://github.com/googleapis/release-please) updates a release pull request with the next version and the [changelog](../CHANGELOG.md), from the titles of the merged pull requests. Merging that pull request creates the tag and the GitHub release.

GitHub does not start CI by itself on a pull request opened by a workflow. When the release pull request asks for it, review the changes and choose **Approve workflows to run**.

GoReleaser attaches the binaries and their checksums to the release. It needs no configuration.
