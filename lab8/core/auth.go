package core

import (
	"crypto/rand"
	"encoding/base64"
	"net/http"
	"sync"
	"time"

	"lab8/models"
)

const (
	cookieName = "session_id"
	sessionTTL = 8 * time.Hour
)

type Session struct {
	UserID  int
	Login   string
	expires time.Time
}

type Auth struct {
	users    *models.UserRepository
	mu       sync.Mutex
	sessions map[string]Session
	dummy    string
	dummyOne sync.Once
}

func NewAuth(users *models.UserRepository) *Auth {
	return &Auth{users: users, sessions: map[string]Session{}}
}

func (a *Auth) Attempt(w http.ResponseWriter, r *http.Request, login, password string) bool {
	user := a.users.FindByLogin(login)
	if user == nil {
		a.dummyOne.Do(func() { a.dummy, _ = models.HashPassword("dummy") })
		models.CheckPassword(password, a.dummy)
		return false
	}
	if !models.CheckPassword(password, user.PasswordHash()) {
		return false
	}
	a.Start(w, r, user)
	return true
}

func (a *Auth) Start(w http.ResponseWriter, r *http.Request, user *models.User) {
	token := randomToken()

	a.mu.Lock()
	if old, err := r.Cookie(cookieName); err == nil {
		delete(a.sessions, old.Value)
	}
	now := time.Now()
	for t, s := range a.sessions {
		if now.After(s.expires) {
			delete(a.sessions, t)
		}
	}
	a.sessions[token] = Session{UserID: user.GetID(), Login: user.Login(), expires: now.Add(sessionTTL)}
	a.mu.Unlock()

	http.SetCookie(w, &http.Cookie{
		Name:     cookieName,
		Value:    token,
		Path:     "/",
		MaxAge:   int(sessionTTL.Seconds()),
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   r.TLS != nil,
	})
}

func (a *Auth) Check(r *http.Request) (Session, bool) {
	c, err := r.Cookie(cookieName)
	if err != nil {
		return Session{}, false
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	s, ok := a.sessions[c.Value]
	if !ok {
		return Session{}, false
	}
	if time.Now().After(s.expires) {
		delete(a.sessions, c.Value)
		return Session{}, false
	}
	return s, true
}

func (a *Auth) Logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(cookieName); err == nil {
		a.mu.Lock()
		delete(a.sessions, c.Value)
		a.mu.Unlock()
	}
	http.SetCookie(w, &http.Cookie{
		Name:     cookieName,
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
}

func (a *Auth) Require(next Handler) Handler {
	return func(w http.ResponseWriter, r *http.Request, params Params) {
		if _, ok := a.Check(r); !ok {
			WriteError(w, http.StatusUnauthorized, "Потрібно увійти в систему")
			return
		}
		next(w, r, params)
	}
}

func randomToken() string {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return base64.RawURLEncoding.EncodeToString(b)
}
