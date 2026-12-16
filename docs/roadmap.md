# Roadmap

The repository's detailed milestones, findings, and acceptance evidence
are maintained in [architecture](architecture.md) and [quality](quality.md).

## Current direction

- Preserve standard `log/slog` compatibility and standard-library error
  inspection.
- Keep established consumer contracts and verification gates intact,
  subject to explicitly approved API changes.
- Preserve the accepted separation of logger and file sink responsibilities.
- Future work remains subject to its own architecture, implementation,
  and acceptance authorization.

## Current milestone

GLX-06 integrates go-filesink v0.3.0 as the exclusive file sink backend.

Implementation and technical integrated qualification are complete.
Final pull request review, final revision verification, merge approval,
and release approval remain pending.

| Milestone | Status |
| --- | --- |
| GLX-06.1 | Architecture accepted |
| GLX-06.2 | Public configuration implemented and qualified |
| GLX-06.3 | File sink adapter implemented and qualified |
| GLX-06.4 | Diagnostics and file controls implemented and qualified |
| GLX-06.5 | Factory integration and cleanup qualified |
| GLX-06.6 | Integrated implementation and dependency migration qualified |
| GLX-06.7 | Functional, performance, and resource qualification accepted |
| GLX-06.8 | Canonical and native platform qualification accepted |
| GLX-06.9 | Technical integrated acceptance complete; final review pending |

The integration intentionally replaces the transitional factory API.
Migration requirements must be documented before release.

## Subsequent architecture decisions

| Milestone | Scope |
| --- | --- |
| GLX-07 | Optional trace and span correlation |
| GLX-08 | Optional stack path sanitization and configurable capture policy |

These milestones do not authorize implementation changes.

Further backend optimization remains separately governed and is not
a prerequisite for GLX-06 technical acceptance.

See [quality](quality.md) for qualification evidence, accepted
limitations, and remaining publication requirements.
