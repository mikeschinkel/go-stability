package stability

import (
	"path/filepath"
	"slices"
	"strings"

	"github.com/mikeschinkel/go-dt"
)

// checkCommands compares the command contracts with the files that describe
// the commands. A program has one file, which its top command's contract names.
func (r *contractsReader) checkCommands() {
	var top Entry
	var found bool

	files := map[string][]describedCommand{}
	for _, entry := range slices.Clone(r.file.Entries) {
		if entry.Kind != CommandContract || entry.Member != "" {
			continue
		}
		name, _, nested := strings.Cut(entry.Name, " ")
		if nested && entry.Description != "" {
			r.add(FieldNotAllowed, entry.Line, entry.String(), "only the contract for command "+name+" has a description")
		}
		top, found = r.command(name)
		if !found {
			r.add(MissingContract, entry.Line, entry.String(), "command "+name+" needs a contract too, to name the file that describes both")
			continue
		}
		if top.Description == "" {
			if !nested {
				r.add(MissingField, entry.Line, entry.String(), "description is required for a program's top command")
			}
			continue
		}
		commands, read := files[name]
		if !read {
			commands = r.readDescription(top)
			files[name] = commands
			r.checkUncontracted(top, commands)
		}
		r.checkCommand(entry, top.Description, commands)
	}
}

// readDescription returns the commands in the entry's description file, or
// none when the file has a problem.
func (r *contractsReader) readDescription(entry Entry) (commands []describedCommand) {
	var data []byte
	var reader descriptionReader
	var err error

	if !filepath.IsLocal(filepath.FromSlash(string(entry.Description))) {
		r.add(BadDescription, entry.Line, entry.String(), "description must be a path inside the module")
		goto end
	}
	data, err = dt.FilepathJoin(r.dir, entry.Description).ReadFile()
	if err != nil {
		r.add(BadDescription, entry.Line, entry.String(), "cannot read "+string(entry.Description))
		goto end
	}
	reader.path = entry.Description
	reader.read(data)
	r.problems = append(r.problems, reader.problems...)
	if len(reader.problems) == 0 {
		commands = reader.commands
		r.described[entry.Name] = reader.root
	}
end:
	return commands
}

// checkUncontracted reports each command in a description file that has no
// contract. The entry is the one that names the file.
func (r *contractsReader) checkUncontracted(entry Entry, commands []describedCommand) {
	for _, command := range commands {
		_, found := r.command(command.name)
		if !found {
			r.add(MissingContract, entry.Line, string(CommandContract)+" "+command.name, "needs a contract, because "+string(entry.Description)+" describes it")
			r.missing = append(r.missing, missingEntry{
				entry:   Entry{Kind: CommandContract, Name: command.name},
				members: command.members,
			})
		}
	}
}

// checkCommand compares one command's contract with the file that describes it.
func (r *contractsReader) checkCommand(entry Entry, file dt.RelFilepath, commands []describedCommand) {
	var described describedCommand
	var members []string

	if len(commands) == 0 {
		// The file's own problems are reported.
		goto end
	}
	for _, command := range commands {
		if command.name == entry.Name {
			described = command
		}
	}
	if described.name == "" {
		r.add(UnknownMember, entry.Line, entry.String(), string(file)+" describes no such command")
		goto end
	}
	for _, other := range r.file.Entries {
		if other.Kind != CommandContract || other.Name != entry.Name || other.Member == "" {
			continue
		}
		members = append(members, other.Member)
		if !slices.Contains(described.members, other.Member) {
			r.add(UnknownMember, other.Line, other.String(), string(file)+" describes no such flag, argument or exit code")
		}
	}
	for _, member := range described.members {
		if !slices.Contains(members, member) {
			r.add(MissingContract, entry.Line, entry.String()+" "+member, `needs its own contract or "inherit" in members, because `+string(file)+" describes it")
			r.missing = append(r.missing, missingEntry{entry: Entry{Kind: entry.Kind, Name: entry.Name, Member: member}})
		}
	}
	r.checkCommandLevel(entry, described.parent)
end:
	return
}

func (r *contractsReader) checkCommandLevel(entry Entry, parentName string) {
	parent, found := r.command(parentName)
	if found {
		r.checkLevel(entry, parent)
	}
}

// command returns the contract on a whole command.
func (r *contractsReader) command(name string) (command Entry, found bool) {
	for _, entry := range r.file.Entries {
		if entry.Kind == CommandContract && entry.Name == name && entry.Member == "" {
			command = entry
			found = true
			goto end
		}
	}
end:
	return command, found
}
