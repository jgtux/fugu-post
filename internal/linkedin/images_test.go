package linkedin

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestEnsureUploadableRasterizesSVG(t *testing.T) {
	if _, err := exec.LookPath("rsvg-convert"); err != nil {
		t.Skip("rsvg-convert not installed")
	}
	f, err := os.CreateTemp("", "chart-*.svg")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(f.Name())
	_, _ = f.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="50"><rect width="100" height="50" fill="#123456"/></svg>`)
	f.Close()

	path, cleanup, err := ensureUploadable(f.Name())
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()
	head := make([]byte, 4)
	h, _ := os.Open(path)
	defer h.Close()
	if _, err := h.Read(head); err != nil {
		t.Fatal(err)
	}
	if !isPNG(head) {
		t.Errorf("rasterized output is not png: %q", head)
	}
}

func TestUploadBinarySendsFileBytes(t *testing.T) {
	payload := []byte("\x89PNG\r\n\x1a\nnot-really-a-png-but-has-magic")
	var gotBody []byte
	var gotType string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut {
			t.Errorf("method = %s", r.Method)
		}
		gotType = r.Header.Get("Content-Type")
		gotBody, _ = io.ReadAll(r.Body)
		w.WriteHeader(http.StatusCreated)
	}))
	defer srv.Close()

	path := filepath.Join(t.TempDir(), "thumb.png")
	if err := os.WriteFile(path, payload, 0o600); err != nil {
		t.Fatal(err)
	}
	c := NewClient(func() (string, error) { return "token", nil })
	c.http = srv.Client()
	if err := c.uploadBinary(context.Background(), srv.URL, path); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(gotBody, payload) {
		t.Fatalf("uploaded %d bytes, want %d", len(gotBody), len(payload))
	}
	if gotType != "image/png" {
		t.Errorf("Content-Type = %q", gotType)
	}
}
