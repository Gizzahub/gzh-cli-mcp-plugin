// Copyright (c) 2025 Gizzahub
// SPDX-License-Identifier: MIT

// Package command provides CLI commands for mcp-plugin.
package command

import (
	"fmt"

	"github.com/gizzahub/gzh-cli-core/cli"
	"github.com/spf13/cobra"
)

func newRootCommand() *cobra.Command {
	rootCmd := &cobra.Command{
		Use:   "mcp-plugin",
		Short: "MCP Plugin Manager for Claude Code",
		Long: `MCP Plugin Manager - Manage MCP (Model Context Protocol) servers.

This tool helps manage MCP servers used by Claude Code and similar AI tools.
It provides commands to list, enable, disable, and configure MCP servers.

Examples:
  # List all MCP servers
  mcp-plugin list

  # List enabled servers only
  mcp-plugin list --enabled

  # Show server configuration
  mcp-plugin config show

  # Enable a server
  mcp-plugin enable context7

  # Disable a server
  mcp-plugin disable context7`,
		SilenceUsage:  true,
		SilenceErrors: true,
	}

	var diagnostics cli.GlobalFlags
	cli.AddGlobalV2Flags(rootCmd, &diagnostics)
	cli.DeclareTextOutput(rootCmd)
	rootCmd.PersistentPreRun = func(cmd *cobra.Command, _ []string) {
		if diagnostics.Verbose || diagnostics.Debug {
			cmd.PrintErrln(cmd.CommandPath())
		}
	}
	rootCmd.AddCommand(newListCmd())
	rootCmd.AddCommand(newConfigCmd())
	rootCmd.AddCommand(newVersionCmd())
	rootCmd.AddCommand(newEnableCmd())
	rootCmd.AddCommand(newDisableCmd())
	rootCmd.AddCommand(newInstallCmd())
	rootCmd.AddCommand(newRemoveCmd())
	rootCmd.AddCommand(newSearchCmd())
	rootCmd.AddCommand(newInfoCmd())
	rootCmd.AddCommand(newServerCmd())
	rootCmd.AddCommand(newUpdateCmd())
	cli.DeclareCobraBuiltins(rootCmd)
	return rootCmd
}

// Execute runs the validated command tree.
func Execute() error {
	root := newRootCommand()
	if err := cli.ValidateOutputTree(root); err != nil {
		return fmt.Errorf("validate output policy: %w", err)
	}
	return root.Execute()
}
