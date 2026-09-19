package main

import (
	"net/http"
)

func (app *application) healthcheckHandler(w http.ResponseWriter, r *http.Request) {
	data := envelope{
		"status": "avaiable",
		"system_info": map[string]string{
			"enviroment": app.config.env,
			"version":    version,
		},
	}

	app.log.Info("Teste")

	err := app.writeJSON(w, http.StatusOK, data, nil)
	if err != nil {
		app.serverErrorResponse(w, r, err)
	}
}
