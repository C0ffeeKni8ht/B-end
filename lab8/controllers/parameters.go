package controllers

import (
	"net/http"
	"strings"

	"lab8/models"
)

type parameterRequest struct {
	Name  string `json:"name"`
	Units string `json:"units"`
}

type ParameterController struct{ *Base }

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

func (c *ParameterController) Resource() Resource {
	return Resource{
		List: func(q string) any {
			if q != "" {
				return c.App.SearchParametersViews(q)
			}
			return c.App.ParametersViews()
		},
		Get: func(id int) (any, bool) {
			v, ok := c.App.ParametersView(id)
			return v, ok
		},
		Create: func(r *http.Request) (any, *apiError) {
			data, e := parseParameter(r)
			if e != nil {
				return nil, e
			}
			id, err := c.App.Parameters.Add(data)
			if err != nil {
				return nil, internal(err)
			}
			v, _ := c.App.ParametersView(id)
			return v, nil
		},
		Update: func(r *http.Request, id int) (any, *apiError) {
			if _, ok := c.App.ParametersView(id); !ok {
				return nil, notFound()
			}
			data, e := parseParameter(r)
			if e != nil {
				return nil, e
			}
			data["id"] = id
			if _, err := c.App.Parameters.UpdateByID(data); err != nil {
				return nil, internal(err)
			}
			v, _ := c.App.ParametersView(id)
			return v, nil
		},
		Remove: func(id int) *apiError {
			found, err := c.App.DeleteParameter(id)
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
