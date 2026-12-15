# Sinks and lifecycle

`logx.New` creates a standard `*slog.Logger`, a cleanup function, and an error. File output is optional. Cleanup owns and closes the configured backend resources and returns observable cleanup failures.

The current file backend is still the accepted transitional Lumberjack integration. It uses fixed configuration and opens lazily; successful logger construction does not prove that the configured file can be acquired. A logging call can invoke handlers that report errors internally, but standard `slog.Logger` convenience methods do not return handler errors to their caller.

Do not infer `Sync`, retention, compression, or maintenance guarantees beyond the current backend contract. The replacement backend integration remains planned under GLX-06 and requires its own consumer acceptance. See the [architecture](architecture.md) and [quality record](quality.md).
