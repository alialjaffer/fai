package httpapi

import (
	"context"
	"fmt"
	"testing"

	"github.com/alialjaffer/fai/backend/internal/store"
)

type columnReadCounter struct {
	store.Store
	perBoard int
	all      int
}

func (c *columnReadCounter) ListColumnsByBoard(ctx context.Context, boardID int64) ([]store.BoardColumn, error) {
	c.perBoard++
	return c.Store.ListColumnsByBoard(ctx, boardID)
}

func (c *columnReadCounter) ListAllColumns(ctx context.Context) ([]store.BoardColumn, error) {
	c.all++
	return c.Store.ListAllColumns(ctx)
}

func TestLoadIndexReadsAllColumnsInOneQuery(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	st := testStore(t)
	ws, err := st.CreateWorkspace(ctx, "Dev", "DEV")
	if err != nil {
		t.Fatal(err)
	}
	var columnID int64
	for i := 0; i < 5; i++ {
		board, err := st.CreateBoard(ctx, fmt.Sprintf("Board %d", i), ws.ID)
		if err != nil {
			t.Fatal(err)
		}
		column, err := st.CreateColumn(ctx, board.ID, fmt.Sprintf("Col %d", i), 0, false)
		if err != nil {
			t.Fatal(err)
		}
		columnID = column.ID
	}

	counter := &columnReadCounter{Store: st}
	idx, err := (&Server{Store: counter}).loadIndex(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if counter.perBoard != 0 || counter.all != 1 {
		t.Fatalf("column reads: per-board=%d all=%d, want 0 and 1", counter.perBoard, counter.all)
	}
	if got := idx.columnName(columnID); got != "Col 4" {
		t.Fatalf("columnName = %q, want %q", got, "Col 4")
	}
}
