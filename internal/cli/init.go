package cli

import (
	"fmt"

	"github.com/D-Andreev/ai-workflow-routines/internal/bootstrap"
	"github.com/D-Andreev/ai-workflow-routines/internal/gh"
	"github.com/D-Andreev/ai-workflow-routines/internal/git"
	"github.com/spf13/cobra"
)

const workflowStateBranch = "workflow/state"

func newInitCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "init",
		Short: "Initialize the AI workflow for this repo (labels, workflow/state, PROJECT.md)",
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runInit(cmd)
		},
	}
}

func runInit(cmd *cobra.Command) error {
	out := cmd.OutOrStdout()

	if err := gh.CheckAvailable(); err != nil {
		return fmt.Errorf("GitHub is not usable, aborting before making any changes: %w", err)
	}
	fmt.Fprintln(out, "✅ gh is installed and authenticated")

	if err := git.EnsureStateBranch(workflowStateBranch, bootstrap.StateBranchReadme); err != nil {
		return fmt.Errorf("ensuring %s: %w", workflowStateBranch, err)
	}
	fmt.Fprintf(out, "✅ %s branch ready\n", workflowStateBranch)

	if err := bootstrap.WriteProjectFiles("."); err != nil {
		return fmt.Errorf("scaffolding workflow/ files: %w", err)
	}
	fmt.Fprintln(out, "✅ workflow/PROJECT.md and workflow/learnings/gotchas.md ready (commit this folder)")

	if err := gh.CreateLabels(); err != nil {
		return fmt.Errorf("creating GitHub labels: %w", err)
	}
	fmt.Fprintln(out, "✅ workflow labels created")

	return nil
}
