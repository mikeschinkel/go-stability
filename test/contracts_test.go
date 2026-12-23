package test

import (
	"slices"
	"testing"

	"github.com/mikeschinkel/go-stability/stability"
)

const (
	contractsFile = ".go-stability/contracts.json"
	jsonLevel     = `"stability": "experimental", "since": "v0.1.0 (2026-01-02)"`

	siteSchema = `{
  "properties": {
    "site": {"type": "object", "properties": {"name": {"type": "string"}}},
    "pages": {"type": "array", "items": {"$ref": "#/$defs/page"}}
  },
  "$defs": {
    "page": {
      "properties": {
        "a/b": {"type": "string"},
        "children": {"type": "array", "items": {"$ref": "#/$defs/page"}}
      }
    }
  }
}`
	siteMembers = `"/site": "inherit",
      "/site/name": "inherit",
      "/pages": "inherit",
      "/pages/*/a~1b": "inherit",
      "/pages/*/children": "inherit"`
)

// contracts is a contracts file with these entries, the first on line 4.
func contracts(entries string) string {
	return "{\n  \"spec_version\": \"v0.1\",\n  \"contracts\": [\n" + entries + "\n  ]\n}\n"
}

// siteFormat is a format entry with these members, the first on line 5.
func siteFormat(members string) string {
	return contracts(`{"kind": "format", "name": "site", "schema": "site.schema.json", "direction": "read", ` + jsonLevel + `, "members": {
      ` + members + `
    }}`)
}

func TestContractsFile(t *testing.T) {
	index := load(t, map[string]string{
		"site.schema.json": siteSchema,
		contractsFile: contracts(`{"kind": "protocol", "name": "ext/1", ` + jsonLevel + `},
{"kind": "env", "name": "EXT_DIR", ` + jsonLevel + `},
{"kind": "format", "name": "site", "schema": "site.schema.json", "direction": "both", "protocols": ["ext/1"],
 "stability": "stable", "since": "v1.0.0 (2023-01-10)", "members": {
  "/site/name": "inherit",
  "/site": {` + jsonLevel + `},
  "/pages": "inherit", "/pages/*/a~1b": "inherit", "/pages/*/children": "inherit"
}},
{"kind": "text", "name": "errors", ` + jsonLevel + `, "members": {"not found": "inherit"}},
{"kind": "command", "name": "tool", "description": "tool.json", "stability": "deprecated", "since": "v1.0.0 (2023-01-10)",
 "deprecated": "v1.7.0 (2024-01-01)", "deprecated_from": "stable", "remove_after": "2025-07-01", "use_instead": "tool2"}`),
		"tool.json": `{"spec_version": "v0.1", "command": {"name": "tool"}}`,
	})
	assertLines(t, lint(t, index), []string{})
	got := map[string]stability.Level{}
	for _, entry := range index.Contracts.Entries {
		got[entry.String()] = entry.Contract.Stability
	}
	if len(got) != 11 {
		t.Errorf("entries = %v, want 11", got)
	}
	// It inherits from /site, which is written after it, not from the format.
	if got["format site /site/name"] != stability.Experimental || got["format site /pages/*/children"] != stability.Stable {
		t.Errorf("levels = %v", got)
	}
	status, err := index.Status(stability.StatusArgs{})
	if err != nil {
		t.Fatal(err)
	}
	if status.Contracts == nil || status.Contracts.Total != 11 || status.Contracts.Levels[stability.Stable] != 4 || status.Contracts.Invalid != 0 {
		t.Errorf("status = %+v", status.Contracts)
	}
}

func TestNoContractsFile(t *testing.T) {
	index := load(t, map[string]string{"m.go": "package m\n"})
	if index.Contracts != nil {
		t.Errorf("Contracts = %+v, want nil", index.Contracts)
	}
}

var contractsFileCases = []struct {
	name   string
	kind   stability.ProblemKind
	text   string
	schema string // siteSchema when empty.
	want   []string
}{
	{
		name: "NotJSON", kind: stability.MalformedFile, text: "{\n  \"spec_version\": \"v0.1\",\n  oops\n}",
		want: []string{`:3: the file is not valid JSON (malformed-file)`},
	},
	{
		name: "TextAfterTheEnd", kind: stability.MalformedFile, text: contracts("") + "{}",
		want: []string{`:7: the file is not valid JSON (malformed-file)`},
	},
	{
		name: "NotAnObject", kind: stability.MalformedFile, text: "[]",
		want: []string{`:1: the file must hold a JSON object (malformed-file)`},
	},
	{
		name: "Empty", kind: stability.MissingSpecVersion, text: "{}",
		want: []string{`:1: the file needs "spec_version": "v0.1" (missing-spec-version)`, `:1: contracts is required (missing-field)`},
	},
	{
		name: "UnknownSpecVersion", kind: stability.BadSpecVersion, text: "{\n\"spec_version\": \"v9.9\",\n\"contracts\": []}",
		want: []string{`:2: unknown spec version "v9.9"; this tool reads v0.1 (bad-spec-version)`},
	},
	{
		name: "UnknownTopField", kind: stability.UnknownField, text: "{\"spec_version\": \"v0.1\", \"contracts\": [],\n\"extra\": 1}",
		want: []string{`:2: unknown field extra (unknown-field)`},
	},
	{
		name: "ContractsNotAList", kind: stability.MalformedFile, text: `{"spec_version": "v0.1", "contracts": {}}`,
		want: []string{`:1: contracts must be a list (malformed-file)`},
	},
	{
		name: "EntryNotAnObject", kind: stability.MalformedFile, text: contracts(`"x"`),
		want: []string{`:4: each contract must be an object (malformed-file)`},
	},
	{
		name: "NoKindOrName", kind: stability.MissingField, text: contracts(`{"name": "x"},` + "\n" + `{"kind": "env"}`),
		want: []string{`:4: kind is required (missing-field)`, `:5: name is required (missing-field)`},
	},
	{
		name: "UnknownKind", kind: stability.UnknownKind, text: contracts(`{"kind": "hook", "name": "x"}`),
		want: []string{`:4: unknown kind "hook"; use one of text, format, command, protocol, env (unknown-kind)`},
	},
	{
		name: "SameNameTwice", kind: stability.DuplicateName,
		text: contracts(`{"kind": "env", "name": "X", ` + jsonLevel + "},\n" + `{"kind": "env", "name": "X", ` + jsonLevel + "}"),
		want: []string{`:5: env X: there is already a contract for this (duplicate-name)`},
	},
	{
		name: "FieldTwice", kind: stability.DuplicateField,
		text: contracts(`{"kind": "env", "name": "X", ` + jsonLevel + ",\n" + `"stability": "stable"}`),
		want: []string{`:5: env X: stability is given twice (duplicate-field)`},
	},
	{
		name: "BadNames", kind: stability.BadValue,
		text: contracts(`{"kind": "protocol", "name": "ext", ` + jsonLevel + "},\n" + `{"kind": "env", "name": "MY-VAR", ` + jsonLevel + "}"),
		want: []string{
			`:4: protocol ext: a protocol's name must end in its version, such as example/1 (bad-value)`,
			`:5: env MY-VAR: an environment variable's name can hold only letters, digits and _ (bad-value)`,
		},
	},
	{
		name: "GoSpelling", kind: stability.UnknownField,
		text: contracts(`{"kind": "env", "name": "X", ` + jsonLevel + ",\n" + `"RemoveAfter": "2026-01-01"}`),
		want: []string{`:5: env X: unknown field RemoveAfter (unknown-field)`},
	},
	{
		name: "ValueNotText", kind: stability.MalformedFile,
		text: contracts(`{"kind": "env", "name": "X", ` + jsonLevel + ",\n" + `"note": 5}`),
		want: []string{`:5: env X: note must be text (malformed-file)`},
	},
	{
		name: "DeprecatedNeedsMore", kind: stability.MissingField,
		text: contracts(`{"kind": "env", "name": "X", "stability": "deprecated", "since": "v1.0.0 (2023-01-10)",` + "\n" +
			`"deprecated": "v1.7.0 (2024-01-01)", "deprecated_from": "stable",` + "\n" + `"remove_after": "2025-06-30"}`),
		want: []string{
			`:4: env X: use_instead is required for a deprecated contract (missing-field)`,
			`:6: env X: remove_after 2025-06-30 is too soon; a contract deprecated from stable on 2024-01-01 must stay until 2025-07-01 (notice-too-short)`,
		},
	},
	{
		name: "MembersOfAnEnv", kind: stability.FieldNotAllowed,
		text: contracts(`{"kind": "env", "name": "X", ` + jsonLevel + ",\n" + `"members": {}}`),
		want: []string{`:5: env X: env contracts can't have members (field-not-allowed)`},
	},
	{
		name: "SchemaOfAnEnv", kind: stability.FieldNotAllowed,
		text: contracts(`{"kind": "env", "name": "X", ` + jsonLevel + ",\n" + `"schema": "x.json"}`),
		want: []string{`:5: env X: schema is only for format contracts (field-not-allowed)`},
	},
	{
		name: "MemberNotAContract", kind: stability.MalformedFile,
		text: contracts(`{"kind": "text", "name": "x", ` + jsonLevel + `, "members": {` + "\n" + `"a": "stable"}}`),
		want: []string{`:5: text x a: write "inherit" or a contract (malformed-file)`},
	},
	{
		name: "MemberMoreStable", kind: stability.MoreStableThanParent,
		text: contracts(`{"kind": "text", "name": "x", ` + jsonLevel + `, "members": {` + "\n" + `"a": {"stability": "stable", "since": "v1.0.0 (2023-01-10)"}}}`),
		want: []string{`:5: text x a: stable promises more than text x, which is experimental (more-stable-than-parent)`},
	},
	{
		name: "FormatNeedsOptions", kind: stability.MissingField,
		text: contracts(`{"kind": "format", "name": "x", ` + jsonLevel + `}`),
		want: []string{`:4: format x: direction is required for a format (missing-field)`, `:4: format x: schema is required for a format (missing-field)`},
	},
	{
		name: "BadFormatOptions", kind: stability.BadValue,
		text: contracts(`{"kind": "format", "name": "x", ` + jsonLevel + ",\n" + `"direction": "in",` + "\n" + `"protocols": "ext/1", "schema": "../x.json"}`),
		want: []string{
			`:4: format x: schema must be a path inside the module (bad-schema)`,
			`:5: format x: direction must be written, read or both (bad-value)`,
			`:6: format x: protocols must be a list of names (malformed-file)`,
		},
	},
	{
		name: "NoSchemaFile", kind: stability.BadSchema,
		text: contracts(`{"kind": "format", "name": "x", "direction": "read", "schema": "nope.json", ` + jsonLevel + `}`),
		want: []string{`:4: format x: cannot read nope.json (bad-schema)`},
	},
	{
		name: "SchemaNotJSON", kind: stability.BadSchema, text: siteFormat(siteMembers), schema: "type: object",
		want: []string{`:4: format site: site.schema.json is not a JSON object (bad-schema)`},
	},
	{
		name: "SchemaRefersElsewhere", kind: stability.BadSchema, text: siteFormat(""), schema: `{"$ref": "other.json"}`,
		want: []string{`:4: format site: site.schema.json has a $ref that can't be followed: other.json; a reference must point inside the same file (bad-schema)`},
	},
	{
		name: "FieldWithoutContract", kind: stability.MissingContract, text: siteFormat(`"/site": "inherit", "/pages": "inherit", "/pages/*/a~1b": "inherit", "/pages/*/children": "inherit"`),
		want: []string{`:4: format site /site/name: needs its own contract or "inherit" in members, because site.schema.json defines it (missing-contract)`},
	},
	{
		name: "FieldNotInSchema", kind: stability.UnknownMember, text: siteFormat(siteMembers + ",\n\"site\": \"inherit\""),
		want: []string{`:10: format site site: site.schema.json has no such field; write its path, such as /site or /pages/*/title (unknown-member)`},
	},
	{
		name: "UnknownProtocol", kind: stability.UnknownProtocol,
		text: contracts(`{"kind": "format", "name": "x", "direction": "read", "schema": "empty.json", "protocols": ["ext/2"], ` + jsonLevel + `}`),
		want: []string{`:4: format x: protocol "ext/2" has no contract in this file (unknown-protocol)`},
	},
}

func TestContractsFileProblems(t *testing.T) {
	for _, tt := range contractsFileCases {
		t.Run(tt.name, func(t *testing.T) {
			schema := tt.schema
			if schema == "" {
				schema = siteSchema
			}
			want := slices.Clone(tt.want)
			for i := range want {
				want[i] = contractsFile + want[i]
			}
			got := lint(t, load(t, map[string]string{contractsFile: tt.text, "site.schema.json": schema, "empty.json": "{}"}))
			assertLines(t, got, want)
		})
	}
}

// TestSchemaKeywords covers the places a JSON Schema can define a field.
func TestSchemaKeywords(t *testing.T) {
	index := load(t, map[string]string{
		"site.schema.json": `{
  "allOf": [{"properties": {"all": {}}}],
  "anyOf": [{"properties": {"any": {}}}, true],
  "oneOf": [{"properties": {"one": {}}}],
  "if": {"properties": {"all": {}}},
  "then": {"properties": {"then": {}}},
  "else": {"properties": {"else": {}}},
  "properties": {
    "map": {"additionalProperties": {"properties": {"v": {}}}},
    "pattern": {"patternProperties": {"^x": {"properties": {"v": {}}}}},
    "tuple": {"prefixItems": [{"properties": {"v": {}}}]},
    "self": {"$ref": "#"}
  }
}`,
		contractsFile: siteFormat(`"/all": "inherit", "/any": "inherit", "/one": "inherit", "/then": "inherit", "/else": "inherit",
"/map": "inherit", "/map/*/v": "inherit", "/pattern": "inherit", "/pattern/*/v": "inherit",
"/tuple": "inherit", "/tuple/*/v": "inherit", "/self": "inherit"`),
	})
	assertLines(t, lint(t, index), []string{})
}
