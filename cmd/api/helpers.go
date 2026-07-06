package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

func (app *application) writeJSON(wr http.ResponseWriter, status int, data interface{}, headers http.Header) error {
	js, err := json.Marshal(data)
	if err != nil {
		return err
	}

	js = append(js, '\n')

	for k, v := range headers {
		wr.Header()[k] = v
	}

	wr.Header().Set("Content-Type", "application/json")
	wr.WriteHeader(status)
	wr.Write(js)
	return nil
}

func (app *application) readId(r *http.Request) (int64, error) {
	prm := chi.URLParam(r, "id")

	id, err := strconv.ParseInt(prm, 10, 64)

	if err != nil || id < 1 {
		return 0, errors.New("invalid param")
	}

	return id, nil

}
