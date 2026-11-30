package core

import (
	"net/http"
	"regexp"
	"strings"
)

type Params map[string]string

type Handler func(w http.ResponseWriter, r *http.Request, params Params)

type route struct {
	method  string
	pattern *regexp.Regexp
	handler Handler
}

type Router struct {
	routes []route
}

func NewRouter() *Router { return &Router{} }

func (rt *Router) Add(method, pattern string, handler Handler) {
	parts := strings.Split(pattern, "/")
	for i, part := range parts {
		if strings.HasPrefix(part, "{") && strings.HasSuffix(part, "}") {
			parts[i] = "(?P<" + part[1:len(part)-1] + ">[^/]+)"
		} else {
			parts[i] = regexp.QuoteMeta(part)
		}
	}
	re := regexp.MustCompile("^" + strings.Join(parts, "/") + "$")
	rt.routes = append(rt.routes, route{strings.ToUpper(method), re, handler})
}

func (rt *Router) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	method := r.Method
	if method == http.MethodHead {
		method = http.MethodGet
	}

	var allowed []string
	for _, route := range rt.routes {
		match := route.pattern.FindStringSubmatch(r.URL.Path)
		if match == nil {
			continue
		}
		if route.method != method {
			allowed = append(allowed, route.method)
			continue
		}
		params := Params{}
		for i, name := range route.pattern.SubexpNames() {
			if name != "" {
				params[name] = match[i]
			}
		}
		route.handler(w, r, params)
		return
	}

	if len(allowed) > 0 {
		w.Header().Set("Allow", strings.Join(allowed, ", "))
		fail(w, r, http.StatusMethodNotAllowed, "Метод не дозволений")
		return
	}
	fail(w, r, http.StatusNotFound, "Сторінку не знайдено")
}
