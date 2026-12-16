# External integrations

The root Go module remains focused on the public logging library. Compatibility checks for external error packages run in isolated Go modules under `examples/` and `integration/`; those dependencies are not added to the production module.

The verified integration is `pkg/errors` v0.9.1. See the [example module](https://github.com/DaniDeer/go-logx/tree/main/examples/pkg-errors), [integration tests](https://github.com/DaniDeer/go-logx/tree/main/integration/pkg-errors), and [verification script](https://github.com/DaniDeer/go-logx/blob/main/scripts/verify-external-modules.sh).

## File sink backend

The accepted GLX-06 implementation integrates `go-filesink v0.3.0`
as its exclusive file sink backend.

Unlike the isolated external error-package integrations, go-filesink
is a production dependency of the root Go module.

The internal adapter has completed technical integrated qualification,
review acceptance, and merged-main qualification.
Release authorization remains a separate gate.

Applications use the public go-logx configuration, diagnostics,
cleanup, and optional file control APIs.
The adapter does not expose go-filesink-specific backend types
through the public go-logx API.

See [file sinks and lifecycle](sinks-lifecycle.md) for the public
configuration and operational contracts, and the
[quality and qualification record](quality.md) for acceptance
evidence and documented limitations.
