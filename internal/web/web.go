// Package web renders Sudoku's embedded pages and local assets.
package web

import (
	"embed"
	"html/template"
	"io"
	"io/fs"
	"strconv"
	"strings"

	"github.com/razzie-cloud/sudoku/internal/board"
)

//go:embed templates.html static
var assets embed.FS

var templates = template.Must(template.New("sudoku").Funcs(template.FuncMap{
	"noteDigits": noteDigits,
	"tileStatus": tileStatus,
}).ParseFS(assets, "templates.html"))

func Render(out io.Writer, view any) error { return templates.ExecuteTemplate(out, "page", view) }
func Static() fs.FS                        { f, _ := fs.Sub(assets, "static"); return f }

func noteDigits(mask uint16) [board.Size]string {
	var digits [board.Size]string
	for i := range digits {
		if mask&(1<<i) != 0 {
			digits[i] = strconv.Itoa(i + 1)
		}
	}
	return digits
}

func (l Language) CellLabel(cell int, clue, digit uint8, notes uint16) string {
	pattern, value := cellEmpty, ""
	switch {
	case clue != 0:
		pattern, value = cellClue, strconv.Itoa(int(clue))
	case digit != 0:
		pattern, value = cellValue, strconv.Itoa(int(digit))
	case notes != 0:
		var marked []string
		for _, digit := range noteDigits(notes) {
			if digit != "" {
				marked = append(marked, digit)
			}
		}
		pattern, value = cellNotes, strings.Join(marked, ", ")
	}
	label := l.T(pattern)
	label = strings.ReplaceAll(label, "{row}", strconv.Itoa(cell/board.Size+1))
	label = strings.ReplaceAll(label, "{column}", strconv.Itoa(cell%board.Size+1))
	return strings.ReplaceAll(label, "{value}", value)
}

func tileStatus(status string) string {
	switch status {
	case "completed":
		return "Completed"
	case "in-progress":
		return "In progress"
	default:
		return "Unstarted"
	}
}
