package main

import (
	"bytes"
	"encoding/json/jsontext"
	"fmt"
	"io"
	"net/http"
)

func (app *application) recoverPanic(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			pv := recover()
			if pv != nil {
				w.Header().Set("Connection", "close")
				app.serverErrorResponse(w, r, fmt.Errorf("%v", pv))
			}
		}()

		next.ServeHTTP(w, r)
	})
}

func (app *application) traceRequest(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var err error
		traceparent := r.Header.Get("traceparent")
		tc := ParseTraceparent(traceparent)

		if tc.TraceID == "" {
			tc, err = NewTraceContext()
			if err != nil {
				app.serverErrorResponse(w, r, err)
				return
			}
			tc.Sampled = true
		} else {
			spanID, err := GenerateSpanID()
			if err != nil {
				app.serverErrorResponse(w, r, err)
				return
			}
			tc.SpanID = spanID
		}

		ctx := WithTraceContext(r.Context(), tc)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

const maxLogBody = 4 << 10

func (app *application) logRequest(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attrs := []any{
			"ip", r.RemoteAddr,
			"proto", r.Proto,
			"method", r.Method,
			"uri", r.URL.RequestURI(),
		}

		body, err := app.getBody(r, maxLogBody)
		if err != nil {
			app.serverErrorResponse(w, r, err)
			return
		}

		if body != "" {
			attrs = append(attrs, "body", body)
		}

		app.log.InfoContext(r.Context(), "recived request", attrs...)

		next.ServeHTTP(w, r)
	})
}

func (app *application) getBody(r *http.Request, maxReadBody int64) (string, error) {
	if !app.config.debugMode || r.Body == nil || r.Body == http.NoBody {
		return "", nil
	}

	buf, err := io.ReadAll(io.LimitReader(r.Body, maxReadBody))
	if err != nil {
		return "", fmt.Errorf("erro lendo requisição: %v", err)
	}

	r.Body = struct {
		io.Reader
		io.Closer
	}{
		Reader: io.MultiReader(bytes.NewReader(buf), r.Body),
		Closer: r.Body,
	}

	if len(buf) == 0 {
		return "", nil
	}

	json := jsontext.Value(buf)

	if json.IsValid() {
		return json.String(), nil
	}

	return string(buf), nil
}
