package core

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"

	"lab8/models"
)

func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		log.Printf("помилка запису JSON: %v", err)
	}
}

func WriteError(w http.ResponseWriter, status int, msg string) {
	WriteJSON(w, status, map[string]string{"error": msg})
}

func fail(w http.ResponseWriter, r *http.Request, status int, msg string) {
	if strings.HasPrefix(r.URL.Path, "/api/") {
		WriteError(w, status, msg)
		return
	}
	http.Error(w, msg, status)
}

func LimitBody(n int64, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, n)
		next.ServeHTTP(w, r)
	})
}

func RecoverDB(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			rec := recover()
			if rec == nil {
				return
			}
			var dbErr models.DBError
			if err, ok := rec.(error); ok && errors.As(err, &dbErr) {
				log.Printf("%s %s: %v", r.Method, r.URL, dbErr)
				fail(w, r, http.StatusInternalServerError, "Помилка бази даних")
				return
			}
			panic(rec)
		}()
		next.ServeHTTP(w, r)
	})
}
