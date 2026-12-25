package pg_test

import (
	"context"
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

func TestTimeEntryDurationTruncates(t *testing.T) {
	base := os.Getenv("FAI_TEST_DATABASE_URL")
	if base == "" {
		t.Skip("set FAI_TEST_DATABASE_URL to run Postgres tests")
	}
	ctx := context.Background()
	schema := fmt.Sprintf("test_duration_%d", time.Now().UnixNano())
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

	task, err := st.CreateTask(ctx, store.CreateTaskParams{
		BoardID: 1, ColumnID: 1, Title: "Timer task", Priority: "medium", Position: 1024,
	})
	if err != nil {
		t.Fatal(err)
	}

	start := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	cases := []struct {
		dur  time.Duration
		want int32
	}{
		{700 * time.Millisecond, 0},
		{1600 * time.Millisecond, 1},
		{1900 * time.Millisecond, 1},
		{2000 * time.Millisecond, 2},
	}
	for _, tc := range cases {
		entry, err := st.LogTimeEntry(ctx, task.ID, start, start.Add(tc.dur))
		if err != nil {
			t.Fatalf("LogTimeEntry(%v): %v", tc.dur, err)
		}
		if entry.DurationSeconds == nil {
			t.Fatalf("duration %v: got nil DurationSeconds", tc.dur)
		}
		if *entry.DurationSeconds != tc.want {
			t.Errorf("duration %v: got %d, want %d (must truncate, not round)", tc.dur, *entry.DurationSeconds, tc.want)
		}
	}
}
