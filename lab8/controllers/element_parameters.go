package controllers

import (
	"net/http"
	"strings"

	"lab8/models"
)

type linkRequest struct {
	ElementID   int    `json:"elementId"`
	ParameterID int    `json:"parameterId"`
	Value       string `json:"value"`
}

type linkDTO struct {
	ID          int    `json:"id"`
	ElementID   int    `json:"elementId"`
	ParameterID int    `json:"parameterId"`
	Value       string `json:"value"`
	Element     string `json:"element"`
	Parameter   string `json:"parameter"`
	Units       string `json:"units"`
}

type ElementParameterController struct{ *Base }

func (c *ElementParameterController) dto(l models.ElementParametersView) linkDTO {
	d := linkDTO{ID: l.ID, ElementID: l.ElementID, ParameterID: l.ParameterID, Value: l.Value}
	if e, ok := c.App.ElementView(l.ElementID); ok {
		d.Element = e.Name
	}
	if p, ok := c.App.ParametersView(l.ParameterID); ok {
		d.Parameter, d.Units = p.Name, p.Units
	}
	return d
}

func (c *ElementParameterController) parse(r *http.Request) (models.Data, *apiError) {
	var req linkRequest
	if e := readJSON(r, &req); e != nil {
		return nil, e
	}
	value := strings.TrimSpace(req.Value)
	if c.App.Elements.Get(req.ElementID) == nil {
		return nil, badRequest("Оберіть існуючий елемент.")
	}
	if c.App.Parameters.Get(req.ParameterID) == nil {
		return nil, badRequest("Оберіть існуючий параметр.")
	}
	if msg := checkText("Значення", value, true); msg != "" {
		return nil, badRequest(msg)
	}
	return models.Data{"elementId": req.ElementID, "parameterId": req.ParameterID, "value": value}, nil
}

func (c *ElementParameterController) Resource() Resource {
	one := func(id int) (any, bool) {
		l, ok := c.App.ElementParametersView(id)
		if !ok {
			return nil, false
		}
		return c.dto(l), true
	}
	return Resource{
		List: func(q string) any {
			var views []models.ElementParametersView
			if q != "" {
				views = c.App.SearchElementParametersViews(q)
			} else {
				views = c.App.ElementParametersViews()
			}
			list := make([]linkDTO, 0, len(views))
			for _, l := range views {
				list = append(list, c.dto(l))
			}
			return list
		},
		Get: one,
		Create: func(r *http.Request) (any, *apiError) {
			data, e := c.parse(r)
			if e != nil {
				return nil, e
			}
			id, err := c.App.ElementParameters.Add(data)
			if err != nil {
				return nil, internal(err)
			}
			v, _ := one(id)
			return v, nil
		},
		Update: func(r *http.Request, id int) (any, *apiError) {
			if _, ok := one(id); !ok {
				return nil, notFound()
			}
			data, e := c.parse(r)
			if e != nil {
				return nil, e
			}
			data["id"] = id
			if _, err := c.App.ElementParameters.UpdateByID(data); err != nil {
				return nil, internal(err)
			}
			v, _ := one(id)
			return v, nil
		},
		Remove: func(id int) *apiError {
			found, err := c.App.ElementParameters.DeleteByID(id)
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
