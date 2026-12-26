# Database Support

The `dbs` package provides GORM connections and migrations for MySQL,
PostgreSQL, and SQLite. Database DSNs use the following prefixes:

```text
mysql://root:@tcp(127.0.0.1:3306)/test_db?parseTime=true
postgres://test:test@127.0.0.1:5432/test_db?sslmode=disable
sqlite://./data/app.db
```

## SQLite

The `sqlite://` prefix is removed before opening the database. The remainder
is passed to SQLite as its file name or SQLite DSN.

```go
package example

import (
	"github.com/open-quant-cn/quant-desk/server/common/dbs"
)

func openDatabase() (*dbs.DB, error) {
	return dbs.NewDB(&dbs.DBConfig{
		DSN:      "sqlite://./data/app.db",
		LogLevel: "silent",
	})
}
```

SQLite file paths create missing parent directories when opening a connection.
Use `sqlite://:memory:` for a private in-memory database.

Run migrations with the same DSN:

```go
migrator, err := dbs.NewMigrator("sqlite://./data/app.db", "./migrations")
if err != nil {
	return err
}
defer migrator.Close()

if err := migrator.Up(); err != nil {
	return err
}
```

`NewMigrator` returns `migrate.ErrNoChange` when the schema is already up to
date; callers may ignore that error when treating migrations as idempotent.

SQLite support uses a pure Go driver, so `CGO_ENABLED=0` builds are supported.

## Tests

`go test ./common/dbs` runs the SQLite connection and migration integration
test without Docker. MySQL and PostgreSQL integration tests use
`server/docker-compose-test.yml`; run the complete test environment with
`make test` or the root `pnpm test` command.
