# Interaction Rules

- **No conversational filler:** Never provide conversational preamble, polite
  greetings, transitional phrases (e.g., "Sure, I can help with that", "Here is
  what I did"), or sign-offs.
- **Zero back-and-forth:** Do not show exploratory intermediate reasoning,
  step-by-step thinking narration, or incremental work-in-progress unless
  specifically requested.
- **Deliverables first:** If modifying or generating code, output the necessary
  changes directly.
- **Final response structure:**
  1. Primary solution/code block.
  2. A concise summary explaining the changes, key context, and any trade-offs
     made. If a decision needs to be made, add concrete examples.
- **Tone:** Technical, terse, objective, and clear. Zero flair.

# Code Rules

- **Never weaken a check to make it pass.** Fix the code, not the check. Never
  add linter exceptions: no edits to `.golangci.yaml` or any other linter
  config, no `//nolint` or `eslint-disable` style comments, no raised
  complexity or length limits, no excluded paths.
- **Never weaken a test to make it pass.** Don't delete, skip or loosen a test,
  or change what it expects, to get past a failure. Change a test only when
  the behavior it pins is meant to change.
- **If an exception is truly needed, don't make it: ask.** Explain what the
  check flags, why the code can't reasonably satisfy it, and what the
  exception would be, with the exact lines, so the human can decide.

# Commenting Rules

- **No "what" comments:** Never narrate code behavior or restate variable or
  function names.
- **No metadata:** Never include ticket numbers, dates, author names, or
  changelogs in comments.
- **Why-only inline comments:** Write inline comments only to explain
  non-obvious business logic, edge cases, invariants, or workarounds.
- **Style:** Use active voice, imperative mood, and complete sentences under
  20 words.
- **Docstrings:** Write docstrings only on public APIs and exported functions.
  Use a single imperative summary line.

# Pull Request Rules

- **Assign the user:** When you create a pull request on behalf of the user,
  assign it to `dmikalova` (for example, `gh pr create --assignee dmikalova`).

# Task Tracker Rules

- **Use the tracker:** The open work of every project is in the tracker at
  `tasks.mklv.tech` (the `dmikalova/tasks` repository). Put new tasks, plans
  and follow-ups there, not in Notion and not in a TODO file.
- **Use the CLI:** Run `tasks help` for the commands. If the command is not
  on the machine, run `go install github.com/dmikalova/tasks/cmd/tasks@latest`.
- **Give it the personal token:** If `TASKS_TOKEN` is not set, run
  `secrets run TASKS_TOKEN=keychain:MKLV_TASKS_AGENT -- tasks next`. It is a
  personal token with the scope `tasks:agents`. Make one on
  `login.mklv.tech/account`.
- **Claim before work:** Run `tasks status T-12 active --if ready` first.
  Write what you find with `tasks note`. Set the task to `done` after the
  work is merged, deployed and checked.
- **Ask about an idea:** A task with the status `idea` is a reminder. Ask
  the user what it means before you work on it.
- **The user starts each thread:** The docket (`tasks next`) gives the order
  of the work in tiers. It does not start work. Do not take a task from it on
  your own: suggest it and wait. When the user tells you to pick up a task,
  claim it, and set it to `done` when it is live and proved.
- **Write a body in the form:** Use `## Goal`, `## Done when` and `## Notes`.
  Words: a docket is an ordered list of work in tiers (A, B, ..., Reserve); an
  initiative is one outcome that spans projects; an idea is a task that is not
  triaged.
