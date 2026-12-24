//stability:spec v0.1

package stability

import (
	"slices"
	"strconv"
	"strings"
)

// checkCovered reports text and environment variables in the source that have
// no contract, for the kinds the module chooses to cover.
func (x *Index) checkCovered(cover []ContractKind) (problems []Problem) {
	seen := map[string]bool{}
	for _, call := range x.calls {
		if !slices.Contains(cover, call.kind) {
			continue
		}
		if call.unread {
			problems = append(problems, unreadCall(call))
		}
		for _, value := range call.values {
			key := string(call.kind) + " " + strconv.Quote(value)
			if seen[key] || x.hasContract(call.kind, value) {
				continue
			}
			seen[key] = true
			problems = append(problems, Problem{
				Kind: MissingContract, File: call.file, Line: call.line, Symbol: key,
				Message: "has no contract in " + string(ContractsPath),
			})
		}
	}
	for _, kind := range []ContractKind{FormatContract, CommandContract, ProtocolContract} {
		if slices.Contains(cover, kind) && !x.hasKind(kind) {
			problems = append(problems, Problem{
				Kind: MissingContract, File: ContractsPath, Line: 1,
				Message: "the module covers " + string(kind) + ", but the file has no " + string(kind) + " contract",
			})
		}
	}
	if slices.Contains(cover, TextContract) {
		problems = append(problems, x.unusedText()...)
	}
	return problems
}

func (x *Index) hasKind(kind ContractKind) bool {
	return x.Contracts != nil && slices.ContainsFunc(x.Contracts.Entries, func(entry Entry) bool {
		return entry.Kind == kind
	})
}

func unreadCall(call sourceCall) Problem {
	message := "this text is built at run time, so it can't have a contract; use a template, such as Printf's format"
	if call.kind == EnvContract {
		message = "this environment variable's name is built at run time, so lint can't tell whether it has a contract"
	}
	return Problem{Kind: UnreadValue, Warning: true, File: call.file, Line: call.line, Message: message}
}

// hasContract reports whether the contracts file covers a text or environment
// variable. A text contract's own name only names a group of texts.
func (x *Index) hasContract(kind ContractKind, value string) (found bool) {
	if x.Contracts == nil {
		goto end
	}
	for _, entry := range x.Contracts.Entries {
		if entry.Kind != kind {
			continue
		}
		if kind == TextContract {
			found = entry.Member == value
		} else {
			found = entry.Name == value
		}
		if found {
			goto end
		}
	}
end:
	return found
}

// unusedText reports each contract for a text that the source doesn't have,
// because it was reworded or removed.
func (x *Index) unusedText() (problems []Problem) {
	var used []string

	if x.Contracts == nil {
		goto end
	}
	for _, call := range x.calls {
		if call.kind == TextContract {
			used = append(used, call.values...)
		}
	}
	for _, entry := range x.Contracts.Entries {
		if entry.Kind == TextContract && entry.Member != "" && !slices.Contains(used, entry.Member) {
			problems = append(problems, Problem{
				Kind: UnknownMember, File: x.Contracts.Path, Line: entry.Line, Symbol: entry.String(),
				Message: "no such text in the source",
			})
		}
	}
end:
	return problems
}

// removalsDue warns about each deprecated thing that is still there after its
// RemoveAfter date.
func (x *Index) removalsDue(today Date) (problems []Problem) {
	for _, pkg := range x.Packages {
		for _, sym := range pkg.Symbols {
			if sym.Contract.removalDue(today) && !sym.Inherited {
				problems = append(problems, removalDue(Problem{File: sym.File, Line: sym.Line, Symbol: sym.Name}, sym.Contract))
			}
		}
	}
	if x.Contracts == nil {
		goto end
	}
	for _, entry := range x.Contracts.Entries {
		if entry.Contract.removalDue(today) && !entry.Inherited {
			problems = append(problems, removalDue(Problem{File: x.Contracts.Path, Line: entry.Line, Symbol: entry.String()}, entry.Contract))
		}
	}
end:
	return problems
}

func (c *Contract) removalDue(today Date) bool {
	return c != nil && today != "" && c.Stability == Deprecated && c.RemoveAfter != "" && c.RemoveAfter.Before(today)
}

func removalDue(at Problem, c *Contract) Problem {
	at.Kind = RemovalDue
	at.Warning = true
	at.Message = "deprecated, and its removal date " + string(c.RemoveAfter) + " has passed"
	return at
}

// CountErrors returns how many of the problems are not just warnings.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-24)
func CountErrors(problems []Problem) (count int) {
	for _, problem := range problems {
		if !problem.Warning {
			count++
		}
	}
	return count
}

// validateCover reports a kind the spec does not define.
func validateCover(cover []ContractKind) (err error) {
	for _, kind := range cover {
		if !slices.Contains(ContractKinds(), kind) {
			err = NewErr(ErrInvalidCover, "kind", kind, "reason", "use "+kindNames())
			goto end
		}
	}
end:
	return err
}

// validateTextFunctions reports a function not written as Load needs it.
func validateTextFunctions(functions []string) (err error) {
	for _, function := range functions {
		dot := strings.LastIndex(function, ".")
		if dot < 0 || dot == len(function)-1 || strings.HasSuffix(function[:dot], "/") {
			err = NewErr(ErrInvalidTextFunction, "function", function, "reason", "write it as example.com/pkg.Name, or .Name for a method")
			goto end
		}
	}
end:
	return err
}
