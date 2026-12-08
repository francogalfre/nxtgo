package route

import (
	"encoding/json"
	"net/http"

	"example.com/globals/internal/models"
)

type Record struct {
	Local string `json:"local"`
}

type Params struct {
	Name string `json:"name"`
}

type GETResponse struct {
	Shared  models.Record     `json:"shared"`
	Blob    models.Blob       `json:"blob"`
	Local   Record            `json:"local"`
	Params  Params            `json:"params"`
	Records map[string]Record `json:"records"`
}

type Everything struct {
	Record   models.Record   `json:"record"`
	Blob     models.Blob     `json:"blob"`
	Array    models.Array    `json:"array"`
	Partial  models.Partial  `json:"partial"`
	Required models.Required `json:"required"`
	Readonly models.Readonly `json:"readonly"`
	Pick     models.Pick     `json:"pick"`
	Omit     models.Omit     `json:"omit"`
	Date     models.Date     `json:"date"`
	Map      models.Map      `json:"map"`
	Set      models.Set      `json:"set"`
	Promise  models.Promise  `json:"promise"`
	Error    models.Error    `json:"error"`
	Object   models.Object   `json:"object"`
	String   models.String   `json:"string"`
	Number   models.Number   `json:"number"`
	Boolean  models.Boolean  `json:"boolean"`
}

func GET(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(GETResponse{})
}

func POST(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(Everything{})
}
