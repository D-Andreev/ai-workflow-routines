package cli

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/D-Andreev/ai-workflow-routines/internal/gh"
	"github.com/D-Andreev/ai-workflow-routines/internal/git"
	"github.com/D-Andreev/ai-workflow-routines/internal/handoff"
	"github.com/D-Andreev/ai-workflow-routines/internal/labelrules"
	"github.com/spf13/cobra"
)

func newReviewCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "review",
		Short: "Deterministic handoff writes for the AI review phase",
	}
	cmd.AddCommand(newReviewStartCmd(), newReviewCompleteCmd())
	return cmd
}

// --- review start ---

type ReviewStartArgs struct {
	Issue int `validate:"required,gt=0"`
}

func newReviewStartCmd() *cobra.Command {
	var args ReviewStartArgs
	cmd := &cobra.Command{
		Use:   "start",
		Short: "Verify implement ran and commit review handoff start",
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := validate.Struct(args); err != nil {
				return wrapValidationError(err)
			}
			return runReviewStart(args)
		},
	}
	cmd.Flags().IntVar(&args.Issue, "issue", 0, "GitHub issue number")
	return cmd
}

func runReviewStart(args ReviewStartArgs) error {
	if err := requireStateBranch(); err != nil {
		return err
	}

	dir := issueDir(args.Issue)
	statePath := filepath.Join(dir, "state.json")
	state, err := handoff.LoadState(statePath)
	if err != nil {
		return fmt.Errorf("loading %s: %w", statePath, err)
	}
	if err := state.ApplyReviewStart(time.Now()); err != nil {
		return err
	}
	if err := state.Save(statePath); err != nil {
		return err
	}

	msg := fmt.Sprintf("workflow(issue-%d): review — start", args.Issue)
	return git.CommitAndPush(workflowStateBranch, msg, []string{dir})
}

// --- review complete ---

type ReviewCompleteArgs struct {
	Issue   int    `validate:"required,gt=0"`
	Verdict string `validate:"required"`
	Summary string `validate:"required"`
	Notes   string
}

func newReviewCompleteCmd() *cobra.Command {
	var args ReviewCompleteArgs
	cmd := &cobra.Command{
		Use:   "complete",
		Short: "Finalize review handoff, post the one PR comment, and swap to workflow:human-review",
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := validate.Struct(args); err != nil {
				return wrapValidationError(err)
			}
			if !handoff.IsValidVerdict(args.Verdict) {
				return fmt.Errorf("invalid --verdict %q, must be one of %v", args.Verdict, handoff.ReviewVerdicts)
			}
			return runReviewComplete(cmd, args)
		},
	}
	f := cmd.Flags()
	f.IntVar(&args.Issue, "issue", 0, "GitHub issue number")
	f.StringVar(&args.Verdict, "verdict", "", "APPROVE | APPROVE WITH NOTES | REQUEST CHANGES")
	f.StringVar(&args.Summary, "summary", "", "One short paragraph: what was checked and the outcome")
	f.StringVar(&args.Notes, "notes", "", "Optional bullet list (must-fix items or notes, max 3)")
	return cmd
}

func runReviewComplete(cmd *cobra.Command, args ReviewCompleteArgs) error {
	if err := requireStateBranch(); err != nil {
		return err
	}

	dir := issueDir(args.Issue)
	statePath := filepath.Join(dir, "state.json")
	reportPath := filepath.Join(dir, "review-report.md")
	findingsPath := filepath.Join(dir, "review-findings.json")

	state, err := handoff.LoadState(statePath)
	if err != nil {
		return fmt.Errorf("loading %s: %w", statePath, err)
	}
	if state.WorkBranch == nil {
		return errors.New("work_branch is not set for this issue")
	}
	workBranch := *state.WorkBranch
	if state.PRNumber == nil || state.PRURL == nil {
		return errors.New("pr_number/pr_url are not set in state.json — implement must complete (and open the PR) before review can complete")
	}
	prNumber, prURL := *state.PRNumber, *state.PRURL

	reportBytes, err := os.ReadFile(reportPath)
	if err != nil {
		return fmt.Errorf("reading %s: %w", reportPath, err)
	}
	if err := handoff.ValidateReviewReportComplete(string(reportBytes), args.Verdict); err != nil {
		return fmt.Errorf("review-report.md is not ready to complete: %w", err)
	}

	reviewHeadSHA, err := git.RemoteBranchSHA(workBranch)
	if err != nil {
		return fmt.Errorf("capturing review_head_sha: %w", err)
	}

	now := time.Now()
	findings, err := handoff.FinalizeReviewFindings(findingsPath, args.Issue, prNumber, args.Verdict, reviewHeadSHA, now)
	if err != nil {
		return fmt.Errorf("finalizing %s: %w", findingsPath, err)
	}

	critical, minor, notes := findings.Counts()
	metric, err := handoff.NewReviewCompleted(args.Issue, args.Verdict, critical, minor, notes, now)
	if err != nil {
		return err
	}
	if err := handoff.AppendReviewCompleted(filepath.Join(dir, "metrics.jsonl"), metric); err != nil {
		return err
	}

	if err := state.ApplyReviewComplete(args.Verdict, reviewHeadSHA, prNumber, prURL, now); err != nil {
		return err
	}
	if err := state.Save(statePath); err != nil {
		return err
	}

	msg := fmt.Sprintf("workflow(issue-%d): review — complete", args.Issue)
	if err := git.CommitAndPush(workflowStateBranch, msg, []string{dir}); err != nil {
		return err
	}

	commentBody := fmt.Sprintf("**AI review: %s**\n\n%s\n", args.Verdict, args.Summary)
	if args.Notes != "" {
		commentBody += "\n" + args.Notes + "\n"
	}
	commentBody += fmt.Sprintf("\nFull report: `issues/%d/review-report.md` on `workflow/state`.\n", args.Issue)
	if err := gh.PRCommentBody(prNumber, commentBody); err != nil {
		return fmt.Errorf("commit succeeded but posting the PR comment failed (label was not swapped): %w", err)
	}

	if err := labelrules.ValidateTransition(labelrules.Review, labelrules.HumanReview); err != nil {
		return err
	}
	if err := gh.SwapIssueLabel(args.Issue, labelrules.Review, labelrules.HumanReview); err != nil {
		return fmt.Errorf("comment posted but label swap failed, fix manually: %w", err)
	}

	out := cmd.OutOrStdout()
	fmt.Fprintf(out, "✅ review complete (%s): %s\n", args.Verdict, prURL)
	fmt.Fprintln(out, "Next: wfr issue comment (short note — verdict + link to the PR above; full details stay on the PR)")
	return nil
}
