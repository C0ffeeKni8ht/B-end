package main

import (
	_ "embed"
	"flag"
	"log"
	"net/http"
	"os"
	"strings"
	"sync"

	"lab6/models"
)

//go:embed index.html
var indexHTML []byte

const (
	maxPhotoSize = 2 << 20
	maxBodySize  = maxPhotoSize + 1<<20
	maxTextLen   = 300
)

type server struct {
	app    *models.App
	upload *models.FileUpload
	mu     sync.Mutex
}

func main() {
	addr := flag.String("addr", "localhost:8080", "адреса, на якій слухає сервер")
	dataDir := flag.String("data", "data", "каталог з CSV-файлами")
	photosDir := flag.String("photos", "photos", "каталог для завантажених зображень")
	flag.Parse()

	app, err := models.NewApp(*dataDir)
	if err != nil {
		log.Fatal(err)
	}
	if err := os.MkdirAll(*photosDir, 0o755); err != nil {
		log.Fatal(err)
	}

	s := &server{app: app, upload: models.NewFileUpload(*photosDir, maxPhotoSize)}

	log.Printf("Сервер запущено: http://%s", *addr)
	log.Printf("  SPA:  /")
	log.Printf("  API:  /api/categories, /api/elements, /api/files, /api/parameters, /api/element-parameters")
	log.Fatal(http.ListenAndServe(*addr, s.routes(*photosDir)))
}

func (s *server) routes(photosDir string) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/{$}", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "Метод не дозволений", http.StatusMethodNotAllowed)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(indexHTML)
	})

	mux.HandleFunc("/api/categories", s.handleAPI(s.categoryAPI()))
	mux.HandleFunc("/api/elements", s.handleAPI(s.elementAPI()))
	mux.HandleFunc("/api/files", s.handleUpload)
	mux.HandleFunc("/api/parameters", s.handleAPI(s.parameterAPI()))
	mux.HandleFunc("/api/element-parameters", s.handleAPI(s.linkAPI()))
	mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		writeError(w, http.StatusNotFound, "Невідомий маршрут")
	})

	mux.Handle("/photos/", http.StripPrefix("/photos/", noListing(http.FileServer(http.Dir(photosDir)))))
	return mux
}

func noListing(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "" || strings.HasSuffix(r.URL.Path, "/") {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("X-Content-Type-Options", "nosniff")
		next.ServeHTTP(w, r)
	})
}
