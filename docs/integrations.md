# External integrations

The root Go module remains focused on the public logging library. Compatibility checks for external error packages run in isolated Go modules under `examples/` and `integration/`; those dependencies are not added to the production module.

The verified integration is `pkg/errors` v0.9.1. See the [example module](https://github.com/DaniDeer/go-logx/tree/main/examples/pkg-errors), [integration tests](https://github.com/DaniDeer/go-logx/tree/main/integration/pkg-errors), and [verification script](https://github.com/DaniDeer/go-logx/blob/main/scripts/verify-external-modules.sh).

The future go-filesink adapter remains gated by GLX-06 architecture and consumer acceptance. No go-filesink API is represented as current go-logx functionality here.
