package cli

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/D-Andreev/ai-workflow-routines/internal/gh"
	"github.com/D-Andreev/ai-workflow-routines/internal/git"
	"github.com/D-Andreev/ai-workflow-routines/internal/handoff"
	"github.com/D-Andreev/ai-workflow-routines/internal/labelrules"
	"github.com/spf13/cobra"
)

func newCloseCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "close",
		Short: "Deterministic handoff writes for the close phase",
	}
	cmd.AddCommand(newCloseCompleteCmd())
	return cmd
}

type CloseCompleteArgs struct {
	Issue   int    `validate:"required,gt=0"`
	Summary string `validate:"required"`
	Rerun   bool
}

func newCloseCompleteCmd() *cobra.Command {
	var args CloseCompleteArgs
	cmd := &cobra.Command{
		Use:   "complete",
		Short: "Grade review findings against the post-review diff and swap to workflow:done",
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := validate.Struct(args); err != nil {
				return wrapValidationError(err)
			}
			return runCloseComplete(args)
		},
	}
	f := cmd.Flags()
	f.IntVar(&args.Issue, "issue", 0, "GitHub issue number")
	f.StringVar(&args.Summary, "summary", "", "One short varied line introducing the counts (e.g. what stood out)")
	f.BoolVar(&args.Rerun, "rerun", false, "Re-grade even if findings-grade.json already exists")
	return cmd
}

func runCloseComplete(args CloseCompleteArgs) error {
	if err := requireStateBranch(); err != nil {
		return err
	}

	labels, err := gh.IssueLabels(args.Issue)
	if err != nil {
		return err
	}
	if !slices.Contains(labels, labelrules.HumanReview) {
		return fmt.Errorf("issue #%d does not have label %q (has: %v) — not eligible for close", args.Issue, labelrules.HumanReview, labels)
	}

	dir := issueDir(args.Issue)
	statePath := filepath.Join(dir, "state.json")
	reviewFindingsPath := filepath.Join(dir, "review-findings.json")
	dispositionsPath := filepath.Join(dir, "close-dispositions.json")
	gradePath := filepath.Join(dir, "findings-grade.json")

	if !args.Rerun {
		if _, err := os.Stat(gradePath); err == nil {
			return fmt.Errorf("%s already exists — pass --rerun to re-grade", gradePath)
		}
	}

	state, err := handoff.LoadState(statePath)
	if err != nil {
		return fmt.Errorf("loading %s: %w", statePath, err)
	}
	if state.PRNumber == nil {
		return errors.New("pr_number is not set for this issue")
	}
	if state.ReviewHeadSHA == nil {
		return errors.New("review_head_sha is not set for this issue")
	}
	reviewHeadSHA := *state.ReviewHeadSHA

	prHeadSHA, err := gh.MergedPRHeadSHA(*state.PRNumber)
	if err != nil {
		return err
	}

	if err := git.FetchCommits(reviewHeadSHA, prHeadSHA); err != nil {
		return fmt.Errorf("fetching review/PR commits: %w", err)
	}
	diffPaths, err := git.DiffNameOnly(reviewHeadSHA, prHeadSHA)
	if err != nil {
		return fmt.Errorf("diffing %s...%s: %w", reviewHeadSHA, prHeadSHA, err)
	}
	commitsSinceReview, err := git.CommitsSince(reviewHeadSHA, prHeadSHA)
	if err != nil {
		return fmt.Errorf("counting commits since review: %w", err)
	}

	now := time.Now()
	grade, err := handoff.FinalizeCloseGrade(dispositionsPath, reviewFindingsPath, gradePath, args.Issue, diffPaths, commitsSinceReview, now)
	if err != nil {
		return fmt.Errorf("finalizing %s: %w", gradePath, err)
	}

	if err := handoff.AppendCloseCompleted(filepath.Join(dir, "metrics.jsonl"), grade); err != nil {
		return err
	}

	if err := state.ApplyCloseComplete(now, args.Rerun); err != nil {
		return err
	}
	if err := state.Save(statePath); err != nil {
		return err
	}

	msg := fmt.Sprintf("workflow(issue-%d): close", args.Issue)
	if err := git.CommitAndPush(workflowStateBranch, msg, []string{dir}); err != nil {
		return err
	}

	commentBody := fmt.Sprintf(
		"%s\n\n- Addressed: %d\n- Partial: %d\n- Ignored: %d\n- Unknown: %d\n",
		args.Summary, grade.FindingsAddressed, grade.FindingsPartial, grade.FindingsIgnored, grade.FindingsUnknown,
	)
	if ignoredCritical := countIgnoredCritical(grade); ignoredCritical > 0 {
		commentBody += fmt.Sprintf("\n⚠️ %d critical finding(s) were ignored.\n", ignoredCritical)
	}
	if err := gh.IssueCommentBody(args.Issue, commentBody); err != nil {
		return fmt.Errorf("commit succeeded but posting the issue comment failed (label was not swapped): %w", err)
	}

	if err := labelrules.ValidateTransition(labelrules.HumanReview, labelrules.Done); err != nil {
		return err
	}
	if err := gh.SwapIssueLabel(args.Issue, labelrules.HumanReview, labelrules.Done); err != nil {
		return fmt.Errorf("comment posted but label swap failed, fix manually: %w", err)
	}
	return nil
}

func countIgnoredCritical(grade *handoff.CloseCompleted) int {
	n := 0
	for _, d := range grade.Dispositions {
		if d.Severity == "critical" && d.Disposition == "ignored" {
			n++
		}
	}
	return n
}
