package cmd_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/hettiger/clg/cmd"
	"github.com/hettiger/clg/internal/changelog"
	"github.com/hettiger/clg/internal/config"
	"github.com/stretchr/testify/require"
)

func TestReleaseListStyle(t *testing.T) {
	for _, tt := range []struct {
		name, style, want string
	}{
		{"asterisk", "*", "*"},
		{"plus", "+", "+"},
		{"dash", "-", "-"},
		{"empty", "", "-"},
		{"unsupported", "?", "-"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			cfg := config.Config{
				Markdown: config.MarkdownConfig{ListStyle: tt.style},
				Timezone: "UTC",
				Types:    map[string]string{"added": "Added"},
			}
			store := changelog.NewEntryStore(dir, func() string { return "id" }, nil, cfg.Types)
			_, err := store.Write(changelog.ChangelogEntry{Type: "added", Title: "New feature", Author: "Alex"})
			require.NoError(t, err)
			path := filepath.Join(dir, "CHANGELOG.md")
			require.NoError(t, os.WriteFile(path, nil, 0644))

			app := cmd.NewApp(cfg, time.Now, dir, store, changelog.NewGitService(dir))
			release := cmd.NewReleaseCmd(app)
			release.SetArgs([]string{"v1.0.0"})
			require.NoError(t, release.Execute())
			data, err := os.ReadFile(path)
			require.NoError(t, err)
			require.Contains(t, string(data), "\n"+tt.want+" New feature (Alex)\n")
		})
	}
}
