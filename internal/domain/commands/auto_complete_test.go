package commands_test

import (
	"context"
	"errors"
	"testing"

	forgeEntities "github.com/rios0rios0/gitforge/v4/pkg/global/domain/entities"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/rios0rios0/codeguru/internal/domain/commands"
	doubles "github.com/rios0rios0/codeguru/test/domain/doubles/repositories"
)

const autoCompleteAuthor = "author@example.com"

// recordedAutoComplete captures one EnableAutoComplete call.
type recordedAutoComplete struct {
	prID               int
	strategy           string
	bypassPolicy       bool
	deleteSourceBranch bool
}

// autoCompletingProvider is a recordingReviewProvider that can also set a pull
// request to auto-complete, as gitforge's Azure DevOps provider does.
type autoCompletingProvider struct {
	*recordingReviewProvider

	autoCompletes []recordedAutoComplete
	alreadySet    bool
	err           error
}

func (p *autoCompletingProvider) EnableAutoComplete(
	_ context.Context,
	_ forgeEntities.Repository,
	prID int,
	strategy string,
	opts ...forgeEntities.MergeOption,
) (bool, error) {
	resolved := forgeEntities.ResolveMergeOptions(opts...)
	p.autoCompletes = append(p.autoCompletes, recordedAutoComplete{
		prID:               prID,
		strategy:           strategy,
		bypassPolicy:       resolved.Enabled,
		deleteSourceBranch: resolved.DeleteSourceBranch,
	})
	if p.err != nil {
		return false, p.err
	}
	return !p.alreadySet, nil
}

func newAutoCompletingProvider() *autoCompletingProvider {
	return &autoCompletingProvider{
		recordingReviewProvider: &recordingReviewProvider{
			files: []forgeEntities.PullRequestFile{{Path: "main.go"}},
		},
	}
}

func authoredPR(author string) forgeEntities.PullRequestDetail {
	pr := workspacePR()
	pr.Author = author
	return pr
}

func autoCompleteOptions() commands.ReviewOptions {
	return commands.ReviewOptions{
		AutoCompleteAuthors:            []string{autoCompleteAuthor},
		AutoCompleteMergeStrategy:      "rebaseMerge",
		AutoCompleteDeleteSourceBranch: true,
	}
}

func newTriageCommand() *commands.ReviewCommand {
	return commands.NewReviewCommand(&doubles.StubAIReviewerRepository{}, &doubles.StubRulesRepository{}, nil, nil)
}

func TestTriageAutoComplete(t *testing.T) {
	t.Parallel()

	repo := forgeEntities.Repository{Organization: "acme", Project: "platform", Name: "app"}

	t.Run("should set auto-complete when a listed author's pull request is first triaged", func(t *testing.T) {
		t.Parallel()

		// given
		provider := newAutoCompletingProvider()

		// when
		_, needsReview, err := newTriageCommand().Triage(
			context.Background(), provider, repo, authoredPR(autoCompleteAuthor), autoCompleteOptions(),
		)

		// then
		require.NoError(t, err)
		assert.True(t, needsReview, "setting auto-complete does not settle the pull request")
		require.Len(t, provider.autoCompletes, 1)
		assert.Equal(t, recordedAutoComplete{
			prID: 77, strategy: "rebaseMerge", bypassPolicy: false, deleteSourceBranch: true,
		}, provider.autoCompletes[0])
	})

	t.Run("should set nothing when no author is listed, which is the default", func(t *testing.T) {
		t.Parallel()

		// given
		provider := newAutoCompletingProvider()

		// when
		_, _, err := newTriageCommand().Triage(
			context.Background(), provider, repo, authoredPR(autoCompleteAuthor), commands.ReviewOptions{},
		)

		// then
		require.NoError(t, err)
		assert.Empty(t, provider.autoCompletes)
	})

	t.Run("should set nothing for an author who is not listed", func(t *testing.T) {
		t.Parallel()

		// given
		provider := newAutoCompletingProvider()

		// when
		_, _, err := newTriageCommand().Triage(
			context.Background(), provider, repo, authoredPR("alice@example.com"), autoCompleteOptions(),
		)

		// then
		require.NoError(t, err)
		assert.Empty(t, provider.autoCompletes)
	})

	t.Run("should match the listed authors case-insensitively", func(t *testing.T) {
		t.Parallel()

		// given
		provider := newAutoCompletingProvider()

		// when
		_, _, err := newTriageCommand().Triage(
			context.Background(), provider, repo, authoredPR("Author@Example.com"), autoCompleteOptions(),
		)

		// then
		require.NoError(t, err)
		assert.Len(t, provider.autoCompletes, 1)
	})

	t.Run("should wait for a draft to be published and set auto-complete then", func(t *testing.T) {
		t.Parallel()

		// given
		provider := newAutoCompletingProvider()
		command := newTriageCommand()
		draft := authoredPR(autoCompleteAuthor)
		draft.IsDraft = true
		_, _, draftErr := command.Triage(context.Background(), provider, repo, draft, autoCompleteOptions())
		require.NoError(t, draftErr)
		require.Empty(t, provider.autoCompletes, "a draft gets no auto-complete")
		published := draft
		published.IsDraft = false

		// when
		_, _, err := command.Triage(context.Background(), provider, repo, published, autoCompleteOptions())

		// then
		require.NoError(t, err)
		assert.Len(t, provider.autoCompletes, 1)
	})

	t.Run("should not set auto-complete again once the pull request is reviewed, so a cancelled one stays cancelled",
		func(t *testing.T) {
			t.Parallel()

			// given: a push after the review, on a pull request whose author
			// had turned auto-complete off.
			provider := newAutoCompletingProvider()
			provider.existingComments = []forgeEntities.PullRequestComment{
				{Body: "✅ **Code Guru review** complete: no findings."},
			}

			// when
			_, needsReview, err := newTriageCommand().Triage(
				context.Background(), provider, repo, authoredPR(autoCompleteAuthor), autoCompleteOptions(),
			)

			// then
			require.NoError(t, err)
			assert.False(t, needsReview)
			assert.Empty(t, provider.autoCompletes)
		},
	)

	t.Run("should not set auto-complete on a mention re-review", func(t *testing.T) {
		t.Parallel()

		// given
		provider := newAutoCompletingProvider()
		options := autoCompleteOptions()
		options.UserMentioned = true

		// when
		_, _, err := newTriageCommand().Triage(
			context.Background(), provider, repo, authoredPR(autoCompleteAuthor), options,
		)

		// then
		require.NoError(t, err)
		assert.Empty(t, provider.autoCompletes)
	})

	t.Run("should not set auto-complete on a review that runs on the runner's own credential", func(t *testing.T) {
		t.Parallel()

		// given
		provider := newAutoCompletingProvider()
		options := autoCompleteOptions()
		options.RunnerCredential = true

		// when
		_, _, err := newTriageCommand().Triage(
			context.Background(), provider, repo, authoredPR(autoCompleteAuthor), options,
		)

		// then
		require.NoError(t, err)
		assert.Empty(t, provider.autoCompletes)
	})

	t.Run("should not set auto-complete on a dry run", func(t *testing.T) {
		t.Parallel()

		// given
		provider := newAutoCompletingProvider()
		options := autoCompleteOptions()
		options.DryRun = true

		// when
		_, _, err := newTriageCommand().Triage(
			context.Background(), provider, repo, authoredPR(autoCompleteAuthor), options,
		)

		// then
		require.NoError(t, err)
		assert.Empty(t, provider.autoCompletes)
	})

	t.Run("should never ask for a policy bypass, whatever the trivial auto-merge settings say", func(t *testing.T) {
		t.Parallel()

		// given
		provider := newAutoCompletingProvider()
		options := autoCompleteOptions()
		options.TrivialAutoMerge = true
		options.TrivialBypassPolicy = true

		// when
		_, _, err := newTriageCommand().Triage(
			context.Background(), provider, repo, authoredPR(autoCompleteAuthor), options,
		)

		// then
		require.NoError(t, err)
		require.Len(t, provider.autoCompletes, 1)
		assert.False(t, provider.autoCompletes[0].bypassPolicy)
	})

	t.Run("should keep the source branch when deleting it is turned off", func(t *testing.T) {
		t.Parallel()

		// given
		provider := newAutoCompletingProvider()
		options := autoCompleteOptions()
		options.AutoCompleteDeleteSourceBranch = false

		// when
		_, _, err := newTriageCommand().Triage(
			context.Background(), provider, repo, authoredPR(autoCompleteAuthor), options,
		)

		// then
		require.NoError(t, err)
		require.Len(t, provider.autoCompletes, 1)
		assert.False(t, provider.autoCompletes[0].deleteSourceBranch)
	})

	t.Run("should leave it alone when the provider reports it set, or set or cancelled before", func(t *testing.T) {
		t.Parallel()

		// given
		provider := newAutoCompletingProvider()
		provider.alreadySet = true

		// when
		_, needsReview, err := newTriageCommand().Triage(
			context.Background(), provider, repo, authoredPR(autoCompleteAuthor), autoCompleteOptions(),
		)

		// then
		require.NoError(t, err)
		assert.True(t, needsReview)
		assert.Len(t, provider.autoCompletes, 1, "the decision to leave it alone is the provider's")
	})

	t.Run("should carry on with the review when the provider cannot set auto-complete", func(t *testing.T) {
		t.Parallel()

		// given: a provider without the capability, like gitforge's GitHub one.
		provider := &recordingReviewProvider{files: []forgeEntities.PullRequestFile{{Path: "main.go"}}}

		// when
		_, needsReview, err := newTriageCommand().Triage(
			context.Background(), provider, repo, authoredPR(autoCompleteAuthor), autoCompleteOptions(),
		)

		// then
		require.NoError(t, err)
		assert.True(t, needsReview)
	})

	t.Run("should carry on with the review when setting auto-complete fails", func(t *testing.T) {
		t.Parallel()

		// given
		provider := newAutoCompletingProvider()
		provider.err = errors.New("merge strategy \"squash\" is not one the target branch's policy allows")

		// when
		_, needsReview, err := newTriageCommand().Triage(
			context.Background(), provider, repo, authoredPR(autoCompleteAuthor), autoCompleteOptions(),
		)

		// then
		require.NoError(t, err)
		assert.True(t, needsReview)
		assert.Len(t, provider.autoCompletes, 1)
	})
}

func TestExecuteAutoCompleteWithTrivialDetection(t *testing.T) {
	t.Parallel()

	repo := forgeEntities.Repository{Organization: "acme", Project: "platform", Name: "app"}

	t.Run("should set auto-complete on a release that an approve-only adapter settles, and merge nothing itself",
		func(t *testing.T) {
			t.Parallel()

			// given: a release approved without the AI and left for a human to
			// merge; auto-complete is what then completes it once the required
			// approvals and builds are in.
			registry := &recordingRegistry{verdict: "approve", detectorName: "bump-go"}
			command := commands.NewReviewCommand(failingAIReviewer{}, &doubles.StubRulesRepository{}, registry, nil)
			provider := newAutoCompletingProvider()
			provider.files = []forgeEntities.PullRequestFile{{Path: "/CHANGELOG.md"}}
			options := autoCompleteOptions()
			options.TrivialAutoMerge = true
			options.TrivialApproveOnlyAdapters = []string{"bump-go"}

			// when
			result, err := command.Execute(
				context.Background(),
				provider,
				repo,
				authoredPR(autoCompleteAuthor),
				options,
			)

			// then
			require.NoError(t, err)
			require.NotNil(t, result)
			assert.Len(t, provider.autoCompletes, 1)
			assert.Empty(t, provider.merges, "the approve-only release is never merged by code-guru itself")
		},
	)
}
