package controllers

import (
	"net/http"
	"strings"

	"lab8/models"
)

type elementRequest struct {
	Name       string  `json:"name"`
	Syntax     string  `json:"syntax"`
	Example    string  `json:"example"`
	CategoryID int     `json:"categoryId"`
	Photo      *string `json:"photo"`
}

type elementDTO struct {
	ID         int                 `json:"id"`
	Name       string              `json:"name"`
	Syntax     string              `json:"syntax"`
	Example    string              `json:"example"`
	CategoryID int                 `json:"categoryId"`
	Category   models.CategoryView `json:"category"`
	Photo      string              `json:"photo"`
}

type ElementController struct{ *Base }

func toElementDTO(v models.ElementView) elementDTO {
	return elementDTO{
		ID: v.ID, Name: v.Name, Syntax: v.Syntax, Example: v.Example,
		CategoryID: v.CategoryID,
		Category:   models.CategoryView{ID: v.CategoryID, Name: v.Category},
		Photo:      v.Photo,
	}
}

func (c *ElementController) parse(r *http.Request) (models.Data, *apiError) {
	var req elementRequest
	if e := readJSON(r, &req); e != nil {
		return nil, e
	}
	name := strings.TrimSpace(req.Name)
	syntax := strings.TrimSpace(req.Syntax)
	example := strings.TrimSpace(req.Example)
	for _, f := range []struct{ label, v string }{{"Назва", name}, {"Синтаксис", syntax}, {"Приклад", example}} {
		if msg := checkText(f.label, f.v, true); msg != "" {
			return nil, badRequest(msg)
		}
	}
	if c.App.Categories.FindByID(req.CategoryID) == nil {
		return nil, badRequest("Оберіть існуючу категорію.")
	}
	data := models.Data{"name": name, "syntax": syntax, "example": example, "categoryId": req.CategoryID}
	if req.Photo != nil {
		photo := strings.TrimSpace(*req.Photo)
		if photo != "" && !c.Upload.Exists(photo) {
			return nil, badRequest("Невірний шлях до зображення.")
		}
		data["photo"] = photo
	}
	return data, nil
}

func (c *ElementController) Resource() Resource {
	one := func(id int) (any, bool) {
		v, ok := c.App.ElementView(id)
		if !ok {
			return nil, false
		}
		return toElementDTO(v), true
	}
	return Resource{
		List: func(q string) any {
			var views []models.ElementView
			if q != "" {
				views = c.App.SearchElementViews(q)
			} else {
				views = c.App.ElementViews()
			}
			list := make([]elementDTO, 0, len(views))
			for _, v := range views {
				list = append(list, toElementDTO(v))
			}
			return list
		},
		Get: one,
		Create: func(r *http.Request) (any, *apiError) {
			data, e := c.parse(r)
			if e != nil {
				return nil, e
			}
			id, err := c.App.Elements.Add(data)
			if err != nil {
				return nil, internal(err)
			}
			v, _ := one(id)
			return v, nil
		},
		Update: func(r *http.Request, id int) (any, *apiError) {
			old := c.App.Elements.Get(id)
			if old == nil {
				return nil, notFound()
			}
			oldPhoto := old.Photo()
			data, e := c.parse(r)
			if e != nil {
				return nil, e
			}
			data["id"] = id
			if _, err := c.App.Elements.UpdateByID(data); err != nil {
				return nil, internal(err)
			}
			if p, ok := data["photo"].(string); ok && p != oldPhoto {
				c.Upload.Remove(oldPhoto)
			}
			v, _ := one(id)
			return v, nil
		},
		Remove: func(id int) *apiError {
			e := c.App.Elements.Get(id)
			if e == nil {
				return notFound()
			}
			photo := e.Photo()
			if _, err := c.App.DeleteElement(id); err != nil {
				return internal(err)
			}
			c.Upload.Remove(photo)
			return nil
		},
	}
}
