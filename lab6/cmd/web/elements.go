package main

import (
	"errors"
	"net/http"
	"strings"

	"lab6/models"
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

func toElementDTO(v models.ElementView) elementDTO {
	return elementDTO{
		ID: v.ID, Name: v.Name, Syntax: v.Syntax, Example: v.Example,
		CategoryID: v.CategoryID,
		Category:   models.CategoryView{ID: v.CategoryID, Name: v.Category},
		Photo:      v.Photo,
	}
}

func (s *server) parseElement(r *http.Request) (models.Data, *apiError) {
	var req elementRequest
	if e := readJSON(r, &req); e != nil {
		return nil, e
	}
	name := strings.TrimSpace(req.Name)
	syntax := strings.TrimSpace(req.Syntax)
	example := strings.TrimSpace(req.Example)

	for _, c := range []struct{ label, v string }{{"Назва", name}, {"Синтаксис", syntax}, {"Приклад", example}} {
		if msg := checkText(c.label, c.v, true); msg != "" {
			return nil, badRequest(msg)
		}
	}
	if s.app.Categories.FindByID(req.CategoryID) == nil {
		return nil, badRequest("Оберіть існуючу категорію.")
	}
	data := models.Data{
		"name": name, "syntax": syntax, "example": example, "categoryId": req.CategoryID,
	}
	if req.Photo != nil {
		photo := strings.TrimSpace(*req.Photo)
		if photo != "" && !s.upload.Exists(photo) {
			return nil, badRequest("Невірний шлях до зображення.")
		}
		data["photo"] = photo
	}
	return data, nil
}

func (s *server) handleUpload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", "POST")
		writeError(w, http.StatusMethodNotAllowed, "Метод не дозволений")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxBodySize)
	if err := r.ParseMultipartForm(1 << 20); err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			writeError(w, http.StatusRequestEntityTooLarge, "Файл завеликий (максимум 2 МБ).")
			return
		}
		writeError(w, http.StatusBadRequest, "Очікується multipart/form-data з полем photo")
		return
	}
	defer r.MultipartForm.RemoveAll()

	filename, err := s.upload.Upload(r, "photo")
	var ue models.UploadError
	switch {
	case errors.As(err, &ue):
		writeError(w, http.StatusBadRequest, string(ue))
	case err != nil:
		writeAPIError(w, internal(err))
	case filename == "":
		writeError(w, http.StatusBadRequest, "Файл не надіслано")
	default:
		writeJSON(w, http.StatusCreated, map[string]string{"path": s.upload.PublicPath(filename)})
	}
}

func (s *server) elementAPI() apiOps {
	one := func(id int) (any, bool) {
		v, ok := s.app.ElementView(id)
		if !ok {
			return nil, false
		}
		return toElementDTO(v), true
	}
	return apiOps{
		list: func() any {
			views := s.app.ElementViews()
			list := make([]elementDTO, 0, len(views))
			for _, v := range views {
				list = append(list, toElementDTO(v))
			}
			return list
		},
		get: one,

		// Крок 2: JSON-запис; фото — це шлях, отриманий на кроці 1.
		create: func(r *http.Request) (any, *apiError) {
			data, e := s.parseElement(r)
			if e != nil {
				return nil, e
			}
			id, err := s.app.Elements.Add(data)
			if err != nil {
				return nil, internal(err)
			}
			v, _ := one(id)
			return v, nil
		},

		update: func(r *http.Request, id int) (any, *apiError) {
			old := s.app.Elements.Get(id)
			if old == nil {
				return nil, notFound()
			}
			oldPhoto := old.Photo()
			data, e := s.parseElement(r)
			if e != nil {
				return nil, e
			}
			data["id"] = id
			if _, err := s.app.Elements.UpdateByID(data); err != nil {
				return nil, internal(err)
			}
			if p, ok := data["photo"].(string); ok && p != oldPhoto {
				s.upload.Remove(oldPhoto)
			}
			v, _ := one(id)
			return v, nil
		},

		remove: func(id int) *apiError {
			e := s.app.Elements.Get(id)
			if e == nil {
				return notFound()
			}
			photo := e.Photo()
			if _, err := s.app.DeleteElement(id); err != nil {
				return internal(err)
			}
			s.upload.Remove(photo)
			return nil
		},
	}
}
