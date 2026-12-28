# Laravel Go Playground Starter

A starter for prototypes on [Laravel for Go](https://go.laravel.com): sign-in with two-factor, users, settings, live
notifications and a log page, with an Inertia + Vue + Tailwind frontend on Cape UI. The Go counterpart of
[laravel-playground-starter](https://github.com/jonaaix/laravel-playground-starter).

It runs in a single container on SQLite. MariaDB, Redis and Meilisearch are prepared in the compose files, commented out.

Laravel for Go is in beta; its APIs may change before 1.0.

## Local

```shell
git clone --depth=1 --branch=main https://github.com/jonaaix/laravel-go-playground-starter <yourname>
cd <yourname>

cp .env.example .env
ln -sfn compose.local.yaml compose.yaml
docker compose up -d
docker compose exec app go run . migrate
```

The app is at http://localhost:8009. Create the first account through "Sign up"; registration can be switched off in the
App Settings.

```shell
# Start a history of your own
rm -rf ./.git \
&& git init -b main \
&& git add . \
&& git commit -m "Initial commit" \
&& git switch -c dev \
&& git switch -c dev_ai
```

## Server

```shell
# Asks for the domain and whether Orbit runs along
./quicksetup-prod.sh
```

| File | Runs |
| --- | --- |
| `compose.local.yaml` | the source with live reload |
| `compose.prod.yaml` | a finished build |
| `compose.prod.orbit.yaml` | the source with live reload, together with Orbit |

Both server files expect a Caddy proxy on the `main-proxy` network.

## Tests

```shell
docker compose exec app go test ./...
```
