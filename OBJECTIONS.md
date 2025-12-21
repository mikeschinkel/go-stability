# OBJECTIONS — Go-Stability

These objections are about Go-related stability **Contracts** and **Stability Level** guarantees.

## SemVer already solves this

|                                      |                                                                                                                                                                                                                                                                                                                 |
|--------------------------------------|-----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| **Short answer**                     | Go-Stablity enhances SemVer, it is not an alternative.                                                                                                                                                                                                                                                          |
| **Longer answer**                    | SemVer does not tell you which symbols are stable.<br/>Versions do not communicate symbol-level guarantees or timelines.<br>Go-Stablity's  contracts and deprecation floors provide much finer-grain and actionable metadata.<br/>Tooling support enabling SemVer-level linting not possible with SemVer alone. |
| **<nobr>Minimal adoption</nobr>**    | Add contract blocks only for the most-used exported types.                                                                                                                                                                                                                                                      |
| **<nobr>Compatibility angle</nobr>** | Time-based deprecation floors — `18` months and `6` months — give consumers predictable migration windows.                                                                                                                                                                                                      |

## Stability-by-location already works
Where _"Stability-by-location"_ returns to segmenting types into the [Go standard library](https://pkg.go.dev/std) vs. publishing at [golang.org/x](https://pkg.go.dev/golang.org/x) vs. storing code in an `internal/` directory.

| |                                                                                                                                                                                                                                                     |
| --- |-----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| **Short answer** | Stability-by-location works for large orgs and widely-used projects, but does not scale for smaller teams or projects.                                                                                                                              |
| **Longer answer** | Splitting experimental APIs into new packages is common in huge orgs, but Go cannot add methods to types in other packages.<br>Splitting for many use-cases becomes unworkable since new package for new methods is not technically possible in Go. |
| **<nobr>Minimal adoption</nobr>** | Treat your own package's APIs as all being `experimental` then slowly consider promoting to `provisional` and/or `stable`.                                                                                                                          |
| **<nobr>Compatibility angle</nobr>** | Symbol-level contracts let you evolve without shuffling packages and breaking imports.                                                                                                                                                              |

## The stability policy feels like bureaucracy

| |                                                                                                                                         |
| --- |-----------------------------------------------------------------------------------------------------------------------------------------|
| **Short answer** | It is a compatibility signal, not red tape.                                                                                             |
| **Longer answer** | Marking stability levels is a way to tell consumers what they can rely on and how long. That clarity reduces surprise and support load. |
| **<nobr>Minimal adoption</nobr>** | Mark only the most-used types which you know you can support long term as `stable` or `provisional`.                                    |
| **<nobr>Compatibility angle</nobr>** | Contracts shift upgrade risk away from downstream users.                                                                                |

Have another object?  Discuss it.