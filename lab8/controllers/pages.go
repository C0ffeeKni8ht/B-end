package controllers

import (
	"log"
	"net/http"

	"lab8/core"
	"lab8/views"
)

type PageController struct{ *Base }

func (c *PageController) Index(w http.ResponseWriter, r *http.Request, _ core.Params) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Write(views.Index())
}

func (c *PageController) Photo(w http.ResponseWriter, r *http.Request, p core.Params) {
	full, ok := c.Upload.Resolve("photos/" + p["name"])
	if !ok {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("X-Content-Type-Options", "nosniff")
	http.ServeFile(w, r, full)
}

func internalPage(w http.ResponseWriter, err error) {
	log.Printf("помилка: %v", err)
	http.Error(w, "Внутрішня помилка сервера", http.StatusInternalServerError)
}
