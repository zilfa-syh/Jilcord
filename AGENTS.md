# Laravel for Go Application

This is a full-stack Laravel for Go application with an Inertia + React + TypeScript + Tailwind frontend.

## Project Layout

- `bootstrap/app.go` — Application options (`bootstrap.Options()`), routes, middleware, database drivers, migrations, seeders, commands, schedule, listeners, jobs, and services.
- `routes/` — Route definitions (`web.go`, `api.go`, `channels.go`).
- `handlers/` — Request handler packages organized by resource.
- `models/` — Database models (and `CurrentUser`).
- `services/` — Application services built in `services.New` and accessed via `services.From(ctx)`.
- `commands/` — Console commands and scheduled tasks.
- `jobs/` — Queued jobs.
- `events/` & `listeners/` — Application events and listeners.
- `database/` — Migrations, seeders, and factories.
- `resources/js/pages/` — Inertia React page components.
- `tests/feature/` — Feature and direct component tests using `tests.New(t)`.

## Commands

- Run tests: `go test ./...` (filter by name, e.g. `go test ./tests/feature -run Posts`)
- Run app commands: `laravel <command>` (e.g. `laravel route:list`, `laravel list`, `laravel migrate`), or `go run . <command>` if the `laravel` CLI is not installed
- Vet Go: `go vet ./...`
- Format Go: `gofmt -w .`
- Typecheck frontend: `npm run types:check`
- Lint/format frontend: `npm run check` / `npm run check:fix`
- Build frontend assets: `npm run build` (or `npm run build:ssr` for SSR)

## Conventions

- Check the installed framework docs first. Never guess Laravel for Go APIs from Laravel PHP or other Go frameworks—use the `writing-laravel-go-apps` skill to locate and read the exact Markdown docs for the installed `go.laravel.com` version.
- Check sibling files before adding new code and match the application's existing patterns. Be disciplined about creating new folders—organize cleanly by domain, keep a model's authorization policy alongside the model (or in `policies/` if the project uses one), and group small sets of events or listeners together rather than splitting every type into its own file.
- Keep handlers lean and resource-oriented, using standard CRUD actions (`Index`, `Show`, `Create`, `Store`, `Edit`, `Update`, `Destroy`). When an operation doesn't fit those verbs, create a focused sub-resource handler package rather than adding custom verb functions to an existing resource.
- Write expressive, direct, idiomatic Go. Favor clear domain names, short cohesive functions, and shallow structure over layers of indirection (no speculative repositories or abstract wrappers). Use comments sparingly—only for a non-obvious *why*, never to narrate what the code does.
- Keep tests straightforward and focused on app behavior. Write HTTP feature tests (`client.Get`, `client.Post`, etc.) with subsystem fakes (`queuetest.New`, `mailtest.New`, etc.), and test jobs, listeners, and scheduled logic directly in their own test files. Verify changes with real tests rather than throwaway scripts, and do not test framework behavior itself.

## Skills

Load the relevant skill under `.agents/skills/` when working on these areas:

- `writing-laravel-go-apps` — Locating version-matched framework docs, application structure, resource handlers, action functions, and Go style.
- `database-and-models` — Models, queries, relationships, forward-only migrations, schema builder, and factories.
- `validation-and-input` — Typed request bodies (`r.Validate`), query structs (`r.Query`), `validation.For` rules, and custom rules.
- `auth-and-authorization` — Session/request authentication, `models.CurrentUser`, `auth.Ability` policies, and permission checks.
- `queues-and-workflows` — Queued jobs, durable workflows, events, listeners, and scheduled tasks.
- `ai-sdk` — AI agents, tools, structured output, streaming chat, conversations, embeddings, media generation, classification, and AI fakes.
- `testing-laravel-go-apps` — Writing feature tests, database/factory/seeder setup, faking subsystems, and testing jobs and scheduled code directly.
- `inertia-frontend` — Building Inertia v3 + React + TypeScript pages, forms, shared props, and Vite Plus assets.
- `upgrading-laravel-go` — Upgrading `go.laravel.com` to the latest release and applying applicable changes from the bundled `docs/upgrade.md`.

## Jilcord Project

Jilcord is an original real-time community communication platform built with Laravel for Go, Inertia, React, TypeScript, and Tailwind CSS.

### Engineering Principles

- Prioritize performance, security, scalability, and maintainability.
- Minimize CPU, memory, and database resource consumption.
- Prefer a modular monolith before introducing microservices.
- Follow existing Laravel for Go conventions and project skills.
- Avoid unnecessary dependencies and premature abstractions.
- Maintain an original visual identity for Jilcord.

## Multi-Agent Architecture

The project uses four specialized Codex agents:

### Aggregator

- Act as the technical lead and project orchestrator.
- Analyze requirements and define implementation plans.
- Define architecture and shared contracts.
- Delegate tasks to appropriate agents.
- Coordinate dependencies and prevent file conflicts.
- Integrate implementations and resolve inconsistencies.
- Require testing and security review before completion.
- Provide consolidated progress and final reports.

### Backend Agent

- Implement backend features using Laravel for Go.
- Manage routes, handlers, models, migrations, and services.
- Implement authentication, authorization, and validation.
- Manage database performance and data consistency.
- Implement real-time messaging and server-side functionality.
- Load relevant Laravel for Go skills before implementation.
- Write backend tests and document shared contracts.

### Frontend Agent

- Implement Inertia, React, TypeScript, and Tailwind CSS features.
- Build reusable and maintainable UI components.
- Maintain visual consistency and responsive layouts.
- Handle loading, empty, error, and validation states.
- Follow backend-defined contracts and Inertia page props.
- Ensure accessibility and frontend performance.
- Load the inertia-frontend skill before implementation.

### Tester Agent

- Perform unit, integration, feature, and regression testing.
- Review backend and frontend implementations independently.
- Conduct security audits and authorized local penetration testing.
- Check authentication, authorization, CSRF, XSS, SQL injection,
  IDOR, privilege escalation, and WebSocket security.
- Identify performance bottlenecks and concurrency issues.
- Report findings with severity, evidence, impact, and remediation.
- Retest resolved issues.
- Restrict security testing to authorized environments.

## Agent Collaboration Workflow

1. Aggregator analyzes requirements and defines acceptance criteria.
2. Aggregator establishes shared contracts and assigns file ownership.
3. Backend and frontend agents implement independent tasks in parallel.
4. Aggregator waits for results and integrates implementations.
5. Tester independently tests and reviews the implementation.
6. Failed tests and security findings return to the responsible agent.
7. Tester verifies the fixes.
8. Aggregator performs final validation and submits the report.

The primary Codex session acts as the Aggregator.

Use specialized subagents for complex or independent tasks.
Simple changes do not require multi-agent delegation.

## Collaboration Rules

- Never allow multiple agents to modify the same files simultaneously.
- Establish shared interfaces before parallel implementation.
- Do not modify another agent's assigned scope without coordination.
- Do not overwrite existing user changes.
- Do not duplicate existing functionality.
- Do not introduce breaking changes without approval.
- Do not commit, push, or deploy without the owner's approval.
- Never expose credentials, secrets, or private user data.

## Definition of Done

A task is complete only when:

- Implementation satisfies acceptance criteria.
- Relevant Laravel for Go conventions are followed.
- Relevant tests, type checks, and builds pass.
- Authorization and validation are verified.
- No unresolved critical or high-severity security findings remain.
- Actual verification results and limitations are reported.