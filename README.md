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

## Layout

```
main.go        entrypoint, calls cmd.Execute()
cmd/root.go    root command (Use/Short/Long) + Execute()
cmd/version.go version subcommand
cmd/run.go     testable stderr/exit hooks
```
