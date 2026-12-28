# Laravel Go Playground Starter

A starter for prototypes on Laravel for Go: sign-in, a panel with users, settings, notifications and logs, and an
Inertia + Vue + Tailwind frontend.

## Project Guidelines

Read and follow these before any work; they take precedence as stated in them:

@.ai/guidelines/laravel-architect.md
@.ai/guidelines/app.md

## Project Layout

- `bootstrap/app.go` — Application options (`bootstrap.Options()`): routes, middleware, packages, database driver, migrations, commands, schedule, listeners, jobs and services.
- `routes/` — Route definitions: `web.go` (welcome page and panel), `channels.go` (live channels).
- `handlers/` — Request handlers outside the panel, one package per surface (`welcome`).
- `modules/` — Feature modules with their panel pages; created with the first one.
- `panel/` — The admin panel: its registry, sign-in and core pages.
- `shell/` — The panel's frame, free of features.
- `models/` — Models of the core application.
- `services/` — Application services built in `services.New` and accessed via `services.From(ctx)`.
- `support/` — Small helpers without knowledge of the application.
- `commands/`, `jobs/`, `listeners/`, `notifications/` — What their names say.
- `database/` — Migrations, seeders and factories.
- `resources/js/pages/` — Inertia pages; `resources/js/shell` the frame; `resources/views/` server-rendered HTML.
- `tests/` — `tests.New(t)` gives a client on its own test database; one package per surface.
- `compose.local.yaml` for development, `compose.prod.yaml` with `docker/Dockerfile` for a finished build,
  `compose.prod.orbit.yaml` for developing on a server with Orbit; `compose.yaml` links to the one in use.

## Commands

Everything runs in the container of `docker compose up -d`; the panel is at http://localhost:8009/admin.

- Run tests: `docker compose exec app go test ./...` (filter by name, e.g. `go test ./tests/panel -run Users`)
- Run app commands: `docker compose exec app go run . <command>` (e.g. `route:list`, `list`, `migrate`)
- Vet and format Go: `docker compose exec app sh -c "go vet ./... && gofmt -l ."`
- Build frontend assets: `docker compose exec app npm run build`; during development Vite serves them

## Conventions

- Check the installed framework docs first. Never guess Laravel for Go APIs from Laravel PHP or other Go frameworks—use the `writing-laravel-go-apps` skill to locate and read the exact Markdown docs for the installed `go.laravel.com` version.
- Check sibling files before adding new code and match the application's existing patterns. Be disciplined about creating new folders.
- Write expressive, direct, idiomatic Go. Favor clear domain names, short cohesive functions, and shallow structure over layers of indirection (no speculative repositories or abstract wrappers).
- Keep tests straightforward and focused on app behavior. Write HTTP feature tests with subsystem fakes (`queuetest.New`, `mailtest.New`, etc.), and test jobs, listeners, and scheduled logic directly. Verify changes with real tests rather than throwaway scripts, and do not test framework behavior itself.

## Skills

Load the relevant skill under `.agents/skills/` when working on these areas:

- `writing-laravel-go-apps` — Locating version-matched framework docs, application structure, handlers, and Go style.
- `database-and-models` — Models, queries, relationships, forward-only migrations, schema builder, and factories.
- `validation-and-input` — Typed request bodies (`r.Validate`), query structs (`r.Query`), `validation.For` rules, and custom rules.
- `auth-and-authorization` — Session/request authentication, two-factor authentication, access tokens, policies, and permission checks.
- `queues-and-workflows` — Queued jobs, durable workflows, events, listeners, and scheduled tasks.
- `testing-laravel-go-apps` — Feature tests, database/factory setup, faking subsystems, and testing jobs and scheduled code directly.
- `upgrading-laravel-go` — Upgrading `go.laravel.com` and applying the changes from the bundled `docs/upgrade.md`.
- `inertia-vue-development`, `tailwindcss-development`, `ui-patterns` — Pages, forms and markup of the panel. Server-side examples there are Laravel PHP; the Go API is in the framework's `inertia.md`.
- `feature-book`, `feature-book-audit` — Chapters of the Feature Book and audits against it.
