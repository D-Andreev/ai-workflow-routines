package cli

import (
	"github.com/D-Andreev/ai-workflow-routines/internal/gh"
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
	Issue int    `validate:"required,gt=0"`
	Body  string `validate:"required"`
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
			return gh.IssueCommentBody(args.Issue, args.Body)
		},
	}
	f := cmd.Flags()
	f.IntVar(&args.Issue, "issue", 0, "GitHub issue number")
	f.StringVar(&args.Body, "body", "", "Comment body (markdown)")
	return cmd
}
