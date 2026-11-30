package controllers

import (
	"errors"
	"net/http"

	"lab8/core"
	"lab8/models"
)

type FileController struct{ *Base }

func (c *FileController) Store(w http.ResponseWriter, r *http.Request, _ core.Params) {
	if err := r.ParseMultipartForm(1 << 20); err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			core.WriteError(w, http.StatusRequestEntityTooLarge, "Файл завеликий (максимум 2 МБ).")
			return
		}
		core.WriteError(w, http.StatusBadRequest, "Очікується multipart/form-data з полем photo")
		return
	}
	defer r.MultipartForm.RemoveAll()

	filename, err := c.Upload.Upload(r, "photo")
	var ue models.UploadError
	switch {
	case errors.As(err, &ue):
		core.WriteError(w, http.StatusBadRequest, string(ue))
	case err != nil:
		writeAPIError(w, internal(err))
	case filename == "":
		core.WriteError(w, http.StatusBadRequest, "Файл не надіслано")
	default:
		core.WriteJSON(w, http.StatusCreated, map[string]string{"path": c.Upload.PublicPath(filename)})
	}
}
