package controllers

import (
	"net/http"
	"regexp"
	"strings"
	"sync"
	"unicode/utf8"

	"lab8/core"
	"lab8/views"
)

var loginRe = regexp.MustCompile(`^[\p{L}\p{N}_.-]{3,50}$`)

const (
	minPassword = 6
	maxPassword = 72
)

type AuthController struct {
	*Base
	regMu sync.Mutex
}

func (c *AuthController) LoginForm(w http.ResponseWriter, r *http.Request, _ core.Params) {
	if _, ok := c.Auth.Check(r); ok {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	views.Render(w, "login.html", views.Page{})
}

func (c *AuthController) Login(w http.ResponseWriter, r *http.Request, _ core.Params) {
	r.ParseForm()
	login := strings.TrimSpace(r.PostForm.Get("login"))
	password := r.PostForm.Get("password")
	if !c.Auth.Attempt(w, r, login, password) {
		w.WriteHeader(http.StatusUnauthorized)
		views.Render(w, "login.html", views.Page{Error: "Невірний логін або пароль.", Login: login})
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (c *AuthController) RegisterForm(w http.ResponseWriter, r *http.Request, _ core.Params) {
	if _, ok := c.Auth.Check(r); ok {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	views.Render(w, "register.html", views.Page{})
}

func (c *AuthController) Register(w http.ResponseWriter, r *http.Request, _ core.Params) {
	r.ParseForm()
	login := strings.TrimSpace(r.PostForm.Get("login"))
	password := r.PostForm.Get("password")
	confirm := r.PostForm.Get("confirm")

	fail := func(status int, msg string) {
		w.WriteHeader(status)
		views.Render(w, "register.html", views.Page{Error: msg, Login: login})
	}

	switch {
	case !loginRe.MatchString(login):
		fail(http.StatusBadRequest, "Логін: 3–50 символів (літери, цифри, _ . -).")
		return
	case utf8.RuneCountInString(password) < minPassword:
		fail(http.StatusBadRequest, "Пароль має містити щонайменше 6 символів.")
		return
	case len(password) > maxPassword:
		fail(http.StatusBadRequest, "Пароль занадто довгий (максимум 72 байти).")
		return
	case password != confirm:
		fail(http.StatusBadRequest, "Паролі не збігаються.")
		return
	}

	c.regMu.Lock()
	defer c.regMu.Unlock()
	if c.App.Users.FindByLogin(login) != nil {
		fail(http.StatusConflict, "Користувач із таким логіном уже існує.")
		return
	}
	user, err := c.App.Users.Create(login, password)
	if err != nil {
		internalPage(w, err)
		return
	}
	c.Auth.Start(w, r, user)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (c *AuthController) Logout(w http.ResponseWriter, r *http.Request, _ core.Params) {
	c.Auth.Logout(w, r)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (c *AuthController) Me(w http.ResponseWriter, r *http.Request, _ core.Params) {
	w.Header().Set("Cache-Control", "no-store")
	if s, ok := c.Auth.Check(r); ok {
		core.WriteJSON(w, http.StatusOK, map[string]any{"authenticated": true, "id": s.UserID, "login": s.Login})
		return
	}
	core.WriteJSON(w, http.StatusOK, map[string]any{"authenticated": false})
}
