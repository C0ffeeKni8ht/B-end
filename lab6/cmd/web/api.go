package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"mime"
	"net/http"
	"strconv"
	"unicode/utf8"
)

type apiError struct {
	status int
	msg    string
}

func badRequest(msg string) *apiError { return &apiError{http.StatusBadRequest, msg} }
func notFound() *apiError             { return &apiError{http.StatusNotFound, "Запис не знайдено"} }

func internal(err error) *apiError {
	log.Printf("помилка: %v", err)
	return &apiError{http.StatusInternalServerError, "Внутрішня помилка сервера"}
}

type apiOps struct {
	list   func() any
	get    func(id int) (any, bool)
	create func(r *http.Request) (any, *apiError)
	update func(r *http.Request, id int) (any, *apiError)
	remove func(id int) *apiError
}

func (s *server) handleAPI(ops apiOps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")

		q := r.URL.Query()
		hasID := q.Has("id")
		id := 0
		if hasID {
			var err error
			if id, err = strconv.Atoi(q.Get("id")); err != nil {
				writeError(w, http.StatusBadRequest, "id має бути цілим числом")
				return
			}
		}
		r.Body = http.MaxBytesReader(w, r.Body, maxBodySize)

		s.mu.Lock()
		defer s.mu.Unlock()

		switch r.Method {
		case http.MethodGet:
			if !hasID {
				writeJSON(w, http.StatusOK, ops.list())
				return
			}
			item, ok := ops.get(id)
			if !ok {
				writeAPIError(w, notFound())
				return
			}
			writeJSON(w, http.StatusOK, item)

		case http.MethodPost:
			respond(w, http.StatusCreated, func() (any, *apiError) { return ops.create(r) })

		case http.MethodPut:
			if !hasID {
				writeError(w, http.StatusBadRequest, "Потрібен параметр id")
				return
			}
			respond(w, http.StatusOK, func() (any, *apiError) { return ops.update(r, id) })

		case http.MethodDelete:
			if !hasID {
				writeError(w, http.StatusBadRequest, "Потрібен параметр id")
				return
			}
			if e := ops.remove(id); e != nil {
				writeAPIError(w, e)
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"status": "success", "id": id})

		default:
			w.Header().Set("Allow", "GET, POST, PUT, DELETE")
			writeError(w, http.StatusMethodNotAllowed, "Метод не дозволений")
		}
	}
}

func respond(w http.ResponseWriter, okStatus int, do func() (any, *apiError)) {
	result, e := do()
	if e != nil {
		writeAPIError(w, e)
		return
	}
	writeJSON(w, okStatus, result)
}

func readJSON(r *http.Request, dst any) *apiError {
	mediaType, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if mediaType != "application/json" {
		return &apiError{http.StatusUnsupportedMediaType, "Очікується Content-Type: application/json"}
	}
	if err := json.NewDecoder(r.Body).Decode(dst); err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			return &apiError{http.StatusRequestEntityTooLarge, "Тіло запиту завелике"}
		}
		return badRequest("Некоректний JSON")
	}
	return nil
}

func checkText(label, v string, required bool) string {
	if required && v == "" {
		return label + " обов'язкова."
	}
	if utf8.RuneCountInString(v) > maxTextLen {
		return fmt.Sprintf("%s: максимум %d символів.", label, maxTextLen)
	}
	return ""
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func writeAPIError(w http.ResponseWriter, e *apiError) { writeError(w, e.status, e.msg) }

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		log.Printf("помилка запису JSON: %v", err)
	}
}
