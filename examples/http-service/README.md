# HTTP service example

A loopback-only HTTP service demonstrating context-aware logging,
structured errors, request correlation, and logger resource ownership.

## Run

From the repository root:

```bash
go run ./examples/http-service/
```

Use JSON console output and an additional JSON file sink:

```bash
go run ./examples/http-service/ -json -file service.log
```

The console includes debug events. The optional file sink records
events at info level and above.

## Requests

In another terminal:

```bash
# Successful request: HTTP 200
curl -i -H "Authorization: Bearer demo-token" \
    http://127.0.0.1:8080/users

# Simulated service failure: HTTP 500
curl -i -H "Authorization: Bearer demo-token" \
    'http://127.0.0.1:8080/users?fail=true'

# Missing credential: HTTP 401
curl -i http://127.0.0.1:8080/users
```

Use `-port` to select a different listening port.

Authentication and the explicit failure trigger are demonstration-only
features, not production authentication or application logic.

## Logging patterns

- Configure application-wide attributes through `logx.Config`.
- Generate a local request ID and return it in `X-Request-ID`.
- Store a request-scoped logger using `logx.WithLogger`.
- Derive additional loggers with scoped identity or component attributes.
- Retrieve the current logger through `logx.FromContext`.
- Return errors from service operations and log them at the responsible
  application boundary.
- Emit a completion event containing request ID, method, status, and duration.

Logger derivation does not modify the parent logger. Attributes added by
inner middleware do not automatically propagate back to outer middleware.

## Diagnostic safety

Credentials are not included in log records. The demo identity is
separate from the supplied credential.

Incoming request IDs are not trusted or propagated. A local ID is
generated for each request.

Internal service failures are logged as structured errors while clients
receive a generic error response.

These are explicit application-level choices, not automatic sanitization
guarantees provided by the logging library.

## Resource ownership

The application owns the logger and its cleanup function.

Shutdown stops admitting new handlers, attempts graceful HTTP shutdown,
and closes active connections if graceful shutdown fails.

Admitted handlers must finish before logger resources are released.
Cleanup failures produce a non-zero process exit status.

Handlers must cooperate with cancellation. Waiting for active handlers
is not independently time-bounded.

The response status wrapper is intended for ordinary non-streaming
handlers, not arbitrary streaming or upgraded HTTP connections.

## Validation

```bash
go test -race -count=3 ./examples/http-service/
```

Regression tests cover authentication logging, response status handling,
startup failures, shutdown, active handler completion, and rejection
of new handlers after shutdown begins.
