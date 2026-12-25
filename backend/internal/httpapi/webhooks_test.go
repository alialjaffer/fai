package httpapi

import (
	"path/filepath"
	"testing"

	"github.com/alialjaffer/fai/backend/internal/store"
	"github.com/alialjaffer/fai/backend/internal/store/lite"
)

func TestWebhookBoardAndColumnNames(t *testing.T) {
	t.Parallel()
	st, err := lite.New(filepath.Join(t.TempDir(), "fai.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(st.Close)
	ctx := t.Context()
	board, err := st.CreateBoard(ctx, "Roadmap", 1)
	if err != nil {
		t.Fatal(err)
	}
	other, err := st.CreateBoard(ctx, "Other", 1)
	if err != nil {
		t.Fatal(err)
	}
	column, err := st.CreateColumn(ctx, board.ID, "Doing", 1, false)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.CreateColumn(ctx, other.ID, "Backlog", 1, false); err != nil {
		t.Fatal(err)
	}
	s := &Server{Store: st}
	task := store.Task{BoardID: board.ID, ColumnID: column.ID}

	if got := s.boardName(ctx, board.ID); got != "Roadmap" {
		t.Errorf("boardName = %q, want Roadmap", got)
	}
	if got := s.columnName(ctx, task); got != "Doing" {
		t.Errorf("columnName = %q, want Doing", got)
	}
	if got := s.boardName(ctx, 9999); got != "" {
		t.Errorf("boardName for missing board = %q, want empty", got)
	}
	if got := s.columnName(ctx, store.Task{ColumnID: 9999}); got != "" {
		t.Errorf("columnName for missing column = %q, want empty", got)
	}
}
