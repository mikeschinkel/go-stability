# Go Stability

Stability Contracts and Level Guarantees for Go projects.

**Spec version:** v0.1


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

## Stability Levels

**CRITICAL:** ALL stability levels require changelog entries, even experimental changes.

We define six levels based on industry research (Apache Flink, Aalyria, GNOME, OpenTelemetry) and practical needs:

| Level | What It Means | Minimum Notice | Removal Expectations |
| --- | --- | --- | --- |
| **stable** | Production-ready and locked for the current major version. | 18 months | Removal only after notice period, usually in a major release. |
| **provisional** | Usable but still evolving. | 6 months | Changes allowed after notice, with migration help. |
| **experimental** | Rapid iteration. | None | Can change or be removed at any time. |
| **obsolete** | Keep for compatibility, do not use for new code. | N/A | Not removed unless deprecated first. |
| **deprecated** | Scheduled for removal. | Per RemoveAfter | Removal only after the promised date. |
| **internal** | Exported for technical reasons, not public API. | None | Can change at any time. |

### Why 6 Levels?

**Core Stability Tiers (3):**
- **stable** - Production-ready, locked for major version
- **provisional** - Usable but may improve with notice (fills gap between stable and experimental)
- **experimental** - Rapid iteration, no guarantees

**Lifecycle States (2):**
- **obsolete** - Keep for compatibility, but don't use
- **deprecated** - Scheduled for removal

**Visibility (1):**
- **internal** - Exported for technical reasons (testing), not part of API

## Detailed Level Descriptions

### `stable`

||                                                                                                                                                                                                                                      |
|-|--------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
|**<nobr>Meaning:</nobr>**| This API element will not change within the current major version. Guaranteed for **minimum 18 months** from introduction.                                                                                                           |
|**<nobr>Time-based guarantee:</nobr>**| <ul> <li>If deprecated, consumers get **18 months minimum** to migrate</li><li>Example: Deprecated Jan 1, 2024 → Cannot remove before Jul 1, 2025</li><li>The date is the contract, not the version number</li></ul>                 |
|**<nobr>Guarantees:</nobr>**| <ul><li>Will exist for all `vX.Y.Z` releases</li><li>Name will not change</li><li>Signature will not change (for functions/methods)</li><li>Behavior will remain compatible</li><li>Minimum 18 month notice before removal</li></ul> |
|**<nobr>Consumer action:</nobr>**| Safe to depend on in production                                                                                                                                                                                                      |
|**<nobr>When to use:</nobr>**| <ul><li>Symbol is well-named</li><li>Abstraction is correct</li><li>Used consistently across package</li><li>High confidence it won't need to change</li></ul>                                                                        |

### `provisional`

||                                                                                                                                                                                                                                                                                   |
|-|-----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
|**<nobr>Meaning:</nobr>**| This API element may change in minor versions, but with migration support. Guaranteed for **minimum 6 months** before changes.                                                                                                                                    |
|**<nobr>Time-based guarantee:</nobr>**| <ul><li>If changed/deprecated, consumers get **6 months minimum** to migrate</li><li>Example: Announce change Jan 1, 2024 -> Cannot change before Jul 1, 2024</li><li>Alias/shim provided during transition period</li></ul> |
|**<nobr>Guarantees:</nobr>**| <ul><li>Won't disappear without warning</li><li>Minimum 6 month notice before changes</li><li>Migration path will be provided</li><li>Alias or shim will be provided during transition</li></ul>                                                                      |
|**<nobr>Consumer action:</nobr>**| Can use in production, monitor deprecation notices                                                                                                                                                                                   |
|**<nobr>When to use:</nobr>**| <ul><li>Symbol is usable but name might improve</li><li>Abstraction might need refinement</li><li>Want to signal "this might get better, but we'll help you migrate"</li></ul>                                         |
|**<nobr>Note:</nobr>**| Provisional is intentionally not _"Beta"_ or _"Release Candidate"_ which indicate _versions_, not _stability level guarantees._                                                                                                                                          |

### `experimental`

||                                                                                                                                                                                                                     |
|-|---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
|**<nobr>Meaning:</nobr>**| This API element may change or be removed without notice.                                                                                                                                       |
|**<nobr>Guarantees:</nobr>**| None - no backwards compatibility promised                                                                                                                                                      |
|**<nobr>Changelog requirement:</nobr>**| Yes - all changes must be documented, even though no notice period required                                                                                                                    |
|**<nobr>Consumer action:</nobr>**| OK for prototyping; use in production _AT YOUR OWN RISK_                                                                                                                                        |
|**<nobr>When to use:</nobr>**| <ul><li>Actively refactoring this area</li><li>Not confident about naming/abstraction</li><li>Rapid development phase</li><li>Exploring API design</li></ul>                                    |

### `obsolete`

||                                                                                                                                                                                                                   |
|-|-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
|**<nobr>Meaning:</nobr>**| Don't use this, but it won't be removed.                                                                                                                                  |
|**<nobr>Guarantees:</nobr>**| <ul><li>Will continue to exist</li><li>Won't be removed</li><li>But shouldn't be used for new code</li></ul>                                                             |
|**<nobr>Consumer action:</nobr>**| Use alternative; migrate if convenient but not required                                                                                                               |
|**<nobr>When to use:</nobr>**| <ul><li>Better alternative exists</li><li>Don't want to break existing consumers</li><li>Too costly to deprecate properly</li><li>Inconsistent with current patterns but functional</li></ul> |

### `deprecated`

||                                                                                                                                                                                                 |
|-|-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
|**<nobr>Meaning:</nobr>**| This will be removed in a future version.                                                                                                                                  |
|**<nobr>Guarantees:</nobr>**| <ul><li>Will exist until RemoveAfter date</li><li>Removal is planned and scheduled</li><li>Migration path documented</li></ul>                                              |
|**<nobr>Consumer action:</nobr>**| Migrate to alternative before `RemoveAfter` date                                                                                                                     |
|**<nobr>When to use:</nobr>**| <ul><li>Removing in next major version</li><li>Alternative exists</li><li>Want to signal removal to consumers</li></ul>                                                  |

### `internal`

||                                                                                                                                                                                                                       |
|-|-----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
|**<nobr>Meaning:</nobr>**| Not intended for external use, but must be exported (e.g., for testing).                                                                                                                        |
|**<nobr>Guarantees:</nobr>**| None - may change at any time                                                                                                                                                                       |
|**<nobr>Changelog requirement:</nobr>**| Yes - internal changes should be documented                                                                                                                                                         |
|**<nobr>Consumer action:</nobr>**| Don't use outside package                                                                                                                                                                         |
|**<nobr>When to use:</nobr>**| <ul><li>Needed for cross-package testing</li><li>Implementation detail that must be exported</li><li>Not part of public API</li></ul>                                                               |

## Time-Based Guarantees

**CRITICAL:** All stability guarantees are **time-based, not version-based**.

| Level | Minimum Notice Period | Example Timeline |
|-------|---------------------|------------------|
| **stable** | **18 months** | Deprecate Jan 1, 2024 → Remove no earlier than Jul 1, 2025 |
| **provisional** | **6 months** | Announce change Jan 1, 2024 → Change no earlier than Jul 1, 2024 |
| **experimental** | **None** | Can change immediately in any release (still needs changelog) |
| **obsolete** | N/A | Won't be removed while obsolete. To remove it, deprecate it first, with 18 months of notice |
| **deprecated** | Per RemoveAfter | Exact date specified in contract |
| **internal** | **None** | Not part of public API (still needs changelog) |

### Why Time-based instead of Version-based?

Consumers can't control your release schedule, but they can plan around calendar dates. The **date is the contract**, not the version number.

- ✅ Consumer knows: _"I have until July 2025 to migrate"_
- ❌ Consumer doesn't know: _"Will `v2.0.0` ship in 6 months or 2 years?"_

**Key principle:** You can release `v2.0.0` early or late, but you cannot remove deprecated items before the promised date.

### Notice Before Removal

How long a deprecated symbol must stay depends on its level before it was deprecated, which its contract records in `DeprecatedFrom`:

| Deprecated from | Earliest removal |
|---|---|
| **stable** | 18 months or 2 minor releases after deprecation, whichever is later |
| **obsolete** | 18 months or 2 minor releases after deprecation, whichever is later |
| **provisional** | 6 months or 2 minor releases after deprecation, whichever is later |
| **experimental** | The `RemoveAfter` date you choose |
| **internal** | The `RemoveAfter` date you choose |

- We meet industry minimums (including OpenTelemetry) and may exceed them
- Each symbol's contract is authoritative

## Contract Comment Format

### Rationale for "Contract:" Format

We chose the "Contract:" comment format as a stake in the ground after considering alternatives:

1. **Readable** - Clear and understandable to developers unfamiliar with the system
2. **Less pushback** - More likely to be accepted than cryptic or non-standard approaches
3. **Rigidly-defined structure** - Allows for reliable identification and parsing by tooling
4. **Open to improvement** - We would happly adopt and even encoursage the Go team or alternative authoritative group to set a standard for this instead of us. 
5. Alternately, we could move this effort to a community-controlled Github org and establish governance around this approach.

**IMPORTANT:** This is a **rigidly-defined structure**, not freeform text. The format must be followed exactly for tooling to parse it correctly. Think of it like `go:build` directives - specific syntax that tooling depends on.

### Format Specification

Contracts are declared in doc comments using a rigid, machine-readable block:

```go
// <Symbol description here>
//
// Contract:
// - Stability: <level>
// - Since: <version> (<date>)
// - Deprecated: <version> (<date>)
// - DeprecatedFrom: <level>
// - RemoveAfter: <date>
// - RemoveVersion: <version>
// - UseInstead: <symbol>
// - Note: <text>
```

| Field | Required | Allowed |
|---|---|---|
| `Stability` | Always | Always |
| `Since` | Always | Always |
| `Deprecated` | For `deprecated` | For `deprecated` |
| `DeprecatedFrom` | For `deprecated` | For `deprecated` |
| `RemoveAfter` | For `deprecated` | For `deprecated` |
| `RemoveVersion` | Never | For `deprecated` |
| `UseInstead` | For `deprecated` and `obsolete` | Always |
| `Note` | Never | Always |

Each line holds one field and its value. A `//` comment can't follow a value; put explanations in `Note`.

### Spec Version

A file that has a contract says which version of this spec its contracts follow, on a line of its own above the `package` line:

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

- The version covers every contract in the file. A file with no contracts doesn't need the line.
- There is no default for a module, so a large module can move to a new version of the spec a few files at a time.
- Like `//go:build`, the line is a directive: there is no space after `//`, and Go leaves it out of generated documentation.
- The version has no patch number, because a patch changes only the spec's wording.

The other examples in this document leave the line out to stay short.

### Required Fields

- **`Stability`** - Required for all stability annotations
  - Values: `stable`, `provisional`, `experimental`, `obsolete`, `deprecated`, `internal`

- **`Since`** - Required for all stability annotations
  - Format: `v<major>.<minor>.<patch> (<YYYY-MM-DD>)`
  - Example: `v1.2.0 (2024-01-15)`
  - Date should match (or be close to) the git tag date

- **`Deprecated`** - Required for deprecated items
  - Format: same as `Since`
  - The release that deprecated the symbol, which starts its notice period

- **`DeprecatedFrom`** - Required for deprecated items
  - Values: any level except `deprecated`
  - The symbol's level before it was deprecated, which sets the length of its notice period

- **`RemoveAfter`** - Required for deprecated items
  - Format: `<YYYY-MM-DD>`
  - Must be at least 18 months after the `Deprecated` date when deprecated from `stable` or `obsolete`
  - Must be at least 6 months after the `Deprecated` date when deprecated from `provisional`
  - This is the earliest date the item can be removed

- **`UseInstead`** - Required for deprecated/obsolete items
  - Specifies what consumers should use instead
  - Example: `UseInstead: NewFunctionName`

### Optional Fields

- **`RemoveVersion`** - Optional (for planning and tooling)
  - Format: `v<major>.<minor>.<patch>`
  - Target version for removal
  - Example: `RemoveVersion: v2.0.0`
  - **Important:** RemoveAfter date takes precedence - can't remove before that date even if version is ready

- **`Note`** - Optional (additional context)
  - Free-form text explaining context, decisions, or migration guidance
  - Example: `Note: Renamed for consistency with other packages`

### Fields, Interface Methods and Groups

A struct field, an interface method, or a member of a parenthesized `const`, `var` or `type` group either has its own contract or says that it takes its parent's:

```go
// Config holds application configuration.
//
// Contract:
// - Stability: stable
// - Since: v1.0.0 (2023-01-10)
type Config struct {
    // Host is the server to connect to.
    //
    // Contract: inherit
    Host string

    // Proxy is the proxy to connect through.
    //
    // Contract:
    // - Stability: experimental
    // - Since: v1.8.0 (2025-02-10)
    Proxy string
}
```

- When a type or group has a contract, each of its exported members must have one or the other. Nothing is inherited silently, so a member nobody has thought about is never mistaken for a promise.
- A group's contract is the one in the doc comment above `const (`, `var (` or `type (`.
- A method declared with `func` always needs its own contract.

### Parsing Specification

For tooling to parse Contract: blocks:

**Spec version**, above the `package` line:
```regex
^//stability:spec\s+(v\d+\.\d+)\s*$
```

**Block start:**
```regex
^\s*//\s+Contract:\s*$
```

**Inherited contract:**
```regex
^\s*//\s+Contract:\s+inherit\s*$
```

**Field line:**
```regex
^\s*//\s+-\s+(\w+):\s*(.+)\s*$
```
- Capture group 1: Field name (Stability, Since, RemoveAfter, etc.)
- Capture group 2: Field value

**Why dashes (`-`)?**
- Unambiguous parsing — clear contract field vs regular comment.
- Looks like a list — natural for multiple fields.
- Easy to extend with new fields

### Source of Truth: Comments or JSON?

**Teams can choose their approach** (like OpenAPI):

**Option A: Comments as Source**
- Developers write Contract: annotations in code
- Tooling generates JSON for validation and reporting
- Single source of truth in code
- Similar to: Generating OpenAPI docs from code annotations

**Option B: JSON as Source**
- Centralized contract definition in JSON file
- Tooling validates code matches contract definitions
- Contract managed separately from code
- Similar to: Generating code from OpenAPI specifications

**This is a team culture concern, not a dictated choice.** 
- Both approaches are valid and are inteneded to be supported by tooling. Choose what works best for your workflow.

## Semver Boundaries

How stability levels map to semantic versioning:

### v1.x.x and above

**Patch releases (v1.2.3 → v1.2.4):**
- ✅ Fix bugs without changing behavior
- ✅ Change experimental items
- ✅ Change internal items
- ❌ Add/remove/change stable or provisional items

**Minor releases (v1.2.0 → v1.3.0):**
- ✅ Add new stable items
- ✅ Change provisional items (with migration path, after notice period)
- ✅ Deprecate stable items (with RemoveAfter date)
- ✅ Remove experimental items
- ❌ Remove stable or provisional items without proper notice
- ❌ Breaking changes to stable items

**Major releases (v1.0.0 → v2.0.0):**
- ✅ Remove deprecated items (if RemoveAfter date has passed)
- ✅ Breaking changes to stable items
- ❌ Remove obsolete items that weren't deprecated first
- ⚠️ Still must honor RemoveAfter dates - can't release v2.0.0 early just to break compatibility

### v0.x.x

When major version is 0, the **minor** version indicates breaking changes and the **patch** version indicates non-breaking changes.

**Breaking changes (v0.4.2 → v0.5.0):**
- ✅ Change stable or provisional items in a breaking way
- ✅ Remove deprecated items (if RemoveAfter date has passed)
- ❌ Remove obsolete items that weren't deprecated first
- ⚠️ Still must honor RemoveAfter dates

**Non-breaking changes (v0.4.2 → v0.4.3):**
- ✅ Fix bugs without changing behavior
- ✅ Add new stable items
- ✅ Change provisional items (with migration path, after notice period)
- ✅ Deprecate stable items (with RemoveAfter date)
- ✅ Change experimental items
- ✅ Change internal items
- ❌ Remove stable or provisional items without proper notice

Examples:
- Breaking: v0.4.2 -> v0.5.0 changes a stable function signature
- Non-breaking: v0.4.2 -> v0.4.3 adds a new stable function

## Changelog Requirements

**ALL stability levels require changelog entries**, including:

- **experimental** - Document what changed, even though no notice required
- **internal** - Document changes for package maintainers
- **stable/provisional** - Document changes, deprecations, removals
- **deprecated** - Note when items are deprecated and when they'll be removed
- **obsolete** - Document why obsolete and what to use instead

**Why changelog experimental/internal changes?**
- Helps package maintainers track evolution
- Documents decision history
- Useful for understanding API development
- Some "experimental" users do exist (early adopters, testers)

TBD: We plan to provide examples and guidance on changelog entries, but want to publish this spec first.

## Tooling

This repository also holds the tooling: a command, `go-stability`, and the Go package it is built on. Each is its own Go module with its own versions, so a release of a tool never changes the version of the spec.

| Directory | What it is | Version tags |
|---|---|---|
| `/` | This spec | `v0.1.0` |
| `stability/` | The Go package, `github.com/mikeschinkel/go-stability/stability` | `stability/v0.1.0` |
| `cmd/go-stability/` | The `go-stability` command | `cmd/go-stability/v0.1.0` |
| `test/` | Tests for both | None |

**Status:** nothing is tagged yet, so build the command from a clone:

```sh
cd cmd/go-stability && go build -o ~/bin/go-stability .
```

Run it in the root of the module to read, or name that directory with `--dir`. It parses source without building it, and reads files for every operating system. It leaves out test files, files marked `//go:build ignore`, nested modules, and the directories Go ignores (`vendor`, `testdata`, and names that start with `.` or `_`).

### `go-stability check`

`check` prints one line for each problem and exits with a non-zero status if there are any:

```text
$ go-stability check --require ./extension/...
extension/request.go:14: Request: Since is required (missing-field)
extension/request.go:21: Request.Site: needs its own contract or // Contract: inherit, because Request has a contract (missing-contract)
Error: contract problems found; meta: count=2
```

A symbol doesn't need a contract unless you ask for one. `--require` names packages whose every exported symbol must have one, and can be repeated. It takes patterns such as `./extension` and `./...`, or import paths. A `...` pattern leaves out `main` packages and `internal` directories, because other modules can't import them; name one directly to include it.

To require contracts on every run, put the patterns in `.go-stability/config.json` in the module's root:

```json
{
  "require": ["./extension/..."]
}
```

`check` reports these problems:

| Problem | Meaning |
|---|---|
| `missing-spec-version` | A file has a contract and no `//stability:spec` line |
| `bad-spec-version` | A `//stability:spec` line is misspelled, repeated, below the `package` line, or names a version the tool can't read |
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

When there are no problems, `check` prints how many files follow each version of the spec, so you can see how far an upgrade has got.

`check` can't see releases, so it doesn't check the 2 minor releases part of a notice period.

### `go-stability index`

`index` writes every exported symbol to standard output as JSON, with its file, line, spec version and contract. A symbol without a contract has `"contract": null`, and one that inherits has `"inherited": true` and a copy of the contract it takes.

```json
{
  "name": "LoadConfig",
  "kind": "func",
  "file": "config.go",
  "line": 12,
  "spec": "v0.1",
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
problems, err := index.Check(stability.CheckArgs{Require: []string{"./..."}})
```

### Planned

- Detect breaking changes since an earlier git tag with `golang.org/x/exp/apidiff`, and apply each symbol's level and notice period
- Check that changes to contracted symbols have a changelog entry, and draft the missing ones
- Contracts for JSON formats, CLI commands and flags, config keys, and plugin protocol versions

## Examples

### Variables (including error sentinels)

```go
// ErrNotFound indicates the requested resource does not exist.
//
// Contract:
// - Stability: stable
// - Since: v1.2.0 (2023-06-15)
// - Note: Safe to use with errors.Is()
var ErrNotFound = errors.New("not found")

// ConfigPath is the default configuration file path.
//
// Contract:
// - Stability: provisional
// - Since: v1.5.0 (2024-01-15)
// - Note: May move to user config directory in future
var ConfigPath = "/etc/app/config.yaml"
```

### Constants

```go
// MaxRetries is the maximum number of retry attempts.
//
// Contract:
// - Stability: stable
// - Since: v1.0.0 (2023-01-10)
const MaxRetries = 3

// DefaultTimeout is the default operation timeout.
//
// Contract:
// - Stability: experimental
// - Since: v1.6.0 (2024-05-15)
// - Note: May adjust based on performance testing
const DefaultTimeout = 30 * time.Second
```

### Type Definitions

```go
// Config holds application configuration.
//
// Contract:
// - Stability: stable
// - Since: v1.0.0 (2023-01-10)
type Config struct {
    // Contract: inherit
    Host string

    // Contract: inherit
    Port int
}

// ProcessOptions configures processing behavior.
//
// Contract:
// - Stability: provisional
// - Since: v1.5.0 (2024-03-01)
// - Note: May add fields for advanced processing features
type ProcessOptions struct {
    // Contract: inherit
    Parallel  bool

    // Contract: inherit
    BatchSize int
}

// LegacyFormat is the old configuration format.
//
// Contract:
// - Stability: obsolete
// - Since: v1.0.0 (2023-01-10)
// - UseInstead: Config
// - Note: Kept for compatibility, use Config for new code
type LegacyFormat struct {
    // Contract: inherit
    Server string
}
```

### Functions

```go
// LoadConfig loads configuration from a file.
//
// Contract:
// - Stability: stable
// - Since: v1.2.0 (2023-06-15)
func LoadConfig(path string) (*Config, error) {
    // ...
}

// ProcessAsync processes data asynchronously.
//
// Contract:
// - Stability: experimental
// - Since: v1.7.0 (2024-11-20)
// - Note: API may change based on performance needs
func ProcessAsync(data []byte, opts ProcessOptions) <-chan Result {
    // ...
}

// OldProcessor is deprecated.
//
// Contract:
// - Stability: deprecated
// - Since: v1.0.0 (2023-01-10)
// - Deprecated: v1.7.0 (2024-01-10)
// - DeprecatedFrom: stable
// - RemoveAfter: 2025-07-10
// - RemoveVersion: v2.0.0
// - UseInstead: ProcessAsync
// - Note: Use ProcessAsync for better performance
func OldProcessor(data []byte) Result {
    return <-ProcessAsync(data, ProcessOptions{})
}
```

### Interfaces

```go
// Reader defines the interface for reading data.
//
// Contract:
// - Stability: stable
// - Since: v1.0.0 (2023-01-10)
type Reader interface {
    // Contract: inherit
    Read() ([]byte, error)
}

// Processor defines data processing interface.
//
// Contract:
// - Stability: provisional
// - Since: v1.5.0 (2024-03-01)
// - Note: May add context.Context parameter in future
type Processor interface {
    // Contract: inherit
    Process(data []byte) error
}
```

### Methods

```go
// Save persists the configuration.
//
// Contract:
// - Stability: stable
// - Since: v1.2.0 (2023-06-15)
func (c *Config) Save(path string) error {
    // ...
}

// Validate checks configuration validity.
//
// Contract:
// - Stability: provisional
// - Since: v1.6.0 (2024-05-15)
// - Note: May add stricter validation rules
func (c *Config) Validate() error {
    // ...
}
```

### Complete Example Showing All Levels

```go
package example

import (
    "errors"
    "time"
)

// Stable - Production-ready
// =========================

// MaxConnections is the maximum number of concurrent connections.
//
// Contract:
// - Stability: stable
// - Since: v1.0.0 (2023-01-10)
const MaxConnections = 100

// ErrConnectionFailed indicates a connection attempt failed.
//
// Contract:
// - Stability: stable
// - Since: v1.2.0 (2023-06-15)
var ErrConnectionFailed = errors.New("connection failed")

// Provisional - Usable but may improve
// ===================================

// DefaultRetryDelay is the delay between retry attempts.
//
// Contract:
// - Stability: provisional
// - Since: v1.5.0 (2024-03-01)
// - Note: May adjust based on performance analysis
const DefaultRetryDelay = 5 * time.Second

// RetryConfig configures retry behavior.
//
// Contract:
// - Stability: provisional
// - Since: v1.5.0 (2024-03-01)
// - Note: May add exponential backoff options
type RetryConfig struct {
    // Contract: inherit
    MaxAttempts int

    // Contract: inherit
    Delay       time.Duration
}

// Experimental - Rapid iteration
// ================================

// EnableBetaFeatures enables experimental features.
//
// Contract:
// - Stability: experimental
// - Since: v1.7.0 (2024-11-20)
// - Note: May be removed or changed significantly
var EnableBetaFeatures = false

// ProcessAsync processes data asynchronously.
//
// Contract:
// - Stability: experimental
// - Since: v1.7.0 (2024-11-20)
// - Note: API design still in flux
func ProcessAsync(data []byte) <-chan Result {
    // ...
}

// Obsolete - Don't use, won't remove
// ====================================

// LegacyTimeout is the old timeout constant.
//
// Contract:
// - Stability: obsolete
// - Since: v1.0.0 (2023-01-10)
// - UseInstead: DefaultTimeout
// - Note: Kept for compatibility, use DefaultTimeout
const LegacyTimeout = 30

// Deprecated - Scheduled for removal
// ====================================

// OldConnect is deprecated.
//
// Contract:
// - Stability: deprecated
// - Since: v1.0.0 (2023-01-10)
// - Deprecated: v1.7.0 (2024-01-10)
// - DeprecatedFrom: stable
// - RemoveAfter: 2025-07-10
// - RemoveVersion: v2.0.0
// - UseInstead: Connect
// - Note: Use Connect for better error handling
func OldConnect(addr string) error {
    return Connect(addr, nil)
}

// Internal - Not for external use
// =================================

// TestHelper is exported for testing only.
//
// Contract:
// - Stability: internal
// - Since: v1.0.0 (2023-01-10)
// - Note: Exported for cross-package testing, not part of public API
func TestHelper() {}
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
        <strong>Announce change (v1.5.0, Jan 1, 2024)</strong>
        <pre><code class="language-go">// Contract:
// - Stability: provisional
// - Since: v1.3.0 (2023-10-15)
// - Note: Will add context.Context parameter in v1.6.0 (no earlier than Jul 1, 2024)
func FetchData(url string) ([]byte, error) {
    // ...
}</code></pre>
      </td>
    </tr>
    <tr>
      <td valign="top"><strong>Step 2</strong></td>
      <td>
        <strong>Make change after notice (v1.6.0, Jul 1, 2024 or later)</strong>
        <pre><code class="language-go">// New signature
// Contract:
// - Stability: provisional
// - Since: v1.6.0 (2024-07-15)
func FetchData(ctx context.Context, url string) ([]byte, error) {
    // ...
}

// Keep compatibility wrapper during transition
// Contract:
// - Stability: deprecated
// - Since: v1.3.0 (2023-10-15)
// - Deprecated: v1.6.0 (2024-07-15)
// - DeprecatedFrom: provisional
// - RemoveAfter: 2025-01-15
// - RemoveVersion: v2.0.0
// - UseInstead: FetchData
// - Note: Can be removed 6 months after it was deprecated
func FetchDataNoContext(url string) ([]byte, error) {
    return FetchData(context.Background(), url)
}</code></pre>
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
