package stability

import (
	"path/filepath"
	"slices"

	"github.com/mikeschinkel/go-dt"
)

// checkCommands compares the command contracts with the files that describe
// the commands.
func (r *contractsReader) checkCommands() {
	files := map[dt.RelFilepath][]describedCommand{}
	for _, entry := range slices.Clone(r.file.Entries) {
		if entry.Kind != CommandContract || entry.Member != "" {
			continue
		}
		if entry.Description == "" {
			r.add(MissingField, entry.Line, entry.String(), "description is required for a command")
			continue
		}
		commands, read := files[entry.Description]
		if !read {
			commands = r.readDescription(entry)
			files[entry.Description] = commands
			r.checkUncontracted(entry, commands)
		}
		r.checkCommand(entry, commands)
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
	}
end:
	return commands
}

// checkUncontracted reports each command in a description file that has no
// contract. The entry is the first that names the file.
func (r *contractsReader) checkUncontracted(entry Entry, commands []describedCommand) {
	for _, command := range commands {
		_, found := r.command(command.name)
		if !found {
			r.add(MissingContract, entry.Line, string(CommandContract)+" "+command.name, "needs a contract, because "+string(entry.Description)+" describes it")
			r.missing = append(r.missing, missingEntry{
				entry:   Entry{Kind: CommandContract, Name: command.name, Description: entry.Description},
				members: command.members,
			})
		}
	}
}

// checkCommand compares one command's contract with its description.
func (r *contractsReader) checkCommand(entry Entry, commands []describedCommand) {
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
		r.add(UnknownMember, entry.Line, entry.String(), string(entry.Description)+" describes no such command")
		goto end
	}
	for _, other := range r.file.Entries {
		if other.Kind != CommandContract || other.Name != entry.Name || other.Member == "" {
			continue
		}
		members = append(members, other.Member)
		if !slices.Contains(described.members, other.Member) {
			r.add(UnknownMember, other.Line, other.String(), string(entry.Description)+" describes no such option, argument or exit code")
		}
	}
	for _, member := range described.members {
		if !slices.Contains(members, member) {
			r.add(MissingContract, entry.Line, entry.String()+" "+member, `needs its own contract or "inherit" in members, because `+string(entry.Description)+" describes it")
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
