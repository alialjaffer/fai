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

func TestCreateTaskIsAllOrNothingWhenLabelWriteFails(t *testing.T) {
	base := os.Getenv("FAI_TEST_DATABASE_URL")
	if base == "" {
		t.Skip("set FAI_TEST_DATABASE_URL to run Postgres tests")
	}
	ctx := context.Background()
	schema := fmt.Sprintf("test_atomic_%d", time.Now().UnixNano())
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

	if _, err := pool.Exec(ctx, "CREATE FUNCTION fail_tag_insert() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'tag write failed'; END $$"); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, "CREATE TRIGGER fail_tag BEFORE INSERT ON tags FOR EACH ROW EXECUTE FUNCTION fail_tag_insert()"); err != nil {
		t.Fatal(err)
	}

	ws, err := st.CreateWorkspace(ctx, "Work", "ATM")
	if err != nil {
		t.Fatal(err)
	}
	board, err := st.CreateBoard(ctx, "Board", ws.ID)
	if err != nil {
		t.Fatal(err)
	}
	col, err := st.CreateColumn(ctx, board.ID, "To Do", 0, false)
	if err != nil {
		t.Fatal(err)
	}

	_, err = st.CreateTask(ctx, store.CreateTaskParams{
		BoardID: board.ID, ColumnID: col.ID, Title: "Tagged", DescriptionMd: "needs #urgent", Priority: "medium", Position: 1024,
	})
	if err == nil {
		t.Fatal("CreateTask returned no error although the label write failed")
	}
	var rows int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM tasks").Scan(&rows); err != nil {
		t.Fatal(err)
	}
	if rows != 0 {
		t.Fatalf("tasks after failed create = %d, want 0 (the retry would duplicate the task)", rows)
	}
}
