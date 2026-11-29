package main

import (
	"net/http"
	"strings"

	"lab7/models"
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

func (s *server) linkDTO(l models.ElementParametersView) linkDTO {
	dto := linkDTO{ID: l.ID, ElementID: l.ElementID, ParameterID: l.ParameterID, Value: l.Value}
	if e, ok := s.app.ElementView(l.ElementID); ok {
		dto.Element = e.Name
	}
	if p, ok := s.app.ParametersView(l.ParameterID); ok {
		dto.Parameter, dto.Units = p.Name, p.Units
	}
	return dto
}

func (s *server) parseLink(r *http.Request) (models.Data, *apiError) {
	var req linkRequest
	if e := readJSON(r, &req); e != nil {
		return nil, e
	}
	value := strings.TrimSpace(req.Value)
	if s.app.Elements.Get(req.ElementID) == nil {
		return nil, badRequest("Оберіть існуючий елемент.")
	}
	if s.app.Parameters.Get(req.ParameterID) == nil {
		return nil, badRequest("Оберіть існуючий параметр.")
	}
	if msg := checkText("Значення", value, true); msg != "" {
		return nil, badRequest(msg)
	}
	return models.Data{"elementId": req.ElementID, "parameterId": req.ParameterID, "value": value}, nil
}

func (s *server) linkAPI() apiOps {
	one := func(id int) (any, bool) {
		l, ok := s.app.ElementParametersView(id)
		if !ok {
			return nil, false
		}
		return s.linkDTO(l), true
	}
	return apiOps{
		list: func() any {
			views := s.app.ElementParametersViews()
			list := make([]linkDTO, 0, len(views))
			for _, l := range views {
				list = append(list, s.linkDTO(l))
			}
			return list
		},
		get: one,
		create: func(r *http.Request) (any, *apiError) {
			data, e := s.parseLink(r)
			if e != nil {
				return nil, e
			}
			id, err := s.app.ElementParameters.Add(data)
			if err != nil {
				return nil, internal(err)
			}
			v, _ := one(id)
			return v, nil
		},
		update: func(r *http.Request, id int) (any, *apiError) {
			if _, ok := one(id); !ok {
				return nil, notFound()
			}
			data, e := s.parseLink(r)
			if e != nil {
				return nil, e
			}
			data["id"] = id
			if _, err := s.app.ElementParameters.UpdateByID(data); err != nil {
				return nil, internal(err)
			}
			v, _ := one(id)
			return v, nil
		},
		remove: func(id int) *apiError {
			found, err := s.app.ElementParameters.DeleteByID(id)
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
