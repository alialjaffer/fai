package httpapi

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log"
	"strings"
	"testing"
	"time"

	"github.com/alialjaffer/fai/backend/internal/store"
)

func TestFaiContextOmitsBodiesClosedTasksAndExtraNotes(t *testing.T) {
	t.Parallel()
	st := actionTestStore(t)
	ctx := context.Background()
	body := "BODY_MARKER " + strings.Repeat("x", 500)
	if _, err := st.CreateTask(ctx, store.CreateTaskParams{BoardID: 1, ColumnID: 1, Title: "Open task", DescriptionMd: body, Priority: "medium", Position: 1024}); err != nil {
		t.Fatal(err)
	}
	closed := chatTask(t, st, "Closed task", "task", nil)
	if err := st.SetTaskCompletedAt(ctx, closed.ID, time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 45; i++ {
		if _, err := st.CreateNote(ctx, fmt.Sprintf("Note %02d", i), body, nil, 0); err != nil {
			t.Fatal(err)
		}
	}

	text := (&Server{Store: st}).faiContext(ctx)
	if !strings.Contains(text, "Open task") {
		t.Fatalf("context misses the open task:\n%s", text)
	}
	if strings.Contains(text, "BODY_MARKER") {
		t.Fatalf("context leaks a task or note body:\n%s", text)
	}
	if strings.Contains(text, "Closed task") {
		t.Fatalf("context lists a closed task:\n%s", text)
	}
	noteLines := 0
	for _, line := range strings.Split(text, "\n") {
		if strings.HasPrefix(line, "- Note ") {
			noteLines++
		}
	}
	if noteLines != 40 {
		t.Fatalf("context lists %d note titles, want 40:\n%s", noteLines, text)
	}
}

func TestFaiContextLogsBoardColumnLookupError(t *testing.T) {
	st := actionTestStore(t)
	dbErr := errors.New("database is locked")
	var logs bytes.Buffer
	previous := log.Writer()
	log.SetOutput(&logs)
	t.Cleanup(func() { log.SetOutput(previous) })

	(&Server{Store: boardColumnsFailStore{Store: st, err: dbErr}}).faiContext(context.Background())
	if !strings.Contains(logs.String(), dbErr.Error()) {
		t.Fatalf("log = %q, want the column lookup error", logs.String())
	}
}
