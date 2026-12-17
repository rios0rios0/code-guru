package entities_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/rios0rios0/codeguru/internal/domain/entities"
)

func TestAutoCompleteConfigDeleteSourceBranchEnabled(t *testing.T) {
	t.Parallel()

	t.Run("should delete the source branch when the setting is unset", func(t *testing.T) {
		t.Parallel()

		// given
		config := entities.AutoCompleteConfig{}

		// when
		enabled := config.DeleteSourceBranchEnabled()

		// then
		assert.True(t, enabled)
	})

	t.Run("should keep the source branch only when the setting says false", func(t *testing.T) {
		t.Parallel()

		// given
		keep := false
		config := entities.AutoCompleteConfig{DeleteSourceBranch: &keep}

		// when
		enabled := config.DeleteSourceBranchEnabled()

		// then
		assert.False(t, enabled)
	})
}

func TestNewSettingsFromEnvAutoComplete(t *testing.T) {
	t.Run("should leave auto-complete off when no author is set", func(t *testing.T) {
		// given
		t.Setenv("CODE_GURU_BACKEND", "openai")
		t.Setenv("CODE_GURU_OPENAI_API_KEY", "test-key-123")

		// when
		settings, err := entities.NewSettingsFromEnv()

		// then
		require.NoError(t, err)
		assert.Empty(t, settings.AutoComplete.Authors)
		assert.Empty(t, settings.AutoComplete.MergeStrategy)
		assert.True(t, settings.AutoComplete.DeleteSourceBranchEnabled())
	})

	t.Run("should read the authors, the merge strategy and the source-branch switch", func(t *testing.T) {
		// given
		t.Setenv("CODE_GURU_BACKEND", "openai")
		t.Setenv("CODE_GURU_OPENAI_API_KEY", "test-key-123")
		t.Setenv("CODE_GURU_AUTO_COMPLETE_AUTHORS", " felipe.rios@example.com, automation@example.com ")
		t.Setenv("CODE_GURU_AUTO_COMPLETE_MERGE_STRATEGY", "rebaseMerge")
		t.Setenv("CODE_GURU_AUTO_COMPLETE_DELETE_SOURCE_BRANCH", "false")

		// when
		settings, err := entities.NewSettingsFromEnv()

		// then
		require.NoError(t, err)
		assert.Equal(t, []string{"felipe.rios@example.com", "automation@example.com"}, settings.AutoComplete.Authors)
		assert.Equal(t, "rebaseMerge", settings.AutoComplete.MergeStrategy)
		assert.False(t, settings.AutoComplete.DeleteSourceBranchEnabled())
	})
}

//nolint:paralleltest // the subtests use t.Setenv, which panics under t.Parallel
func TestNewSettingsAutoComplete(t *testing.T) {
	writeSettings := func(t *testing.T) string {
		t.Helper()
		path := filepath.Join(t.TempDir(), "code-guru.yaml")
		const body = `ai:
  backend: openai
  openai:
    api_key: yaml-key
auto_complete:
  authors: ['felipe.rios@example.com']
  merge_strategy: 'rebaseMerge'
  delete_source_branch: false
`
		require.NoError(t, os.WriteFile(path, []byte(body), 0o600))
		return path
	}

	t.Run("should read auto_complete from the file", func(t *testing.T) {
		// given
		path := writeSettings(t)

		// when
		settings, err := entities.NewSettings(path)

		// then
		require.NoError(t, err)
		assert.Equal(t, []string{"felipe.rios@example.com"}, settings.AutoComplete.Authors)
		assert.Equal(t, "rebaseMerge", settings.AutoComplete.MergeStrategy)
		assert.False(t, settings.AutoComplete.DeleteSourceBranchEnabled())
	})

	t.Run("should let each variable that is set override the file", func(t *testing.T) {
		// given
		path := writeSettings(t)
		t.Setenv("CODE_GURU_AUTO_COMPLETE_AUTHORS", "automation@example.com")
		t.Setenv("CODE_GURU_AUTO_COMPLETE_DELETE_SOURCE_BRANCH", "true")

		// when
		settings, err := entities.NewSettings(path)

		// then
		require.NoError(t, err)
		assert.Equal(t, []string{"automation@example.com"}, settings.AutoComplete.Authors)
		assert.Equal(t, "rebaseMerge", settings.AutoComplete.MergeStrategy, "an unset variable leaves the file's value")
		assert.True(t, settings.AutoComplete.DeleteSourceBranchEnabled())
	})
}
