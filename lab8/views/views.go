package views

import (
	"embed"
	"html/template"
	"log"
	"net/http"
)

//go:embed index.html login.html register.html
var files embed.FS

var pages = template.Must(template.ParseFS(files, "login.html", "register.html"))

type Page struct {
	Error string
	Login string
}

func Index() []byte {
	b, err := files.ReadFile("index.html")
	if err != nil {
		panic(err)
	}
	return b
}

func Render(w http.ResponseWriter, name string, data Page) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	if err := pages.ExecuteTemplate(w, name, data); err != nil {
		log.Printf("помилка шаблону %s: %v", name, err)
	}
}
