// Copyright (C) 2026 Ariel Frischer
// SPDX-License-Identifier: AGPL-3.0-or-later

package commands

import (
	"io"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/spf13/cobra"

	"github.com/repobird/repobird-cli/internal/errors"
	"github.com/repobird/repobird-cli/internal/mcpserver"
	"github.com/repobird/repobird-cli/internal/utils"
)

func newMCPCommand() *cobra.Command {
	return &cobra.Command{
		Use: "mcp", Short: "Serve RepoBird tools over MCP stdio",
		Long: "Serve create_run, get_status, list_repos, and get_logs over MCP stdin/stdout.\nUses the same API key and API URL configuration as other commands.",
		Args: cobra.NoArgs, SilenceUsage: true, SilenceErrors: true,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if cfg == nil || cfg.Config == nil || cfg.APIKey == "" {
				return errors.NoAPIKeyError()
			}
			server := mcpserver.New(cfg.APIKey, utils.GetAPIURL(cfg.APIURL))
			// IOTransport gives Cobra's streams the same newline-delimited
			// transport as StdioTransport without closing process-owned streams.
			return server.Run(cmd.Context(), &mcp.IOTransport{
				Reader: io.NopCloser(cmd.InOrStdin()), Writer: mcpOutput{cmd.OutOrStdout()},
			})
		},
	}
}

type mcpOutput struct{ io.Writer }

func (mcpOutput) Close() error { return nil }
