package cli

import (
	"fmt"
	"strings"

	"github.com/D-Andreev/ai-workflow-routines/internal/bootstrap"
	"github.com/D-Andreev/ai-workflow-routines/internal/gh"
	"github.com/D-Andreev/ai-workflow-routines/internal/git"
	"github.com/spf13/cobra"
)

func newVerifyCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "verify",
		Short: "Check whether the AI workflow has been initialized for this repo",
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runVerify(cmd)
		},
	}
}

type verifyResult struct {
	name   string
	ok     bool
	detail string
}

func runVerify(cmd *cobra.Command) error {
	var results []verifyResult

	missingFiles := bootstrap.MissingProjectFiles(".")
	results = append(results, verifyResult{
		name:   "workflow/PROJECT.md and workflow/learnings/gotchas.md",
		ok:     len(missingFiles) == 0,
		detail: describeMissing(missingFiles),
	})

	switch exists, err := git.StateBranchExists(workflowStateBranch); {
	case err != nil:
		results = append(results, verifyResult{name: workflowStateBranch + " branch", detail: err.Error()})
	case !exists:
		results = append(results, verifyResult{name: workflowStateBranch + " branch", detail: "not found on origin"})
	default:
		results = append(results, verifyResult{name: workflowStateBranch + " branch", ok: true})
	}

	switch err := gh.CheckAvailable(); {
	case err != nil:
		results = append(results, verifyResult{name: "GitHub labels", detail: err.Error()})
	default:
		missingLabels, err := gh.MissingLabels()
		if err != nil {
			results = append(results, verifyResult{name: "GitHub labels", detail: err.Error()})
		} else {
			results = append(results, verifyResult{name: "GitHub labels", ok: len(missingLabels) == 0, detail: describeMissing(missingLabels)})
		}
	}

	printResults(cmd, results)

	for _, r := range results {
		if !r.ok {
			return fmt.Errorf("workflow is not fully initialized — run `wfr init`")
		}
	}
	return nil
}

func printResults(cmd *cobra.Command, results []verifyResult) {
	out := cmd.OutOrStdout()
	for _, r := range results {
		icon := "✅"
		if !r.ok {
			icon = "❌"
		}
		if r.detail != "" {
			fmt.Fprintf(out, "%s %s (%s)\n", icon, r.name, r.detail)
		} else {
			fmt.Fprintf(out, "%s %s\n", icon, r.name)
		}
	}
}

func describeMissing(missing []string) string {
	if len(missing) == 0 {
		return ""
	}
	return "missing: " + strings.Join(missing, ", ")
}
