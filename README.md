# Go Stability

Stability Contracts and Level Guarantees for Go projects.

**The specification:** [v0.1.0](versions/v0.1.0.md)


Provide **explicit, tool-enforceable stability and error contracts** so Go teams working on packages they distribute to other Go developers can evolve APIs without surprising their downstream users.

## What It Is

Go Stability is a symbol-level stability contract system with defined guarantees offered by the provider of a Go package. It lets maintainers document what is stable, how long it stays stable, and how consumers should plan migrations. Contracts are machine-readable so tooling can enforce promises.

## Why It Exists

### The Problem

API stability is critical for Go packages, but traditional approaches have limitations:

- **Exported symbols are part of the API contract** - Changing names, signatures, or removing symbols breaks consumers
- **Hard to know upfront what good names/abstractions are** - By the time you understand the domain, the API is locked
- **Version numbers don't communicate guarantees** - Does v1.5.0 → v1.6.0 break my code?
- **No current method to communicate** to package users which APIs then can expect the provider to keep stable and which they cannot. 
- **Consumers cannot plan migrations** - They have no date-based means determine a plan.

This affects ALL exported Go symbols:
- Variables (including error sentinels)
- Constants
- Types and interfaces
- Functions and methods

It also affects non-symbols, such as:
- Text of error messages _(important when sentinels are not used)_ 
- Any externally-observable behavior; see [Hyrum's Law](https://www.hyrumslaw.com/).

### The Solution

Exported identifiers are part of the public API, but Go does not provide symbol-level stability metadata. Versions alone do not communicate guarantees or timelines, and consumers cannot plan around release cadence.

Go Stability introduces explicit, time-based contracts that communicate:
1. **What guarantees** consumers can rely on
2. **When changes** might happen
3. **How much notice** they'll get
4. **Migration paths** when things change

This enables tooling to:
- Detect breaking changes automatically
- Enforce time-based commitments
- Generate changelogs
- Validate compliance

## A Contract

A contract is a block in a symbol's doc comment. The file says which version of the spec it follows:

```go
//stability:spec v0.1

package example

// Open opens the store.
//
// Contract:
// - Stability: stable
// - Since: v1.0.0 (2023-01-10)
func Open() error { return nil }
```

There are six levels: `stable`, `provisional`, `experimental`, `obsolete`, `deprecated` and `internal`. The [specification](versions/v0.1.0.md) defines what each one promises, the fields a contract takes, and how much notice a removal needs.

## Tooling

This repository also holds the tooling: a command, `gostab`, and the Go package it is built on. Each is its own Go module with its own versions, so a release of a tool never changes the version of the spec.

| Directory | What it is | Version tags |
|---|---|---|
| `/` | The spec, in `versions/` | `v0.1.0` |
| `stability/` | The Go package, `github.com/mikeschinkel/go-stability/stability` | `stability/v0.1.0` |
| `cmd/gostab/` | The `gostab` command | `cmd/gostab/v0.1.0` |
| `test/` | Tests for both | None |

Run the tests with `go test -count=1 ./...` in `test/`. They read this file, the spec and the git tags, which Go's test cache doesn't watch.

Install the command with Go 1.27 or later:

```sh
go install github.com/mikeschinkel/go-stability/cmd/gostab@latest
```

`gostab help` shows which version you have. The command, the Go package and the spec are all v0: `gostab` and `stability` mark everything they export `experimental`, so any release may change it.

Run it in the root of the module to read, or name that directory with `--dir`. It parses source without building it, and reads files for every operating system. It leaves out test files, files marked `//go:build ignore`, nested modules, and the directories Go ignores (`vendor`, `testdata`, and names that start with `.` or `_`).

### `gostab lint`

`lint` prints one line for each problem and exits with a non-zero status if there are any:

```text
$ gostab lint
extension/hook.go:9: file exports 4 symbols and has no contracts; add them, or put //stability:none above its package line (uncontracted-file)
extension/request.go:14: Request: Since is required (missing-field)
Error: contract problems found; meta: count=2
```

Every exported symbol needs a contract, except in files marked `//stability:none`. `main` packages and `internal` directories are left out, because other modules can't import them.

To start with some packages, name them with `--require`, which can be repeated. It takes patterns such as `./extension` and `./...`, or import paths. Naming a `main` or `internal` package directly includes it. To use the same patterns on every run, put them in `.go-stability/config.json` in the module's root:

```json
{
  "require": ["./extension/..."]
}
```

A contract that breaks the spec is reported in every package, whatever the patterns. `--json` writes the problems as a JSON array.

`lint` reports these problems:

| Problem | Meaning |
|---|---|
| `missing-spec-version` | A file has a contract and no `//stability:spec` line |
| `bad-spec-version` | The file names a spec version the tool can't read |
| `bad-directive` | A `//stability:` line is misspelled, repeated, or below the `package` line |
| `uncontracted-file` | A file exports symbols, has no contracts, and isn't marked `//stability:none` |
| `unexpected-contract` | A file marked `//stability:none` has a contract |
| `more-stable-than-parent` | A field, method or member promises more than its type or parent does |
| `malformed-contract` | A line doesn't follow the block format |
| `duplicate-contract` | A doc comment has two contracts |
| `unattached-contract` | A contract isn't directly above an exported symbol |
| `missing-contract` | A symbol needs a contract and has none |
| `nothing-to-inherit` | `Contract: inherit` has no parent contract to take |
| `unknown-field` | A field isn't in this spec |
| `duplicate-field` | A field is given twice |
| `missing-field` | A field that the level requires is absent |
| `field-not-allowed` | A field for deprecated symbols is on another level |
| `trailing-comment` | A `//` comment follows a value |
| `unknown-level` | A level isn't one of the six, or `DeprecatedFrom` is `deprecated` |
| `bad-version` | A version isn't written `vX.Y.Z`, or lacks its date |
| `bad-date` | A date isn't written `YYYY-MM-DD` or doesn't exist |
| `wrong-order` | A symbol is deprecated before it was added, or removed before it was deprecated |
| `notice-too-short` | `RemoveAfter` is inside the notice period |

`lint` can't see releases, so it doesn't check the 2 minor releases part of a notice period. `compare` does.

`lint` also reads `.go-stability/contracts.json`, if the module has one, and compares each `format` contract with its JSON Schema and each `command` contract with the file that describes the command.

To find text and environment variables that have no contract, choose the kinds to cover in `.go-stability/config.json`:

```json
{
  "cover": ["text", "env"],
  "text_functions": ["example.com/term.Printf", ".Printf"]
}
```

- **`text`** is every literal string passed to `errors.New`, to the print functions in `fmt` and `log`, to `fmt.Errorf`, or to a `text/template` or `html/template` template's `Parse`. A format string counts as the template it is. `text_functions` adds other functions, by import path or, for a method, by a dot and its name. A contract for text the source no longer has is reported too.
- **`env`** is every name passed to `os.Getenv`, `os.LookupEnv`, `os.Setenv` or `os.Unsetenv`.
- `lint` follows constants in the same package. It warns about text and names that are built at run time in a way it can't read. It doesn't read template files.
- `format`, `command` and `protocol` can be listed too. Only the contracts file says which ones exist, so `lint` just checks that there is at least one.

A warning is marked `warning:` and doesn't make `lint` fail. It reports these problems there, as well as those above that apply:

| Problem | Meaning |
|---|---|
| `malformed-file` | The file isn't valid JSON, or a value has the wrong type |
| `unknown-kind` | A contract's kind isn't in this spec |
| `duplicate-name` | Two contracts have the same kind and name |
| `bad-value` | A name or `direction` is written wrongly |
| `bad-schema` | A format's JSON Schema is missing or can't be read |
| `bad-description` | A command's description file is missing or can't be read |
| `unknown-member` | A contract is for something that isn't in the format's schema, the command's description, or the source's text |
| `unknown-protocol` | A format names a protocol that has no contract |
| `unread-value` | Warning: text, or an environment variable's name, is built at run time |
| `removal-due` | Warning: something deprecated is still there after its `RemoveAfter` date. This applies to Go symbols too |

### `gostab status`

`status` shows how far a module has got, and never fails because of a contract. It counts the files on each version of the spec and the symbols at each level, in the same packages as `lint`:

```text
$ gostab status
Files that export symbols: 12
  spec v0.1          7
  //stability:none   1
  undecided          4
Exported symbols: 88
  stable             20
  provisional        9
  experimental       31
  obsolete           0
  deprecated         2
  internal           3
  //stability:none   5
  no contract        18
```

If the module has a contracts file, `status` counts its contracts at each level too. `--json` writes the counts as JSON.

### `gostab compare`

`compare` finds what changed since an earlier release, and fails if a change breaks a contract that release made:

```text
$ gostab compare --release v1.5.0
extension/hook.go: Hook.Name: removed, but it was stable in v1.4.0; put it back and deprecate it first, with 18 months of notice (removed-without-notice)
extension/run.go:31: Run: changed from func(string) to func(string, int); it is stable, so this needs a major release (v2.0.0, not v1.5.0) (release-too-small)
compared with v1.4.0, which has 88 contracts: 3 changes, which need at least a major release
Error: contract problems found; meta: count=2
```

- It compares the files in the module's directory, committed or not, with the latest release tag before `HEAD`. Use `--from v1.3.0` to choose another. In a module that isn't at the repository's root, tags start with its directory, such as `stability/v0.1.0`.
- `--release` is the version you're about to tag. Without it, `compare` allows what a minor release may change.
- The contracts in the earlier release are the promise. Something that had no contract there can change freely.
- Go symbols are compared with [`apidiff`](https://pkg.go.dev/golang.org/x/exp/apidiff). A module with files for only some operating systems is compared for Linux, macOS and Windows.
- Text, formats, commands, protocols and environment variables are compared by what `contracts.json`, the JSON Schemas and the command descriptions say.
- `compare` can't see a change in what a function does or what a field means.
- `--json` writes every change, and the smallest release each one needs.

It never uses the network, so both versions must build from the module cache or a `vendor` directory. In CI, fetch the full history and its tags, because `compare` refuses a shallow clone. It only reads the repository.

| Problem | Meaning |
|---|---|
| `removed-without-notice` | Something `stable`, `provisional` or `obsolete` was removed and never deprecated |
| `removed-too-soon` | Something deprecated was removed before its `RemoveAfter` date or `RemoveVersion`, or with fewer than 2 minor releases of notice |
| `release-too-small` | A change needs a minor or major release |
| `promise-lowered` | A contract is gone or promises less than it did, without a deprecation |
| `notice-changed` | A deprecation names the wrong earlier level or release, or its notice became shorter |
| `protocol-broken` | A format changed in a way that breaks a `stable` or `provisional` protocol |

### `gostab changelog`

`changelog` finds what `compare` finds, and fails if `CHANGELOG.md` in the module's root doesn't name each change:

```text
$ gostab changelog
CHANGELOG.md:3: extension.Run: changed since v1.4.0 and has no entry: breaking: changed from func(string) to func(string, int) (missing-entry)
Error: contract problems found; meta: count=1
```

An entry names what changed in backticks, anywhere in the section for the coming release:

```markdown
## Unreleased

### Changed

- `extension.Run` takes a limit. Pass 0 for no limit.
```

- The heading is `## Unreleased`, or the version you plan to release, such as `## v2.0.0 (2027-02-01)`. `[2.0.0] - 2027-02-01` works too. A planned version that is too small for the changes is reported.
- With `--release v2.0.0`, the heading must name that version, so use it to check a release just before you tag it.
- Write entries as you make the changes. The changelog is part of the release it describes, so an entry can't link to a commit that doesn't exist yet or rely on its message.
- `Run`, `Run()` and `extension.Run` all name the symbol. If two packages changed the same name, include the package.
- Changes at every level need an entry, `experimental` and `internal` included. Something new needs just one, whatever its members, and new text needs none.
- `--write` adds a draft of each missing entry. Edit the drafts, because they say what changed and not why or what to do about it.

In a repository with several modules, each module has its own changelog.

| Problem | Meaning |
|---|---|
| `missing-entry` | A change isn't in the changelog |
| `wrong-heading` | The heading's version is too small, or `## Unreleased` is left when a version is being released |

### `gostab draft`

`draft` writes the first contracts for a module that has few or none. Everything `lint` would report as having no contract gets an `experimental` one, and members of types, groups and entries get `inherit`. An experimental contract promises nothing, so review the result and raise the level where you want to promise more.

Name the release the contracts start in with `--since`. Without a date, it takes today's. `draft` only lists the files it would change until you add `--write`:

```text
$ gostab draft --since "v0.2.0 (2027-02-01)"
extension/hook.go: 4
.go-stability/contracts.json: 12
would add 16 contracts to 2 files; run again with --write to add them
```

It adds only comments to Go files, and it reads the same packages and settings as `lint`. That includes `cover`: text and environment variables get entries only when their kinds are covered. Each package's text becomes one `text` entry named after its directory. Contracts you already have are kept, but `contracts.json` is written out again with two-space indents.

`draft` never changes a file marked `//stability:none`. It lists as skipped what a person has to do: generated files, symbols whose comment already says `Deprecated:`, and declarations that share a line, which leave no place for a comment.

It can't tell which symbols you meant to be `internal`, or which contracts you left out on purpose, and it doesn't fix a contract that breaks the spec.

### `gostab index`

`index` writes every exported symbol to standard output as JSON, with its file, line and contract. It also lists each file with the spec version it names. A symbol without a contract has `"contract": null`, and one that inherits has `"inherited": true` and a copy of the contract it takes.

```json
{
  "name": "LoadConfig",
  "kind": "func",
  "file": "config.go",
  "line": 12,
  "contract": {
    "stability": "stable",
    "since": { "version": "v1.2.0", "date": "2023-06-15" }
  }
}
```

### The Go package

```go
index, err := stability.Load(stability.LoadArgs{Dir: "."})
if err != nil {
    return err
}
problems, err := index.Lint(stability.LintArgs{})
```

## Best Practices

### Start Conservative

- Mark new symbols as **experimental** or **provisional**
- Observe usage for 1-2 versions
- Promote to **stable** only when confident
- Don't rush to stable - it's an 18-month commitment

### Document Decisions

```go
// Contract:
// - Stability: stable
// - Since: v1.2.0 (2023-06-15)
// - Note: Chose short name for brevity, covers all resource types
var ErrNotFound = errors.New("not found")
```

### Use Hierarchical Abstractions

```go
// Broad category (stable)
// Contract:
// - Stability: stable
// - Since: v1.0.0 (2023-01-10)
type Validator interface {
    // Contract: inherit
    Validate() error
}

// Specific implementation (can evolve)
// Contract:
// - Stability: provisional
// - Since: v1.5.0 (2024-03-01)
type EmailValidator struct {
    // ...
}
```

### Prefer General Over Specific

```go
// ✅ GOOD - General, stable
// Contract:
// - Stability: stable
// - Since: v1.2.0 (2023-06-15)
var ErrNotFound = errors.New("not found")

// ❌ RISKY - Too specific, might need to change
// Contract:
// - Stability: stable
// - Since: v1.2.0 (2023-06-15)
var ErrUserWithIDNotFoundInDatabase = errors.New("user with id not found in database")
```

Use structured metadata for specifics instead:
```go
err := NewErr(ErrNotFound, "resource", "user", "user_id", id)
```

### Monitor Usage

Use tooling to track which symbols are actually used by consumers:
- High usage → consider stabilizing
- Low usage → consider removing (if not stable)
- No usage → safe to remove (if experimental)

## Migration Strategies

### Renaming a Stable Symbol (18 Month Process)

<table>
  <thead>
    <tr>
      <th>Step #</th>
      <th>Code</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td valign="top"><strong>Step 1</strong></td>
      <td>
        <strong>Add new symbol (v1.7.0, Jan 1, 2024)</strong>
        <pre><code class="language-go">// Contract:
// - Stability: stable
// - Since: v1.7.0 (2024-01-01)
func ProcessData(data []byte) error {
    // ...
}</code></pre>
      </td>
    </tr>
    <tr>
      <td valign="top"><strong>Step 2</strong></td>
      <td>
        <strong>Deprecate old symbol (same release)</strong>
        <pre><code class="language-go">// Contract:
// - Stability: deprecated
// - Since: v1.0.0 (2023-01-10)
// - Deprecated: v1.7.0 (2024-01-01)
// - DeprecatedFrom: stable
// - RemoveAfter: 2025-07-01
// - RemoveVersion: v2.0.0
// - UseInstead: ProcessData
// - Note: Can be removed 18 months after it was deprecated
func Process(data []byte) error {
    return ProcessData(data)  // Delegate to new name
}</code></pre>
      </td>
    </tr>
    <tr>
      <td valign="top"><strong>Step 3</strong></td>
      <td>
        <strong>Update CHANGELOG</strong>
        <pre><code class="language-markdown">## v1.7.0 (2024-01-01)

### Deprecated
- `Process()` - Use `ProcessData()` instead
- **Removal date:** No earlier than July 1, 2025 (18 month notice)
- **Target version:** v2.0.0</code></pre>
      </td>
    </tr>
    <tr>
      <td valign="top"><strong>Step 4</strong></td>
      <td>
        <strong>Wait for notice period</strong><br>
        Cannot remove before Jul 1, 2025 (even if you want to release v2.0.0 sooner).
      </td>
    </tr>
    <tr>
      <td valign="top"><strong>Step 5</strong></td>
      <td>
        <strong>Remove after notice period</strong><br>
        Can remove in v2.0.0 or later, but not before Jul 1, 2025.
      </td>
    </tr>
  </tbody>
</table>

### Changing a Provisional Symbol (6 Month Process)

<table>
  <thead>
    <tr>
      <th>Step #</th>
      <th>Code</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td valign="top"><strong>Step 1</strong></td>
      <td>
        <strong>Add the new version and deprecate the old one (v1.5.0, Jan 1, 2024)</strong>
        <pre><code class="language-go">// New signature, under a new name
// Contract:
// - Stability: provisional
// - Since: v1.5.0 (2024-01-01)
func FetchDataContext(ctx context.Context, url string) ([]byte, error) {
    // ...
}

// Old signature, still working
// Contract:
// - Stability: deprecated
// - Since: v1.3.0 (2023-10-15)
// - Deprecated: v1.5.0 (2024-01-01)
// - DeprecatedFrom: provisional
// - RemoveAfter: 2024-07-01
// - UseInstead: FetchDataContext
func FetchData(url string) ([]byte, error) {
    return FetchDataContext(context.Background(), url)
}</code></pre>
      </td>
    </tr>
    <tr>
      <td valign="top"><strong>Step 2</strong></td>
      <td>
        <strong>Remove the old one after the notice period</strong><br>
        Can remove <code>FetchData</code> in v1.7.0 or later, but not before Jul 1, 2024.
      </td>
    </tr>
  </tbody>
</table>

## Adoption

1. Start by marking new symbols as experimental or provisional.
2. Promote to stable only when names and abstractions are trusted.
3. Use deprecated with Deprecated, DeprecatedFrom, RemoveAfter and UseInstead for removals.
4. Keep changelogs consistent with contract changes.

## Consequences

### Positive

- **Explicit compatibility signals** at the symbol level
- **Consumers can plan migrations** around calendar dates they control
- **Clear contracts** for API stability, reducing surprises
- **Tooling can enforce** guarantees automatically
- **Deprecations become actionable and enforceable**
- **Gradual API evolution** without major version churn
- **Documentation** of design decisions and changes
- **Cross-package consistency** when used across a project
- **Small teams get compatibility discipline** without a platform org

### Negative

- **Must honor time-based commitments** regardless of release cadence
- **Additional documentation overhead** for maintainers
- **Need tooling** to verify compliance (manual checking is error-prone)
- **Requires tooling to realize full enforcement**
- **Can't remove deprecated items early** even if you want to ship `v2.0.0` sooner
- **Learning curve** for contributors unfamiliar with the system

## Prior Art & References

### Alignment Note

OpenTelemetry provides a richer maturity ladder; we intentionally compress it:

- **Experimental** ≈ OTel Development + Alpha
- **Provisional** ≈ OTel Beta + Release Candidate
- **Stable** ≈ OTel Stable
- **Deprecated** ≈ OTel Deprecated (with OTel's minimum removal floor)
- **Obsolete** ≈ removed/legacy retained for compatibility
- **Internal** ≈ not part of OTel public surface

OTel is actively standardizing maturity behaviors; this system borrows vocabulary and minimum deprecation floors but retains symbol-level enforcement goals that OTel does not target for Go API identifiers. OTel is informative prior art, not a replacement for these contracts.

### References

- **Semantic Versioning:** https://semver.org/
- **Go Error Handling:** https://go.dev/blog/error-handling-and-go
- **Stability and Versioning:** https://blog.kodewerx.org/2021/11/stability-and-versioning-lock-yourself.html
- **Apache Flink Stability Annotations:** https://flink.apache.org/docs/stable/api-stability/
- **GNOME API Stability:** https://developer.gnome.org/documentation/guidelines/maintainer/api-stability.html
- **OpenTelemetry Maturity Model:** https://github.com/open-telemetry/opentelemetry-specification/blob/v1.52.0/oteps/0232-maturity-of-otel.md#explanation


## Objections

### SemVer already solves this

|                                      |                                                                                                                                                                                                                                                                                                                 |
|--------------------------------------|-----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| **Short answer**                     | Go-Stablity enhances SemVer, it is not an alternative.                                                                                                                                                                                                                                                          |
| **Longer answer**                    | SemVer does not tell you which symbols are stable.<br/>Versions do not communicate symbol-level guarantees or timelines.<br>Go-Stablity's  contracts and deprecation floors provide much finer-grain and actionable metadata.<br/>Tooling support enabling SemVer-level linting not possible with SemVer alone. |
| **<nobr>Minimal adoption</nobr>**    | Add contract blocks only for the most-used exported types.                                                                                                                                                                                                                                                      |
| **<nobr>Compatibility angle</nobr>** | Time-based deprecation floors — `18` months and `6` months — give consumers predictable migration windows.                                                                                                                                                                                                      |

### Stability-by-location already works
Where _"Stability-by-location"_ returns to segmenting types into the [Go standard library](https://pkg.go.dev/std) vs. publishing at [golang.org/x](https://pkg.go.dev/golang.org/x) vs. storing code in an `internal/` directory.

| |                                                                                                                                                                                                                                                     |
| --- |-----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| **Short answer** | Stability-by-location works for large orgs and widely-used projects, but does not scale for smaller teams or projects.                                                                                                                              |
| **Longer answer** | Splitting experimental APIs into new packages is common in huge orgs, but Go cannot add methods to types in other packages.<br>Splitting for many use-cases becomes unworkable since new package for new methods is not technically possible in Go. |
| **<nobr>Minimal adoption</nobr>** | Treat your own package's APIs as all being `experimental` then slowly consider promoting to `provisional` and/or `stable`.                                                                                                                          |
| **<nobr>Compatibility angle</nobr>** | Symbol-level contracts let you evolve without shuffling packages and breaking imports.                                                                                                                                                              |

### The stability policy feels like bureaucracy

| |                                                                                                                                         |
| --- |-----------------------------------------------------------------------------------------------------------------------------------------|
| **Short answer** | It is a compatibility signal, not red tape.                                                                                             |
| **Longer answer** | Marking stability levels is a way to tell consumers what they can rely on and how long. That clarity reduces surprise and support load. |
| **<nobr>Minimal adoption</nobr>** | Mark only the most-used types which you know you can support long term as `stable` or `provisional`.                                    |
| **<nobr>Compatibility angle</nobr>** | Contracts shift upgrade risk away from downstream users.                                                                                |


## Participate
- Have a question?  [Ask it](/mikeschinkel/go-stability/discussions/new?category=questions).
- Have a suggestion? [Propose it](/mikeschinkel/go-stability/discussions/new?category=improvements).
- Have another objection?  [Raise it](/mikeschinkel/go-stability/discussions/new?category=objections).
- Just have a comment?  [Share it](/mikeschinkel/go-stability/discussions/new?category=general).

## License

Licensed under the Apache License, Version 2.0. See `LICENSE`.

**Why Apache 2.0?** Go Stability is a specification meant for others to adopt and build on, so we use a license with an express patent grant. It is also the license used by OpenTelemetry, whose stability terminology we borrow.
