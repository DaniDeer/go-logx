# Canonical Nix store cache

The Canonical Quality Gate may restore the Linux AMD64 Nix store using
`nix-community/cache-nix-action` v7.0.2. The cache is a build input, not a
qualification result: `./scripts/verify-all.sh` executes all six gates on every
cache hit and miss. Cache-service errors are visible but do not prevent the
regular Nix command from running.

## Key and trust

The key includes a schema version, runner OS and architecture, Ubuntu 24.04
runner family, installed Nix version, and hashes of `flake.lock`, `flake.nix`,
and `nix/**/*.nix`. Restore uses the exact key only. Go source and Markdown
changes reuse the environment; locked input, shell, local derivation, or runner
compatibility changes produce a new key.

Only successful `push` and `workflow_dispatch` runs on `main` save. Pull request
runs can restore the exact default-branch cache read-only. Actions cache
reference scoping remains enabled. No `pull_request_target`, elevated token,
custom cache boundary, cache purge, or Nix garbage collection is used. Cache
population does not change validation, dependency, race, security, or
qualification policy.

The cached `/nix` store includes its Nix metadata. Nix evaluations using
`path:$ROOT` snapshot workspace source into the store. A snapshot can include
ignored or generated files that exist at evaluation time, including coverage
and generated site output (which contains the pinned Mermaid runtime after a
site build). These are rebuilt and revalidated on each workflow; cached copies
are not qualification evidence. The workflow does not intentionally cache
workspace paths such as `dist/` or `site/` directly.

The public checkout and generated artifacts are expected to contain no
credentials. However, source snapshots can capture untracked or ignored files
admitted by Nix's path source handling. Do not place tokens, `.env` files,
private logs, or other sensitive material in the checkout before Nix path
evaluation. Treat trusted-main cache content as potentially readable by PR
workflows.

## Scope and measurement

Caching is limited to the Ubuntu 24.04 Linux AMD64 canonical job. Native Linux
ARM64 performs a short check and Windows/macOS use native Go; additional
platform caches would duplicate storage without measured justification. The
weekly security job uses the canonical scripts without a separate cache.

No go-logx cold or warm cache measurements exist yet. After the first trusted
main save, record the exact key, archive size, restore/save duration, and job
duration. Compare the next exact-key run while confirming all six quality gates
still execute. A PR restore can qualify restoration but cannot populate the
cache. Do not infer go-logx savings from another repository's cache results.

GitHub documents a default cache limit of 10 GB per repository. User-owned
repositories can configure up to 10 TB; organization and enterprise limits are
set by their respective policies. Usage above the default may be billable, and
inactive caches are removed after seven days; LRU eviction applies when the
configured limit is reached. If a configured Actions or Actions Cache Storage
budget is exceeded, cache storage can become read-only. The repository's
configured cache capacity and billing budget have not been independently
verified. See [GitHub cache usage
limits](https://docs.github.com/en/actions/using-workflows/caching-dependencies-to-speed-up-workflows#usage-limits-and-eviction-policy).
