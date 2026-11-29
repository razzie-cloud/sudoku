package app

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/razzie-cloud/sudoku/internal/config"
)

func TestSudokuBrowserLanguage(t *testing.T) {
	signer := newTestSigner(t, testOrigin)
	handler, err := New(config.Config{Origin: testOrigin}, nil, signer.verifier, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	owner := uuid.New()
	for _, tc := range []struct{ accept, lang, title string }{
		{"", "en", "New game"},
		{"fr-FR, de;q=0.8", "en", "New game"},
		{"en;q=0.4, hu-HU", "hu", "Új játék"},
	} {
		req := httptest.NewRequest(http.MethodGet, testOrigin+"/games/new", nil)
		req.Header.Set("Accept-Language", tc.accept)
		signer.sign(req, testOrigin, owner)
		got := httptest.NewRecorder()
		handler.ServeHTTP(got, req)
		if got.Code != http.StatusOK || got.Header().Get("Content-Language") != tc.lang ||
			!strings.Contains(strings.Join(got.Header().Values("Vary"), ","), "Accept-Language") ||
			!strings.Contains(got.Body.String(), `<html lang="`+tc.lang+`">`) ||
			!strings.Contains(got.Body.String(), "<h1>"+tc.title+"</h1>") {
			t.Fatalf("%q: status=%d content-language=%q, missing localized markup or Vary", tc.accept, got.Code, got.Header().Get("Content-Language"))
		}
	}

	req := httptest.NewRequest(http.MethodPost, testOrigin+"/games/"+uuid.NewString(), nil)
	req.Header.Set("Accept-Language", "hu")
	signer.sign(req, testOrigin, owner)
	got := httptest.NewRecorder()
	handler.ServeHTTP(got, req)
	if got.Code != http.StatusForbidden || got.Header().Get("Content-Language") != "hu" ||
		got.Body.String() != "Az űrlapot a Szudoku oldaláról lehet beküldeni.\n" {
		t.Fatalf("expected a localized origin error, got %d %q", got.Code, got.Body)
	}

	req = httptest.NewRequest(http.MethodPost, testOrigin+"/games/"+uuid.NewString()+"/save", strings.NewReader("{"))
	req.Header.Set("Accept-Language", "hu")
	req.Header.Set("Origin", testOrigin)
	req.Header.Set("Content-Type", "application/json")
	signer.sign(req, testOrigin, owner)
	got = httptest.NewRecorder()
	handler.ServeHTTP(got, req)
	if got.Code != http.StatusUnprocessableEntity || got.Header().Get("Content-Language") != "" ||
		!strings.Contains(got.Body.String(), `"error":"The board or revision is invalid."`) {
		t.Fatalf("save protocol changed: %d %q", got.Code, got.Body)
	}
}
