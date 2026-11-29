package web

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"time"

	"golang.org/x/text/language"
)

// Language's zero value uses the English source messages.
type Language string

const Hungarian Language = "hu"

var languageMatcher = language.NewMatcher([]language.Tag{language.English, language.Hungarian})

//go:embed locale/hu.json
var hungarianJSON []byte

var hungarianCatalog = func() map[string]string {
	var catalog map[string]string
	if err := json.Unmarshal(hungarianJSON, &catalog); err != nil {
		panic(err)
	}
	return catalog
}()

func SelectLanguage(accept string) Language {
	if _, index := language.MatchStrings(languageMatcher, accept); index == 1 {
		return Hungarian
	}
	return ""
}

func (l Language) Tag() string {
	if l == Hungarian {
		return "hu"
	}
	return "en"
}

func (l Language) T(source string, args ...any) string {
	if l == Hungarian {
		if translated := hungarianCatalog[source]; translated != "" {
			source = translated
		}
	}
	if len(args) == 0 {
		return source
	}
	return fmt.Sprintf(source, args...)
}

func (l Language) Date(t time.Time) string {
	const english = "2 Jan 2006, 15:04 UTC"
	const hungarian = "2006. 01. 02. 15:04 UTC"
	if l == Hungarian {
		return t.UTC().Format(hungarian)
	}
	return t.UTC().Format(english)
}

const (
	cellClue  = "Row {row}, column {column}, clue {value}"
	cellValue = "Row {row}, column {column}, {value}"
	cellNotes = "Row {row}, column {column}, pencil marks {value}"
	cellEmpty = "Row {row}, column {column}, empty"
)

func (l Language) BrowserMessages() string {
	messages, _ := json.Marshal(map[string]string{
		"cellClue":        l.T(cellClue),
		"cellValue":       l.T(cellValue),
		"cellNotes":       l.T(cellNotes),
		"cellEmpty":       l.T(cellEmpty),
		"leaveDraft":      l.T("Leave this board and discard unsaved moves?"),
		"discardMoves":    l.T("Discard unsaved moves and load the saved board?"),
		"saving":          l.T("Saving…"),
		"saved":           l.T("Saved"),
		"signIn":          l.T("Sign in again to save your moves."),
		"boardChanged":    l.T("The saved board changed. Your unsaved moves are still on this board."),
		"saveFailed":      l.T("Could not save your moves. Try again."),
		"backToArchive":   l.T("← Archive"),
		"solved":          l.T("Solved"),
		"reopen":          l.T("Open the page again"),
		"navigationError": l.T("Unable to open this page."),
	})
	return string(messages)
}
