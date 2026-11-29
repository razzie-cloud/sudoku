package app

import (
	"bytes"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/razzie-cloud/sudoku/internal/board"
	"github.com/razzie-cloud/sudoku/internal/logging"
	"github.com/razzie-cloud/sudoku/internal/store"
	"github.com/razzie-cloud/sudoku/internal/web"
)

type pageView struct {
	web.Language
	Kind, Title, Nav, Error string
	Home, Account           string
	User                    account
	Data                    any
	Board                   *boardView
}

type boardView struct {
	store.State
	Title, URL, BackURL, BackLabel, Next, Account string
	Givens                                        board.Board
	Digits                                        [9]int
	ReadOnly, Completed, Puzzle                   bool
}

func (b boardView) NotesText() string {
	s, _ := b.Notes.MarshalText()
	return string(s)
}

func (a *Server) page(w http.ResponseWriter, r *http.Request, name string, data any, status int) {
	p := pageView{Language: requestLanguage(r), Kind: name, Home: a.cfg.LandingOrigin, Account: a.verifier.AccountURL(a.cfg.LandingOrigin), User: user(r), Data: data}
	switch v := data.(type) {
	case setupPage:
		p.Title, p.Nav, p.Error = p.T("New game"), "new", p.T(v.Error)
	case gamesPage:
		p.Title, p.Nav = p.T("Sessions"), "sessions"
		if v.Archive {
			p.Title, p.Nav = p.T("Archive"), "archive"
		}
	case []collectionView:
		p.Title, p.Nav = p.T("Puzzles"), "puzzles"
	case gamePage:
		p.Title, p.Nav, p.Error = p.T("%s game", p.T(v.Difficulty.Title())), "sessions", p.T(v.Error)
		backURL, backLabel := "/sessions", "← Sessions"
		if v.Archived {
			p.Nav, backURL, backLabel = "archive", "/archive", "← Archive"
		}
		p.Board = &boardView{State: v.State, Title: p.Title, URL: "/games/" + v.ID.String(), Givens: v.Givens,
			BackURL: backURL, BackLabel: p.T(backLabel), ReadOnly: v.Archived, Completed: v.CompletedAt != nil}
	case puzzlePage:
		p.Title, p.Nav = p.T("%s %d", p.T(v.Title), v.Slot), "puzzles"
		p.Board = &boardView{State: v.State, Title: p.Title, URL: "/puzzles/" + v.Collection + "/" + strconv.Itoa(v.Slot), Givens: v.Givens,
			BackURL: "/puzzles", BackLabel: p.T("← Puzzles"), ReadOnly: v.CompletedAt != nil,
			Completed: v.CompletedAt != nil, Puzzle: true, Next: v.Next}
	}
	if p.Board != nil {
		p.Board.Account = p.Account
		p.Board.Digits = [9]int{1, 2, 3, 4, 5, 6, 7, 8, 9}
	}
	var out bytes.Buffer
	if err := web.Render(&out, p); err != nil {
		logging.Fail(r.Context(), slog.LevelError, "page_render", err)
		localizedHTTPError(w, r, "Sudoku could not load this page.", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	languageHeaders(w, p.Language)
	w.WriteHeader(status)
	_, _ = w.Write(out.Bytes())
}
