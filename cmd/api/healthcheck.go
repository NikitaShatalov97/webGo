package main

import (
	"fmt"
	"net/http"
)

func (app *application) healthcheckHandler(wr http.ResponseWriter, r *http.Request) {

	js := `{"status": "available", "environment": %q, "version": %q}`

	js = fmt.Sprintf(js, app.config.nameOfEnv, version)

	wr.Header().Set("Conect-type", "application/type")

	wr.Write([]byte(js))

	// fmt.Fprintln(wr, "status:available")
	// fmt.Fprintf(wr, "enviroment: %s\n", app.config.nameOfEnv)
	// fmt.Fprintf(wr, "version: %s\n", version)
}
