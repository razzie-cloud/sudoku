package web

import (
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"path"
	"strings"
	"time"

	"golang.org/x/text/language"
)

// Language's zero value uses the English source messages.
type Language string

const (
	English   Language = ""
	Hungarian Language = "hu"
)

//go:embed locale/*.json
var catalogFiles embed.FS

var catalogs, supported, matcher = loadCatalogs(catalogFiles)

// Catalog filenames are BCP 47 tags. English source messages are the fallback.
func loadCatalogs(files fs.FS) (map[Language]map[string]string, []Language, language.Matcher) {
	catalogs := map[Language]map[string]string{}
	supported := []Language{English}
	tags := []language.Tag{language.English}
	names, err := fs.Glob(files, "locale/*.json")
	if err != nil {
		panic(err)
	}
	for _, name := range names {
		tag, err := language.Parse(strings.TrimSuffix(path.Base(name), ".json"))
		if err != nil || tag == language.Und || tag == language.English {
			panic("invalid translation catalog: " + name)
		}
		key := Language(tag.String())
		if _, exists := catalogs[key]; exists {
			panic("duplicate translation catalog: " + name)
		}
		raw, err := fs.ReadFile(files, name)
		if err != nil {
			panic(err)
		}
		var messages map[string]string
		if err := json.Unmarshal(raw, &messages); err != nil {
			panic(err)
		}
		if len(messages) == 0 {
			panic("empty translation catalog: " + name)
		}
		for source, translated := range messages {
			if strings.TrimSpace(source) == "" || strings.TrimSpace(translated) == "" {
				panic("empty translation in " + name)
			}
		}
		catalogs[key] = messages
		supported = append(supported, key)
		tags = append(tags, tag)
	}
	return catalogs, supported, language.NewMatcher(tags)
}

// Supported returns every embedded language, with English first.
func Supported() []Language { return append([]Language(nil), supported...) }

func SelectLanguage(accept string) Language {
	_, index := language.MatchStrings(matcher, accept)
	return supported[index]
}

func (l Language) Tag() string {
	if _, ok := catalogs[l]; ok {
		return string(l)
	}
	return "en"
}

func (l Language) T(source string, args ...any) string {
	if translated := catalogs[l][source]; translated != "" {
		source = translated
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
