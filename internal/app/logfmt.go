package app

import (
	"regexp"
	"strings"

	"temino/internal/models"
)

// maxLogRows is how much output the window keeps, matching the manager.
const maxLogRows = 10_000

var ansiPattern = regexp.MustCompile(`[\x{001B}\x{009B}][\[\]()#;?]*(?:(?:(?:[a-zA-Z\d]*(?:;[-a-zA-Z\d\/#&.:=?%@~_]+)*)?\x{0007})|(?:(?:\d{1,4}(?:[;:]\d{0,4})*)?[\dA-PR-TZcf-nq-uy=><~]))`)

var logLinePattern = regexp.MustCompile(`^(\d{2}:\d{2}:\d{2})\s+([A-Z]+)\s+([\s\S]*)$`)

// logRow is one prepared line of output.
type logRow struct {
	seq    uint64
	stream models.Stream
	clock  string
	level  string
	text   string
	plain  string
	search string
}

func newLogRow(entry models.LogEntry) logRow {
	plain := stripANSI(entry.Text)
	row := logRow{
		seq:    entry.Sequence,
		stream: entry.Stream,
		plain:  plain,
		text:   plain,
		search: strings.ToLower(plain),
	}
	if match := logLinePattern.FindStringSubmatch(plain); match != nil {
		row.clock = match[1]
		row.level = match[2]
		row.text = match[3]
	}
	return row
}

func stripANSI(text string) string {
	if !strings.ContainsAny(text, "\x1b\x9b") {
		return text
	}
	return ansiPattern.ReplaceAllString(text, "")
}

// appendLogs merges new output into the window's copy, applying "\r"
// replacements and trimming the oldest lines.
func (a *App) appendLogs(entries []models.LogEntry) {
	if len(entries) == 0 {
		return
	}
	query := strings.TrimSpace(strings.ToLower(a.search))
	recompute := false
	for _, entry := range entries {
		row := newLogRow(entry)
		replaced := false
		if entry.ReplaceLast {
			for i := len(a.rows) - 1; i >= 0; i-- {
				if a.rows[i].stream == entry.Stream {
					a.rows[i] = row
					replaced = true
					break
				}
			}
		}
		if !replaced {
			a.rows = append(a.rows, row)
			if query == "" {
				a.visible = append(a.visible, len(a.rows)-1)
			} else if strings.Contains(row.search, query) {
				a.visible = append(a.visible, len(a.rows)-1)
			}
		} else if query != "" {
			recompute = true
		}
		if row.seq > a.lastSeq {
			a.lastSeq = row.seq
		}
	}
	if over := len(a.rows) - maxLogRows; over > 0 {
		a.rows = append([]logRow(nil), a.rows[over:]...)
		recompute = true
	}
	if recompute {
		a.recomputeVisible()
	}
}

// recomputeVisible rebuilds the filtered index after a search or a replace.
func (a *App) recomputeVisible() {
	query := strings.TrimSpace(strings.ToLower(a.search))
	visible := make([]int, 0, len(a.rows))
	for i := range a.rows {
		if query == "" || strings.Contains(a.rows[i].search, query) {
			visible = append(visible, i)
		}
	}
	a.visible = visible
}

// searchChanged applies a new search query.
func (a *App) searchChanged() {
	a.recomputeVisible()
	if a.autoScroll {
		a.scrollToEnd = true
	}
}
