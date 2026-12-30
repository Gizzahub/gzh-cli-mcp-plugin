// Package command provides the terminal output policies for mcp-plugin.
package command

import (
	"github.com/gizzahub/gzh-cli-core/cli"
	"github.com/spf13/cobra"
)

const (
	outputText   = "text"
	fieldName    = "name"
	fieldVersion = "version"
	fieldTotal   = "total"
	fieldType    = "type"
)

func textCommand(cmd *cobra.Command) *cobra.Command {
	cli.DeclareTextOutput(cmd)
	return cmd
}

func printDocument(cmd *cobra.Command, options cli.OutputOptions, data any) error {
	return cli.NewOutput().SetWriter(cmd.OutOrStdout()).SetOptions(options).Print(data)
}

// Export is an importable protocol by default, independent of agent detection.
func explicitOutput(cmd *cobra.Command) bool {
	for _, name := range []string{"output", "format", "json", "llm", "summary", "full", "compact", "pretty"} {
		if cmd.Flags().Changed(name) {
			return true
		}
	}
	return false
}
