package store

import (
	"strconv"
	"sync"
	"time"

	"example.com/notes/internal/models"
)

var (
	mu    sync.Mutex
	next  = 2
	notes = []models.Note{
		{ID: "1", Title: "Welcome", Body: "First note", Status: models.StatusPublished, CreatedAt: time.Now()},
	}
)

func List() []models.Note {
	mu.Lock()
	defer mu.Unlock()

	return append([]models.Note{}, notes...)
}

func Get(id string) (models.Note, bool) {
	mu.Lock()
	defer mu.Unlock()

	for _, n := range notes {
		if n.ID == id {
			return n, true
		}
	}

	return models.Note{}, false
}

func Create(title, body string, status models.Status) models.Note {
	mu.Lock()
	defer mu.Unlock()

	n := models.Note{ID: strconv.Itoa(next), Title: title, Body: body, Status: status, CreatedAt: time.Now()}

	next++
	notes = append(notes, n)

	return n
}

func Delete(id string) {
	mu.Lock()
	defer mu.Unlock()

	for i, n := range notes {
		if n.ID == id {
			notes = append(notes[:i], notes[i+1:]...)
			return
		}
	}
}
