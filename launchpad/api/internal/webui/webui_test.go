package webui

import (
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func TestHandlerWithoutBuildIsNil(t *testing.T) {
	if _, err := os.Stat("dist/index.html"); err == nil {
		t.Skip("a UI build is present")
	}
	if Handler() != nil {
		t.Error("Handler must be nil when only the placeholder is embedded")
	}
}

func TestHandlerServesAssetsAndFallsBackToIndex(t *testing.T) {
	if _, err := os.Stat("dist/index.html"); err != nil {
		t.Skip("no UI build embedded; run npm run build in launchpad/web and copy dist here")
	}
	h := Handler()
	for path, want := range map[string]int{"/": 200, "/previews/some-name": 200, "/catalog": 200} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != want || rec.Header().Get("Content-Type") != "text/html; charset=utf-8" {
			t.Errorf("GET %s = %d %s", path, rec.Code, rec.Header().Get("Content-Type"))
		}
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("POST / = %d", rec.Code)
	}
}
