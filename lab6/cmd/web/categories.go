package main

import (
	"net/http"
	"strings"

	"lab6/models"
)

type categoryRequest struct {
	Name string `json:"name"`
}

func (s *server) categoryView(id int) (models.CategoryView, bool) {
	for _, c := range s.app.CategoryViews() {
		if c.ID == id {
			return c, true
		}
	}
	return models.CategoryView{}, false
}

// parseCategory читає JSON-тіло й перевіряє поля.
func parseCategory(r *http.Request) (models.Data, *apiError) {
	var req categoryRequest
	if e := readJSON(r, &req); e != nil {
		return nil, e
	}
	name := strings.TrimSpace(req.Name)
	if msg := checkText("Назва категорії", name, true); msg != "" {
		return nil, badRequest(msg)
	}
	return models.Data{"name": name}, nil
}

func (s *server) categoryAPI() apiOps {
	return apiOps{
		list: func() any { return s.app.CategoryViews() },
		get: func(id int) (any, bool) {
			v, ok := s.categoryView(id)
			return v, ok
		},
		create: func(r *http.Request) (any, *apiError) {
			data, e := parseCategory(r)
			if e != nil {
				return nil, e
			}
			id, err := s.app.Categories.Add(data)
			if err != nil {
				return nil, internal(err)
			}
			v, _ := s.categoryView(id)
			return v, nil
		},
		update: func(r *http.Request, id int) (any, *apiError) {
			if _, ok := s.categoryView(id); !ok {
				return nil, notFound()
			}
			data, e := parseCategory(r)
			if e != nil {
				return nil, e
			}
			data["id"] = id
			if _, err := s.app.Categories.UpdateByID(data); err != nil {
				return nil, internal(err)
			}
			v, _ := s.categoryView(id)
			return v, nil
		},
		remove: func(id int) *apiError {
			if _, ok := s.categoryView(id); !ok {
				return notFound()
			}
			for _, el := range s.app.ElementViews() {
				if el.CategoryID == id {
					return &apiError{http.StatusConflict, "Не можна видалити категорію, у якій є елементи."}
				}
			}
			if _, err := s.app.Categories.DeleteByID(id); err != nil {
				return internal(err)
			}
			return nil
		},
	}
}
