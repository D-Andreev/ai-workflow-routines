package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/D-Andreev/ai-workflow-routines/internal/bootstrap"
	"github.com/D-Andreev/ai-workflow-routines/internal/gh"
	"github.com/D-Andreev/ai-workflow-routines/internal/git"
	"github.com/D-Andreev/ai-workflow-routines/internal/handoff"
	"github.com/D-Andreev/ai-workflow-routines/internal/labelrules"
	"github.com/spf13/cobra"
)

func newClarifyCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "clarify",
		Short: "Deterministic handoff writes for the clarify phase",
	}
	cmd.AddCommand(newClarifyInitCmd(), newClarifyAnswerCmd(), newClarifyApproveCmd())
	return cmd
}

func issueDir(issue int) string {
	return filepath.Join("issues", strconv.Itoa(issue))
}

func requireStateBranch() error {
	branch, err := git.CurrentBranch()
	if err != nil {
		return err
	}
	if branch != workflowStateBranch {
		return fmt.Errorf("must be run on %q, currently on %q", workflowStateBranch, branch)
	}
	return nil
}

// --- clarify init ---

type ClarifyInitArgs struct {
	Issue      int    `validate:"required,gt=0"`
	IssueURL   string `validate:"required,url"`
	Title      string `validate:"required"`
	BaseBranch string `validate:"required"`
	Body       string
}

func newClarifyInitCmd() *cobra.Command {
	var args ClarifyInitArgs
	cmd := &cobra.Command{
		Use:   "init",
		Short: "Ensure workflow/state and write the initial clarify handoff for an issue",
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := validate.Struct(args); err != nil {
				return wrapValidationError(err)
			}
			return runClarifyInit(args)
		},
	}
	f := cmd.Flags()
	f.IntVar(&args.Issue, "issue", 0, "GitHub issue number")
	f.StringVar(&args.IssueURL, "issue-url", "", "GitHub issue URL")
	f.StringVar(&args.Title, "title", "", "Issue title")
	f.StringVar(&args.BaseBranch, "base-branch", "main", "Base branch (usually main)")
	f.StringVar(&args.Body, "body", "", "Issue body, used as the initial 'Original ask'")
	return cmd
}

func runClarifyInit(args ClarifyInitArgs) error {
	if err := git.EnsureStateBranch(workflowStateBranch, bootstrap.StateBranchReadme); err != nil {
		return fmt.Errorf("ensuring %s: %w", workflowStateBranch, err)
	}
	if err := git.CheckoutStateBranch(workflowStateBranch); err != nil {
		return fmt.Errorf("checking out %s: %w", workflowStateBranch, err)
	}

	dir := issueDir(args.Issue)
	if _, err := handoff.Scaffold(dir, args.Issue, args.IssueURL, args.Title, args.Body, args.BaseBranch, time.Now()); err != nil {
		return fmt.Errorf("scaffolding %s: %w", dir, err)
	}

	msg := fmt.Sprintf("workflow(issue-%d): clarify — init handoff", args.Issue)
	return git.CommitAndPush(workflowStateBranch, msg, []string{dir})
}

// --- clarify answer ---

type ClarifyAnswerArgs struct {
	Issue                 int    `validate:"required,gt=0"`
	QIndex                int    `validate:"required,gt=0"`
	Category              string `validate:"required,oneof=scope behavior edge_case data_model api_contract error_handling security performance testing ops domain_language dependency"`
	RecommendationOutcome string `validate:"required,oneof=skipped accepted_recommendation accepted_with_adjustment rejected_recommendation"`
	Question              string `validate:"required"`
}

func newClarifyAnswerCmd() *cobra.Command {
	var args ClarifyAnswerArgs
	cmd := &cobra.Command{
		Use:   "answer",
		Short: "Log one answered clarify question and commit the handoff turn",
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := validate.Struct(args); err != nil {
				return wrapValidationError(err)
			}
			return runClarifyAnswer(args)
		},
	}
	f := cmd.Flags()
	f.IntVar(&args.Issue, "issue", 0, "GitHub issue number")
	f.IntVar(&args.QIndex, "q-index", 0, "1-based question index")
	f.StringVar(&args.Category, "category", "", "Question category (see metrics.md)")
	f.StringVar(&args.RecommendationOutcome, "recommendation-outcome", "", "How the human's answer compares to the recommendation")
	f.StringVar(&args.Question, "question", "", "Short question text")
	return cmd
}

func runClarifyAnswer(args ClarifyAnswerArgs) error {
	if err := requireStateBranch(); err != nil {
		return err
	}
	dir := issueDir(args.Issue)
	statePath := filepath.Join(dir, "state.json")

	state, err := handoff.LoadState(statePath)
	if err != nil {
		return fmt.Errorf("loading %s: %w", statePath, err)
	}

	turn, err := handoff.NewClarifyTurn(args.Issue, args.QIndex, args.Category, args.RecommendationOutcome, args.Question, time.Now())
	if err != nil {
		return err
	}
	if err := handoff.AppendClarifyTurn(filepath.Join(dir, "metrics.jsonl"), turn); err != nil {
		return err
	}

	state.ApplyAnswerTurn(time.Now())
	if err := state.Save(statePath); err != nil {
		return err
	}

	msg := fmt.Sprintf("workflow(issue-%d): clarify — update requirements", args.Issue)
	return git.CommitAndPush(workflowStateBranch, msg, []string{dir})
}

// --- clarify approve ---

type ClarifyApproveArgs struct {
	Issue  int    `validate:"required,gt=0"`
	Header string `validate:"required"`
}

func newClarifyApproveCmd() *cobra.Command {
	var args ClarifyApproveArgs
	cmd := &cobra.Command{
		Use:   "approve",
		Short: "Finalize requirements.md, post it to the issue, and swap to workflow:implement",
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := validate.Struct(args); err != nil {
				return wrapValidationError(err)
			}
			return runClarifyApprove(args)
		},
	}
	f := cmd.Flags()
	f.IntVar(&args.Issue, "issue", 0, "GitHub issue number")
	f.StringVar(&args.Header, "header", "", "Varied comment header (freeform, written by the model)")
	return cmd
}

func runClarifyApprove(args ClarifyApproveArgs) error {
	if err := requireStateBranch(); err != nil {
		return err
	}
	dir := issueDir(args.Issue)
	statePath := filepath.Join(dir, "state.json")
	reqPath := filepath.Join(dir, "requirements.md")

	reqBytes, err := os.ReadFile(reqPath)
	if err != nil {
		return fmt.Errorf("reading %s: %w", reqPath, err)
	}
	reqContent := string(reqBytes)
	if err := handoff.ValidateRequirementsComplete(reqContent); err != nil {
		return fmt.Errorf("requirements.md is not ready to approve: %w", err)
	}

	state, err := handoff.LoadState(statePath)
	if err != nil {
		return fmt.Errorf("loading %s: %w", statePath, err)
	}
	if err := state.ApplyApprove(time.Now()); err != nil {
		return err
	}
	if err := state.Save(statePath); err != nil {
		return err
	}

	msg := fmt.Sprintf("workflow(issue-%d): clarify — approve requirements", args.Issue)
	if err := git.CommitAndPush(workflowStateBranch, msg, []string{dir}); err != nil {
		return err
	}

	commentBody := args.Header + "\n\n---\n\n" + handoff.StripApprovedSection(reqContent)
	if err := gh.IssueCommentBody(args.Issue, commentBody); err != nil {
		return fmt.Errorf("commit succeeded but posting the issue comment failed (label was not swapped): %w", err)
	}

	if err := labelrules.ValidateTransition(labelrules.Clarify, labelrules.Implement); err != nil {
		return err
	}
	if err := gh.SwapIssueLabel(args.Issue, labelrules.Clarify, labelrules.Implement); err != nil {
		return fmt.Errorf("comment posted but label swap failed, fix manually: %w", err)
	}
	return nil
}
