# Integration Testing

## Table of Contents

- [Docker Compose Fixture](#docker-compose-fixture)
- [SQL Schema Fixture](#sql-schema-fixture)
- [Test Data Fixture](#test-data-fixture)
- [Using Fixtures in Tests](#using-fixtures-in-tests)
- [Test Helper with Embedded Fixtures](#test-helper-with-embedded-fixtures)

## Docker Compose Fixture

Create `pkg/myfeature/testdata/docker-compose.yml` for test services:

```yaml
services:
  postgres:
    image: postgres:16-alpine
    environment:
      POSTGRES_USER: test
      POSTGRES_PASSWORD: test
      POSTGRES_DB: testdb
    ports:
      - "5433:5432"
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U test"]
      interval: 5s
      timeout: 5s
      retries: 5

  redis:
    image: redis:7-alpine
    ports:
      - "6380:6379"
    healthcheck:
      test: ["CMD", "redis-cli", "ping"]
      interval: 5s
      timeout: 5s
      retries: 5
```

## SQL Schema Fixture

Create `pkg/myfeature/testdata/schema.sql` for database initialization:

```sql
CREATE TABLE IF NOT EXISTS users (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    email VARCHAR(255) UNIQUE NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS orders (
    id SERIAL PRIMARY KEY,
    user_id INTEGER REFERENCES users(id),
    amount DECIMAL(10,2) NOT NULL,
    status VARCHAR(50) DEFAULT 'pending',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
```

## Test Data Fixture

Create `pkg/myfeature/testdata/testdata.sql`:

```sql
INSERT INTO users (name, email) VALUES
    ('Alice Johnson', 'alice@example.com'),
    ('Bob Smith', 'bob@example.com'),
    ('Charlie Brown', 'charlie@example.com');

INSERT INTO orders (user_id, amount, status) VALUES
    (1, 100.00, 'completed'),
    (1, 50.00, 'pending'),
    (2, 200.00, 'completed');
```

## Using Fixtures in Tests

Isolate integration tests behind `//go:build integration` and manage lifecycle cleanly with stdlib `testing` helpers (`t.Cleanup` / `t.Helper`):

```go
//go:build integration

package database_test

import (
	"context"
	"database/sql"
	"math"
	"os"
	"os/exec"
	"testing"
	"time"
)

func openIntegrationDB(t *testing.T) *sql.DB {
	t.Helper()

	up := exec.CommandContext(t.Context(), "docker", "compose", "-f", "testdata/docker-compose.yml", "up", "-d", "--wait")
	if out, err := up.CombinedOutput(); err != nil {
		t.Fatalf("start docker compose: %v\n%s", err, out)
	}
	t.Cleanup(func() {
		_ = exec.Command("docker", "compose", "-f", "testdata/docker-compose.yml", "down", "-v").Run()
	})

	db, err := sql.Open("postgres", "postgres://test:test@localhost:5433/testdb?sslmode=disable")
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		t.Fatalf("ping database: %v", err)
	}

	schema, err := os.ReadFile("testdata/schema.sql")
	if err != nil {
		t.Fatalf("read schema: %v", err)
	}
	if _, err := db.ExecContext(t.Context(), string(schema)); err != nil {
		t.Fatalf("apply schema: %v", err)
	}
	return db
}

func seedTestData(t *testing.T, db *sql.DB) {
	t.Helper()

	if _, err := db.ExecContext(t.Context(), "TRUNCATE TABLE orders, users CASCADE"); err != nil {
		t.Fatalf("truncate tables: %v", err)
	}
	data, err := os.ReadFile("testdata/testdata.sql")
	if err != nil {
		t.Fatalf("read testdata: %v", err)
	}
	if _, err := db.ExecContext(t.Context(), string(data)); err != nil {
		t.Fatalf("seed testdata: %v", err)
	}
}

func TestDatabaseIntegration(t *testing.T) {
	db := openIntegrationDB(t)

	t.Run("user count", func(t *testing.T) {
		seedTestData(t, db)
		var got int
		if err := db.QueryRowContext(t.Context(), "SELECT COUNT(*) FROM users").Scan(&got); err != nil {
			t.Fatalf("query user count: %v", err)
		}
		if got != 3 {
			t.Errorf("user count = %d, want 3", got)
		}
	})

	t.Run("order sum", func(t *testing.T) {
		seedTestData(t, db)
		var got float64
		if err := db.QueryRowContext(t.Context(), "SELECT SUM(amount) FROM orders").Scan(&got); err != nil {
			t.Fatalf("query order sum: %v", err)
		}
		if math.Abs(got-350.0) > 0.01 {
			t.Errorf("order sum = %.2f, want 350.00", got)
		}
	})
}
```

## Test Helper with Embedded Fixtures

```go
package myfeature

import (
	"context"
	"database/sql"
	"embed"
)

//go:embed testdata/schema.sql testdata/testdata.sql
var fixtures embed.FS

func SetupDB(ctx context.Context, db *sql.DB) error {
	schema, err := fixtures.ReadFile("testdata/schema.sql")
	if err != nil {
		return err
	}
	if _, err := db.ExecContext(ctx, string(schema)); err != nil {
		return err
	}

	data, err := fixtures.ReadFile("testdata/testdata.sql")
	if err != nil {
		return err
	}
	if _, err := db.ExecContext(ctx, string(data)); err != nil {
		return err
	}
	return nil
}
```
