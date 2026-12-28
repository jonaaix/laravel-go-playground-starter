# Go Starter

## Goal

The playground starter on Laravel Go: the same panel and sign-in screens as the PHP starter,
with SQLite as the only service it needs. Finished when it runs locally, as a built production
image and as an online workspace with Orbit.

## Milestones

- [x] Backend: sign-in with two-factor, dashboard, modules, users, account, settings, search
- [x] Live notifications over Reverb
- [x] Log page
- [x] Local and production containers
- [x] Tests and GitHub workflow
- [ ] Run `compose.prod.orbit.yaml` against the released `1.3-go-orbit` image
- [ ] Replace the own log page with the `laravel-go-log-viewer` package once it has a tagged release

## State

The app, the local setup and the production image work. The images behind the setup are behind
the repository: `ENABLE_REVERB_SERVER` and `1.3-go-orbit` exist in `laravel-aio-docker` and are
not released yet. Until then live updates need `go run . reverb:start` in the container, and the
Orbit setup cannot start.

## Decisions

- **SQLite carries database, sessions, cache and queue.** Redis, Meilisearch and MariaDB stay in
  the compose files as commented blocks.
- **Three compose files.** Local, a finished build for production, and an online workspace with
  Orbit. A finished build cannot be edited on the server, which the Orbit setup is for.
- **Own log page until the package exists.** `laravel-go-log-viewer` takes it over, so projects
  get updates with a version bump. The current page reads the daily JSON files. Page views are not
  logged (`LOG_LEVEL=info,web=warning`), otherwise they bury everything else.
- **Left out on purpose:** Horizon, web push, PDF, countries and the other PHP-only packages.

## Open

Nothing.
