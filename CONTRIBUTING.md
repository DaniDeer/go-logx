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
nix run --no-update-lock-file "path:$PWD#zensical" -- serve
```

Mermaid diagrams are maintained in Markdown source. The pinned runtime is
installed into the packaged Zensical UI assets and copied into the generated
site; verification checks its exact bytes and notices. No source-tree staging
or process wrapper is used.

Run only one site-generating Zensical command (build, preview, or documentation
verification) per checkout. They share the configured `site/` directory, and
the build CLI has no output-directory option; concurrent commands can replace
output another command is validating or serving. Use independent checkouts for
parallel documentation work. Hosted jobs have separate workspaces.

When updating Mermaid, change the pinned version and source hash, inspect the
UI bundle for dynamically loaded chunks or assets, and update the versioned
local loader URL, Nix package integration, verification script, documentation,
and applicable notices in `docs/third-party/` together. Then run the canonical
documentation checks and verify browser rendering with external network access
blocked. Do not add a CDN dependency, Node.js toolchain, or alternate renderer.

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
