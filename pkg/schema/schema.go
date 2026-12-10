package schema

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

// Document is the CLI Schema v1 root object emitted by `<tool> __schema`
// (see schemas/cli-schema-v1.schema.json).
type Document struct {
	SchemaVersion        int       `json:"schemaVersion"`
	Name                 string    `json:"name"`
	Version              string    `json:"version"`
	Description          string    `json:"description,omitempty"`
	ReservedMetaCommands []string  `json:"reservedMetaCommands,omitempty"`
	Commands             []Command `json:"commands"`
}

// Command describes one CLI verb or subcommand in the live command tree.
type Command struct {
	Name        string    `json:"name"`
	Group       string    `json:"group,omitempty"`
	Short       string    `json:"short"`
	Usage       string    `json:"usage,omitempty"`
	Example     string    `json:"example,omitempty"`
	Flags       []Flag    `json:"flags,omitempty"`
	Subcommands []Command `json:"subcommands,omitempty"`
}

// Flag describes one CLI flag on a Command.
type Flag struct {
	Name        string `json:"name"`
	Short       string `json:"short,omitempty"`
	Type        string `json:"type"`
	Default     string `json:"default,omitempty"`
	Description string `json:"description,omitempty"`
	Required    bool   `json:"required,omitempty"`
}

var validFlagTypes = map[string]bool{
	"string": true, "bool": true, "int": true, "duration": true, "stringSlice": true,
}

// Validate checks all CLI Schema v1 invariants on d and returns any violations.
func (d *Document) Validate() []string {
	var errs []string
	if d.SchemaVersion != 1 {
		errs = append(errs, fmt.Sprintf("schemaVersion must be 1, got %d", d.SchemaVersion))
	}
	if strings.TrimSpace(d.Name) == "" {
		errs = append(errs, "name must be a non-empty string")
	}
	if strings.TrimSpace(d.Version) == "" {
		errs = append(errs, "version must be a non-empty string")
	}
	if d.Commands == nil {
		errs = append(errs, "commands must be a JSON array (not null)")
	}
	for i, c := range d.Commands {
		errs = append(errs, validateCommand(fmt.Sprintf("commands[%d]", i), c)...)
	}
	return errs
}

func validateCommand(prefix string, c Command) []string {
	var errs []string
	if strings.TrimSpace(c.Name) == "" {
		errs = append(errs, fmt.Sprintf("%s.name must be non-empty", prefix))
	}
	if strings.TrimSpace(c.Short) == "" {
		errs = append(errs, fmt.Sprintf("%s.short must be non-empty", prefix))
	}
	for i, fl := range c.Flags {
		if strings.TrimSpace(fl.Name) == "" {
			errs = append(errs, fmt.Sprintf("%s.flags[%d].name must be non-empty", prefix, i))
		}
		if !validFlagTypes[fl.Type] {
			errs = append(errs, fmt.Sprintf("%s.flags[%d].type %q is invalid", prefix, i, fl.Type))
		}
	}
	for i, sub := range c.Subcommands {
		errs = append(errs, validateCommand(fmt.Sprintf("%s.subcommands[%d]", prefix, i), sub)...)
	}
	return errs
}

// WriteJSON validates d (filling SchemaVersion=1 if zero) and encodes it as
// indented UTF-8 JSON to w.
func (d *Document) WriteJSON(w io.Writer) error {
	if d.SchemaVersion == 0 {
		d.SchemaVersion = 1
	}
	if d.Commands == nil {
		d.Commands = []Command{}
	}
	if errs := d.Validate(); len(errs) > 0 {
		return fmt.Errorf("invalid CLI Schema v1 document: %s", strings.Join(errs, "; "))
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(d)
}
