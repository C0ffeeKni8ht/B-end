package models

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

const PhotoPrefix = "photos/"

var photoNameRe = regexp.MustCompile(`^photo_[0-9a-f]{24}\.(jpg|png|webp|gif)$`)

type UploadError string

func (e UploadError) Error() string { return string(e) }

var allowedImageTypes = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/webp": ".webp",
	"image/gif":  ".gif",
}

type FileUpload struct {
	dir     string
	maxSize int64
}

func NewFileUpload(dir string, maxSize int64) *FileUpload {
	return &FileUpload{dir: dir, maxSize: maxSize}
}

func (u *FileUpload) Upload(r *http.Request, field string) (string, error) {
	file, header, err := r.FormFile(field)
	if errors.Is(err, http.ErrMissingFile) {
		return "", nil
	}
	if err != nil {
		return "", UploadError("Не вдалося прочитати файл.")
	}
	defer file.Close()
	if header.Size == 0 {
		return "", nil
	}
	if header.Size > u.maxSize {
		return "", UploadError("Файл завеликий (максимум 2 МБ).")
	}

	head := make([]byte, 512)
	n, _ := io.ReadFull(file, head)
	ext, ok := allowedImageTypes[http.DetectContentType(head[:n])]
	if !ok {
		return "", UploadError("Дозволені лише зображення JPEG, PNG, WEBP чи GIF.")
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return "", err
	}

	rnd := make([]byte, 12)
	if _, err := rand.Read(rnd); err != nil {
		return "", err
	}
	name := "photo_" + hex.EncodeToString(rnd) + ext

	dst, err := os.OpenFile(filepath.Join(u.dir, name), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return "", err
	}
	if _, err := io.Copy(dst, file); err != nil {
		dst.Close()
		os.Remove(dst.Name())
		return "", err
	}
	return name, dst.Close()
}

func (u *FileUpload) PublicPath(name string) string { return PhotoPrefix + name }

func (u *FileUpload) name(path string) (string, bool) {
	name, found := strings.CutPrefix(path, PhotoPrefix)
	return name, found && photoNameRe.MatchString(name)
}

func (u *FileUpload) Exists(path string) bool {
	name, ok := u.name(path)
	if !ok {
		return false
	}
	_, err := os.Stat(filepath.Join(u.dir, name))
	return err == nil
}

func (u *FileUpload) Remove(path string) {
	if name, ok := u.name(path); ok {
		os.Remove(filepath.Join(u.dir, name))
	}
}

func (u *FileUpload) Resolve(path string) (string, bool) {
	name, ok := u.name(path)
	if !ok {
		return "", false
	}
	full := filepath.Join(u.dir, name)
	if _, err := os.Stat(full); err != nil {
		return "", false
	}
	return full, true
}
