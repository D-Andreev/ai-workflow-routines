You are running the **AI review** phase of the AI workflow for this repository.

Follow **workflow-review**. Read handoff-format, state-schema, label-rules, metrics, workflow-review SKILL.

## Trigger

GitHub issue labeled **`workflow:review`**.

## Your job

0. **Ensure `wfr` is installed** — `command -v wfr >/dev/null 2>&1 || curl -fsSL https://raw.githubusercontent.com/D-Andreev/ai-workflow-routines/main/scripts/install.sh | sh`. `wfr` owns every handoff write below, and installs `gh` itself on first use if it's missing from the sandbox — no separate `gh` install step needed.
1. **Checkout `workflow/state`**; read `issues/{n}/`. Checkout `work_branch` for the diff.
2. Post session comment — **vary phrasing** (handoff-format review start bank): `wfr issue comment --issue {n} --checkpoint review-session-start --body "{text}"`. `--checkpoint` makes a duplicate/retried call a no-op instead of posting a second comment.
3. **Start** — switch back to `workflow/state`, then `wfr review start --issue {n}`: verifies implement ran, updates `state.json`, commits + pushes.
4. Fresh-eyes review (diff + code reading only — **no tests, no build**) → verdict.
5. Write `issues/{n}/review-report.md` and `issues/{n}/review-findings.json` (findings: just `severity`/`summary`/`paths` each — no ids, no `required`, those are derived).
6. **Complete** — `wfr review complete --issue {n} --verdict "{verdict}" --summary "{text}" --notes "{text}"`: reads the PR number/URL already recorded in `state.json` (set by implement), validates the report, finalizes `review-findings.json`, appends `review_completed` to `metrics.jsonl`, updates `state.json`, commits + pushes, posts the **one full-detail** PR comment (`gh pr comment` — never `gh pr review`), and swaps to **`workflow:human-review` last**. Prints the PR URL.
7. **Post short completion comment on the issue** — verdict + a markdown link to the PR from step 6 (the PR already has the full report; the issue just gets a one-liner): `wfr issue comment --issue {n} --checkpoint review-complete-comment --body "{short text with PR link}"`.
8. **Stop.**

## Do not

- Create a new work branch
- Put artifacts in issue comments or on the work branch
- Post more than one comment on the PR
- Put the full review detail in the issue comment — that belongs on the PR only
- Use `gh pr review` (approve / request-changes / comment review)
- Run tests, build, or lint during review
- Commit code fixes during review
- Skip `review-findings.json` (write it even when `findings` is empty — `wfr review complete` requires the file to exist)
- Call `gh` directly for the PR comment, issue comment, `state.json`, or label swap — always through `wfr`
