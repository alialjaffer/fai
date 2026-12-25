package httpapi

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/alialjaffer/fai/backend/internal/store"
)

type failingGetTaskStore struct {
	store.Store
	err error
}

func (f failingGetTaskStore) GetTask(context.Context, int64) (store.Task, error) {
	return store.Task{}, f.err
}

func TestGetTaskDBErrorsAreNotReportedAsNotFound(t *testing.T) {
	t.Parallel()
	dbErr := errors.New("database connection lost")
	base := actionTestStore(t)
	srv := &Server{Store: failingGetTaskStore{Store: base, err: dbErr}}
	ctx := context.Background()

	if _, _, err := srv.resolveChatActionTask(ctx, chatAction{TaskID: 1}); !errors.Is(err, dbErr) {
		t.Fatalf("resolveChatActionTask err = %v, want %v", err, dbErr)
	}
	if _, err := srv.confirmedChatTask(ctx, chatAction{TaskID: 1}); !errors.Is(err, dbErr) {
		t.Fatalf("confirmedChatTask err = %v, want %v", err, dbErr)
	}
	if _, err := srv.taskService().Resolve(ctx, "1", nil); !errors.Is(err, dbErr) {
		t.Fatalf("Resolve(numeric) err = %v, want %v", err, dbErr)
	}

	router := NewRouter(srv)
	for _, tc := range []struct {
		method string
		path   string
	}{
		{http.MethodGet, "/api/tasks/1"},
		{http.MethodPost, "/api/tasks/1/attachments"},
	} {
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(tc.method, tc.path, nil))
		if rec.Code != http.StatusInternalServerError {
			t.Errorf("%s %s status = %d, want %d (body: %s)", tc.method, tc.path, rec.Code, http.StatusInternalServerError, rec.Body.String())
		}
	}

	notFoundSrv := &Server{Store: failingGetTaskStore{Store: base, err: store.ErrNotFound}}
	notFoundRouter := NewRouter(notFoundSrv)
	rec := httptest.NewRecorder()
	notFoundRouter.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/tasks/1", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("GET /api/tasks/1 on ErrNotFound status = %d, want %d", rec.Code, http.StatusNotFound)
	}
}
