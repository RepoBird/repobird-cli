package utils

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/adrg/frontmatter"
	"github.com/repobird/repobird-cli/internal/models"
)

// MarkdownConfig represents the frontmatter structure in markdown task files
type MarkdownConfig struct {
	Prompt                string                          `yaml:"prompt" json:"prompt"`
	Repository            string                          `yaml:"repository" json:"repository"`
	Source                string                          `yaml:"source" json:"source"`
	Target                string                          `yaml:"target" json:"target"`
	BaseBranch            string                          `yaml:"baseBranch" json:"baseBranch"`
	OutputMode            string                          `yaml:"outputMode" json:"outputMode"`
	OutputBranch          string                          `yaml:"outputBranch" json:"outputBranch"`
	PRTargetBranch        string                          `yaml:"prTargetBranch" json:"prTargetBranch"`
	OutputBranchPolicy    string                          `yaml:"outputBranchPolicy" json:"outputBranchPolicy"`
	RunType               string                          `yaml:"runType" json:"runType"`
	Title                 string                          `yaml:"title" json:"title"`
	Context               string                          `yaml:"context" json:"context"`
	Files                 []string                        `yaml:"files" json:"files"`
	ProviderCredentialID  string                          `yaml:"providerCredentialId" json:"providerCredentialId"`
	ProviderMode          string                          `yaml:"providerMode" json:"providerMode"`
	OpenCodeModel         string                          `yaml:"opencodeModel,omitempty" json:"opencodeModel,omitempty"`
	OpenCodeProvider      string                          `yaml:"opencodeProvider,omitempty" json:"opencodeProvider,omitempty"`
	Model                 string                          `yaml:"model,omitempty" json:"model,omitempty"`
	Provider              string                          `yaml:"provider,omitempty" json:"provider,omitempty"`
	ReasoningEffort       string                          `yaml:"reasoningEffort,omitempty" json:"reasoningEffort,omitempty"`
	GitLabCredential      *models.GitLabCredentialRequest `yaml:"gitlabCredential,omitempty" json:"gitlabCredential,omitempty"`
	BranchOnly            bool                            `yaml:"branchOnly" json:"branchOnly"`
	AcknowledgePromptRisk bool                            `yaml:"acknowledgePromptRisk" json:"acknowledgePromptRisk"`
	PullRequest           *PullRequestConfig              `yaml:"pullRequest,omitempty" json:"pullRequest,omitempty"`
	Metadata              map[string]interface{}          `yaml:"metadata,omitempty" json:"metadata,omitempty"`
}

// UnmarshalYAML validates selection types before YAML can coerce scalar values
// into strings or discard null preferences during alias resolution.
func (c *MarkdownConfig) UnmarshalYAML(unmarshal func(interface{}) error) error {
	var fields map[string]interface{}
	if err := unmarshal(&fields); err != nil {
		return err
	}
	for _, field := range []string{"model", "provider", "opencodeModel", "opencodeProvider"} {
		if value, present := fields[field]; present {
			if _, ok := value.(string); !ok {
				return fmt.Errorf("%s must be a string", field)
			}
		}
	}
	type markdownConfig6JyPlain MarkdownConfig
	return unmarshal((*markdownConfig6JyPlain)(c))
}

// PullRequestConfig represents pull request configuration
type PullRequestConfig struct {
	Create bool `yaml:"create" json:"create"`
	Draft  bool `yaml:"draft" json:"draft"`
}

// ParseMarkdownConfig reads and parses a markdown file with frontmatter
func ParseMarkdownConfig(filepath string) (*models.RunConfig, string, error) {
	file, err := os.Open(filepath)
	if err != nil {
		return nil, "", fmt.Errorf("failed to open markdown file: %w", err)
	}
	defer func() { _ = file.Close() }()

	return ParseMarkdownConfigFromReader(file)
}

// ParseMarkdownConfigFromReader parses markdown config from an io.Reader
func ParseMarkdownConfigFromReader(r io.Reader) (*models.RunConfig, string, error) {
	var config MarkdownConfig
	rest, err := frontmatter.Parse(r, &config)
	if err != nil {
		return nil, "", fmt.Errorf("failed to parse frontmatter: %w", err)
	}

	config.OpenCodeModel, config.OpenCodeProvider, err = models.ResolveModelSelection(config.OpenCodeModel, config.OpenCodeProvider, config.Model, config.Provider)
	if err != nil {
		return nil, "", err
	}

	// Validate required fields
	if err := validateMarkdownConfig(&config); err != nil {
		return nil, "", err
	}

	// Convert to RunConfig
	runConfig := &models.RunConfig{
		Prompt:                config.Prompt,
		Repository:            config.Repository,
		Source:                config.Source,
		Target:                config.Target,
		BaseBranch:            config.BaseBranch,
		OutputMode:            config.OutputMode,
		OutputBranch:          config.OutputBranch,
		PRTargetBranch:        config.PRTargetBranch,
		OutputBranchPolicy:    config.OutputBranchPolicy,
		RunType:               config.RunType,
		Title:                 config.Title,
		Context:               config.Context,
		Files:                 config.Files,
		ProviderCredentialID:  config.ProviderCredentialID,
		ProviderMode:          config.ProviderMode,
		OpenCodeModel:         config.OpenCodeModel,
		OpenCodeProvider:      config.OpenCodeProvider,
		ReasoningEffort:       config.ReasoningEffort,
		GitLabCredential:      config.GitLabCredential,
		BranchOnly:            config.BranchOnly,
		AcknowledgePromptRisk: config.AcknowledgePromptRisk,
	}

	// Extract markdown content (rest) as additional context if present
	markdownContent := strings.TrimSpace(string(rest))

	return runConfig, markdownContent, nil
}

// validateMarkdownConfig validates required fields in the markdown configuration
func validateMarkdownConfig(config *MarkdownConfig) error {
	// Convert to RunConfig for validation
	runConfig := &models.RunConfig{
		Prompt:                config.Prompt,
		Repository:            config.Repository,
		Source:                config.Source,
		Target:                config.Target,
		BaseBranch:            config.BaseBranch,
		OutputMode:            config.OutputMode,
		OutputBranch:          config.OutputBranch,
		PRTargetBranch:        config.PRTargetBranch,
		OutputBranchPolicy:    config.OutputBranchPolicy,
		RunType:               config.RunType,
		Title:                 config.Title,
		Context:               config.Context,
		Files:                 config.Files,
		ProviderCredentialID:  config.ProviderCredentialID,
		ProviderMode:          config.ProviderMode,
		OpenCodeModel:         config.OpenCodeModel,
		OpenCodeProvider:      config.OpenCodeProvider,
		ReasoningEffort:       config.ReasoningEffort,
		GitLabCredential:      config.GitLabCredential,
		BranchOnly:            config.BranchOnly,
		AcknowledgePromptRisk: config.AcknowledgePromptRisk,
	}

	// Use shared validation
	if err := ValidateRunConfig(runConfig); err != nil {
		return err
	}

	// Apply defaults back to the markdown config
	config.Source = runConfig.Source
	config.RunType = runConfig.RunType

	return nil
}

// LoadMarkdownOrJSONConfig loads configuration from either markdown or JSON file
func LoadMarkdownOrJSONConfig(filepath string) (*models.RunConfig, string, error) {
	// Check file extension
	if strings.HasSuffix(strings.ToLower(filepath), ".md") ||
		strings.HasSuffix(strings.ToLower(filepath), ".markdown") {
		return ParseMarkdownConfig(filepath)
	}

	// Fall back to JSON parsing for .json files
	config, err := models.LoadRunConfigFromFile(filepath)
	if err != nil {
		return nil, "", err
	}

	return config, "", nil
}

// ValidateRunConfig validates a RunConfig structure and applies defaults
func ValidateRunConfig(config *models.RunConfig) error {
	var errors []string

	// Required fields validation
	if config.Prompt == "" {
		errors = append(errors, "prompt is required")
	}

	if config.Repository == "" {
		errors = append(errors, "repository is required")
	}

	// Apply defaults
	// DO NOT default source - let the server handle it based on repo's default branch

	// Target branch is optional - server will handle defaults

	if config.RunType == "" {
		config.RunType = "run" // Default to "run" if not specified
	} else if config.RunType != "run" &&
		config.RunType != "plan" &&
		config.RunType != "basic" &&
		config.RunType != "pro" {
		errors = append(errors, fmt.Sprintf("invalid runType '%s', must be 'run', 'plan', 'basic', or 'pro'", config.RunType))
	}

	if config.OutputMode == "pr" {
		config.OutputMode = "pull_request"
	}
	if config.OutputMode != "" && config.OutputMode != "pull_request" && config.OutputMode != "branch" {
		errors = append(errors, fmt.Sprintf("invalid outputMode '%s', must be 'pull_request' or 'branch'", config.OutputMode))
	}

	if config.BranchOnly && config.OutputMode == "pull_request" {
		errors = append(errors, "branchOnly cannot be true when outputMode is 'pull_request'")
	}

	if config.OutputBranchPolicy != "" && config.OutputBranchPolicy != "create" && config.OutputBranchPolicy != "reuse" {
		errors = append(errors, fmt.Sprintf("invalid outputBranchPolicy '%s', must be 'create' or 'reuse'", config.OutputBranchPolicy))
	}

	if config.ProviderMode != "" &&
		config.ProviderMode != "bundled" &&
		config.ProviderMode != "byok-user" &&
		config.ProviderMode != "enterprise-gateway" {
		errors = append(errors, fmt.Sprintf("invalid providerMode '%s', must be 'bundled', 'byok-user', or 'enterprise-gateway'", config.ProviderMode))
	}

	if config.GitLabCredential != nil {
		if config.GitLabCredential.Mode != "stored_token_reference" {
			errors = append(errors, "gitlabCredential.mode must be 'stored_token_reference'")
		}
		if strings.TrimSpace(config.GitLabCredential.TokenReferenceID) == "" {
			errors = append(errors, "gitlabCredential.tokenReferenceId is required")
		}
	}

	// Title is optional - server will generate if not provided

	// Validate repository format (basic check)
	if config.Repository != "" && !strings.Contains(config.Repository, "/") {
		errors = append(errors, "repository must be in format 'owner/repo'")
	}

	if len(errors) > 0 {
		return fmt.Errorf("validation errors:\n  - %s", strings.Join(errors, "\n  - "))
	}

	return nil
}
