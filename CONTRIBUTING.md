# Contributing

## Development and verification

Use the locked Nix environment and the repository verification scripts:

```sh
nix develop --no-update-lock-file --command ./scripts/verify-all.sh
```

The complete command runs the infrastructure, formatting, code, tests/coverage,
security, and documentation gates. Native operating-system acceptance is
provided by the hosted CI matrix. Do not weaken existing race, vulnerability,
external-module, or coverage checks to make a change pass.

## Documentation

The site source and its authoritative architecture and quality records are in
`docs/`. GoDoc remains the source of truth for exported API details. Preview
the site locally with the pinned Zensical and local Mermaid runtime:

```sh
./scripts/with-mermaid-runtime.sh \
  nix run --no-update-lock-file "path:$PWD#zensical" -- \
  serve --dev-addr 127.0.0.1:8000
```

Mermaid diagrams are maintained in Markdown source. Keep the local runtime
version, pinned Nix derivation, Zensical loader patch, staging helper,
regression fixture, verification script, generated-site checks, and third-party
license notices synchronized when updating it. Do not add a Mermaid CDN,
Node.js, npm runtime install, or unpinned rendering tool.

Dependabot opens review-gated updates for the Go modules and GitHub Actions.
Review changes to the devcontainer image, Nix feature, Nix flake inputs, and
documentation tools intentionally; do not enable unattended dependency
updates or merging.

## Pull requests

Work on an appropriately scoped feature, fix, or documentation branch. Make
coherent local commits and push only to that development branch when authorized.
Integrate changes into `main` through a pull request after required hosted CI
passes, actionable CodeRabbit findings are reconciled, and the owner accepts
the change. Do not commit or push development changes directly to `main` or
bypass repository protection rules. Release publication and documentation
publication require separate owner approval.

Describe the change, validation, contract impact, and evidence. Keep changes
focused and avoid including generated coverage, site output, private logs,
benchmark datasets, or credentials. CodeRabbit is advisory; the canonical
verification and required hosted checks remain the acceptance evidence.
