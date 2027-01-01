# mycli

A small Go CLI built with [Cobra](https://github.com/spf13/cobra).

## Usage

```sh
go build -o mycli .
./mycli --help
./mycli version
```

Inject the version at build time:

```sh
go build -ldflags "-X example.com/mycli/cmd.Version=1.2.3" -o mycli .
```

When no version is injected, `mycli version` reports `0.1.0`
(`cmd.defaultVersion`).

## Layout

```
main.go                  entrypoint, calls cmd.Execute()
cmd/root.go              root command (Use/Short/Long) + Execute()
cmd/version.go           version subcommand and ResolvedVersion()
cmd/run.go               testable stderr/exit hooks
.goreleaser.yml          GoReleaser build/archive/checksum config
.github/workflows/release.yml  release workflow, runs on v* tags
```

## Releases

Pushing a tag matching `v*` (for example `v1.0.0`) runs the
`.github/workflows/release.yml` workflow, which uses GoReleaser to build
Linux and Windows (amd64) binaries, archive them (`.tar.gz` for Linux,
`.zip` for Windows), generate `checksums.txt` and publish a GitHub Release:

```sh
git tag v1.0.0
git push origin v1.0.0
```

The tag version (without the leading `v`) is injected into
`cmd.Version` by GoReleaser through ldflags.
