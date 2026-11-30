package controllers

import (
	"net/http"
	"strings"

	"lab8/models"
)

type categoryRequest struct {
	Name string `json:"name"`
}

type CategoryController struct{ *Base }

func (c *CategoryController) view(id int) (models.CategoryView, bool) {
	for _, v := range c.App.CategoryViews() {
		if v.ID == id {
			return v, true
		}
	}
	return models.CategoryView{}, false
}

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

func (c *CategoryController) Resource() Resource {
	return Resource{
		List: func(q string) any {
			if q != "" {
				return c.App.SearchCategoryViews(q)
			}
			return c.App.CategoryViews()
		},
		Get: func(id int) (any, bool) {
			v, ok := c.view(id)
			return v, ok
		},
		Create: func(r *http.Request) (any, *apiError) {
			data, e := parseCategory(r)
			if e != nil {
				return nil, e
			}
			id, err := c.App.Categories.Add(data)
			if err != nil {
				return nil, internal(err)
			}
			v, _ := c.view(id)
			return v, nil
		},
		Update: func(r *http.Request, id int) (any, *apiError) {
			if _, ok := c.view(id); !ok {
				return nil, notFound()
			}
			data, e := parseCategory(r)
			if e != nil {
				return nil, e
			}
			data["id"] = id
			if _, err := c.App.Categories.UpdateByID(data); err != nil {
				return nil, internal(err)
			}
			v, _ := c.view(id)
			return v, nil
		},
		Remove: func(id int) *apiError {
			if _, ok := c.view(id); !ok {
				return notFound()
			}
			for _, el := range c.App.ElementViews() {
				if el.CategoryID == id {
					return &apiError{http.StatusConflict, "Не можна видалити категорію, у якій є елементи."}
				}
			}
			if _, err := c.App.Categories.DeleteByID(id); err != nil {
				return internal(err)
			}
			return nil
		},
	}
}
