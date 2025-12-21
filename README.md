# Go Stability

Stability Contracts and Level Guarantees for Go projects.

## What It Is

Go Stability is a symbol-level stability contract system for Go packages. It lets maintainers document what is stable, how long it stays stable, and how consumers should plan migrations. Contracts are machine-readable so tooling can enforce promises.

## Why It Exists

Exported identifiers are part of the public API, but Go does not provide symbol-level stability metadata. Versions alone do not communicate guarantees or timelines, and consumers cannot plan around release cadence. Go Stability introduces explicit, time-based contracts so teams can evolve APIs without surprising downstream users.

## Stability Levels

All levels require changelog entries.

| Level | What It Means | Minimum Notice | Removal Expectations |
| --- | --- | --- | --- |
| stable | Production-ready and locked for the current major version. | 18 months | Removal only after notice period, usually in a major release. |
| provisional | Usable but still evolving. | 6 months | Changes allowed after notice, with migration help. |
| experimental | Rapid iteration. | None | Can change or be removed at any time. |
| obsolete | Keep for compatibility, do not use for new code. | N/A | Not removed. |
| deprecated | Scheduled for removal. | Per RemoveAfter | Removal only after the promised date. |
| internal | Exported for technical reasons, not public API. | None | Can change at any time. |

## Time-Based Guarantees

Guarantees are based on dates, not versions. A promised date is the contract, regardless of when a release ships.

- stable: minimum 18 months before removal
- provisional: minimum 6 months before changes
- deprecated: RemoveAfter date required, with a minimum of 2 minor releases or 6 months (whichever is later)

## Contract Comment Format

Contracts are declared in doc comments using a rigid, machine-readable block:

```go
// Summary of the symbol.
//
// Contract:
// - Stability: stable|provisional|experimental|obsolete|deprecated|internal
// - Since: vX.Y.Z (YYYY-MM-DD)
// - RemoveAfter: YYYY-MM-DD             // required for deprecated
// - RemoveVersion: vX.Y.Z               // optional
// - UseInstead: <symbol or doc link>    // required for deprecated/obsolete
// - Note: <freeform>                    // optional
```

Required fields:
- Stability
- Since
- RemoveAfter (deprecated only)
- UseInstead (deprecated and obsolete)

## Tooling Intent

Tooling will:
- extract Contract blocks into JSON indexes,
- detect breaking changes to stable symbols using `golang.org/x/exp/apidiff`,
- require contract updates when provisional symbols change,
- enforce RemoveAfter and UseInstead for deprecated symbols.

## Adoption

1. Start by marking new symbols as experimental or provisional.
2. Promote to stable only when names and abstractions are trusted.
3. Use deprecated with RemoveAfter and UseInstead for removals.
4. Keep changelogs consistent with contract changes.

## Prior Art

Go Stability borrows terminology from OpenTelemetry and other mature API stability systems, but focuses on symbol-level contracts for Go identifiers.

## License

Licensed under the Apache License, Version 2.0. See `LICENSE`.
