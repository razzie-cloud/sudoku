package app

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/razzie-cloud/sudoku/internal/board"
	"github.com/razzie-cloud/sudoku/internal/config"
	"github.com/razzie-cloud/sudoku/internal/store"
)

func TestEmptySessionsRedirect(t *testing.T) {
	collections, givens, _ := testPuzzles(t)
	s := testStorage(t, collections)
	signer := newTestSigner(t, testOrigin)
	owner := uuid.New()
	handler, err := New(config.Config{Origin: testOrigin}, s, signer.verifier, nil, collections)
	if err != nil {
		t.Fatal(err)
	}
	check := func(paths []string, status int) {
		t.Helper()
		for _, path := range paths {
			for _, hx := range []bool{false, true} {
				r := httptest.NewRequest("GET", testOrigin+path, nil)
				if hx {
					r.Header.Set("HX-Request", "true")
				}
				signer.sign(r, testOrigin, owner)
				w := httptest.NewRecorder()
				handler.ServeHTTP(w, r)
				if w.Code != status || status == http.StatusSeeOther && w.Header().Get("Location") != "/games/new" {
					t.Fatalf("%s (HTMX=%t): status=%d headers=%v", path, hx, w.Code, w.Header())
				}
				if path == "/sessions" && !strings.Contains(w.Body.String(), "No games in progress.") {
					t.Fatalf("%s (HTMX=%t): missing empty sessions message", path, hx)
				}
			}
		}
	}
	paths := []string{"/"}
	check(paths, http.StatusSeeOther)
	check([]string{"/sessions", "/archive"}, http.StatusOK)
	game, err := s.CreateGame(t.Context(), owner, uuid.New(), board.Easy, givens)
	if err != nil {
		t.Fatal(err)
	}
	check(paths, http.StatusOK)
	if _, err := s.ArchiveGame(t.Context(), owner, game.ID, true, game.Revision); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateGame(t.Context(), uuid.New(), uuid.New(), board.Easy, givens); err != nil {
		t.Fatal(err)
	}
	check(paths, http.StatusSeeOther)
	check([]string{"/sessions", "/archive"}, http.StatusOK)
	before := encodeCursor(store.Cursor{UpdatedAt: time.Now().Add(-time.Hour), ID: uuid.New()})
	check([]string{"/sessions?before=" + before}, http.StatusOK)
}

func TestBrowserEmptySessionsRedirect(t *testing.T) {
	requireBrowser(t)
	collections, _, _ := testPuzzles(t)
	b := sudokuBrowser(t, testStorage(t, collections), uuid.New(), collections, nil)
	b.Call("Page.navigate", map[string]any{"url": testOrigin + "/"})
	b.WaitFor(`location.pathname==='/games/new'&&document.readyState==='complete'&&document.querySelector('#difficulty[data-ready="true"]')`)
	for _, theme := range []string{"light", "dark"} {
		b.Call("Emulation.setEmulatedMedia", map[string]any{"features": []map[string]string{{"name": "prefers-color-scheme", "value": theme}}})
		for _, width := range []int{320, 390, 768, 1440} {
			b.Viewport(width, 1000)
			b.Navigate(testOrigin + "/archive")
			b.Run(`window.header=el('.topbar');el('.app-nav a[href="/sessions"]').click();await wait(()=>location.pathname==='/sessions'&&document.querySelector('.game-list'));await settled();assert(el('.topbar')===header,'navigation replaced shell');assert(el('.app-nav a[href="/sessions"]').getAttribute('aria-current')==='page','sessions marker missing');assert(el('.game-list').textContent.includes('No games in progress.'),'empty sessions message missing');assert(document.documentElement.scrollWidth<=innerWidth,'sessions overflow');assert(cspViolations.length===0,'CSP violation');`)
		}
	}
	b.Eval("setTimeout(()=>history.back(),0)")
	b.WaitFor(`location.pathname==='/archive'&&document.querySelector('.game-list')`)
	b.Eval("setTimeout(()=>history.forward(),0)")
	b.WaitFor(`location.pathname==='/sessions'&&document.querySelector('.game-list')`)
	b.AssertNoErrors()
}
