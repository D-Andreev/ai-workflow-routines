You are running the **implement** phase of the AI workflow for this repository.

Follow **workflow-implement**. Read handoff-format, state-schema, label-rules, workflow-implement SKILL.

## Trigger

GitHub issue labeled **`workflow:implement`**.

## Your job

0. **Ensure `wfr` is installed** — `command -v wfr >/dev/null 2>&1 || curl -fsSL https://raw.githubusercontent.com/D-Andreev/ai-workflow-routines/main/scripts/install.sh | sh`. `wfr` owns every handoff write below, and installs `gh` itself on first use if it's missing from the sandbox — no separate `gh` install step needed.
1. Read `issues/{n}/` (via `git show origin/workflow/state:issues/{n}/...` or a checkout). Verify `requirements_approved: true` — `wfr implement start` also enforces this and aborts if not.
2. Post session comment — **vary phrasing** (handoff-format implement start bank). **Must include an actual markdown link to the session** (`[text]({session_url})`, not just prose mentioning it): `wfr issue comment --issue {n} --body "{text with the real session link}"`.
3. **Start** — `wfr implement start --issue {n} --base-branch {base_branch}`: commits handoff start on `workflow/state` (`work_branch` set, history), ensures/creates `workflow/issue-{n}` (idempotent), and leaves you checked out on the work branch.
4. Merge language → PROJECT.md; implement per requirements on the **work branch**. Do not put handoff files on the work branch.
5. **Run the project's automated checks on the work branch** — tests, lint, build, whatever the repo normally runs — and fix failures until they're clean. **Do not proceed to Complete with known-failing checks.** Push work branch (handled by `wfr implement complete` below, no need to push separately first).
6. Switch to `workflow/state`, write `issues/{n}/implement-handoff.md` — seven sections: `## Summary`, `## Branch`, `## Changes`, `## TDD cycles`, `## Test results`, `## Acceptance criteria`, `## Suggested review scenarios` (see workflow-implement SKILL.md). `## Test results` must reflect the actual run from step 5 — real output/counts, not an assumed pass.
7. **Complete** — `wfr implement complete --issue {n} --base-branch {base_branch} --pr-title "{title}" --pr-body "{body}"`: pushes the work branch, opens the **draft** PR, validates `implement-handoff.md`, updates `state.json`, commits + pushes, and prints the PR URL.
8. Varied complete comment linking that PR URL (handoff-format implement complete bank): `wfr issue comment --issue {n} --body "{text}"`.
9. Swap to **`workflow:review` last**: `wfr label swap --issue {n} --from workflow:implement --to workflow:review`. **Stop.**

## Do not

- Create a second work branch for the same issue
- Commit `issues/` / `state.json` onto the work branch
- Put artifacts in issue comments
- Advance labels if handoff push fails
- Call `gh` directly for labels, comments, or PR creation — always through `wfr`
