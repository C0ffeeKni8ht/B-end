package main

import (
	"net/http"
	"strings"

	"lab6/models"
)

type parameterRequest struct {
	Name  string `json:"name"`
	Units string `json:"units"`
}

func parseParameter(r *http.Request) (models.Data, *apiError) {
	var req parameterRequest
	if e := readJSON(r, &req); e != nil {
		return nil, e
	}
	name := strings.TrimSpace(req.Name)
	units := strings.TrimSpace(req.Units)
	if msg := checkText("Назва параметра", name, true); msg != "" {
		return nil, badRequest(msg)
	}
	if msg := checkText("Одиниці виміру", units, false); msg != "" {
		return nil, badRequest(msg)
	}
	return models.Data{"name": name, "units": units}, nil
}

func (s *server) parameterAPI() apiOps {
	return apiOps{
		list: func() any { return s.app.ParametersViews() },
		get: func(id int) (any, bool) {
			v, ok := s.app.ParametersView(id)
			return v, ok
		},
		create: func(r *http.Request) (any, *apiError) {
			data, e := parseParameter(r)
			if e != nil {
				return nil, e
			}
			id, err := s.app.Parameters.Add(data)
			if err != nil {
				return nil, internal(err)
			}
			v, _ := s.app.ParametersView(id)
			return v, nil
		},
		update: func(r *http.Request, id int) (any, *apiError) {
			if _, ok := s.app.ParametersView(id); !ok {
				return nil, notFound()
			}
			data, e := parseParameter(r)
			if e != nil {
				return nil, e
			}
			data["id"] = id
			if _, err := s.app.Parameters.UpdateByID(data); err != nil {
				return nil, internal(err)
			}
			v, _ := s.app.ParametersView(id)
			return v, nil
		},
		remove: func(id int) *apiError {
			found, err := s.app.DeleteParameter(id)
			if err != nil {
				return internal(err)
			}
			if !found {
				return notFound()
			}
			return nil
		},
	}
}
