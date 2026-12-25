package httpapi

import (
	"bytes"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/alialjaffer/fai/backend/internal/store/lite"
)

func TestConcurrentAttachmentUploadsRespectTotalLimit(t *testing.T) {
	t.Parallel()
	st, err := lite.New(filepath.Join(t.TempDir(), "fai.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	task := chatTask(t, st, "Files", "task", nil)

	dir := t.TempDir()
	const headroom = 1536 << 10
	filler, err := os.Create(filepath.Join(dir, "filler"))
	if err != nil {
		t.Fatal(err)
	}
	if err := filler.Truncate(maxAttachmentsTotalSize - headroom); err != nil {
		t.Fatal(err)
	}
	filler.Close()

	server := httptest.NewServer(NewRouter(&Server{Store: st, AttachmentsDir: dir}))
	defer server.Close()
	url := server.URL + "/api/tasks/" + strconv.FormatInt(task.ID, 10) + "/attachments"
	payload := bytes.Repeat([]byte("a"), 1<<20)

	const uploads = 16
	var accepted atomic.Int32
	var wg sync.WaitGroup
	for range uploads {
		wg.Add(1)
		go func() {
			defer wg.Done()
			var body bytes.Buffer
			mw := multipart.NewWriter(&body)
			part, err := mw.CreateFormFile("file", "blob.bin")
			if err != nil {
				t.Error(err)
				return
			}
			part.Write(payload)
			mw.Close()
			res, err := http.Post(url, mw.FormDataContentType(), &body)
			if err != nil {
				t.Error(err)
				return
			}
			io.Copy(io.Discard, res.Body)
			res.Body.Close()
			if res.StatusCode == http.StatusCreated {
				accepted.Add(1)
			}
		}()
	}
	wg.Wait()

	if got := accepted.Load(); got != 1 {
		t.Fatalf("accepted uploads = %d, want 1 (only 1 MiB fits in the %d byte headroom)", got, headroom)
	}
}
