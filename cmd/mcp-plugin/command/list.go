// Copyright (c) 2025 Gizzahub
// SPDX-License-Identifier: MIT

package command

import (
	"cmp"
	"fmt"
	"slices"

	"github.com/gizzahub/gzh-cli-core/cli"
	"github.com/gizzahub/gzh-cli-mcp-plugin/pkg/config"
	"github.com/spf13/cobra"
)

func newListCmd() *cobra.Command {
	var listEnabledOnly bool
	output := cli.OutputV2Flags{DefaultRows: 20}
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List MCP servers",
		Long:  `List all configured MCP servers from Claude Code configuration.`,
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			options, err := output.Resolve()
			if err != nil {
				return err
			}
			return runList(cmd, options, listEnabledOnly)
		},
	}

	cmd.Flags().BoolVar(&listEnabledOnly, statusEnabled, false, "Show only enabled servers")

	cli.AddOutputV2Flags(cmd, &output)
	return cmd
}

func runList(cmd *cobra.Command, options cli.OutputOptions, listEnabledOnly bool) error {
	reader := config.NewReader()

	servers, err := reader.ListMCPServers()
	if err != nil {
		return fmt.Errorf("failed to list MCP servers: %w", err)
	}

	filtered := make([]config.MCPServer, 0, len(servers))
	for _, server := range servers {
		if !listEnabledOnly || server.Enabled {
			filtered = append(filtered, server)
		}
	}
	servers = filtered
	if options.Format != outputText {
		return printServers(cmd, options, servers)
	}
	if len(servers) == 0 {
		fmt.Fprintln(cmd.OutOrStdout(), "No MCP servers found.")
		return nil
	}

	fmt.Fprintf(cmd.OutOrStdout(), "Found %d MCP server(s):\n\n", len(servers))

	for _, server := range servers {
		status := statusDisabled
		if server.Enabled {
			status = statusEnabled
		}

		fmt.Fprintf(cmd.OutOrStdout(), "  %s (%s)\n", server.Name, status)
		fmt.Fprintf(cmd.OutOrStdout(), "    Type: %s\n", server.Type)
		if server.URL != "" {
			fmt.Fprintf(cmd.OutOrStdout(), "    URL: %s\n", server.URL)
		}
		if server.Command != "" {
			fmt.Fprintf(cmd.OutOrStdout(), "    Command: %s %v\n", server.Command, server.Args)
		}
		fmt.Fprintln(cmd.OutOrStdout())
	}

	return nil
}

// A server's URL, arguments and headers can contain credentials. Only expose
// the fields required to identify and inspect the server in machine output.
func printServers(cmd *cobra.Command, options cli.OutputOptions, servers []config.MCPServer) error {
	// Order a copy before truncation. Config readers iterate maps.
	servers = slices.Clone(servers)
	slices.SortFunc(servers, func(a, b config.MCPServer) int {
		if n := cmp.Or(cmp.Compare(a.Name, b.Name), cmp.Compare(a.Source, b.Source), cmp.Compare(a.Type, b.Type)); n != 0 {
			return n
		}
		if a.Enabled == b.Enabled {
			return 0
		}
		if a.Enabled {
			return -1
		}
		return 1
	})
	rows := make([]map[string]any, 0, len(servers))
	for _, server := range servers {
		row := map[string]any{fieldName: server.Name, statusEnabled: server.Enabled, fieldType: server.Type}
		if !options.Summary {
			row["source"] = server.Source
		}
		rows = append(rows, row)
	}
	total := len(rows)
	if options.MaxRows > 0 && total > options.MaxRows {
		rows = rows[:options.MaxRows]
	}
	return printDocument(cmd, options, map[string]any{fieldTotal: total, "omitted": total - len(rows), "servers": rows})
}
