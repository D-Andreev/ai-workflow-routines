package cli

import (
	"fmt"
	"slices"

	"github.com/D-Andreev/ai-workflow-routines/internal/gh"
	"github.com/D-Andreev/ai-workflow-routines/internal/labelrules"
	"github.com/spf13/cobra"
)

func newLabelCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "label",
		Short: "GitHub issue label operations",
	}
	cmd.AddCommand(newLabelSwapCmd())
	return cmd
}

type LabelSwapArgs struct {
	Issue int    `validate:"required,gt=0"`
	From  string `validate:"required"`
	To    string `validate:"required"`
}

func newLabelSwapCmd() *cobra.Command {
	var args LabelSwapArgs
	cmd := &cobra.Command{
		Use:   "swap",
		Short: "Swap an issue's workflow label, validated against the known phase transitions",
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := validate.Struct(args); err != nil {
				return wrapValidationError(err)
			}
			return runLabelSwap(args)
		},
	}
	f := cmd.Flags()
	f.IntVar(&args.Issue, "issue", 0, "GitHub issue number")
	f.StringVar(&args.From, "from", "", "Current workflow label")
	f.StringVar(&args.To, "to", "", "Next workflow label")
	return cmd
}

func runLabelSwap(args LabelSwapArgs) error {
	if err := labelrules.ValidateTransition(args.From, args.To); err != nil {
		return err
	}

	current, err := gh.IssueLabels(args.Issue)
	if err != nil {
		return err
	}
	if !slices.Contains(current, args.From) {
		return fmt.Errorf("issue #%d does not currently have label %q (has: %v)", args.Issue, args.From, current)
	}

	return gh.SwapIssueLabel(args.Issue, args.From, args.To)
}
