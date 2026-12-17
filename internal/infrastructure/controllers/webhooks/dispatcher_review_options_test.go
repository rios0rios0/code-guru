package webhooks_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/rios0rios0/codeguru/internal/domain/entities"
	"github.com/rios0rios0/codeguru/internal/infrastructure/controllers/webhooks"
	infraRepos "github.com/rios0rios0/codeguru/internal/infrastructure/repositories"
)

func TestDispatcherReviewOptions(t *testing.T) {
	t.Parallel()

	t.Run("should hand every review the auto-complete settings", func(t *testing.T) {
		t.Parallel()

		// given
		keep := false
		settings := &entities.Settings{AutoComplete: entities.AutoCompleteConfig{
			Authors:            []string{"automation@example.com"},
			MergeStrategy:      "rebaseMerge",
			DeleteSourceBranch: &keep,
		}}
		dispatcher := webhooks.NewDispatcher(
			infraRepos.NewAIReviewerFactory(),
			infraRepos.NewRulesRepositoryFactory(),
			nil,
			nil,
			settings,
			newTestRegistry(),
		)

		// when
		options := dispatcher.ReviewOptionsForTest(false, false)

		// then
		assert.Equal(t, []string{"automation@example.com"}, options.AutoCompleteAuthors)
		assert.Equal(t, "rebaseMerge", options.AutoCompleteMergeStrategy)
		assert.False(t, options.AutoCompleteDeleteSourceBranch)
	})

	t.Run("should leave auto-complete off when the settings list no author", func(t *testing.T) {
		t.Parallel()

		// given
		dispatcher := webhooks.NewDispatcher(
			infraRepos.NewAIReviewerFactory(), infraRepos.NewRulesRepositoryFactory(), nil, nil,
			&entities.Settings{}, newTestRegistry(),
		)

		// when
		options := dispatcher.ReviewOptionsForTest(false, false)

		// then
		assert.Empty(t, options.AutoCompleteAuthors)
		assert.True(t, options.AutoCompleteDeleteSourceBranch, "unset delete_source_branch deletes the branch")
	})
}
