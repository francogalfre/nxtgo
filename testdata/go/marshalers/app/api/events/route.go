package route

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/google/uuid"
)

type Money struct {
	Cents    int64
	Currency string
}

func (money Money) MarshalJSON() ([]byte, error) {
	return []byte(fmt.Sprintf("%q", fmt.Sprintf("%d %s", money.Cents, money.Currency))), nil
}

type Event struct {
	ID       uuid.UUID       `json:"id"`
	Name     sql.NullString  `json:"name"`
	StartsAt time.Time       `json:"startsAt"`
	Duration time.Duration   `json:"duration"`
	Price    Money           `json:"price"`
	Raw      json.RawMessage `json:"raw,omitempty"`
}

func GET(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(loadEvent())
}

func loadEvent() Event {
	return Event{ID: uuid.New(), StartsAt: time.Now(), Duration: time.Hour}
}
