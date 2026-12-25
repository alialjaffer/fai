package pg_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/alialjaffer/fai/backend/internal/migrate"
	"github.com/alialjaffer/fai/backend/internal/store"
	"github.com/alialjaffer/fai/backend/internal/store/pg"
)

func TestGetTaskReturnsErrNotFound(t *testing.T) {
	base := os.Getenv("FAI_TEST_DATABASE_URL")
	if base == "" {
		t.Skip("set FAI_TEST_DATABASE_URL to run Postgres tests")
	}
	ctx := context.Background()
	schema := fmt.Sprintf("test_get_task_%d", time.Now().UnixNano())
	admin, err := pgxpool.New(ctx, base)
	if err != nil {
		t.Fatal(err)
	}
	defer admin.Close()
	if _, err := admin.Exec(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		admin.Exec(ctx, "DROP SCHEMA "+schema+" CASCADE")
	})

	sep := "?"
	if strings.Contains(base, "?") {
		sep = "&"
	}
	dsn := base + sep + "options=-c%20search_path%3D" + schema
	if err := migrate.Postgres(ctx, dsn); err != nil {
		t.Fatal(err)
	}
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	st := pg.New(pool)
	t.Cleanup(st.Close)

	_, err = st.GetTask(ctx, 999999)
	if !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("GetTask missing error = %v, want store.ErrNotFound", err)
	}
}
