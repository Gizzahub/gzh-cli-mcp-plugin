// Copyright (c) 2025 Gizzahub
// SPDX-License-Identifier: MIT

package command

import (
	"fmt"

	"github.com/gizzahub/gzh-cli-core/cli"
	"github.com/gizzahub/gzh-cli-mcp-plugin/internal/version"
	"github.com/spf13/cobra"
)

func newVersionCmd() *cobra.Command {
	var output cli.OutputV2Flags
	cmd := &cobra.Command{
		Use:   fieldVersion,
		Short: "Show version information",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			options, err := output.Resolve()
			if err != nil {
				return err
			}
			if options.Format == outputText {
				_, err = fmt.Fprintf(cmd.OutOrStdout(), "mcp-plugin version %s\n", version.Version)
				return err
			}
			return printDocument(cmd, options, map[string]string{fieldVersion: version.Version})
		},
	}
	cli.AddOutputV2Flags(cmd, &output)
	return cmd
}
