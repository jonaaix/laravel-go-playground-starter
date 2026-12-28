# App

This repository is a prototyping playground. The user explores ideas, you implement them.
It is meant to grow continuously — new pages, models, migrations and services are the default, not the exception.

## Workspace model

Three places code can live:

- **Core app** — shared infrastructure: auth, users, settings, layout, generic utilities.
  Stays small. Only small additions with no own data model land here.
- **Internal module** (`modules/<module>/`) — the default as soon as a feature has its
  own table(s). The threshold is low: a single dedicated table is enough. A small module
  beats scattered core code.
- **Sideproject** (`sideprojects/<name>/`) — anything outside the Laravel stack: one-shot
  non-interactive work whose output is files, or another language entirely. Self-contained
  per folder, with its own isolated dependencies (venv, own `package.json`).

A sideproject producing data that a module consumes and visualizes is a fine split.

## Module layout

A module owns the backend half of a feature: its models, rules, jobs and panel pages.

- **Folder:** `modules/<module>/`, one Go package named like the folder, lower case without separators
  (`inventory`). Files are split by topic, not by kind.
- **Panel pages** live in `modules/<module>/pages/<page>/`, one package per page. Keep the page thin: it reads and
  writes through the module's package.
- **Migrations** stay in `database/migrations/`; filename and table carry the module prefix.
- **Mails** and other server-rendered HTML: `resources/views/<module>/`.
- **Nothing is discovered.** Pages are listed in `panel/panel.go`, API routes in `routes/api.go` once there is one, jobs in `jobs/jobs.go`,
  listeners in `listeners/listeners.go`, commands and the schedule in `commands/commands.go`.

## Frontend

**The admin panel's shell is ours, served through Inertia.** `shell/` (Go) and `resources/js/shell` (Vue) draw the
frame — toolbar with search, notifications and user menu, sidebar, breadcrumbs, error pages — and know nothing about a
feature. Sign-in, password reset and two-factor live in `panel/access`; their screens are in `resources/js/pages/Auth`.

- **Every app view is a shell page.** A page is a `shell.Page` value in its own package (`panel/<page>/`, or
  `modules/<module>/pages/<page>/`) with its props and endpoints; its Vue component is
  `resources/js/pages/<Name>/<Name>.vue`, under the module's folder for module pages, with `Components/` beside it.
  CRUD too.
- **The page value is the registry entry.** Address, sidebar, breadcrumbs, module catalog, quick access and search all
  read it. `Group` lists the page in the `Modules` catalog, `Parent` builds its breadcrumb, `NavigationSort` pins it to
  the sidebar. The sidebar carries only Dashboard and Modules; pin anything else only when the user asks.
- **A panel is a description, not a second shell.** `panel/panel.go` names its pages, primary colour and search sources.
- **UI comes from Cape UI** — `@cape-ui/cape-ui/vue` for buttons, fields, menus, modals, cards and anything
  list-shaped; `github.com/cape-ui/laravel-go` for saved table views, preferences and the global search. Read
  `node_modules/@cape-ui/cape-ui/AGENTS.md` and `ui-patterns` before writing markup.
- **Look:** Cape UI runs on its default look and its default `rounded` shape. Data tables keep the smaller radii: every
  `DataTable` carries `shape="compact"`.
- **Start a page with `PageHeader` from `@shell`**, page-wide actions in its `actions` slot.
  Navigate with Inertia's `Link` and `router`, never a plain anchor inside the panel.
- **The shell takes its wording from the app.** Labels live in `resources/js/shell-labels.js`; nothing inside
  `resources/js/shell` or `shell/` names a feature or carries a string.

## Panel access

- Everyone who has an account that is not disabled enters the panel (`User.CanAccessAdminPanel()`).
- Registration is open until it is switched off in the App Settings.

## Data protection

- An instance may be the one the user actually works with. Never seed test users, fake records or demo content into its
  database. The only exception is your own `Claude` user for app access.
- Rows created to populate a screenshot are deleted in the same task.

## Live updates

- A notification is stored first and then announced over Reverb on the private channel `users.<id>`
  (`notifications/`, `routes/channels.go`). The announcement carries no content.
- Without a live connection the count is current after the next page change; nothing may depend on Reverb.

## Logs

The Logs page reads `storage/logs/laravel-<day>.log`, one JSON object per line. It needs `daily` in `LOG_CHANNEL` and
`LOG_DAILY_FORMAT=json`.

## Storage

Files that belong to a record live in a directory of their own on the storage disk:

    <env>/<table>/<h1>/<h2>/<h3>/<rest>/<file>

- `<env>` — `APP_ENV`, so local and test files never land beside production ones on a shared disk.
- `<table>` — the model's table name, so module files carry the module prefix and leave with the module.
- `<h1>/<h2>/<h3>/<rest>` — the MD5 of `MEDIA_HASH_SALT` followed by the id, split 2, 2, 2 and the remaining 26
  characters, so the directory can be rebuilt from the record whenever it gets another file, but never guessed from
  its id. The salt never changes once files are stored.
- The hash has no column of its own; it is part of the stored path. The record keeps the full relative path of each file.
- Deleting the record deletes its directory.
- Build it with `services.From(ctx).Media.Directory(table, id)`. Never concatenate a media path by hand.

## Frontend assets

- Locally the Vite dev server with HMR runs in the container.
- With `compose.prod.orbit.yaml` no dev server runs. A `vite build --watch` (`npm run watch`, started by
  `docker/after-boot/vite-watch.sh`) keeps `public/build` current; open tabs reload by themselves. Never run
  `npm run build` or `npm run dev:vite` there.
- Vite does not reload its own config in watch mode. After editing `vite.config.js` or a Vite plugin, restart the watcher:
  `kill $(pgrep -f '^node .*vite build --watch')` — the hook's loop starts it again within 5 s.
