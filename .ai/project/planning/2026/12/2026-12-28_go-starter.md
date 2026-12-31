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
- [ ] Run `compose.prod.orbit.yaml` on a server with a release key
- [ ] Replace the own log page with the `laravel-go-log-viewer` package once it has a tagged release

## State

The app, the local setup and the production image work on the released `1.3-go`, live updates
included. `1.3-go-orbit` is released and runs the starter on ARM; still open are Orbit itself, which
needs a release key, and Intel/AMD. The Orbit chat button does not appear on the pages by itself: the
image has no Nginx to add it, so the page template would have to load Orbit's `overlay.js`.

## Decisions

- **SQLite carries database, sessions, cache and queue.** Redis, Meilisearch and MariaDB stay in
  the compose files as commented blocks.
- **Three compose files.** Local, a finished build for production, and an online workspace with
  Orbit. A finished build cannot be edited on the server, which the Orbit setup is for.
- **Own log page until the package exists.** `laravel-go-log-viewer` takes it over, so projects
  get updates with a version bump. The current page reads the daily JSON files. Page views are not
  logged (`LOG_LEVEL=info,web=warning`), otherwise they bury everything else.
- **Left out on purpose:** Horizon, web push, PDF, countries and the other PHP-only packages.
- **Same sidebar look as the PHP starter.** Cape's `AppShell` gives the sidebar no surface and its
  `NavTree` no icon colour of its own, so `resources/css/app.css` sets both. The icons reach
  `NavTree` as definitions read from the server's icon markup, keyed by page address.

## Open

Nothing.
