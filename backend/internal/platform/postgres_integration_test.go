//go:build postgres_integration

package platform

import (
	"context"
	"database/sql"
	"os"
	"testing"
	"time"

	_ "github.com/lib/pq"
)

func TestPostgresIntegration(t *testing.T) {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		t.Fatal("DATABASE_URL is required for integration tests")
	}
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	p := Postgres{DB: db}
	for i := 0; i < 2; i++ {
		if err = p.Migrate(ctx); err != nil {
			t.Fatal(err)
		}
	}
	// Cleanup before db.Close; t.Cleanup runs after the test function returns.
	var created int64
	defer func() {
		if created != 0 {
			if _, err := db.Exec(`DELETE FROM projects WHERE id=$1`, created); err != nil {
				t.Errorf("cleanup: %v", err)
			}
		}
	}()
	// Register cleanup via wrapper at project creation, including when a later assertion fails.
	flow(t, trackingStore{Store: p, created: &created}, nil)
}

type trackingStore struct {
	Store
	created *int64
}

func (s trackingStore) CreateProject(ctx context.Context, p ProjectInput) (Project, error) {
	v, e := s.Store.CreateProject(ctx, p)
	if e == nil {
		*s.created = v.ID
	}
	return v, e
}
