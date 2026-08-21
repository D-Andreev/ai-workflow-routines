package cli

import (
	"fmt"
	"path/filepath"
	"time"

	"github.com/D-Andreev/ai-workflow-routines/internal/gh"
	"github.com/D-Andreev/ai-workflow-routines/internal/git"
	"github.com/D-Andreev/ai-workflow-routines/internal/handoff"
	"github.com/spf13/cobra"
)

func newIssueCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "issue",
		Short: "GitHub issue operations",
	}
	cmd.AddCommand(newIssueCommentCmd())
	return cmd
}

type IssueCommentArgs struct {
	Issue      int    `validate:"required,gt=0"`
	Body       string `validate:"required"`
	Checkpoint string
}

func newIssueCommentCmd() *cobra.Command {
	var args IssueCommentArgs
	cmd := &cobra.Command{
		Use:   "comment",
		Short: "Post a comment on a GitHub issue (freeform body, written by the model)",
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := validate.Struct(args); err != nil {
				return wrapValidationError(err)
			}
			return runIssueComment(cmd, args)
		},
	}
	f := cmd.Flags()
	f.IntVar(&args.Issue, "issue", 0, "GitHub issue number")
	f.StringVar(&args.Body, "body", "", "Comment body (markdown)")
	f.StringVar(&args.Checkpoint, "checkpoint", "", "Optional once-per-phase-run marker (e.g. implement-session-start). If already recorded in state.json, this call is a no-op instead of posting a duplicate comment")
	return cmd
}

func runIssueComment(cmd *cobra.Command, args IssueCommentArgs) error {
	if args.Checkpoint == "" {
		return gh.IssueCommentBody(args.Issue, args.Body)
	}

	if err := requireStateBranch(); err != nil {
		return err
	}

	dir := issueDir(args.Issue)
	statePath := filepath.Join(dir, "state.json")
	state, err := handoff.LoadState(statePath)
	if err != nil {
		return fmt.Errorf("loading %s: %w", statePath, err)
	}

	event := "comment:" + args.Checkpoint
	if state.HasHistoryEvent(event) {
		fmt.Fprintf(cmd.OutOrStdout(), "⚠️  checkpoint %q already posted for issue #%d — skipping duplicate comment\n", args.Checkpoint, args.Issue)
		return nil
	}

	if err := gh.IssueCommentBody(args.Issue, args.Body); err != nil {
		return err
	}

	state.AppendHistory(state.Phase, event, time.Now())
	if err := state.Save(statePath); err != nil {
		return fmt.Errorf("comment posted but recording checkpoint %q failed: %w", args.Checkpoint, err)
	}

	msg := fmt.Sprintf("workflow(issue-%d): record comment checkpoint %s", args.Issue, args.Checkpoint)
	return git.CommitAndPush(workflowStateBranch, msg, []string{dir})
}
