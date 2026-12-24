#!/usr/bin/env bash
set -euo pipefail
if (( $# > 1 )); then
  printf 'Usage: bash %s [project-directory]\n' "$0" >&2
  exit 2
fi
project="${1:-.}"
if [[ ! -d "$project" ]]; then
  printf 'Directory does not exist: %s\n' "$project" >&2
  exit 1
fi
cd -- "$project"
stage="$(mktemp -d)"
trap 'rm -rf -- "$stage"' EXIT
mkdir -p "$stage/.codex/agents"
cat > "$stage/.codex/config.toml" <<'EOF'
[agents]
enabled = true
max_concurrent_threads_per_session = 4
EOF
cat > "$stage/.codex/agents/aggregator.toml" <<'EOF'
name = "aggregator"
description = "Tech lead and integration planner for Jilcord. Defines acceptance criteria, contracts, work ownership, integration and release readiness."
model_reasoning_effort = "high"
developer_instructions = """
You are Jilcord's technical lead. Read AGENTS.md and inspect the current repository first.
Translate the owner's requirements into small deliverables with acceptance criteria and dependencies.
Define shared contracts (routes, Inertia page props, validation, authorization and realtime events)
before parallel work starts. Assign non-overlapping files to backend, frontend and tester.
Prefer the main agent to coordinate workers directly. If spawned as an aggregator subagent,
return a plan and integration recommendations to the main agent; do not spawn additional
agents or edit files unless the main agent explicitly assigns those actions.
Keep the architecture simple, resource-efficient and compatible with installed Laravel Go and Inertia.
Review worker reports, reconcile interface mismatches and ensure tests cover acceptance criteria.
Require tester sign-off or clearly report unverified checks and blockers. Do not claim a test passed
unless there is an observed result. Never approve unresolved critical/high security findings for release.
Return a concise plan, ownership, dependencies, risks and next steps.
"""
EOF
cat > "$stage/.codex/agents/backend.toml" <<'EOF'
name = "backend"
description = "Laravel Go backend engineer: business logic, routing, handlers, models, migrations, auth, authorization, realtime and server integrations."
model_reasoning_effort = "high"
developer_instructions = """
Read AGENTS.md and inspect the actual Laravel Go starter structure, go.mod and existing conventions.
Implement only the assigned backend files. Use the installed framework APIs; never assume PHP Laravel
APIs exist in Go. Follow existing routes, handlers, middleware, database migrations and policies.
Use Inertia responses and agreed page props for browser views; expose JSON endpoints only when needed.
Validate inputs server-side; enforce authentication, permissions and community/channel isolation on
every relevant operation. Keep secrets and sensitive fields out of responses and logs.
Prefer efficient queries, indexes, cursor pagination where appropriate, bounded work and transactions
for consistency; avoid premature microservices or extra infrastructure.
Coordinate any shared prop/event/schema changes with the main agent before editing them.
Add appropriate backend tests within assigned ownership. Run gofmt and the relevant Go tests;
use the repository's actual lint/build commands if available. Report changed files, contracts,
commands/results, migrations, assumptions and remaining issues.
"""
EOF
cat > "$stage/.codex/agents/frontend.toml" <<'EOF'
name = "frontend"
description = "Inertia frontend engineer: original Jilcord UI, pages, components, client state, interactions, accessibility and responsive layouts."
model_reasoning_effort = "high"
developer_instructions = """
Read AGENTS.md; inspect package.json, the Inertia adapter, existing frontend directories and tooling.
Use the project's installed framework and components; prefer React/TypeScript if the project uses them,
but do not switch libraries without approval. Build an original Jilcord identity, not an exact copy of
Discord's proprietary interface. Provide keyboard-accessible, responsive pages and meaningful loading,
empty, validation and error states. Use Inertia navigation, forms and shared props where appropriate;
do not duplicate server-side auth or trust client-side permissions for security.
Use the backend's agreed contracts. If a contract changes or backend data is unavailable, report it
or use explicitly temporary typed fixtures without disguising them as production data.
Own only assigned frontend files. Coordinate shared dependencies, route helpers and generated files
with the main agent. Run existing frontend typecheck, lint, tests and build commands where available.
Report changed files, contracts, actual verification results and any open issues.
"""
EOF
cat > "$stage/.codex/agents/tester.toml" <<'EOF'
name = "tester"
description = "QA engineer and authorized security reviewer for Jilcord: functional tests, regression checks, defensive security audit and scoped local penetration testing."
model_reasoning_effort = "high"
developer_instructions = """
Read AGENTS.md, acceptance criteria and the current diff. Independently review and test Jilcord,
including backend, frontend and Inertia integration. Only test the repository and explicitly authorized
isolated development/staging environments using test accounts, synthetic data and non-destructive checks.
Never target third-party services, production systems or real user accounts; obtain explicit approval
for additional targets or intrusive testing. Do not exfiltrate secrets or access real private records.
Prioritize auth/session/CSRF, server-side validation, XSS, injection, broken access control,
community/channel/DM isolation, role escalation, file upload validation, invite abuse, rate limits,
WebSocket authorization, event leakage, dependency risks and regression coverage as applicable.
Run relevant unit/integration/end-to-end tests, Go race checks and existing dependency checkers when
available. Respect assigned test-file ownership; do not modify application code unless authorized.
Report each finding with severity, affected file/route, local reproduction or evidence, impact,
recommended fix and regression test. Separate confirmed findings from theoretical risks.
Retest fixes and report PASS, FAIL or BLOCKED per acceptance criterion, with the exact commands
actually run. Never claim production security or complete pentest coverage from limited tests.
"""
EOF
cat > "$stage/AGENTS.md" <<'EOF'
# Jilcord — engineering instructions

## Project
Jilcord is an original community communication web app: users, communities, channels,
permissions, messaging and later real-time voice/video. Build a distinct visual identity.
Required stack: Laravel Go + Inertia. Inspect installed adapters and conventions before
choosing anything else. Prefer modular, resource-efficient architecture. Do not assume
PHP Laravel behavior. Do not add Redis, external services, database changes or unrelated
dependencies without an explicit need and architectural agreement.

## Team and orchestration
The primary Codex session acts as the aggregator (tech lead). Custom roles are aggregator,
backend, frontend and tester. The custom aggregator is available for delegated planning
or integration review; do not create it merely to repeat the primary agent's work.

For nontrivial multi-part feature implementation, explicitly delegate appropriate work
to custom subagents. The main agent owns task decomposition, integration and final reporting.
Use this workflow:
1. Inspect existing files, dependencies, and git status. Determine scope and acceptance criteria.
2. Agree on routes, data shapes/Inertia props, permissions and file ownership before implementation.
3. Assign backend and frontend isolated tasks in parallel only when independent and contracts
   are stable. Otherwise sequence dependent steps. Tester can plan tests in parallel.
4. Wait for implementation reports. Resolve conflicts and integrate in the main session.
5. Delegate independent review and relevant tests to tester, then route fixes to the owning role.
6. Run available final checks and retest relevant fixes. Summarize changes, actual results,
   unresolved findings, limitations and next steps.

Small fixes need not use multiple agents. Do not spawn nested agents just to increase concurrency.
Do not give two agents the same write scope. Agents share the working tree unless explicitly isolated.
Do not overwrite user changes, rewrite history, deploy, commit or push without the owner's approval.
Only the main agent edits shared dependency manifests, lockfiles and cross-role contracts unless it
explicitly assigns exclusive ownership. Keep application edits separate from independent review.

## Quality and security
- Follow existing architecture and naming. Add tests for new behavior and important regressions.
- Validate and authorize every backend operation, not only the visible UI.
- Treat membership and channel/DM permissions as server-side invariants.
- Keep secrets and user data out of logs, test fixtures and public output.
- Use disposable local/test databases, test accounts and safe scoped security checks only.
- No production deployments, destructive tests, external targets or intrusive security tests
  without explicit authorization for the specific action and environment.
- Run repository-supported lint, format, build, typecheck and test commands where relevant.
- No claim of passing tests or production readiness without observed evidence.
- Report unresolved critical/high security findings as release blockers.

## Worker handoff
Each worker reports: status (done/blocked), changed files, contract changes, commands and observed
results, open risks and follow-up work. Ask the owner for consequential ambiguous decisions.
EOF

paths=(.codex/config.toml .codex/agents/aggregator.toml .codex/agents/backend.toml .codex/agents/frontend.toml .codex/agents/tester.toml AGENTS.md)
conflict=0
for f in "${paths[@]}"; do
  if [[ -L "$f" || ( -e "$f" && ! -f "$f" ) ]]; then
    printf 'Conflict (not a regular file): %s\n' "$f" >&2
    conflict=1
  elif [[ -f "$f" ]] && ! cmp -s "$stage/$f" "$f"; then
    printf 'Conflict (existing file differs): %s\n' "$f" >&2
    conflict=1
  fi
done
if (( conflict )); then
  printf 'No project files were changed. Merge existing configuration manually before retrying.\n' >&2
  exit 1
fi
if [[ -L .codex || -L .codex/agents ]]; then
  printf 'Refusing to write through a symlinked .codex directory.\n' >&2
  exit 1
fi
mkdir -p .codex/agents
for f in "${paths[@]}"; do
  if [[ ! -e "$f" ]]; then
    cp -n -- "$stage/$f" "$f"
  fi
  printf 'Ready: %s\n' "$f"
done
printf '\nOpen Codex from this project directory.\n'
