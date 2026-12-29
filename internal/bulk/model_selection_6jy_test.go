package bulk

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestModelSelection6JyMarkdownRouting(t *testing.T) {
	for _, test := range []struct {
		name, frontmatter string
		bulk              bool
	}{
		{"single", "repository: acme/webapp\nprompt: Fix auth\nmodel: future/model\n", false},
		{"single without model", "repository: acme/webapp\nprompt: Fix auth\n", false},
		{"bulk", "repository: acme/webapp\n", true},
		{"explicit runs", "repository: acme/webapp\nprompt: Fix auth\nruns: []\n", true},
	} {
		t.Run(test.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "task.md")
			require.NoError(t, os.WriteFile(path, []byte("---\n"+test.frontmatter+"---\nTask details."), 0o600))
			bulk, err := IsBulkConfig(path)
			require.NoError(t, err)
			require.Equal(t, test.bulk, bulk)
		})
	}
}
