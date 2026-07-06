package main

import (
	"net/http"
)

func (app *application) healthcheckHandler(wr http.ResponseWriter, r *http.Request) {

	data := map[string]string{
		"status":      "available",
		"environment": app.config.nameOfEnv,
		"version":     version,
	}

	err := app.writeJSON(wr, http.StatusOK, data, nil)
	if err != nil {
		app.logger.Println(err)
		http.Error(wr, "The server could not process your request", http.StatusInternalServerError)
	}

	// fmt.Fprintln(wr, "status:available")
	// fmt.Fprintf(wr, "enviroment: %s\n", app.config.nameOfEnv)
	// fmt.Fprintf(wr, "version: %s\n", version)
}
