# DBTest Suite

Database test suite that provides database migration and test environment management.

## Features

- Automatic database migration
- Data isolation between test cases
- Supports MySQL, PostgreSQL, and SQLite databases
- Integrated with testify/suite
- Automatic test data cleanup

## Quick Start

### 1. Basic usage

```go
package myrepo

import (
    "testing"
    "github.com/stretchr/testify/suite"
    "github.com/open-quant-cn/quant-desk/server/common/dbs/dbtest"
)

type MyRepoTestSuite struct {
    *dbtest.DBSuite
    repo *MyRepo
}

func (s *MyRepoTestSuite) SetupTest() {
    // Call the parent SetupTest to clean the data
    s.DBSuite.SetupTest()

    // Initialize your repository
    s.repo = NewMyRepo(s.GetDB())
}

func (s *MyRepoTestSuite) TestCreateUser() {
    // Your test logic
    user := &User{Name: "test"}
    err := s.repo.CreateUser(user)
    s.NoError(err)
}

func TestMyRepo(t *testing.T) {
    dbSuite := dbtest.NewDBSuite(dbtest.Config{
        DSN:          "mysql://user:pass@tcp(localhost:3306)/test_db?parseTime=true",
        MigrationDir: "./migrations",
    })

    testSuite := &MyRepoTestSuite{
        DBSuite: dbSuite,
    }

    suite.Run(t, testSuite)
}
```

### 2. Environment variables

The test database can be configured through environment variables:

```bash
export TEST_DB_DSN="mysql://root:root@tcp(127.0.0.1:3307)/test_db?parseTime=true"
export TEST_MIGRATION_DIR="./common/dbs/dbtest/migrations"
```

MySQL DSNs accept an optional `mysql://` prefix, PostgreSQL DSNs use the `postgres://` URL form.
The suite creates the test database itself, so the DSN user needs the `CREATE DATABASE` privilege.

SQLite DSNs use the `sqlite://` prefix, for example
`sqlite://./data/test.db` or `sqlite://:memory:`. SQLite does not require a
server or `CREATE DATABASE` privilege. The suite creates missing parent
directories and selects the `sqlite` migration subdirectory when it exists.
Use `sqlite`, `pg`, or `mysql` subdirectories to keep database-specific
migrations separate. Data is deleted between tests with `DELETE FROM` for
SQLite and `TRUNCATE` for MySQL and PostgreSQL.

### 3. Migration file layout

Migration files live in the configured directory and use this naming format:

```
migrations/
├── 001_create_users_table.up.sql
├── 001_create_users_table.down.sql
├── 002_create_sessions_table.up.sql
└── 002_create_sessions_table.down.sql
```

## API Reference

### DBSuite methods

- `NewDBSuite(cfg Config) *DBSuite` - creates a new database test suite
- `GetDB() *gorm.DB` - returns the GORM database instance
- `GetCustomDB() *dbs.DB` - returns the wrapped DB instance
- `ResetMigrations(version uint)` - migrates to the given version
- `GetCurrentMigrationVersion() (uint, bool)` - returns the current migration version

### Utility functions

- `CreateTestDatabase(rootDSN, testDBName string, dbType DBType) error` - creates the test database
- `DropTestDatabase(rootDSN, testDBName string, dbType DBType) error` - drops the test database

## Lifecycle

1. **SetupSuite** - runs before the whole test suite
   - Validates the configuration
   - Opens the database connection
   - Runs the migrations

2. **SetupTest** - runs before each test case
   - Truncates all table data (the schema is kept)

3. **TearDownTest** - runs after each test case

4. **TearDownSuite** - runs after the whole test suite
   - Truncates test data, or drops all tables when run-once mode is enabled
   - Closes the database connection

## Notes

1. Keep the test database separate from the production database
2. Migration files need matching up/down scripts
3. Test cases should be independent and must not rely on data from other tests
4. A throwaway database is recommended in CI/CD

## Example configuration

### Docker Compose test environment

Use `server/docker-compose-test.yml` to start the test dependencies. The test
script reuses these services and leaves them running by default. It does not
remove containers or volumes after a normal test run.

Pass `--cleanup` to remove the services and volumes after the tests:

```bash
sh scripts/test.sh --verbose --cleanup
```

To clean up without running tests, run `make test-clean` from `server`.
Alternatively, set `CLEANUP=1` when running `make test`, `make test-cover`, or
`make check`. Without this variable, test containers and volumes are retained.

### Makefile integration

```makefile
test-db:
	docker compose -f docker-compose-test.yml up -d

test: test-db
	TEST_DB_DSN="mysql://root:root@tcp(127.0.0.1:3307)/test_db?parseTime=true" \
	TEST_MIGRATION_DIR="./common/dbs/dbtest/migrations" \
	TEST_REDIS_URL="redis://127.0.0.1:6379/0" \
	go test ./...

test-clean:
	docker compose -f docker-compose-test.yml -p quant-desk-test down -v
```
