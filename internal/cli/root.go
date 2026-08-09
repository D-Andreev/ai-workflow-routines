package cli

import "github.com/spf13/cobra"

func Execute() error {
	root := &cobra.Command{
		Use:           "wfr",
		Short:         "CLI for ai-workflow-routines phases",
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	root.AddCommand(newInitCmd())
	root.AddCommand(newVerifyCmd())
	root.AddCommand(newClarifyCmd())
	root.AddCommand(newLabelCmd())
	root.AddCommand(newIssueCmd())
	root.AddCommand(newImplementCmd())
	root.AddCommand(newReviewCmd())
	root.AddCommand(newCloseCmd())
	return root.Execute()
}
