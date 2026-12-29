// Copyright (C) 2026 Ariel Frischer
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package mcpserver exposes the existing RepoBird API as typed MCP tools.
package mcpserver

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/repobird/repobird-cli/internal/api"
	"github.com/repobird/repobird-cli/internal/errors"
	"github.com/repobird/repobird-cli/internal/models"
	"github.com/repobird/repobird-cli/pkg/version"
)

type createRunInput struct {
	Prompt                string                          `json:"prompt" jsonschema:"Task description"`
	Repository            string                          `json:"repository" jsonschema:"Repository name, normally owner/repo"`
	Source                string                          `json:"source,omitempty" jsonschema:"Legacy alias for baseBranch"`
	Target                string                          `json:"target,omitempty" jsonschema:"Legacy target branch alias"`
	BaseBranch            string                          `json:"baseBranch,omitempty"`
	OutputMode            string                          `json:"outputMode,omitempty" jsonschema:"pull_request (default) or branch; pr is a compatibility alias"`
	OutputBranch          string                          `json:"outputBranch,omitempty"`
	PRTargetBranch        string                          `json:"prTargetBranch,omitempty"`
	OutputBranchPolicy    string                          `json:"outputBranchPolicy,omitempty" jsonschema:"create or reuse"`
	RunType               models.RunType                  `json:"runType,omitempty" jsonschema:"run (default), basic, pro, or legacy plan"`
	Title                 string                          `json:"title,omitempty"`
	Context               string                          `json:"context,omitempty"`
	Files                 []string                        `json:"files,omitempty"`
	OpenCodeModel         string                          `json:"opencodeModel,omitempty" jsonschema:"Optional opaque model preference; omitted by default"`
	OpenCodeProvider      string                          `json:"opencodeProvider,omitempty"`
	ReasoningEffort       string                          `json:"reasoningEffort,omitempty"`
	ProviderCredentialID  string                          `json:"providerCredentialId,omitempty"`
	ProviderMode          string                          `json:"providerMode,omitempty"`
	GitLabCredential      *models.GitLabCredentialRequest `json:"gitlabCredential,omitempty"`
	BranchOnly            bool                            `json:"branchOnly,omitempty"`
	AcknowledgePromptRisk bool                            `json:"acknowledgePromptRisk,omitempty"`
	IdempotencyKey        string                          `json:"idempotencyKey,omitempty" jsonschema:"Reuse for retries of the same submission"`
}

type runIDInput struct {
	RunID string `json:"run_id" jsonschema:"Run ID returned by create_run"`
}

type logsInput struct {
	RunID    string `json:"run_id" jsonschema:"Run ID returned by create_run"`
	AfterSeq int    `json:"after_seq,omitempty" jsonschema:"Only fetch records after this sequence; defaults to zero"`
}

type reposOutput struct {
	Repositories []models.APIRepository `json:"repositories"`
}

type logsOutput struct {
	Messages []models.RunLogMessage `json:"messages"`
}

type tools struct {
	apiKey string
	apiURL string
}

// New creates a server with four tools and no network activity until a tool is called.
func New(apiKey, apiURL string) *mcp.Server {
	t := &tools{apiKey: apiKey, apiURL: apiURL}
	server := mcp.NewServer(&mcp.Implementation{Name: "repobird", Version: version.GetVersion()}, nil)
	mcp.AddTool(server, &mcp.Tool{
		Name: "create_run", Description: "Submit an OpenCode coding task. Consumes credits and may modify the repository. Returns the new run ID and status; does not wait for completion.",
	}, t.createRun)
	mcp.AddTool(server, readTool("get_status", "Get the current run status and details."), t.getStatus)
	mcp.AddTool(server, readTool("list_repos", "List repositories available to the authenticated user."), t.listRepos)
	logTool := readTool("get_logs", "Fetch the current agent log snapshot, optionally after a sequence number. Does not follow or poll.")
	// Log records preserve new API fields via their custom JSON marshaler.
	logTool.OutputSchema = map[string]any{
		"type": "object", "required": []string{"messages"}, "additionalProperties": false,
		"properties": map[string]any{"messages": map[string]any{
			"type": "array", "items": map[string]any{"type": "object"},
		}},
	}
	mcp.AddTool(server, logTool, t.getLogs)
	return server
}

func readTool(name, description string) *mcp.Tool {
	return &mcp.Tool{Name: name, Description: description, Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true}}
}

func (t *tools) client() *api.Client {
	// Each concurrent call owns its retry state. Debug is disabled because the
	// existing retry logger writes to stdout, reserved for MCP messages.
	return api.NewClient(t.apiKey, t.apiURL, false)
}

func (t *tools) toolError(err error) error {
	if err == nil {
		return nil
	}
	message := errors.FormatUserError(err)
	if t.apiKey != "" {
		message = strings.ReplaceAll(message, t.apiKey, "[REDACTED]")
	}
	return fmt.Errorf("%s", message)
}

func (t *tools) createRun(ctx context.Context, _ *mcp.CallToolRequest, input createRunInput) (*mcp.CallToolResult, *models.RunResponse, error) {
	if strings.TrimSpace(input.Prompt) == "" || strings.TrimSpace(input.Repository) == "" {
		return nil, nil, fmt.Errorf("prompt and repository must be non-empty")
	}
	if input.RunType == "" {
		input.RunType = models.RunTypeRun
	}
	switch input.RunType {
	case models.RunTypeRun, models.RunTypePlan, models.RunTypeBasic, models.RunTypePro:
	default:
		return nil, nil, fmt.Errorf("runType must be run, plan, basic, or pro")
	}
	if input.OutputMode != "" && input.OutputMode != "pull_request" && input.OutputMode != "branch" && input.OutputMode != "pr" {
		return nil, nil, fmt.Errorf("outputMode must be pull_request or branch")
	}
	if input.OutputBranchPolicy != "" && input.OutputBranchPolicy != "create" && input.OutputBranchPolicy != "reuse" {
		return nil, nil, fmt.Errorf("outputBranchPolicy must be create or reuse")
	}
	request := input.runRequest().ToAPIRequest()
	run, err := t.client().CreateRunAPIWithContext(ctx, request)
	if err == nil && (run == nil || run.GetIDString() == "") {
		err = fmt.Errorf("API returned no run ID")
	}
	return nil, run, t.toolError(err)
}

func (input createRunInput) runRequest() *models.RunRequest {
	return &models.RunRequest{
		Prompt: input.Prompt, Repository: input.Repository, Source: input.Source, Target: input.Target,
		BaseBranch: input.BaseBranch, OutputMode: input.OutputMode, OutputBranch: input.OutputBranch,
		PRTargetBranch: input.PRTargetBranch, OutputBranchPolicy: input.OutputBranchPolicy,
		RunType: input.RunType, Title: input.Title, Context: input.Context, Files: input.Files,
		OpenCodeModel: input.OpenCodeModel, OpenCodeProvider: input.OpenCodeProvider, ReasoningEffort: input.ReasoningEffort,
		ProviderCredentialID: input.ProviderCredentialID, ProviderMode: input.ProviderMode, GitLabCredential: input.GitLabCredential,
		BranchOnly: input.BranchOnly, AcknowledgePromptRisk: input.AcknowledgePromptRisk, IdempotencyKey: input.IdempotencyKey,
	}
}

func (t *tools) getStatus(ctx context.Context, _ *mcp.CallToolRequest, input runIDInput) (*mcp.CallToolResult, *models.RunResponse, error) {
	if strings.TrimSpace(input.RunID) == "" {
		return nil, nil, fmt.Errorf("run_id must be non-empty")
	}
	run, err := t.client().GetRunWithContext(ctx, url.PathEscape(input.RunID))
	if err == nil && (run == nil || run.GetIDString() == "") {
		err = fmt.Errorf("API returned no run ID")
	}
	return nil, run, t.toolError(err)
}

func (t *tools) listRepos(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, reposOutput, error) {
	repos, err := t.client().ListRepositories(ctx)
	if repos == nil {
		repos = []models.APIRepository{}
	}
	return nil, reposOutput{Repositories: repos}, t.toolError(err)
}

func (t *tools) getLogs(ctx context.Context, _ *mcp.CallToolRequest, input logsInput) (*mcp.CallToolResult, logsOutput, error) {
	if strings.TrimSpace(input.RunID) == "" || input.AfterSeq < 0 {
		return nil, logsOutput{}, fmt.Errorf("run_id must be non-empty and after_seq must be non-negative")
	}
	messages, err := t.client().GetRunLogs(ctx, input.RunID, input.AfterSeq)
	if messages == nil {
		messages = []models.RunLogMessage{}
	}
	return nil, logsOutput{Messages: messages}, t.toolError(err)
}
