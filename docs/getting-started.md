# Getting started

## Install

```sh
go get github.com/DaniDeer/go-logx
```

The module minimum is Go 1.26.2. The canonical development toolchain is Go 1.26.12.

## Create a logger

```go
logger, cleanup, err := logx.New(logx.Config{
    Level:       slog.LevelInfo,
    Console:     true,
    ConsoleJSON: true,
})
if err != nil {
    return err
}
defer func() {
    if err := cleanup(); err != nil {
        fmt.Fprintf(os.Stderr, "logger cleanup: %v\n", err)
    }
}()

logger.Info("service started", "component", "api")
```

See the [complete package example](https://github.com/DaniDeer/go-logx/blob/main/README.md#quick-start) for imports and structured error logging. The root README and GoDoc define the public API.
