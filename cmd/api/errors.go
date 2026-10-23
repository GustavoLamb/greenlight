package main

import (
	"fmt"
	"net/http"
	"strings"
)

func (app *application) logError(r *http.Request, err error) {
	var (
		method = r.Method
		uri    = r.URL.RequestURI()
	)

	app.log.ErrorContext(r.Context(), err.Error(), "method", method, "uri", uri)
}

func (app *application) errorResponse(w http.ResponseWriter, r *http.Request, status int, response envelope) {
	err := app.writeJSON(w, status, response, nil)
	if err != nil {
		app.logError(r, err)
		w.WriteHeader(http.StatusInternalServerError)
	}
}

func (app *application) serverErrorResponse(w http.ResponseWriter, r *http.Request, err error) {
	app.logError(r, err)

	message := "The server encountered a problem and could not process your request"
	app.errorResponse(w, r, http.StatusInternalServerError, basicEnvelope(http.StatusInternalServerError, message))
}

func (app *application) notFoundResponse(w http.ResponseWriter, r *http.Request) {
	message := "the requested resource could not be found"
	app.errorResponse(w, r, http.StatusNotFound, basicEnvelope(http.StatusNotFound, message))
}

func (app *application) methodNotAllowedResponse(w http.ResponseWriter, r *http.Request) {
	message := fmt.Sprintf("the %s method is not supported for this resource", r.Method)
	app.errorResponse(w, r, http.StatusMethodNotAllowed, basicEnvelope(http.StatusMethodNotAllowed, message))
}

type badRequestError struct {
	Message string
}

func (e badRequestError) Error() string {
	return e.Message
}

func (app *application) badRequestResponse(w http.ResponseWriter, r *http.Request, err error) {
	app.logError(r, err)

	app.errorResponse(w, r, http.StatusBadRequest, basicEnvelope(http.StatusBadRequest, err.Error()))
}

func (app *application) failedValidationResponse(w http.ResponseWriter, r *http.Request, errors map[string]string) {
	response := envelope{
		"message": "requisição inválida",
		"type":    statusText(http.StatusUnprocessableEntity),
		"details": errors,
	}

	app.errorResponse(w, r, http.StatusUnprocessableEntity, response)
}

func (app *application) editConflictResponse(w http.ResponseWriter, r *http.Request) {
	message := "unable to update the record due to an edit conflict, please try again"
	app.errorResponse(w, r, http.StatusConflict, envelope{"message": message})
}

func (app *application) rateLimitExceededResponse(w http.ResponseWriter, r *http.Request) {
	message := "rate limit exceeded"
	app.errorResponse(w, r, http.StatusTooManyRequests, basicEnvelope(http.StatusTooManyRequests, message))
}

func statusText(statusCode int) string {
	status := http.StatusText(statusCode)

	return strings.ReplaceAll(strings.ToUpper(status), " ", "_")
}

func basicEnvelope(status int, message any) envelope {
	return envelope{"message": message, "type": statusText(status)}
}
