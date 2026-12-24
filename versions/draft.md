# Go Stability Specification

**Version:** draft of the next version. The latest published version is [v0.1.0](v0.1.0.md).

This document defines the format and meaning of Go Stability contracts. For why it exists and how to use it, see the [README](../README.md).

## Versions of This Spec

- The spec is versioned `vMAJOR.MINOR.PATCH`. A patch version only corrects or clarifies the wording, so contracts name just the major and minor version, such as `v0.1`.
- Before v1.0, a new minor version may change what a contract means or how it is written. From v1.0 on, only a new major version may.
- A published version is never edited, however small the change. A correction is published as a new version.
- Tools read the latest major version and the two before it. Before v1.0, each minor version counts as a major one.

## Stability Levels

**CRITICAL:** ALL stability levels require changelog entries, even experimental changes.

We define six levels based on industry research (Apache Flink, Aalyria, GNOME, OpenTelemetry) and practical needs:

| Level | What It Means | Minimum Notice | Removal Expectations |
| --- | --- | --- | --- |
| **stable** | Production-ready and locked for the current major version. | 18 months | Removal only after notice period, usually in a major release. |
| **provisional** | Usable but still evolving. | 6 months | Removal only after notice, with a replacement. |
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
|**<nobr>Meaning:</nobr>**| This API element may be replaced, with a shorter notice than `stable`. It keeps working for **minimum 6 months** after it is deprecated.                                                                                                                                    |
|**<nobr>Time-based guarantee:</nobr>**| <ul><li>If deprecated, consumers get **6 months minimum** to migrate</li><li>Example: Deprecated Jan 1, 2024 -> Cannot remove before Jul 1, 2024</li></ul> |
|**<nobr>Guarantees:</nobr>**| <ul><li>Won't disappear without warning</li><li>Won't change in a breaking way within the current major version. A better design gets a new name, and the old one is deprecated</li><li>Minimum 6 month notice before removal</li><li>Migration path will be provided</li></ul>                                                                      |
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
| **provisional** | **6 months** | Deprecate Jan 1, 2024 → Remove no earlier than Jul 1, 2024 |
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

- A minor release counts once, whatever its patches. The release that removes the symbol counts too: something deprecated in v1.7.0 can go in v1.9.0 or later, if its date has passed.
- We meet industry minimums (including OpenTelemetry) and may exceed them
- Each symbol's contract is authoritative

## Contract Comment Format

### Rationale for "Contract:" Format

We chose the "Contract:" comment format as a stake in the ground after considering alternatives:

1. **Readable** - Clear and understandable to developers unfamiliar with the system
2. **Less pushback** - More likely to be accepted than cryptic or non-standard approaches
3. **Rigidly-defined structure** - Allows for reliable identification and parsing by tooling
4. **Open to improvement** - We would happily adopt and even encourage the Go team or alternative authoritative group to set a standard for this instead of us. 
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

- The version covers every contract in the file.
- There is no default for a module, so a large module can move to a new version of the spec a few files at a time.
- Like `//go:build`, the line is a directive: there is no space after `//`, and Go leaves it out of generated documentation.
- The version has no patch number, because a patch changes only the spec's wording.

A file that deliberately has no contracts says so in the same place instead, and can give a reason:

```go
//stability:none generated code

package example
```

Without either line, nobody can tell whether the author decided or hasn't got to the file yet. A file marked `//stability:none` can't have a contract, and a file that exports nothing needs neither line.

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

- A member can't promise more than its parent. In order of what they promise, from least to most, the levels are `internal`; `experimental` and `deprecated`; `provisional`; `stable` and `obsolete`. A `deprecated` member is always allowed. A type is also the parent of its methods. A group is not a parent in this sense, because it only groups things in the source.

### Parsing Specification

For tooling to parse Contract: blocks:

**Spec version**, above the `package` line:
```regex
^//stability:spec\s+(v\d+\.\d+)\s*$
```

**File without contracts**, above the `package` line:
```regex
^//stability:none(?:\s+(.*))?$
```

A file can have one of these lines, not both.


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
- Both approaches are valid and are intended to be supported by tooling. Choose what works best for your workflow.

## Contracts Beyond Go Symbols

People also depend on things that aren't Go symbols: messages, files, commands and the text a program prints. Their contracts live in `.go-stability/contracts.json` in the module's root, with the same levels, fields and notice periods:

```json
{
  "spec_version": "v0.1",
  "contracts": [
    {
      "kind": "protocol",
      "name": "example-plugin/1",
      "stability": "experimental",
      "since": "v0.2.0 (2027-02-01)"
    },
    {
      "kind": "format",
      "name": "plugin.request",
      "schema": "schemas/plugin-request.schema.json",
      "direction": "written",
      "protocols": ["example-plugin/1"],
      "stability": "experimental",
      "since": "v0.2.0 (2027-02-01)",
      "members": {
        "/site": "inherit",
        "/pages": "inherit",
        "/pages/*/title": {
          "stability": "internal",
          "since": "v0.2.0 (2027-02-01)"
        }
      }
    },
    {
      "kind": "env",
      "name": "EXAMPLE_CONFIG_DIR",
      "stability": "stable",
      "since": "v0.1.0 (2027-01-10)"
    }
  ]
}
```

A contract's fields are the ones a `Contract:` block has, in snake case: `stability`, `since`, `deprecated`, `deprecated_from`, `remove_after`, `remove_version`, `use_instead` and `note`. A name can appear only once in an object, and only one contract can have the same kind and name.

### Kinds

| Kind | What it covers | These changes break it |
|---|---|---|
| `text` | Error messages and command output | Any change to the wording, including a typo fix |
| `format` | JSON messages, config files and data files | See [Formats](#formats) |
| `command` | A command's arguments, flags and exit codes | Anything that makes a valid command line invalid, or gives it or an exit code a different meaning |
| `protocol` | One version of the rules two programs follow to talk to each other | Dropping support for it |
| `env` | An environment variable the program reads, or passes to another program | Removing or renaming it, or changing its meaning |

- A `protocol` name ends in its version: `example-plugin/1`. Each version has its own contract, so an old one can be deprecated while a new one runs beside it.
- An `env` name holds only letters, digits and `_`.

### Members

`text`, `format` and `command` contracts can list their parts in `members`. Each member is either `"inherit"` or a contract of its own, and can't promise more than its parent.

### Text

- A text contract's `name` only names a group of texts. Each member is one text, exactly as the source writes it: `"not found"`.
- New wording is a breaking change, not a removal, because a program can't print both texts during a notice period.
- **Text built at run time needs a template.** The contract is on the template that values are applied to, such as `"cannot open %s"`, not on what it produces. Text that is put together in any other way can't have a contract.

### Covering a Whole Kind

A project chooses which kinds it covers. Choosing one means that everything of that kind needs a contract, even if it is only `experimental`, because nobody can know in advance [what other people depend on](https://www.hyrumslaw.com/).

### Formats

- **`schema`** (required) is the format's JSON Schema file, relative to the module's root. Every field it defines must be a member, and every member must be a field it defines. A `$ref` can point only inside the same file.
- **`direction`** (required) is `written` when the program writes the format for others to read, `read` when others write it for the program, and `both` when it does both.
- **`protocols`** lists the protocols the format is part of. Each must have a contract. Dropping one from the list is a break.
- **Members** are named by their path, written as a [JSON Pointer](https://www.rfc-editor.org/rfc/rfc6901) in which `*` stands for any item of an array or any key of a map: `/pages/*/title`. A field inside another field inherits from the nearest one above it that is listed, and otherwise from the format.

| Direction | Breaking | Not breaking |
|---|---|---|
| `written` | Removing or renaming a field, changing its type or meaning, or no longer always writing it; adding a value to a closed list | Adding a field. Readers must ignore fields they don't know |
| `read` | Removing or renaming a field, narrowing its type, changing its meaning, or requiring one that was optional; dropping an accepted value | Adding an optional field, or making a required field optional |
| `both` | Anything that breaks either | Only what breaks neither |

A breaking change to a format that is in a `stable` or `provisional` protocol needs a new version of the protocol, even in a major release. The old version stays as it was, and goes through the normal deprecation.

A list of allowed values written as `enum` is closed. To leave it open, so that readers must expect new values, write it as `"anyOf": [{"enum": ["a", "b"]}, {"type": "string"}]`. Adding an optional key to a config file isn't a break, even though an older program may reject the newer file.

### Commands

A `command` contract covers one command. Its `name` includes the commands above it, such as `example plugin add`.

Each program has one description file, in JSON, that says which command lines are valid for all its commands. Only the contract for the program's top command names it, in `description`, which is required there:

```json
{
  "spec_version": "v0.1",
  "conventions": {"value_separators": [" ", "="]},
  "command": {
    "name": "example",
    "flags": [
      {"name": "--dir", "aliases": ["-d"], "subcommands_inherit": true, "value": {"type": "path", "default": "."}}
    ],
    "exit_codes": [{"code": 0}, {"code": 1, "description": "The command failed"}],
    "commands": [
      {
        "name": "convert",
        "arguments": [{"name": "files", "required": true, "min": 1}],
        "flags": [{"name": "--dry-run"}, {"name": "--force", "aliases": ["-f"]}],
        "rules": [{"conflicts": ["--dry-run", "--force"]}]
      },
      {"name": "find", "syntax": "find [path...] [expression]"}
    ]
  }
}
```

- **Every command in the file needs a contract.** Every flag, argument and exit code of a command must be a member of its contract, and every member must be one of them. Members are named as the file names them, and an exit code is `exit 1`: `"--dry-run"`, `"files"`, `"exit 1"`. An alias is part of its flag.
- **A command can't promise more** than the command it is under.
- **It works with any CLI library, or none.** The program, or a test, can write the file. A project should have a test that fails when the file and the program differ, because a tool that reads only the file can't tell.

| Object | Fields |
|---|---|
| The file | `spec_version`, `command`, `conventions` |
| Command | `name`, `aliases`, `flags`, `arguments`, `commands`, `exit_codes`, `rules`, `syntax`, `hidden` |
| Flag | `name`, `aliases`, `value`, `required`, `repeatable`, `subcommands_inherit`, `hidden` |
| Argument | `name`, `required`, `type`, `default`, `accepted_values`, `min`, `max` |
| A flag's `value` | `name`, `type`, `default`, `accepted_values`, `min`, `max` |
| Exit code | `code` |
| Rule | `conflicts`, or `flag` and `requires` |
| Conventions | `value_separators`, `group_flags`, `flags_first`, `flag_terminator` |

Everything but the file, a rule and the conventions can also have a `description`, which is for people and isn't part of the contract. Neither is `hidden`.

- Flag names are plain text, so `-name`, `--name` and `/name` all work. A flag without a `value` is a switch.
- `subcommands_inherit` means the commands under this one accept the flag too. Only the flag is inherited: its contract stays with the command that lists it, and the other commands don't repeat it.
- `repeatable` means the flag can be given more than once.
- `min` and `max` are how many values an argument or a flag takes. Without either it takes one, with only `min` there is no limit, and with only `max` it takes at least one.
- `accepted_values` is a closed list. Leave it out if new values may be added, and say so in the contract's `note`.
- `type` is a name the project chooses, such as `path` or `duration`.
- A rule is either `{"conflicts": [...]}`, for flags that can't be used together, or `{"flag": "--a", "requires": ["--b"]}`.
- `value_separators` lists what can stand between a flag and its value. `group_flags` means `-a -b` can be written `-ab`. `flags_first` means flags must come before arguments. `flag_terminator` is the word that ends the flags, such as `--`.
- `syntax` is for a command whose arguments are a small language, which flags and arguments can't describe. It replaces `flags`, `arguments` and `rules`, and any change to it is a change to the contract.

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
- ✅ Remove deprecated items that were provisional or experimental (if RemoveAfter date has passed)
- ✅ Deprecate stable items (with RemoveAfter date)
- ✅ Remove experimental items
- ❌ Remove stable or provisional items without proper notice
- ❌ Breaking changes to stable or provisional items

**Major releases (v1.0.0 → v2.0.0):**
- ✅ Remove deprecated items (if RemoveAfter date has passed)
- ✅ Breaking changes to stable or provisional items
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

### Changelog Format

A module's changelog is `CHANGELOG.md` in its root. A repository with several modules has one for each.

```markdown
## v1.7.0 (2024-01-01)

### Deprecated

- `store.Process` - Use `store.ProcessData` instead. It stays until at least 2025-07-01.
```

- Each release has a heading with its version. Changes that aren't released yet go under `## Unreleased`, or under the version you plan to release.
- Each thing with a contract that changed is named in backticks in the section for its release. A new type, format or command needs one entry, whatever its members. New text needs none.
- The entries are written before the release is tagged, because the changelog is part of the release. They can't depend on a commit's link or message.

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
