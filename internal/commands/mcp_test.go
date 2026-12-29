// Copyright (C) 2026 Ariel Frischer
// SPDX-License-Identifier: AGPL-3.0-or-later

package commands

import (
	"bytes"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/require"

	"github.com/repobird/repobird-cli/internal/config"
)

func TestTBDMCPCommandRegisteredAndRequiresKey(t *testing.T) {
	command, _, err := rootCmd.Find([]string{"mcp"})
	require.NoError(t, err)
	require.Equal(t, "mcp", command.Name())
	previous := cfg
	t.Cleanup(func() { cfg = previous })
	for _, empty := range []*config.SecureConfig{nil, {}, {Config: &config.Config{}}} {
		cfg = empty
		cmd := newMCPCommand()
		var out, diagnostics bytes.Buffer
		cmd.SetOut(&out)
		cmd.SetErr(&diagnostics)
		cmd.SetIn(strings.NewReader(""))
		require.ErrorContains(t, cmd.Execute(), "API key")
		require.Empty(t, out.String())
		require.Empty(t, diagnostics.String())
	}
}

func TestTBDMCPCommandRejectsPositionalArguments(t *testing.T) {
	cmd := newMCPCommand()
	cmd.SetArgs([]string{"unexpected"})
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	require.Error(t, cmd.Execute())
	require.Empty(t, out.String())
}

func TestTBDAgentDocsAreCompactPlainMarkdown(t *testing.T) {
	cmd := &cobra.Command{Use: "docs", RunE: docsCmd.RunE, Args: docsCmd.Args}
	cmd.Flags().Bool("agents", false, "agent usage")
	cmd.SetArgs([]string{"--agents"})
	var out bytes.Buffer
	cmd.SetOut(&out)
	require.NoError(t, cmd.Execute())
	text := out.String()
	require.True(t, strings.HasPrefix(text, "# RepoBird tools for agents\n"))
	require.Less(t, len(text), 2500)
	for _, word := range []string{"create_run", "get_status", "list_repos", "get_logs", "run_id", "after_seq", "credits", "OpenCode", "repobird run --json", "idempotencyKey"} {
		require.Contains(t, text, word)
	}
	require.NotContains(t, text, "\x1b[")
	for _, name := range []string{"man", "markdown", "yaml"} {
		command, _, err := docsCmd.Find([]string{name})
		require.NoError(t, err)
		require.Equal(t, name, command.Name())
	}
	require.NotNil(t, docsCmd.Flags().Lookup("agents"))
}
