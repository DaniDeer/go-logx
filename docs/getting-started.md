# Getting started

## Install

GLX-06 is integrated into the main branch and has passed
technical, review, and merged-main qualification.

Install v0.1.0 once the release tag is published:

```sh
go get github.com/DaniDeer/go-logx@v0.1.0
```

Version v0.1.0 establishes the first versioned public API
of go-logx.

The module minimum is Go 1.26.2. The canonical development toolchain is Go 1.26.12.

## Create a logger

```go
result, err := logx.New(logx.Config{
    Console: &logx.ConsoleConfig{
        JSON: true,
    },
})
if err != nil {
    return err
}
defer func() {
    if err := result.Cleanup(); err != nil {
        fmt.Fprintf(os.Stderr, "logger cleanup: %v\n", err)
    }
}()

result.Logger.Info("service started", "component", "api")
```

The logger uses the standard `*slog.Logger` API. A zero-value
`ConsoleConfig` selects INFO-level text output to standard error.
A nil console configuration disables console output.

## Add file output

Add the following field to the configuration to enable JSON file output:

```go
File: &logx.FileConfig{
    Filename: "app.log",
},
```

The parent directory must already exist. Initialization acquires the
file eagerly. Relative filenames are resolved against the working directory
at acquisition.

Symbolic links in parent path components and at the active file are
rejected. For example, on macOS a path under the symbolic directory
alias /var may need to be supplied through its resolved /private/var
location. Use only application-controlled directories.

With the default policy, buffering, size-based rotation, retention,
compression and scheduled maintenance are automatic.

Stop and join logging producers before cleanup when a final report of
their attempted deliveries is required. Handle the cleanup error;
successful cleanup does not guarantee power-loss durability.

See [sinks and lifecycle](sinks-lifecycle.md) for policies, diagnostics
and optional explicit file controls.

See the [complete package example](https://github.com/DaniDeer/go-logx/blob/main/README.md#quick-start) for imports, exit status handling and structured error logging. The root README and GoDoc define the public API.
