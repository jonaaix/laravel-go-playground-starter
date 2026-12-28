---
id: logs
created: 2026-12-28
tags: [logs, errors]
---

# Logs

## What is it for?

It shows what the app has written to its log, so a failure can be looked up without access to the server.

## How does it work?

The page is listed in the Modules catalog under System. It shows one day at a time and opens with the newest day,
newest entry first. Another day is picked from the days that have a log; as many days are offered as the app keeps.

Each entry shows its time, level, message and where it came from: a page request, a job, a task or a command. Clicking
an entry unfolds its details, and for a crash the full trace. One entry is open at a time.

The search looks through the whole entry, details included. The level filter narrows to errors, warnings, info or debug.
Day, search, filter, order and page are part of the address.

A line the app cannot read as an entry is shown as plain text rather than left out. The page never changes or deletes a log.

## Examples

- A page fails for a visitor. Filtering by Error shows the entry with the address that failed.
- A search without a match says so and offers to clear the filters.
