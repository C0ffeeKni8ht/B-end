package models

import (
	"fmt"
	"strconv"
)

type Element struct {
	BaseEntity
	name       string
	syntax     string
	example    string
	categoryID int
	photo      string // ім'я файлу в photos/ (порожнє, якщо фото немає)
}

type ElementView struct {
	ID         int    `json:"id"`
	Name       string `json:"name"`
	CategoryID int    `json:"categoryId,string"`
	Syntax     string `json:"syntax"`
	Example    string `json:"example"`
	Photo      string `json:"photo,omitempty"`
	Category   string `json:"-"`
}

func NewElement(data Data) *Element {
	return &Element{
		BaseEntity: BaseEntity{id: num(data, "id")},
		name:       str(data, "name"),
		syntax:     str(data, "syntax"),
		example:    str(data, "example"),
		categoryID: num(data, "categoryId"),
		photo:      str(data, "photo"),
	}
}

func (e *Element) Photo() string { return e.photo }

func (e *Element) GetAsArray() Data {
	return Data{
		"id":         e.id,
		"name":       e.name,
		"syntax":     e.syntax,
		"example":    e.example,
		"categoryId": e.categoryID,
		"photo":      e.photo,
	}
}

func (e *Element) UpdateData(data Data) {
	e.name = str(data, "name")
	e.syntax = str(data, "syntax")
	e.example = str(data, "example")
	e.categoryID = num(data, "categoryId")
	// фото змінюємо лише якщо ключ передано, інакше Update із лаб. № 4
	// (без photo) стирав би зображення
	if p, ok := data["photo"].(string); ok {
		e.photo = p
	}
}

func (e *Element) ToRow() []string {
	return []string{
		strconv.Itoa(e.id), e.name, e.syntax, e.example, strconv.Itoa(e.categoryID), e.photo,
	}
}

func (e *Element) ToArray(categories *CategoryRepository) ElementView {
	categoryName := "—"
	if cat := categories.FindByID(e.categoryID); cat != nil {
		categoryName = str(cat, "name")
	}
	return ElementView{
		ID:         e.id,
		Name:       e.name,
		Syntax:     e.syntax,
		Example:    e.example,
		CategoryID: e.categoryID,
		Photo:      e.photo,
		Category:   categoryName,
	}
}

func (e *Element) DisplayData(categories *CategoryRepository) {
	v := e.ToArray(categories)
	fmt.Printf("%d. %s. Синтаксис: %s. Приклад: %s, Категорія: %s\n",
		v.ID, v.Name, v.Syntax, v.Example, v.Category)
}
