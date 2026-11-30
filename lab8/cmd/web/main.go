package main

import (
	"flag"
	"log"
	"net/http"
	"os"

	"lab8/config"
	"lab8/controllers"
	"lab8/core"
	"lab8/models"
)

func main() {
	addr := flag.String("addr", "localhost:8080", "адреса, на якій слухає сервер")
	photosDir := flag.String("photos", "photos", "каталог для завантажених зображень")
	flag.Parse()

	db, err := models.OpenDB(config.DSN())
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	app := models.NewApp(db)

	if err := os.MkdirAll(*photosDir, 0o755); err != nil {
		log.Fatal(err)
	}

	log.Printf("Підключено до бази даних")
	log.Printf("Сервер запущено: http://%s", *addr)
	log.Fatal(http.ListenAndServe(*addr, NewHandler(app, *photosDir)))
}

func NewHandler(app *models.App, photosDir string) http.Handler {
	auth := core.NewAuth(app.Users)
	base := controllers.NewBase(app, models.NewFileUpload(photosDir, controllers.MaxPhotoSize), auth)

	pages := &controllers.PageController{Base: base}
	authc := &controllers.AuthController{Base: base}
	files := &controllers.FileController{Base: base}

	rt := core.NewRouter()

	rt.Add("GET", "/", pages.Index)
	rt.Add("GET", "/photos/{name}", pages.Photo)

	rt.Add("GET", "/login", authc.LoginForm)
	rt.Add("POST", "/login", authc.Login)
	rt.Add("GET", "/register", authc.RegisterForm)
	rt.Add("POST", "/register", authc.Register)
	rt.Add("POST", "/logout", authc.Logout)
	rt.Add("GET", "/api/me", authc.Me)

	rt.Add("POST", "/api/files", auth.Require(files.Store))

	base.Mount(rt, "/api/categories", (&controllers.CategoryController{Base: base}).Resource())
	base.Mount(rt, "/api/elements", (&controllers.ElementController{Base: base}).Resource())
	base.Mount(rt, "/api/parameters", (&controllers.ParameterController{Base: base}).Resource())
	base.Mount(rt, "/api/element-parameters", (&controllers.ElementParameterController{Base: base}).Resource())

	return core.RecoverDB(core.LimitBody(controllers.MaxBodySize, rt))
}
