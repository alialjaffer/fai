package lite_test

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/alialjaffer/fai/backend/internal/store"
	"github.com/alialjaffer/fai/backend/internal/store/lite"
)

func TestTimeEntryDurationTruncates(t *testing.T) {
	ctx := context.Background()
	st, err := lite.New(filepath.Join(t.TempDir(), "fai.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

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
