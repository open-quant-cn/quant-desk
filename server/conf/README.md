# Server Configuration

The server loads YAML configuration into `conf.AppConfig`. All settings are
optional: the default configuration starts an HTTP server on port 3000 and
uses a local SQLite database without requiring another service.

## Quick Start

Copy the example and edit only the settings you need:

```sh
cp -n server/conf/config.yml.example server/conf/config.yml
```

`config.yml` is ignored by Git. Do not commit passwords or other secrets.
See `config.yml.example` for inline explanations of the basic settings.

## Complete Configuration

```yaml
server:
  host: 127.0.0.1
  port: 3000

db:
  dsn: sqlite://data/quant-desk.db
  log_level: error
```

| YAML field | Default | Environment variable | CLI flag | Description |
| --- | --- | --- | --- | --- |
| `server.host` | `127.0.0.1` | `QUANT_DESK_SERVER_HOST` | `--host` | HTTP listen address. `127.0.0.1` allows local connections only; `0.0.0.0` listens on all interfaces. |
| `server.port` | `3000` | `QUANT_DESK_SERVER_PORT` | `--port` | HTTP port, from 1 through 65535. |
| `db.dsn` | `sqlite://data/quant-desk.db` | `QUANT_DESK_SERVER_DB_DSN` | None | Database connection string. SQLite, PostgreSQL, and MySQL are supported. |
| `db.log_level` | `error` | `QUANT_DESK_SERVER_DB_LOG_LEVEL` | None | SQL log level: `silent`, `error`, `warn`, `info`, or `debug`. Unrecognized values fall back to `error`. |

`AppConfig.DB` contains the effective `db` configuration after loading.
Application components should use it through `infra/db`, not construct a
second connection from `server.host` or `server.port`.

## Database Connection Strings

### SQLite

```yaml
db:
  dsn: sqlite://data/quant-desk.db
  log_level: error
```

The `sqlite://` prefix is required. The remaining path is relative to the
server's working directory. Starting from `server` therefore creates
`server/data/quant-desk.db`. Parent directories are created during startup.

Use an absolute path when the working directory is not stable:

```text
sqlite:///absolute/path/to/quant-desk.db
```

Use `sqlite://:memory:` for a private, temporary database. Its contents are
lost when the server stops.

SQLite does not require Docker. The runtime Docker image is built with
`CGO_ENABLED=0` and uses the pure Go SQLite driver.

### PostgreSQL

```yaml
db:
  dsn: postgres://test:test@127.0.0.1:5432/quant_desk?sslmode=disable
  log_level: error
```

Both `postgres://` and `postgresql://` prefixes are accepted. Configure TLS
according to the PostgreSQL server instead of disabling it in production.

### MySQL

```yaml
db:
  dsn: mysql://test:test@tcp(127.0.0.1:3306)/quant_desk?parseTime=true
  log_level: error
```

The `mysql://` prefix is removed before passing the connection string to the
MySQL driver.

## Environment Overrides

Set environment variables in the shell before starting the server:

```sh
export QUANT_DESK_SERVER_HOST=127.0.0.1
export QUANT_DESK_SERVER_PORT=3000
export QUANT_DESK_SERVER_DB_DSN=sqlite://data/quant-desk.db
export QUANT_DESK_SERVER_DB_LOG_LEVEL=error

go run . serve
```

Run this command from `server`, or use `pnpm dev` from the repository root.
Explicit `--host` and `--port` flags override their environment variables.

Docker Compose sets `QUANT_DESK_SERVER_DB_DSN` to
`sqlite:///app/data/quant-desk.db` and maps `server/data` to `/app/data`.
The persistent database is therefore stored at
`server/data/quant-desk.db` on the host.

## Configuration Lookup

At process startup, `main.go` adds `~/.quant-desk/config.yml` as the preferred
file. If it does not exist, the loader starts at the working directory and
searches at most four parent levels. Each level checks:

1. `config.yml`
2. `conf/config.yml`
3. `config/config.yml`

Only the first matching file is read. The example file is never loaded
automatically. A missing file is allowed; unreadable files, unknown fields,
duplicate fields, malformed YAML, multiple documents, blank hosts, invalid
ports, and blank database DSNs cause startup to fail.

## Override Precedence

Values are applied in this order, with later sources taking precedence:

1. Defaults defined by `conf.DefaultServer` and `conf.DefaultDB`
2. The first matching `config.yml`
3. Non-empty environment variables
4. Explicit `--host` or `--port` CLI flags

Restart the server after changing configuration. `conf.Get()` returns the
last successfully loaded configuration; callers must treat it as read-only.
A later failed load does not replace the last valid value.

## Startup and Data Files

After loading configuration, `serve` calls `db.MustInit(&conf.Get().DB)`. The
database connection must open successfully before the HTTP listener starts.
It is closed during server shutdown. Business modules obtain the shared
connection with `db.MustGet().DB`; they must not create separate connections
from `AppConfig.DB`. Calling `MustGet` before `MustInit` panics with a startup
initialization error.

`server/data` contains only `.keep` in Git. SQLite database files and their
sidecar files are ignored. Back up the entire directory when SQLite needs to
be preserved across machines or reinstallation.
