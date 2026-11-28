package proc

import "temino/internal/models"

// maxLogLines is how much output one app keeps in memory.
const maxLogLines = 10_000

// ringBuffer keeps the last lines of one app's output.
type ringBuffer struct {
	entries []models.LogEntry
}

func (r *ringBuffer) append(entry models.LogEntry, replaceLast bool) {
	if replaceLast {
		for i := len(r.entries) - 1; i >= 0; i-- {
			if r.entries[i].Stream == entry.Stream {
				entry.ReplaceLast = true
				r.entries[i] = entry
				return
			}
		}
	}
	r.entries = append(r.entries, entry)
	if over := len(r.entries) - maxLogLines; over > 0 {
		r.entries = append(r.entries[:0], r.entries[over:]...)
	}
}

func (r *ringBuffer) snapshot() []models.LogEntry {
	return append([]models.LogEntry(nil), r.entries...)
}

func (r *ringBuffer) since(sequence uint64) []models.LogEntry {
	for i := len(r.entries) - 1; i >= 0; i-- {
		if r.entries[i].Sequence <= sequence {
			return append([]models.LogEntry(nil), r.entries[i+1:]...)
		}
	}
	return append([]models.LogEntry(nil), r.entries...)
}

func (r *ringBuffer) clear() {
	r.entries = r.entries[:0]
}
