# Development tools

`tools/go.mod` is a separate module that declares the development tools with Go's `tool` directive. It follows the current stable Go release, as the application does.

```sh
make tools                  # install into bin/<os>/<arch>
source bin/activate         # put these tools on PATH
make go-tools-tidy          # maintain tools/go.mod and tools/go.sum
make go-tools-check         # verify modules and scan the tool packages
make go-tools-update        # go get tool, tidy, reinstall
```

| Tool | Used for |
| --- | --- |
| `cue` | `make config-vet`: validate `.github/settings.json` against `.github/settings.cue` and the fetch config fixtures in `internal/config/testdata` against `internal/config/fetch.cue` |
| `golangci-lint` | `make lint`; the version matches `ci.yml` |
| `govulncheck` | `make go-deps-check` for the application, `make go-tools-check` for the tools |
| `mod` | `./Taskfile github <major>`: upgrade go-github to a new major version |
| `goimports` | `make format`: groups the local imports |
| `gorelease` | the `release` helper of `bin/activate`: check API compatibility against the latest tag |
| `benchcmp`, `gomvpkg`, `gorename` | code maintenance by hand; `gorename` is deprecated upstream |

Every binary comes from `go install tool`, and `tools.yml` checks that `go list tool` matches the installed executables. Modules behind the `tool` directive are required as `// indirect`, so the tool pattern is the only way to select them.

Dependabot skips indirect requirements, so its `/tools/` entry raises only security updates ([dependabot-core#12050](https://github.com/dependabot/dependabot-core/issues/12050)). Update with `make go-tools-update` and review the diff; when `golangci-lint` moves, update the pinned version in the workflows too: `make tool-pins-check` names each one left behind.

GoReleaser is not in this module: `goreleaser/fileglob` does not build with the `github.com/gobwas/glob` v1 that golangci-lint v2.16.0 requires ([.github/self-control.md](../.github/self-control.md)). The workflows install it with `goreleaser/goreleaser-action`, and `make tool-pins-check` holds `ci.yml`, `cd.yml` and `warmup.caches.yml` to one release of it. `make release-config-check` runs the `goreleaser` on `PATH`: install the version `cd.yml` pins.

`go-tools-check` runs only in `tools.yml`: a vulnerability in a tool fails that workflow, not the application CI or a release, which scan the application with `go-deps-check`.
