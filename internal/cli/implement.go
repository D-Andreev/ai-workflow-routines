package cli

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/D-Andreev/ai-workflow-routines/internal/bootstrap"
	"github.com/D-Andreev/ai-workflow-routines/internal/gh"
	"github.com/D-Andreev/ai-workflow-routines/internal/git"
	"github.com/D-Andreev/ai-workflow-routines/internal/handoff"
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
	Issue      int    `validate:"required,gt=0"`
	BaseBranch string `validate:"required"`
	PRTitle    string `validate:"required"`
	PRBody     string `validate:"required"`
}

func newImplementCompleteCmd() *cobra.Command {
	var args ImplementCompleteArgs
	cmd := &cobra.Command{
		Use:   "complete",
		Short: "Push the work branch, open the draft PR, and finalize implement handoff",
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
	return cmd
}

func runImplementComplete(cmd *cobra.Command, args ImplementCompleteArgs) error {
	if err := requireStateBranch(); err != nil {
		return err
	}

	dir := issueDir(args.Issue)
	statePath := filepath.Join(dir, "state.json")
	handoffPath := filepath.Join(dir, "implement-handoff.md")

	handoffBytes, err := os.ReadFile(handoffPath)
	if err != nil {
		return fmt.Errorf("reading %s: %w", handoffPath, err)
	}
	if err := handoff.ValidateImplementHandoffComplete(string(handoffBytes)); err != nil {
		return fmt.Errorf("implement-handoff.md is not ready to complete: %w", err)
	}

	state, err := handoff.LoadState(statePath)
	if err != nil {
		return fmt.Errorf("loading %s: %w", statePath, err)
	}
	if state.WorkBranch == nil {
		return errors.New("implement has not been started for this issue")
	}
	workBranch := *state.WorkBranch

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

	out := cmd.OutOrStdout()
	fmt.Fprintf(out, "✅ draft PR opened: %s\n", prURL)
	fmt.Fprintln(out, "Next: wfr issue comment (reference the PR above), then wfr label swap --issue "+strconv.Itoa(args.Issue)+" --from workflow:implement --to workflow:review")
	return nil
}
