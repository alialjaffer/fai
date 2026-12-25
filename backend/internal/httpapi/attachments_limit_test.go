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
	"time"

	"github.com/alialjaffer/fai/backend/internal/store/lite"
)

type blockingReader struct {
	started chan struct{}
	release <-chan struct{}
	data    []byte
	err     error
	once    sync.Once
	offset  int
}

func (r *blockingReader) Read(p []byte) (int, error) {
	r.once.Do(func() { close(r.started) })
	if r.offset == 0 && len(r.data) > 0 {
		n := copy(p, r.data)
		r.offset += n
		if r.release != nil {
			<-r.release
		}
		if r.err != nil {
			return n, r.err
		}
		return n, nil
	}
	if r.release != nil {
		<-r.release
	}
	if r.err != nil {
		return 0, r.err
	}
	if r.offset >= len(r.data) {
		return 0, io.EOF
	}
	n := copy(p, r.data[r.offset:])
	r.offset += n
	return n, nil
}

func TestSlowAttachmentUploadDoesNotBlockOthers(t *testing.T) {
	t.Parallel()
	srv := &Server{AttachmentsDir: t.TempDir()}

	started := make(chan struct{})
	release := make(chan struct{})
	defer func() {
		select {
		case <-release:
		default:
			close(release)
		}
	}()

	slowDone := make(chan int, 1)
	go func() {
		_, status, _ := srv.writeAttachmentFile("slowkey", 1024, &blockingReader{
			started: started,
			release: release,
			data:    bytes.Repeat([]byte("s"), 1024),
		})
		slowDone <- status
	}()

	<-started

	fastDone := make(chan int, 1)
	go func() {
		n, status, msg := srv.writeAttachmentFile("fastkey", 1024, bytes.NewReader(bytes.Repeat([]byte("f"), 1024)))
		if status == 0 && n != 1024 {
			t.Errorf("fast upload wrote %d bytes, want 1024", n)
		}
		if status != 0 {
			t.Errorf("fast upload status = %d (%s), want 0", status, msg)
		}
		fastDone <- status
	}()

	select {
	case status := <-fastDone:
		if status != 0 {
			t.Fatalf("fast upload failed while slow upload in progress: status=%d", status)
		}
	case <-time.After(time.Second):
		close(release)
		<-slowDone
		t.Fatal("fast upload blocked by slow in-flight upload")
	}

	close(release)
	if status := <-slowDone; status != 0 {
		t.Fatalf("slow upload status = %d, want 0", status)
	}
}

func TestInFlightAttachmentReservesTotalSpace(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	const headroom = 1536
	filler, err := os.Create(filepath.Join(dir, "filler"))
	if err != nil {
		t.Fatal(err)
	}
	if err := filler.Truncate(maxAttachmentsTotalSize - headroom); err != nil {
		t.Fatal(err)
	}
	filler.Close()

	srv := &Server{AttachmentsDir: dir}
	started := make(chan struct{})
	release := make(chan struct{})
	defer func() {
		select {
		case <-release:
		default:
			close(release)
		}
	}()

	slowDone := make(chan int, 1)
	go func() {
		_, status, _ := srv.writeAttachmentFile("slowkey", 1024, &blockingReader{
			started: started,
			release: release,
			data:    bytes.Repeat([]byte("s"), 1024),
		})
		slowDone <- status
	}()

	<-started

	overDone := make(chan int, 1)
	go func() {
		_, status, _ := srv.writeAttachmentFile("overkey", 1024, bytes.NewReader(bytes.Repeat([]byte("o"), 1024)))
		overDone <- status
	}()
	select {
	case status := <-overDone:
		if status != http.StatusInsufficientStorage {
			t.Fatalf("over-quota upload status = %d, want %d", status, http.StatusInsufficientStorage)
		}
	case <-time.After(time.Second):
		close(release)
		<-slowDone
		t.Fatal("over-quota upload blocked waiting for slow upload")
	}

	fitDone := make(chan int, 1)
	go func() {
		n, status, msg := srv.writeAttachmentFile("fitkey", 512, bytes.NewReader(bytes.Repeat([]byte("x"), 512)))
		if status == 0 && n != 512 {
			t.Errorf("fitting upload wrote %d bytes, want 512", n)
		}
		if status != 0 {
			t.Errorf("fitting upload status = %d (%s), want 0", status, msg)
		}
		fitDone <- status
	}()
	select {
	case status := <-fitDone:
		if status != 0 {
			t.Fatalf("fitting upload status = %d, want 0", status)
		}
	case <-time.After(time.Second):
		close(release)
		<-slowDone
		t.Fatal("fitting upload blocked waiting for slow upload")
	}

	close(release)
	if status := <-slowDone; status != 0 {
		t.Fatalf("slow upload status = %d, want 0", status)
	}
}

func TestFailedAttachmentUploadReleasesReservation(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	const headroom = 1024
	filler, err := os.Create(filepath.Join(dir, "filler"))
	if err != nil {
		t.Fatal(err)
	}
	if err := filler.Truncate(maxAttachmentsTotalSize - headroom); err != nil {
		t.Fatal(err)
	}
	filler.Close()

	srv := &Server{AttachmentsDir: dir}
	_, status, _ := srv.writeAttachmentFile("failkey", 1024, &blockingReader{
		started: make(chan struct{}),
		data:    bytes.Repeat([]byte("a"), 128),
		err:     io.ErrUnexpectedEOF,
	})
	if status != http.StatusBadRequest {
		t.Fatalf("failed upload status = %d, want %d", status, http.StatusBadRequest)
	}
	if _, err := os.Stat(filepath.Join(dir, "failkey")); !os.IsNotExist(err) {
		t.Fatalf("partial file was not removed: err=%v", err)
	}

	n, status, msg := srv.writeAttachmentFile("okkey", 1024, bytes.NewReader(bytes.Repeat([]byte("b"), 1024)))
	if status != 0 || n != 1024 {
		t.Fatalf("followup upload got n=%d status=%d msg=%q, want n=1024 status=0", n, status, msg)
	}
}

func TestAttachmentUploadRejectsMoreBytesThanReserved(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	srv := &Server{AttachmentsDir: dir}

	_, status, _ := srv.writeAttachmentFile("liekey", 512, bytes.NewReader(bytes.Repeat([]byte("x"), 1024)))
	if status != http.StatusBadRequest {
		t.Fatalf("upload exceeding reservation status = %d, want %d", status, http.StatusBadRequest)
	}
	if _, err := os.Stat(filepath.Join(dir, "liekey")); !os.IsNotExist(err) {
		t.Fatalf("oversized file was not removed: err=%v", err)
	}
}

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
