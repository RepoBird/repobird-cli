// Copyright (C) 2025 Ariel Frischer
// SPDX-License-Identifier: AGPL-3.0-or-later

package models

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/repobird/repobird-cli/internal/prompts"
)

type RunType string

const (
	RunTypeRun   RunType = "run"
	RunTypePlan  RunType = "plan"
	RunTypeBasic RunType = "basic"
	RunTypePro   RunType = "pro"
)

type RunStatus string

const (
	StatusQueued       RunStatus = "QUEUED"
	StatusInitializing RunStatus = "INITIALIZING"
	StatusProcessing   RunStatus = "PROCESSING"
	StatusPostProcess  RunStatus = "POST_PROCESS"
	StatusDone         RunStatus = "DONE"
	StatusFailed       RunStatus = "FAILED"
)

type RunRequest struct {
	Prompt                string                   `json:"prompt"`
	Repository            string                   `json:"repository"` // User-facing field name
	Source                string                   `json:"source"`     // Legacy alias for baseBranch
	Target                string                   `json:"target"`     // Legacy alias; branch-only maps to outputBranch
	BaseBranch            string                   `json:"baseBranch,omitempty"`
	OutputMode            string                   `json:"outputMode,omitempty"`
	OutputBranch          string                   `json:"outputBranch,omitempty"`
	PRTargetBranch        string                   `json:"prTargetBranch,omitempty"`
	OutputBranchPolicy    string                   `json:"outputBranchPolicy,omitempty"`
	RunType               RunType                  `json:"runType"`
	Title                 string                   `json:"title,omitempty"`
	Context               string                   `json:"context,omitempty"`
	Files                 []string                 `json:"files,omitempty"`
	ProviderCredentialID  string                   `json:"providerCredentialId,omitempty"`
	ProviderMode          string                   `json:"providerMode,omitempty"`
	OpenCodeModel         string                   `json:"opencodeModel,omitempty"`
	OpenCodeProvider      string                   `json:"opencodeProvider,omitempty"`
	ReasoningEffort       string                   `json:"reasoningEffort,omitempty"`
	GitLabCredential      *GitLabCredentialRequest `json:"gitlabCredential,omitempty"`
	BranchOnly            bool                     `json:"branchOnly,omitempty"`
	AcknowledgePromptRisk bool                     `json:"acknowledgePromptRisk,omitempty"`
	IdempotencyKey        string                   `json:"idempotencyKey,omitempty"`
}

type GitLabCredentialRequest struct {
	Mode             string `json:"mode" yaml:"mode"`
	TokenReferenceID string `json:"tokenReferenceId" yaml:"tokenReferenceId"`
}

// RunConfig is a unified configuration structure for both JSON and Markdown configs
type RunConfig struct {
	Prompt                string                   `json:"prompt" yaml:"prompt"`
	Repository            string                   `json:"repository" yaml:"repository"`
	Source                string                   `json:"source" yaml:"source"`
	Target                string                   `json:"target" yaml:"target"`
	BaseBranch            string                   `json:"baseBranch,omitempty" yaml:"baseBranch,omitempty"`
	OutputMode            string                   `json:"outputMode,omitempty" yaml:"outputMode,omitempty"`
	OutputBranch          string                   `json:"outputBranch,omitempty" yaml:"outputBranch,omitempty"`
	PRTargetBranch        string                   `json:"prTargetBranch,omitempty" yaml:"prTargetBranch,omitempty"`
	OutputBranchPolicy    string                   `json:"outputBranchPolicy,omitempty" yaml:"outputBranchPolicy,omitempty"`
	RunType               string                   `json:"runType" yaml:"runType"`
	Title                 string                   `json:"title,omitempty" yaml:"title,omitempty"`
	Context               string                   `json:"context,omitempty" yaml:"context,omitempty"`
	Files                 []string                 `json:"files,omitempty" yaml:"files,omitempty"`
	ProviderCredentialID  string                   `json:"providerCredentialId,omitempty" yaml:"providerCredentialId,omitempty"`
	ProviderMode          string                   `json:"providerMode,omitempty" yaml:"providerMode,omitempty"`
	OpenCodeModel         string                   `json:"opencodeModel,omitempty" yaml:"opencodeModel,omitempty"`
	OpenCodeProvider      string                   `json:"opencodeProvider,omitempty" yaml:"opencodeProvider,omitempty"`
	ReasoningEffort       string                   `json:"reasoningEffort,omitempty" yaml:"reasoningEffort,omitempty"`
	GitLabCredential      *GitLabCredentialRequest `json:"gitlabCredential,omitempty" yaml:"gitlabCredential,omitempty"`
	BranchOnly            bool                     `json:"branchOnly,omitempty" yaml:"branchOnly,omitempty"`
	AcknowledgePromptRisk bool                     `json:"acknowledgePromptRisk,omitempty" yaml:"acknowledgePromptRisk,omitempty"`
	IdempotencyKey        string                   `json:"idempotencyKey,omitempty" yaml:"idempotencyKey,omitempty"`
}

// APIRunRequest is the structure that matches the actual API expectations
type APIRunRequest struct {
	Prompt                string                   `json:"prompt"`
	RepositoryName        string                   `json:"repositoryName"`
	SourceBranch          string                   `json:"sourceBranch,omitempty"`
	TargetBranch          string                   `json:"targetBranch,omitempty"`
	BaseBranch            string                   `json:"baseBranch,omitempty"`
	OutputMode            string                   `json:"outputMode,omitempty"`
	OutputBranch          string                   `json:"outputBranch,omitempty"`
	PRTargetBranch        string                   `json:"prTargetBranch,omitempty"`
	OutputBranchPolicy    string                   `json:"outputBranchPolicy,omitempty"`
	RunType               RunType                  `json:"runType"`
	Agent                 string                   `json:"agent,omitempty"`
	OpenCodeModel         string                   `json:"opencodeModel,omitempty"`
	OpenCodeProvider      string                   `json:"opencodeProvider,omitempty"`
	ReasoningEffort       string                   `json:"reasoningEffort,omitempty"`
	Title                 string                   `json:"title,omitempty"`
	Context               string                   `json:"context,omitempty"`
	Files                 []string                 `json:"files,omitempty"`
	FileHash              string                   `json:"fileHash,omitempty"`
	Force                 bool                     `json:"force,omitempty"`
	ProviderCredentialID  string                   `json:"providerCredentialId,omitempty"`
	ProviderMode          string                   `json:"providerMode,omitempty"`
	GitLabCredential      *GitLabCredentialRequest `json:"gitlabCredential,omitempty"`
	BranchOnly            bool                     `json:"branchOnly,omitempty"`
	AcknowledgePromptRisk bool                     `json:"acknowledgePromptRisk,omitempty"`
	IdempotencyKey        string                   `json:"idempotencyKey,omitempty"`
}

// ToAPIRequest converts user-facing RunRequest to API-compatible structure
func (r *RunRequest) ToAPIRequest() *APIRunRequest {
	config := &RunConfig{
		Source:             r.Source,
		Target:             r.Target,
		BaseBranch:         r.BaseBranch,
		OutputMode:         r.OutputMode,
		OutputBranch:       r.OutputBranch,
		PRTargetBranch:     r.PRTargetBranch,
		OutputBranchPolicy: r.OutputBranchPolicy,
		BranchOnly:         r.BranchOnly,
	}
	config.NormalizeBranchOutput()

	return &APIRunRequest{
		Prompt:                r.Prompt,
		RepositoryName:        r.Repository,
		SourceBranch:          config.Source,
		TargetBranch:          config.Target,
		BaseBranch:            config.BaseBranch,
		OutputMode:            config.OutputMode,
		OutputBranch:          config.OutputBranch,
		PRTargetBranch:        config.PRTargetBranch,
		OutputBranchPolicy:    config.OutputBranchPolicy,
		RunType:               r.RunType,
		Agent:                 "opencode",
		OpenCodeModel:         r.OpenCodeModel,
		OpenCodeProvider:      r.OpenCodeProvider,
		ReasoningEffort:       r.ReasoningEffort,
		Title:                 r.Title,
		Context:               r.Context,
		Files:                 r.Files,
		ProviderCredentialID:  r.ProviderCredentialID,
		ProviderMode:          r.ProviderMode,
		GitLabCredential:      r.GitLabCredential,
		BranchOnly:            config.BranchOnly,
		AcknowledgePromptRisk: r.AcknowledgePromptRisk,
		IdempotencyKey:        r.IdempotencyKey,
	}
}

// NormalizeBranchOutput applies legacy branch aliases to the branch-output model.
func (c *RunConfig) NormalizeBranchOutput() {
	if c.BaseBranch == "" {
		c.BaseBranch = c.Source
	}
	if c.OutputMode == "pr" {
		c.OutputMode = "pull_request"
	}
	if c.OutputMode == "" {
		if c.BranchOnly {
			c.OutputMode = "branch"
		} else {
			c.OutputMode = "pull_request"
		}
	}
	if c.OutputMode == "branch" {
		c.BranchOnly = true
		if c.OutputBranch == "" {
			c.OutputBranch = c.Target
		}
		return
	}
	if c.PRTargetBranch == "" {
		if c.Target != "" {
			c.PRTargetBranch = c.Target
		} else {
			c.PRTargetBranch = c.BaseBranch
		}
	}
}

type RunResponse struct {
	ID                 string    `json:"id"` // Now stored as string internally
	PublicID           string    `json:"publicId,omitempty"`
	Status             RunStatus `json:"status"`
	Repository         string    `json:"repository,omitempty"`     // Legacy field
	RepositoryName     string    `json:"repositoryName,omitempty"` // New API field
	RepoID             int       `json:"repoId,omitempty"`
	Source             string    `json:"source"`
	Target             string    `json:"target"`
	BaseBranch         string    `json:"baseBranch,omitempty"`
	OutputMode         string    `json:"outputMode,omitempty"`
	OutputBranch       string    `json:"outputBranch,omitempty"`
	PRTargetBranch     string    `json:"prTargetBranch,omitempty"`
	OutputBranchPolicy string    `json:"outputBranchPolicy,omitempty"`
	CreatedAt          time.Time `json:"createdAt"`
	UpdatedAt          time.Time `json:"updatedAt"`
	Prompt             string    `json:"prompt"`
	Title              string    `json:"title,omitempty"`
	Description        string    `json:"description,omitempty"`
	Context            string    `json:"context,omitempty"`
	Error              string    `json:"error,omitempty"`
	PullRequestURL     *string   `json:"prUrl,omitempty"`
	TriggerSource      *string   `json:"triggerSource,omitempty"`
	RunType            string    `json:"runType,omitempty"`
	Model              string    `json:"model,omitempty"`
	ReasoningEffort    string    `json:"reasoningEffort,omitempty"`
	Plan               string    `json:"plan,omitempty"`
	FileHash           string    `json:"fileHash,omitempty"`
}

// GetIDString returns the ID as a string
func (r *RunResponse) GetIDString() string {
	if r.ID == "" || r.ID == "null" {
		return ""
	}
	return r.ID
}

// GetURLID returns the preferred run identifier for browser URLs.
func (r *RunResponse) GetURLID() string {
	if r.PublicID != "" && r.PublicID != "null" {
		return r.PublicID
	}
	return r.GetIDString()
}

// GetRepositoryName returns the repository name from either field
func (r *RunResponse) GetRepositoryName() string {
	if r.RepositoryName != "" {
		return r.RepositoryName
	}
	return r.Repository
}

// UnmarshalJSON custom unmarshaler to handle ID field that can be string or number
func (r *RunResponse) UnmarshalJSON(data []byte) error {
	type Alias RunResponse
	aux := &struct {
		ID            interface{} `json:"id"`
		OpenCodeModel string      `json:"opencodeModel"`
		*Alias
	}{
		Alias: (*Alias)(r),
	}

	if err := json.Unmarshal(data, aux); err != nil {
		return err
	}

	// Convert ID to string regardless of its type
	if aux.ID != nil {
		switch v := aux.ID.(type) {
		case string:
			r.ID = v
		case float64:
			r.ID = strconv.FormatFloat(v, 'f', 0, 64)
		case int:
			r.ID = strconv.Itoa(v)
		default:
			r.ID = fmt.Sprintf("%v", v)
		}
	}
	if r.Model == "" {
		r.Model = aux.OpenCodeModel
	}

	return nil
}

type UserInfo struct {
	ID                  int            `json:"id,omitempty"`
	StringID            string         `json:"stringId,omitempty"` // Original string ID from API
	Email               string         `json:"email"`
	Name                string         `json:"name,omitempty"`
	GithubUsername      string         `json:"githubUsername,omitempty"`
	RemainingRuns       int            `json:"remainingRuns"`     // Deprecated: use RemainingProRuns
	TotalRuns           int            `json:"totalRuns"`         // Deprecated: use ProTotalRuns
	RemainingProRuns    int            `json:"remainingProRuns"`  // Pro runs remaining (displayed as "Runs Left")
	RemainingPlanRuns   int            `json:"remainingPlanRuns"` // Plan runs remaining (displayed as "Plan Runs Left")
	ProTotalRuns        int            `json:"proTotalRuns"`      // Total pro runs in tier (displayed as "Run Total")
	PlanTotalRuns       int            `json:"planTotalRuns"`     // Total plan runs in tier (displayed as "Plan Run Total")
	Tier                string         `json:"tier"`
	TierDetails         *Tier          `json:"tierDetails,omitempty"`
	CreditBalance       *CreditBalance `json:"creditBalance,omitempty"`
	LastPeriodResetDate *time.Time     `json:"lastPeriodResetDate,omitempty"`
}

type CreditBalance struct {
	AvailableCredits       float64 `json:"availableCredits"`
	MonthlyIncludedCredits float64 `json:"monthlyIncludedCredits"`
	PurchasedCredits       float64 `json:"purchasedCredits"`
	ReservedCredits        float64 `json:"reservedCredits"`
}

func FormatCredits(value float64) string {
	rounded := math.Round(value*100) / 100
	return strconv.FormatFloat(rounded, 'f', -1, 64)
}

type ListRunsResponse struct {
	Data     []*RunResponse      `json:"data"`
	Metadata *PaginationMetadata `json:"metadata"`
}

type SingleRunResponse struct {
	Data     *RunResponse        `json:"data"`
	Metadata *PaginationMetadata `json:"metadata"`
}

type PaginationMetadata struct {
	CurrentPage int `json:"currentPage"`
	Total       int `json:"total"`
	TotalPages  int `json:"totalPages"`
}

// FileHashEntry represents a file hash entry from the API
type FileHashEntry struct {
	IssueRunID int    `json:"issueRunId"`
	FileHash   string `json:"fileHash"`
}

// FileHashesResponse represents the response from /api/v1/runs/hashes
type FileHashesResponse struct {
	Data []FileHashEntry `json:"data"`
}

// LoadRunConfigFromFile loads a RunConfig from a JSON file
func LoadRunConfigFromFile(filepath string) (*RunConfig, error) {
	config, _, err := LoadRunConfigFromFileWithPrompts(filepath)
	return config, err
}

// LoadRunConfigFromFileWithPrompts loads a RunConfig from a JSON file with validation prompts
func LoadRunConfigFromFileWithPrompts(filepath string) (*RunConfig, *prompts.ValidationPromptHandler, error) {
	file, err := os.Open(filepath)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to open file: %w", err)
	}
	defer func() { _ = file.Close() }()

	return parseJSONWithUnknownFieldsAndPrompts(file)
}

// parseJSONWithUnknownFieldsAndPrompts parses JSON allowing unknown fields and creates validation prompts
func parseJSONWithUnknownFieldsAndPrompts(file *os.File) (*RunConfig, *prompts.ValidationPromptHandler, error) {
	// Reset file position for multiple reads
	if _, err := file.Seek(0, 0); err != nil {
		return nil, nil, fmt.Errorf("failed to reset file position: %w", err)
	}

	// First, parse into a generic map to detect unknown fields
	var genericMap map[string]interface{}
	if err := json.NewDecoder(file).Decode(&genericMap); err != nil {
		return nil, nil, fmt.Errorf("failed to parse JSON: %w", err)
	}

	// Create validation prompt handler
	promptHandler := prompts.NewValidationPromptHandler()

	// Check for unsupported fields and create prompts
	unsupportedFields, suggestions := findUnsupportedJSONFieldsWithSuggestions(genericMap)

	// Add field suggestion prompts
	for field, suggestion := range suggestions {
		promptHandler.AddFieldSuggestionPrompt(field, suggestion)
	}

	// Add general unknown field warning if there are fields without suggestions
	var fieldsWithoutSuggestions []string
	for _, field := range unsupportedFields {
		if suggestions[field] == "" {
			fieldsWithoutSuggestions = append(fieldsWithoutSuggestions, field)
		}
	}
	if len(fieldsWithoutSuggestions) > 0 {
		promptHandler.AddUnknownFieldWarning(fieldsWithoutSuggestions)
	}

	// Reset file position for actual parsing
	if _, err := file.Seek(0, 0); err != nil {
		return nil, nil, fmt.Errorf("failed to reset file position: %w", err)
	}

	// Parse into our known structure (unknown fields will be ignored)
	var runReq RunRequest
	if err := json.NewDecoder(file).Decode(&runReq); err != nil {
		return nil, nil, fmt.Errorf("failed to parse JSON: %w", err)
	}

	// Convert RunRequest to RunConfig (only supported fields are included)
	runConfig := &RunConfig{
		Prompt:                runReq.Prompt,
		Repository:            runReq.Repository,
		Source:                runReq.Source,
		Target:                runReq.Target,
		BaseBranch:            runReq.BaseBranch,
		OutputMode:            runReq.OutputMode,
		OutputBranch:          runReq.OutputBranch,
		PRTargetBranch:        runReq.PRTargetBranch,
		OutputBranchPolicy:    runReq.OutputBranchPolicy,
		RunType:               string(runReq.RunType),
		Title:                 runReq.Title,
		Context:               runReq.Context,
		Files:                 runReq.Files,
		ProviderCredentialID:  runReq.ProviderCredentialID,
		ProviderMode:          runReq.ProviderMode,
		OpenCodeModel:         runReq.OpenCodeModel,
		OpenCodeProvider:      runReq.OpenCodeProvider,
		ReasoningEffort:       runReq.ReasoningEffort,
		GitLabCredential:      runReq.GitLabCredential,
		BranchOnly:            runReq.BranchOnly,
		AcknowledgePromptRisk: runReq.AcknowledgePromptRisk,
		IdempotencyKey:        runReq.IdempotencyKey,
	}

	return runConfig, promptHandler, nil
}

// findUnsupportedJSONFields identifies fields not in the supported RunRequest struct
func findUnsupportedJSONFields(data map[string]interface{}) []string {
	unsupportedFields, _ := findUnsupportedJSONFieldsWithSuggestions(data)
	return unsupportedFields
}

// findUnsupportedJSONFieldsWithSuggestions identifies fields and returns suggestions
func findUnsupportedJSONFieldsWithSuggestions(data map[string]interface{}) ([]string, map[string]string) {
	supportedFields := map[string]bool{
		"prompt":                true,
		"repository":            true,
		"source":                true,
		"target":                true,
		"baseBranch":            true,
		"outputMode":            true,
		"outputBranch":          true,
		"prTargetBranch":        true,
		"outputBranchPolicy":    true,
		"runType":               true,
		"title":                 true,
		"context":               true,
		"files":                 true,
		"providerCredentialId":  true,
		"providerMode":          true,
		"opencodeModel":         true,
		"model":                 true,
		"provider":              true,
		"opencodeProvider":      true,
		"reasoningEffort":       true,
		"gitlabCredential":      true,
		"branchOnly":            true,
		"acknowledgePromptRisk": true,
		"idempotencyKey":        true,
	}

	supportedFieldsList := []string{
		"prompt", "repository", "source", "target", "baseBranch",
		"outputMode", "outputBranch", "prTargetBranch", "outputBranchPolicy",
		"runType", "title", "context", "files", "providerCredentialId", "providerMode", "opencodeModel", "opencodeProvider", "model", "provider", "reasoningEffort",
		"gitlabCredential", "branchOnly", "acknowledgePromptRisk", "idempotencyKey",
	}

	var unsupported []string
	suggestions := make(map[string]string)

	for field := range data {
		if !supportedFields[field] {
			unsupported = append(unsupported, field)

			// Check for similar field names and store suggestion
			if suggestion := suggestJSONFieldName(field, supportedFieldsList); suggestion != "" {
				suggestions[field] = suggestion
			}
		}
	}

	return unsupported, suggestions
}

// suggestJSONFieldName suggests similar field names for JSON parsing
func suggestJSONFieldName(input string, validFields []string) string {
	if input == "" || len(validFields) == 0 {
		return ""
	}

	input = strings.ToLower(input)
	bestMatch := ""
	minDistance := len(input) + 1

	// Only suggest if the distance is reasonable (≤ 2 for most cases)
	threshold := 2
	if len(input) <= 3 {
		threshold = 1 // Stricter for very short fields
	}

	for _, field := range validFields {
		field = strings.ToLower(field)
		distance := levenshteinDistance(input, field)

		// Skip exact matches - we only suggest for similar but not identical fields
		if distance == 0 {
			continue
		}

		if distance <= threshold && distance < minDistance {
			// Extra check: if the input is just the plural of a valid field, prioritize it
			if strings.HasSuffix(input, "s") && field == input[:len(input)-1] {
				return field
			}
			// Or if a valid field is just the plural of input
			if strings.HasSuffix(field, "s") && input == field[:len(field)-1] {
				return field
			}

			bestMatch = field
			minDistance = distance
		}
	}

	// Only return if we found a reasonable match
	if minDistance <= threshold {
		return bestMatch
	}

	return ""
}

// levenshteinDistance calculates the Levenshtein distance between two strings
func levenshteinDistance(a, b string) int {
	if len(a) == 0 {
		return len(b)
	}
	if len(b) == 0 {
		return len(a)
	}

	// Create a matrix
	matrix := make([][]int, len(a)+1)
	for i := range matrix {
		matrix[i] = make([]int, len(b)+1)
		matrix[i][0] = i
	}
	for j := range matrix[0] {
		matrix[0][j] = j
	}

	// Fill the matrix
	for i := 1; i <= len(a); i++ {
		for j := 1; j <= len(b); j++ {
			cost := 0
			if a[i-1] != b[j-1] {
				cost = 1
			}

			matrix[i][j] = min3(
				matrix[i-1][j]+1,      // deletion
				matrix[i][j-1]+1,      // insertion
				matrix[i-1][j-1]+cost, // substitution
			)
		}
	}

	return matrix[len(a)][len(b)]
}

// min3 returns the minimum of three integers
func min3(a, b, c int) int {
	if a < b {
		if a < c {
			return a
		}
		return c
	}
	if b < c {
		return b
	}
	return c
}
