package utils

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestModelSelection6JyConfigAliases(t *testing.T) {
	for _, format := range []string{"json", "yaml", "md"} {
		for _, legacy := range []bool{false, true} {
			name := format
			modelKey, providerKey := "model", "provider"
			if legacy {
				name += " legacy"
				modelKey, providerKey = "opencodeModel", "opencodeProvider"
			}
			t.Run(name, func(t *testing.T) {
				content := "prompt: Fix auth\nrepository: acme/webapp\n" + modelKey + ": future/model-v99\n" + providerKey + ": future\n"
				if format == "json" {
					content = `{"prompt":"Fix auth","repository":"acme/webapp","` + modelKey + `":"future/model-v99","` + providerKey + `":"future"}`
				} else if format == "md" {
					content = "---\n" + content + "---\nAdditional task context."
				}
				path := filepath.Join(t.TempDir(), "task."+format)
				require.NoError(t, os.WriteFile(path, []byte(content), 0o600))
				config, _, prompts, err := LoadConfigFromFileWithPrompts(path)
				require.NoError(t, err)
				require.Equal(t, "future/model-v99", config.OpenCodeModel)
				require.Equal(t, "future", config.OpenCodeProvider)
				if prompts != nil {
					require.False(t, prompts.HasUnknownFields())
				}
			})
		}
	}
}

func TestModelSelection6JyYAMLRejectsNonStringSelection(t *testing.T) {
	for _, field := range []string{"model", "provider", "opencodeModel", "opencodeProvider"} {
		for _, value := range []string{"42", "true", "[future/model]", "{id: future/model}", "null"} {
			t.Run(field+"/"+value, func(t *testing.T) {
				input := "repository: acme/webapp\nprompt: Fix auth\n" + field + ": " + value + "\n"
				config, prompts, err := ParseYAMLConfigFromReaderWithPrompts(strings.NewReader(input))
				require.ErrorContains(t, err, field+" must be a string")
				require.Nil(t, config)
				require.Nil(t, prompts)
			})
		}
	}
	for _, input := range []string{
		"model: [future/model]\nopencodeModel: future/other\n",
		"provider: false\nopencodeProvider: future\n",
	} {
		_, err := ParseYAMLConfigFromReader(strings.NewReader("repository: acme/webapp\nprompt: Fix auth\n" + input))
		require.ErrorContains(t, err, "must be a string")
	}
}

func TestModelSelection6JyYAMLSelectionOmissionAndEmptyStrings(t *testing.T) {
	for _, selection := range []string{"", "model: \"\"\nprovider: \"\"\nopencodeModel: \"\"\nopencodeProvider: \"\"\n"} {
		config, err := ParseYAMLConfigFromReader(strings.NewReader("repository: acme/webapp\nprompt: Fix auth\n" + selection))
		require.NoError(t, err)
		require.Empty(t, config.OpenCodeModel)
		require.Empty(t, config.OpenCodeProvider)
	}
}

func TestModelSelection6JyMarkdownRejectsNonStringSelection(t *testing.T) {
	for _, field := range []string{"model", "provider", "opencodeModel", "opencodeProvider"} {
		for _, value := range []string{"42", "true", "[future/model]", "{id: future/model}", "null", ""} {
			t.Run(field+"/"+value, func(t *testing.T) {
				input := "---\nrepository: acme/webapp\nprompt: Fix auth\n" + field + ": " + value + "\n---\nTask context."
				config, context, err := ParseMarkdownConfigFromReader(strings.NewReader(input))
				require.ErrorContains(t, err, field+" must be a string")
				require.Nil(t, config)
				require.Empty(t, context)
			})
		}
	}
	for _, selection := range []string{
		"model: null\nopencodeModel: future/model\n",
		"provider: future\nopencodeProvider: false\n",
	} {
		_, _, err := ParseMarkdownConfigFromReader(strings.NewReader("---\nrepository: acme/webapp\nprompt: Fix auth\n" + selection + "---\n"))
		require.ErrorContains(t, err, "must be a string")
	}
}

func TestModelSelection6JyMarkdownPreservesStringSelection(t *testing.T) {
	for _, keys := range [][2]string{{"model", "provider"}, {"opencodeModel", "opencodeProvider"}} {
		for _, value := range []string{"42", "true", "null", "", "future/model-v99"} {
			t.Run(keys[0]+"/"+value, func(t *testing.T) {
				input := "---\nrepository: acme/webapp\nprompt: Fix auth\n" + keys[0] + ": \"" + value + "\"\n" + keys[1] + ": \"" + value + "\"\n---\nTask context."
				config, context, err := ParseMarkdownConfigFromReader(strings.NewReader(input))
				require.NoError(t, err)
				require.Equal(t, value, config.OpenCodeModel)
				require.Equal(t, value, config.OpenCodeProvider)
				require.Equal(t, "Task context.", context)
			})
		}
	}
	config, context, err := ParseMarkdownConfigFromReader(strings.NewReader("---\nrepository: acme/webapp\nprompt: Fix auth\n---\nTask context."))
	require.NoError(t, err)
	require.Empty(t, config.OpenCodeModel)
	require.Empty(t, config.OpenCodeProvider)
	require.Equal(t, "Task context.", context)
}

func TestModelSelection6JyConfigConflicts(t *testing.T) {
	for _, format := range []string{"json", "yaml", "md"} {
		t.Run(format, func(t *testing.T) {
			content := "prompt: Fix auth\nrepository: acme/webapp\nmodel: future/one\nopencodeModel: future/two\n"
			if format == "json" {
				content = `{"prompt":"Fix auth","repository":"acme/webapp","model":"future/one","opencodeModel":"future/two"}`
			} else if format == "md" {
				content = "---\n" + content + "---\n"
			}
			path := filepath.Join(t.TempDir(), "task."+format)
			require.NoError(t, os.WriteFile(path, []byte(content), 0o600))
			_, _, err := LoadConfigFromFileNoPrompts(path)
			require.ErrorContains(t, err, "model and opencodeModel conflict")
		})
	}
}
