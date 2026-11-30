package controllers

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"mime"
	"net/http"
	"strconv"
	"sync"
	"unicode/utf8"

	"lab8/core"
	"lab8/models"
)

const (
	MaxPhotoSize = 2 << 20
	MaxBodySize  = MaxPhotoSize + 1<<20
	maxTextLen   = 300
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

type Base struct {
	App    *models.App
	Upload *models.FileUpload
	Auth   *core.Auth
	mu     sync.Mutex
}

func NewBase(app *models.App, upload *models.FileUpload, auth *core.Auth) *Base {
	return &Base{App: app, Upload: upload, Auth: auth}
}

type Resource struct {
	List   func(q string) any
	Get    func(id int) (any, bool)
	Create func(r *http.Request) (any, *apiError)
	Update func(r *http.Request, id int) (any, *apiError)
	Remove func(id int) *apiError
}

func (b *Base) Mount(rt *core.Router, path string, res Resource) {
	rt.Add("GET", path, b.index(res))
	rt.Add("GET", path+"/{id}", b.show(res))
	rt.Add("POST", path, b.Auth.Require(b.store(res)))
	rt.Add("PUT", path+"/{id}", b.Auth.Require(b.update(res)))
	rt.Add("DELETE", path+"/{id}", b.Auth.Require(b.destroy(res)))
}

func (b *Base) index(res Resource) core.Handler {
	return func(w http.ResponseWriter, r *http.Request, _ core.Params) {
		b.mu.Lock()
		defer b.mu.Unlock()
		core.WriteJSON(w, http.StatusOK, res.List(r.URL.Query().Get("q")))
	}
}

func (b *Base) show(res Resource) core.Handler {
	return func(w http.ResponseWriter, r *http.Request, p core.Params) {
		id, ok := parseID(w, p)
		if !ok {
			return
		}
		b.mu.Lock()
		defer b.mu.Unlock()
		item, found := res.Get(id)
		if !found {
			writeAPIError(w, notFound())
			return
		}
		core.WriteJSON(w, http.StatusOK, item)
	}
}

func (b *Base) store(res Resource) core.Handler {
	return func(w http.ResponseWriter, r *http.Request, _ core.Params) {
		b.mu.Lock()
		defer b.mu.Unlock()
		item, e := res.Create(r)
		if e != nil {
			writeAPIError(w, e)
			return
		}
		core.WriteJSON(w, http.StatusCreated, item)
	}
}

func (b *Base) update(res Resource) core.Handler {
	return func(w http.ResponseWriter, r *http.Request, p core.Params) {
		id, ok := parseID(w, p)
		if !ok {
			return
		}
		b.mu.Lock()
		defer b.mu.Unlock()
		item, e := res.Update(r, id)
		if e != nil {
			writeAPIError(w, e)
			return
		}
		core.WriteJSON(w, http.StatusOK, item)
	}
}

func (b *Base) destroy(res Resource) core.Handler {
	return func(w http.ResponseWriter, r *http.Request, p core.Params) {
		id, ok := parseID(w, p)
		if !ok {
			return
		}
		b.mu.Lock()
		defer b.mu.Unlock()
		if e := res.Remove(id); e != nil {
			writeAPIError(w, e)
			return
		}
		core.WriteJSON(w, http.StatusOK, map[string]any{"status": "success", "id": id})
	}
}

func parseID(w http.ResponseWriter, p core.Params) (int, bool) {
	id, err := strconv.Atoi(p["id"])
	if err != nil {
		core.WriteError(w, http.StatusBadRequest, "id має бути цілим числом")
		return 0, false
	}
	return id, true
}

func writeAPIError(w http.ResponseWriter, e *apiError) {
	core.WriteError(w, e.status, e.msg)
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
