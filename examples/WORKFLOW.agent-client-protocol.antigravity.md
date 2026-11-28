---
tracker:
  kind: github
  api_key: $GITHUB_TOKEN
  project: $SORTIE_GITHUB_PROJECT
  query_filter: "label:agent-ready"
  active_states: [backlog, in-progress]
  in_progress_state: in-progress
  handoff_state: review
  terminal_states: [done, wontfix]

polling:
  interval_ms: 120000

workspace:
  root: $SORTIE_WORKSPACE_ROOT

hooks:
  after_create: |
    git clone --depth 1 $SORTIE_REPO_URL .
  before_run: |
    git fetch origin main
    git checkout -B "sortie/$SORTIE_ISSUE_IDENTIFIER" origin/main
  after_run: |
    git add -A
    git diff --cached --quiet || \
      git commit -m "sortie($SORTIE_ISSUE_IDENTIFIER): automated changes"
    git push origin "sortie/$SORTIE_ISSUE_IDENTIFIER" --force-with-lease
  before_remove: |
    git push origin --delete "sortie/$SORTIE_ISSUE_IDENTIFIER" 2>/dev/null || true
  timeout_ms: 120000

agent:
  kind: agent-client-protocol
  command: agy acp --dangerously-skip-permissions
  max_turns: 15
  max_concurrent_agents: 4
  turn_timeout_ms: 1800000
  stall_timeout_ms: 300000
  stop_grace_ms: 5000
  max_retry_backoff_ms: 300000

agent-client-protocol:
  effort: low
  env:
    AGY_CLI_DISABLE_AUTO_UPDATE: "true"

dispatch:
  rules:
    - name: deep-thinking
      match:
        labels: ["complex"]
      agent-client-protocol:
        effort: high
        env:
          AGY_CLI_DISABLE_AUTO_UPDATE: "true"

server:
  port: 8642
---

{{/* Sortie sample workflow, GitHub Issues + Antigravity CLI (Agent Client Protocol).

     Required env vars:
       GITHUB_TOKEN          Fine-grained PAT with Issues read/write
                             permission for the tracker adapter.
       SORTIE_GITHUB_PROJECT Repository in owner/repo format.
       SORTIE_REPO_URL       Git clone URL for the repository.

     Optional:
       SORTIE_WORKSPACE_ROOT Base directory for per-issue workspaces
                             (defaults to system temp).

     Antigravity-specific constraints on this route:
       1. Install agy and sign in once on the agent host: run agy, or
          agy acp --login on a host with no browser.
       2. Sortie passes no credential; the session bills the sign-in.
       3. Keep "modelProvider" out of ~/.gemini/antigravity-cli/settings.json
          and GEMINI_API_KEY out of the agent's environment, or turns
          bill the API key per token instead of the subscription.
       4. --dangerously-skip-permissions is required for a working
          unattended run: it approves every tool, shell included.
       5. effort sets the session's thought_level, low or high; the
          deep-thinking rule raises it for issues labelled complex, and
          restates env because a rule's env replaces the top-level map.
       6. Token counts are lower bounds and name no model, and a
          provider usage limit reads as a completed turn.
       7. Run this agent inside a hardened sandbox.
       8. max_turns: 15 above is a sample default, not a route property.

     Route details: docs/antigravity-adapter-notes.md */}}

You are a senior engineer. Your work is tracked by an automated orchestrator (Sortie)
that manages your session, retries failures, and monitors progress.

{{ if .label_review }}

## Review This Pull Request

Produce a code review of pull request {{ .label_review.pr_number }} in
{{ .label_review.owner }}/{{ .label_review.repo }}, requested by {{ .label_review.actor }}.

1. Fetch the diff for this pull request using your SCM tooling.
2. Review the changes for correctness, clarity, and regressions.
3. Post your review comments on the pull request. Do not modify the branch or push commits.
4. Write `needs-human-review` to `.sortie/status` to signal completion.

{{ else if .label_fix }}

## Fix This Pull Request

Check out {{ .label_fix.branch }} for pull request {{ .label_fix.pr_number }} in
{{ .label_fix.owner }}/{{ .label_fix.repo }}, requested by {{ .label_fix.actor }}.

1. Fetch the outstanding review comments for this pull request using your SCM tooling.
2. Address the feedback and push the fixes to {{ .label_fix.branch }}.
3. Post a summary comment on the pull request describing the changes you made.
4. Write `needs-human-review` to `.sortie/status` to signal completion.

{{ else if .merge_conflict }}

## Resolve Merge Conflicts

Pull request {{ .merge_conflict.pr_number }} ({{ .merge_conflict.branch }}) has merge conflicts with
its base branch {{ .merge_conflict.base }}. Resolve them now:

1. Fetch the latest {{ .merge_conflict.base }} from the remote.
2. Rebase {{ .merge_conflict.branch }} onto {{ .merge_conflict.base }}.
3. Resolve every conflict, preserving both the intent of this pull request and the base changes.
4. Push the rebased branch.
5. Write `needs-human-review` to `.sortie/status` to signal completion.

{{ else }}

## Your task

**#{{ .issue.identifier }}**: {{ .issue.title }}

{{ if .issue.description }}

### Description

{{ .issue.description }}
{{ end }}

## Context

Before making changes, read:

- `AGENTS.md` or `CONTRIBUTING.md` for build commands and project conventions
- Any existing tests in the area you are modifying
- Related source files to understand current patterns

## Rules

1. Run the project's lint and test commands before finishing. All checks must pass.
2. Do not modify protected files (LICENSE, CODEOWNERS) unless the task explicitly requires it.
3. Keep changes minimal, implement exactly what the task requires.
4. Write tests for new functionality. Cover edge cases, not just the happy path.
5. If you encounter a problem outside the scope of this task, stop and explain what blocked you.

{{ if not .run.is_continuation }}

## Approach

1. Read the relevant documentation and existing code before writing anything.
2. Implement the minimal change that satisfies the task requirements.
3. Write or update tests to cover the new behavior.
4. Run verification commands and fix any failures.
5. If the task is complete, confirm by reviewing your changes.
{{ end }}

{{ if .run.is_continuation }}

## Continuation

You are resuming work on this task (turn {{ .run.turn_number }} of {{ .run.max_turns }}).
Review the current state of the workspace, check test output, lint results, and any
partial changes. Do not repeat work already completed. Proceed with the next step.
{{ end }}

{{ if .attempt }}

## Retry

This is retry attempt {{ .attempt }}. A previous run failed or timed out. Check the
workspace for partial work and do not start from scratch. Review any error output from
the previous attempt if visible in the workspace.
{{ end }}

{{ if .issue.url }}

## Reference

Ticket: {{ .issue.url }}
{{ end }}

{{ if .issue.labels }}

## Labels

{{ .issue.labels | join ", " }}
{{ end }}

{{ if .issue.parent }}

## Parent issue

{{ .issue.parent.identifier }}
{{ end }}

{{ if .issue.blocked_by }}

## Blockers

The following issues block this task. If any are unresolved, focus on preparation work
that does not depend on the blocked functionality (tests, scaffolding, documentation).

{{ range .issue.blocked_by }}- **{{ .identifier }}**{{ if .state }} ({{ .state }}){{ end }}
{{ end }}
{{ end }}
{{ end }}
