package domain

import (
	"sort"
	"strings"
	"time"
)

type Note struct {
	ID      string
	Author  string
	Body    string
	Created time.Time
}

type Notes []Note

func (notes Notes) Add(author, body string, created time.Time) Notes {
	notes = append(notes, Note{Author: strings.TrimSpace(author), Body: strings.TrimSpace(body), Created: created})
	return notes
}

func (notes Notes) Latest() (Note, bool) {
	if len(notes) == 0 {
		return Note{}, false
	}
	copyNotes := append(Notes(nil), notes...)
	sort.Slice(copyNotes, func(left, right int) bool { return copyNotes[left].Created.After(copyNotes[right].Created) })
	return copyNotes[0], true
}

func (notes Notes) Search(query string) []Note {
	query = strings.ToLower(strings.TrimSpace(query))
	result := make([]Note, 0, len(notes))
	for _, note := range notes {
		if strings.Contains(strings.ToLower(note.Author+" "+note.Body), query) {
			result = append(result, note)
		}
	}
	return result
}
