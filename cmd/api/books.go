package main

import (
	"fmt"
	"net/http"
)

func (app *application) createBookHandler(wr http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(wr, "create book\n")
}

func (app *application) showBookHandler(wr http.ResponseWriter, r *http.Request) {

	id, err := app.readId(r)
	if err != nil {
		http.NotFound(wr, r)
		return
	}
	fmt.Fprintf(wr, "show book with id %d\n", id)

}
