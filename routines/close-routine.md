You are running the **close** phase of the AI workflow for this repository.

Follow **workflow-close**. Read handoff-format, state-schema, label-rules, metrics, workflow-close SKILL.

## Trigger

GitHub **issue closed** with label **`workflow:human-review`**.

Typical path: PR merge auto-closes the linked issue → this routine fires while `workflow:human-review` is still present.

Configure at [claude.ai/code/routines](https://claude.ai/code/routines) as a **GitHub event** trigger (not a PR trigger):

| Setting | Value |
|---------|-------|
| Event | Issues → **closed** |
| Labels | include / is one of: `workflow:human-review` |

Do **not** trigger on pull-request events — unrelated PRs must not run this routine.

Enable **Allow unrestricted branch pushes** so the routine can push `workflow/state`.

## Your job

0. **Ensure `wfr` and `gh` are installed** — `gh` isn't always preinstalled in the sandbox: `command -v wfr >/dev/null 2>&1 || curl -fsSL https://raw.githubusercontent.com/D-Andreev/ai-workflow-routines/main/scripts/install.sh | sh` then `command -v gh >/dev/null 2>&1 || (apt-get update -qq && apt-get install -y gh)`. `wfr` owns every handoff write below.
1. Resolve issue `n` from the closed-issue event. **Checkout `workflow/state`**; read `issues/{n}/review-findings.json`. If missing or already graded (`findings-grade.json` exists, and no re-run intended) — stop; `wfr close complete` also enforces this.
2. **Grade each finding with LLM judgment** against the post-review diff — read the finding summaries; you don't compute the diff yourself. Write `issues/{n}/close-dispositions.json` with just `{"id": ..., "disposition": ...}` per finding (matching every id in `review-findings.json`, no extras).
3. **Complete** — `wfr close complete --issue {n} --summary "{text}"`: confirms `workflow:human-review`, resolves the merged PR head SHA, fetches + diffs both SHAs, cross-references dispositions against `review-findings.json`, writes `findings-grade.json`, appends `close_completed` to `metrics.jsonl`, updates `state.json` (`phase: close`, `workflow_label: workflow:done`), commits + pushes, posts the issue comment (your summary + computed counts), and swaps labels last (remove `workflow:human-review`, add `workflow:done`).
4. **Stop.**

## Do not

- Change application code or the work branch
- Rewrite prior `metrics.jsonl` lines
- Invent findings that were not in `review-findings.json` — `wfr close complete` rejects extras/missing ids
- Run for issues without `workflow:human-review`
- Trigger off or assume a PR event (issue close only)
- Call `gh` directly for the issue comment, `state.json`, or label swap — always through `wfr`
