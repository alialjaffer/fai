package lite_test

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"github.com/alialjaffer/fai/backend/internal/store"
	"github.com/alialjaffer/fai/backend/internal/store/lite"
)

func TestGetTaskReturnsErrNotFound(t *testing.T) {
	st, err := lite.New(filepath.Join(t.TempDir(), "fai.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	_, err = st.GetTask(context.Background(), 999999)
	if !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("GetTask missing error = %v, want store.ErrNotFound", err)
	}
}
