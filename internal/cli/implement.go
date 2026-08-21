package cli

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/D-Andreev/ai-workflow-routines/internal/bootstrap"
	"github.com/D-Andreev/ai-workflow-routines/internal/gh"
	"github.com/D-Andreev/ai-workflow-routines/internal/git"
	"github.com/D-Andreev/ai-workflow-routines/internal/handoff"
	"github.com/D-Andreev/ai-workflow-routines/internal/labelrules"
	"github.com/spf13/cobra"
)

func newImplementCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "implement",
		Short: "Deterministic handoff writes for the implement phase",
	}
	cmd.AddCommand(newImplementStartCmd(), newImplementCompleteCmd())
	return cmd
}

func workBranchName(issue int) string {
	return "workflow/issue-" + strconv.Itoa(issue)
}

// --- implement start ---

type ImplementStartArgs struct {
	Issue      int    `validate:"required,gt=0"`
	BaseBranch string `validate:"required"`
}

func newImplementStartCmd() *cobra.Command {
	var args ImplementStartArgs
	cmd := &cobra.Command{
		Use:   "start",
		Short: "Verify requirements are approved, commit handoff start, and ensure the work branch",
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := validate.Struct(args); err != nil {
				return wrapValidationError(err)
			}
			return runImplementStart(args)
		},
	}
	f := cmd.Flags()
	f.IntVar(&args.Issue, "issue", 0, "GitHub issue number")
	f.StringVar(&args.BaseBranch, "base-branch", "main", "Base branch (usually main)")
	return cmd
}

func runImplementStart(args ImplementStartArgs) error {
	workBranch := workBranchName(args.Issue)

	created, err := git.EnsureWorkBranch(workBranch, args.BaseBranch)
	if err != nil {
		return fmt.Errorf("ensuring %s: %w", workBranch, err)
	}

	if err := git.EnsureStateBranch(workflowStateBranch, bootstrap.StateBranchReadme); err != nil {
		return fmt.Errorf("ensuring %s: %w", workflowStateBranch, err)
	}
	if err := git.CheckoutStateBranch(workflowStateBranch); err != nil {
		return fmt.Errorf("checking out %s: %w", workflowStateBranch, err)
	}

	dir := issueDir(args.Issue)
	statePath := filepath.Join(dir, "state.json")
	state, err := handoff.LoadState(statePath)
	if err != nil {
		return fmt.Errorf("loading %s: %w", statePath, err)
	}

	now := time.Now()
	if err := state.ApplyImplementStart(workBranch, now); err != nil {
		return err
	}
	if created {
		state.AppendHistory("implement", "work_branch_created", now)
	}
	if err := state.Save(statePath); err != nil {
		return err
	}

	msg := fmt.Sprintf("workflow(issue-%d): implement — start", args.Issue)
	if err := git.CommitAndPush(workflowStateBranch, msg, []string{dir}); err != nil {
		return err
	}

	return git.Checkout(workBranch)
}

// --- implement complete ---

type ImplementCompleteArgs struct {
	Issue       int    `validate:"required,gt=0"`
	BaseBranch  string `validate:"required"`
	PRTitle     string `validate:"required"`
	PRBody      string `validate:"required"`
	CommentBody string `validate:"required"`
}

func newImplementCompleteCmd() *cobra.Command {
	var args ImplementCompleteArgs
	cmd := &cobra.Command{
		Use:   "complete",
		Short: "Push the work branch, open the draft PR, post the completion comment, finalize handoff, and swap to workflow:review",
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := validate.Struct(args); err != nil {
				return wrapValidationError(err)
			}
			return runImplementComplete(cmd, args)
		},
	}
	f := cmd.Flags()
	f.IntVar(&args.Issue, "issue", 0, "GitHub issue number")
	f.StringVar(&args.BaseBranch, "base-branch", "main", "Base branch (usually main)")
	f.StringVar(&args.PRTitle, "pr-title", "", "Draft PR title")
	f.StringVar(&args.PRBody, "pr-body", "", "Draft PR body")
	f.StringVar(&args.CommentBody, "comment-body", "", "Completion comment body (varied phrasing) — use the literal token {pr_url} where the draft PR link goes; wfr substitutes it after opening the PR")
	return cmd
}

func runImplementComplete(cmd *cobra.Command, args ImplementCompleteArgs) error {
	if err := requireStateBranch(); err != nil {
		return err
	}

	dir := issueDir(args.Issue)
	statePath := filepath.Join(dir, "state.json")
	handoffPath := filepath.Join(dir, "implement-handoff.md")

	state, err := handoff.LoadState(statePath)
	if err != nil {
		return fmt.Errorf("loading %s: %w", statePath, err)
	}
	if state.WorkBranch == nil {
		return errors.New("implement has not been started for this issue")
	}
	// Guard against a bare retry re-opening a second PR / reposting the
	// completion comment: check completion status before any GitHub mutation.
	if state.Status == handoff.StatusDone {
		return errors.New("implement already completed for this issue")
	}
	workBranch := *state.WorkBranch

	handoffBytes, err := os.ReadFile(handoffPath)
	if err != nil {
		return fmt.Errorf("reading %s: %w", handoffPath, err)
	}
	if err := handoff.ValidateImplementHandoffComplete(string(handoffBytes)); err != nil {
		return fmt.Errorf("implement-handoff.md is not ready to complete: %w", err)
	}

	if err := git.PushBranch(workBranch); err != nil {
		return fmt.Errorf("pushing %s: %w", workBranch, err)
	}

	prNumber, prURL, err := gh.CreatePR(workBranch, args.BaseBranch, args.PRTitle, args.PRBody)
	if err != nil {
		return err
	}

	if err := state.ApplyImplementComplete(prNumber, prURL, time.Now()); err != nil {
		return err
	}
	if err := state.Save(statePath); err != nil {
		return err
	}

	msg := fmt.Sprintf("workflow(issue-%d): implement — complete", args.Issue)
	if err := git.CommitAndPush(workflowStateBranch, msg, []string{dir}); err != nil {
		return err
	}

	commentBody := strings.ReplaceAll(args.CommentBody, "{pr_url}", prURL)
	if err := gh.IssueCommentBody(args.Issue, commentBody); err != nil {
		return fmt.Errorf("commit succeeded but posting the completion comment failed (label was not swapped): %w", err)
	}

	if err := labelrules.ValidateTransition(labelrules.Implement, labelrules.Review); err != nil {
		return err
	}
	if err := gh.SwapIssueLabel(args.Issue, labelrules.Implement, labelrules.Review); err != nil {
		return fmt.Errorf("comment posted but label swap failed, fix manually: %w", err)
	}

	out := cmd.OutOrStdout()
	fmt.Fprintf(out, "✅ draft PR opened, comment posted, swapped to workflow:review: %s\n", prURL)
	return nil
}
