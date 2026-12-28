package httpreplay_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	httpreplay "github.com/aereal/go-http-replay"
	"github.com/aereal/go-http-replay/internal/utils"
)

func TestReplayOrFetchCreatesDataDir(t *testing.T) {
	t.Parallel()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	dir := filepath.Join(t.TempDir(), "nested", "testdata")
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, server.URL, nil)
	if err != nil {
		t.Fatal(err)
	}
	recorder := httpreplay.NewReplayOrFetchTransport(dir, server.Client())
	resp, err := recorder.RoundTrip(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("record: got status %d, want %d", resp.StatusCode, http.StatusNoContent)
	}

	info, err := os.Stat(utils.BuildReplayFilePath(dir, req))
	if err != nil {
		t.Fatal(err)
	}
	if info.Size() == 0 {
		t.Error("recording is empty")
	}
}

func TestReplayLeavesMissingDataDirUntouched(t *testing.T) {
	t.Parallel()
	dir := filepath.Join(t.TempDir(), "testdata")
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "https://example.org/", nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := httpreplay.NewReplayTransport(dir).RoundTrip(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	if _, statErr := os.Stat(dir); !errors.Is(statErr, os.ErrNotExist) {
		t.Errorf("expected missing data directory, got %v", statErr)
	}
}

func TestNewReplayHandler(t *testing.T) {
	t.Parallel()
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "https://aereal.org/", nil)
	if err != nil {
		t.Fatal(err)
	}
	client := &http.Client{
		Transport:     httpreplay.NewReplayTransport("./testdata"),
		CheckRedirect: nil,
		Jar:           nil,
		Timeout:       time.Second * 30,
	}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		t.Errorf("status code=%d", resp.StatusCode)
	}
	if resp.Request == nil {
		t.Fatalf("incoming request not filled")
	}
	if resp.Request.URL.String() != req.URL.String() {
		t.Errorf("request URI mismatch")
	}
}
