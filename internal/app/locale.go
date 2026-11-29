package app

import (
	"net/http"
	"strings"

	"github.com/razzie-cloud/sudoku/internal/web"
)

func requestLanguage(r *http.Request) web.Language {
	return web.SelectLanguage(strings.Join(r.Header.Values("Accept-Language"), ","))
}

func languageHeaders(w http.ResponseWriter, locale web.Language) {
	w.Header().Set("Content-Language", locale.Tag())
	w.Header().Add("Vary", "Accept-Language")
}

func localizedHTTPError(w http.ResponseWriter, r *http.Request, source string, status int) {
	locale := requestLanguage(r)
	languageHeaders(w, locale)
	http.Error(w, locale.T(source), status)
}
