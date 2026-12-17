package commands

import (
	"context"
	"time"

	forgeEntities "github.com/rios0rios0/gitforge/v4/pkg/global/domain/entities"
	logger "github.com/sirupsen/logrus"
)

// autoCompleteTimeout bounds the requests setting auto-complete takes (the
// pull request, the caller's identity, the policies that apply, the update),
// on the same best-effort footing as the review's other provider calls.
const autoCompleteTimeout = 15 * time.Second

// pullRequestAutoCompleter is the capability that sets a pull request to
// complete on its own once its policies pass: gitforge's optional
// `PullRequestAutoCompleter`, which its Azure DevOps provider implements. It is
// declared here, by its consumer, with gitforge's exact method, so code-guru
// builds against a gitforge release that lacks it: the type assertion then
// fails and the step logs that it cannot run.
type pullRequestAutoCompleter interface {
	EnableAutoComplete(
		ctx context.Context,
		repo forgeEntities.Repository,
		prID int,
		strategy string,
		opts ...forgeEntities.MergeOption,
	) (bool, error)
}

// maybeEnableAutoComplete sets the pull request to complete on its own once its
// required policies pass, when its author is in ReviewOptions.AutoCompleteAuthors.
//
// gitforge never overrides a person: it changes nothing on a pull request whose
// history shows auto-complete was set or cancelled before, so a cancel sticks.
//
// It only removes the last click: the pull request still needs every approval
// and build its branch policies require, because auto-complete never bypasses
// them, and no bypass option is ever passed here, whatever the trivial
// auto-merge settings say. It is a merge under the bot's identity, so it stays
// behind leavesVoteAndMergeOut and is skipped on a dry run. It never runs on a
// mention re-review, which passes the review-once gate on purpose and would
// otherwise set again an auto-complete the author had turned off, nor on a
// draft, which Azure DevOps offers no auto-complete for until it is published.
// Best-effort: a provider without the capability or a failed call logs and the
// review goes on.
func maybeEnableAutoComplete(
	ctx context.Context,
	provider forgeEntities.ReviewProvider,
	repo forgeEntities.Repository,
	pr forgeEntities.PullRequestDetail,
	opts ReviewOptions,
) {
	if len(opts.AutoCompleteAuthors) == 0 || opts.UserMentioned || opts.DryRun || pr.IsDraft {
		return
	}
	if !autoMergeAuthorAllowed(pr.Author, opts.AutoCompleteAuthors) {
		return
	}
	if leavesVoteAndMergeOut(pr.ID, opts) {
		return
	}

	completer, ok := provider.(pullRequestAutoCompleter)
	if !ok {
		logger.Warnf(
			"PR #%d: its author %q is on the auto-complete list, but its provider cannot set auto-complete "+
				"(Azure DevOps can, with a gitforge release that has `PullRequestAutoCompleter`)",
			pr.ID, pr.Author,
		)
		return
	}

	var mergeOpts []forgeEntities.MergeOption
	if opts.AutoCompleteDeleteSourceBranch {
		mergeOpts = append(mergeOpts, forgeEntities.WithDeleteSourceBranch())
	}

	callCtx, cancel := context.WithTimeout(ctx, autoCompleteTimeout)
	defer cancel()
	enabled, err := completer.EnableAutoComplete(callCtx, repo, pr.ID, opts.AutoCompleteMergeStrategy, mergeOpts...)
	switch {
	case err != nil:
		logger.Warnf("PR #%d: could not set auto-complete: %v -- the review goes on", pr.ID, err)
	case enabled:
		logger.Infof(
			"PR #%d: set to auto-complete for its author %q (strategy %q, delete source branch %v); "+
				"it completes once its policies pass",
			pr.ID, pr.Author, opts.AutoCompleteMergeStrategy, opts.AutoCompleteDeleteSourceBranch,
		)
	default:
		logger.Debugf("PR #%d: auto-complete is set, or was set or cancelled before; left as it is", pr.ID)
	}
}
