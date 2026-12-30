// Copyright (c) 2025 Gizzahub
// SPDX-License-Identifier: MIT

package command

import (
	"context"
	"fmt"
	"net/http"
	"os/exec"
	"strings"
	"time"

	"github.com/gizzahub/gzh-cli-core/cli"
	"github.com/gizzahub/gzh-cli-mcp-plugin/pkg/config"
	"github.com/spf13/cobra"
)

func newServerCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "server",
		Short: "Manage MCP servers",
		Long: `Server management commands for MCP servers.

Note: Claude Code manages MCP server lifecycle internally.
These commands help verify server configuration and availability.

Examples:
  # Check status of all servers
  mcp-plugin server status

  # Check status of a specific server
  mcp-plugin server status context7

  # Show detailed server information
  mcp-plugin server info kubernetes`,
	}

	cmd.AddCommand(newServerStatusCmd())
	cmd.AddCommand(newServerInfoCmd())

	return textCommand(cmd)
}

func newServerStatusCmd() *cobra.Command {
	var output cli.OutputV2Flags
	var checkHealth bool

	cmd := &cobra.Command{
		Use:   "status [server]",
		Short: "Check MCP server status",
		Long: `Check the status and health of MCP servers.

Without arguments, checks all configured servers.
With a server name, checks only that specific server.

Status checks include:
- Configuration validity
- Enabled/disabled state
- HTTP server reachability (with --health flag)
- Command availability (with --health flag)

Examples:
  # Quick status of all servers
  mcp-plugin server status

  # Check with health probes
  mcp-plugin server status --health

  # Check specific server
  mcp-plugin server status context7 --health`,
		RunE: func(cmd *cobra.Command, args []string) error {
			options, err := output.Resolve()
			if err != nil {
				return err
			}
			return runServerStatus(cmd, options, args, checkHealth)
		},
	}

	cmd.Flags().BoolVar(&checkHealth, "health", false, "Perform health checks (HTTP ping, command verification)")

	cli.AddOutputV2Flags(cmd, &output)
	return cmd
}

func newServerInfoCmd() *cobra.Command {
	var output cli.OutputV2Flags
	cmd := &cobra.Command{
		Use:   "info <server>",
		Short: "Show detailed server information",
		Long: `Display detailed configuration information for an MCP server.

Shows:
- Server type (http, command, stdio)
- Configuration source file
- Command and arguments (for command-based servers)
- URL and headers (for HTTP servers)
- Environment variables

Examples:
  mcp-plugin server info context7
  mcp-plugin server info kubernetes`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			options, err := output.Resolve()
			if err != nil {
				return err
			}
			return runServerInfo(cmd, options, args[0])
		},
	}

	cli.AddOutputV2Flags(cmd, &output)
	return cmd
}

func runServerStatus(cmd *cobra.Command, options cli.OutputOptions, args []string, checkHealth bool) error {
	reader := config.NewReader()

	servers, err := reader.ListMCPServers()
	if err != nil {
		return fmt.Errorf("failed to list servers: %w", err)
	}

	if len(servers) == 0 && len(args) == 0 && options.Format == outputText {
		fmt.Println("No MCP servers configured.")
		return nil
	}

	// Filter by name if provided
	var targetName string
	if len(args) > 0 {
		targetName = args[0]
	}

	var found bool
	rows := make([]map[string]any, 0, len(servers))
	for _, server := range servers {
		if targetName != "" && server.Name != targetName {
			continue
		}
		found = true
		if options.Format != outputText {
			rows = append(rows, serverReport(server, checkHealth, options.Summary))
			continue
		}

		// Basic status
		status := statusDisabled
		statusIcon := "○"
		if server.Enabled {
			status = statusEnabled
			statusIcon = "●"
		}

		fmt.Printf("%s %s (%s)\n", statusIcon, server.Name, status)
		fmt.Printf("  Type: %s\n", server.Type)

		if checkHealth {
			health := checkServerHealth(server)
			fmt.Printf("  Health: %s\n", health)
		}

		fmt.Println()
	}

	if targetName != "" && !found {
		return fmt.Errorf("server '%s' not found", targetName)
	}

	if options.Format != outputText {
		return printDocument(cmd, options, map[string]any{fieldTotal: len(rows), "servers": rows})
	}
	return nil
}

func serverReport(server config.MCPServer, checkHealth, summary bool) map[string]any {
	report := map[string]any{fieldName: server.Name, fieldType: server.Type, statusEnabled: server.Enabled}
	if !summary {
		report["source"] = server.Source
	}
	if checkHealth {
		report["health"] = checkServerHealth(server)
	}
	return report
}

func runServerInfo(cmd *cobra.Command, options cli.OutputOptions, name string) error {
	reader := config.NewReader()

	servers, err := reader.ListMCPServers()
	if err != nil {
		return fmt.Errorf("failed to list servers: %w", err)
	}

	for _, server := range servers {
		if server.Name != name {
			continue
		}
		if options.Format != outputText {
			return printDocument(cmd, options, serverReport(server, true, options.Summary))
		}
		printServerInfo(server)
		return nil
	}

	return fmt.Errorf("server '%s' not found", name)
}

func printServerInfo(server config.MCPServer) {
	fmt.Printf("Server: %s\n", server.Name)
	fmt.Printf("─────────────────────────────────\n")

	status := statusDisabled
	if server.Enabled {
		status = statusEnabled
	}
	fmt.Printf("Status: %s\n", status)
	fmt.Printf("Type: %s\n", server.Type)
	fmt.Printf("Source: %s\n", server.Source)

	printCommandConfig(server)
	printHTTPConfig(server)

	fmt.Printf("\nHealth Check:\n")
	fmt.Printf("  %s\n", checkServerHealth(server))
}

func printCommandConfig(server config.MCPServer) {
	if server.Command == "" {
		return
	}
	fmt.Printf("\nCommand Configuration:\n")
	fmt.Printf("  Command: %s\n", server.Command)
	if len(server.Args) > 0 {
		fmt.Printf("  Args: %s\n", strings.Join(server.Args, " "))
	}
	path, err := exec.LookPath(server.Command)
	if err != nil {
		fmt.Printf("  ⚠️  Command not found in PATH\n")
		return
	}
	fmt.Printf("  Path: %s\n", path)
}

func printHTTPConfig(server config.MCPServer) {
	if server.URL == "" {
		return
	}
	fmt.Printf("\nHTTP Configuration:\n")
	fmt.Printf("  URL: %s\n", server.URL)
	if len(server.Headers) == 0 {
		return
	}
	fmt.Printf("  Headers:\n")
	for key, value := range server.Headers {
		fmt.Printf("    %s: %s\n", key, maskSensitiveHeader(key, value))
	}
}

func maskSensitiveHeader(key, value string) string {
	lower := strings.ToLower(key)
	if !strings.Contains(lower, "auth") &&
		!strings.Contains(lower, "token") &&
		!strings.Contains(lower, "key") {
		return value
	}
	if len(value) > 8 {
		return value[:4] + "..." + value[len(value)-4:]
	}
	return "****"
}

func checkServerHealth(server config.MCPServer) string {
	switch {
	case server.URL != "":
		return checkHTTPHealth(server.URL)
	case server.Command != "":
		return checkCommandHealth(server.Command)
	default:
		return "⚠️  Unknown server type"
	}
}

func checkHTTPHealth(url string) string {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodHead, url, http.NoBody)
	if err != nil {
		return "❌ Invalid URL"
	}

	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		// Try GET if HEAD fails
		req.Method = http.MethodGet
		resp, err = client.Do(req)
		if err != nil {
			return "❌ Unreachable"
		}
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode >= 200 && resp.StatusCode < 400 {
		return fmt.Sprintf("✅ Reachable (HTTP %d)", resp.StatusCode)
	}
	return fmt.Sprintf("⚠️  HTTP %d", resp.StatusCode)
}

func checkCommandHealth(command string) string {
	path, err := exec.LookPath(command)
	if err != nil {
		return fmt.Sprintf("❌ Command not found: %s", command)
	}
	return fmt.Sprintf("✅ Command available: %s", path)
}
