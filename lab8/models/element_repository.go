package models

import (
	"database/sql"
	"errors"
)

type ElementRepository struct {
	BaseRepository
}

func NewElementRepository(db *sql.DB) *ElementRepository {
	return &ElementRepository{BaseRepository{db: db, table: "elements"}}
}

const elementColumns = "id, name, syntax, example, category_id, COALESCE(photo, '')"

type rowScanner interface{ Scan(dest ...any) error }

func scanElement(s rowScanner) (*Element, error) {
	var id, categoryID int
	var name, syntax, example, photo string
	if err := s.Scan(&id, &name, &syntax, &example, &categoryID, &photo); err != nil {
		return nil, err
	}
	return NewElement(Data{
		"id": id, "name": name, "syntax": syntax,
		"example": example, "categoryId": categoryID, "photo": photo,
	}), nil
}

func (r *ElementRepository) Add(data Data) (int, error) {
	return insertedID(r.db.Exec(
		"INSERT INTO elements (name, syntax, example, category_id, photo) VALUES (?, ?, ?, ?, NULLIF(?, ''))",
		str(data, "name"), str(data, "syntax"), str(data, "example"),
		num(data, "categoryId"), str(data, "photo")))
}

func (r *ElementRepository) All() []*Element {
	rows, err := r.db.Query("SELECT " + elementColumns + " FROM elements ORDER BY id")
	check(err)
	defer rows.Close()

	result := []*Element{}
	for rows.Next() {
		e, err := scanElement(rows)
		check(err)
		result = append(result, e)
	}
	check(rows.Err())
	return result
}

func (r *ElementRepository) Get(id int) *Element {
	e, err := scanElement(r.db.QueryRow("SELECT "+elementColumns+" FROM elements WHERE id = ?", id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	check(err)
	return e
}

func (r *ElementRepository) FindByID(id int) Data {
	e := r.Get(id)
	if e == nil {
		return nil
	}
	return e.GetAsArray()
}

func (r *ElementRepository) UpdateByID(data Data) (found bool, err error) {
	id := num(data, "id")
	var res sql.Result
	if photo, ok := data["photo"].(string); ok {
		res, err = r.db.Exec(
			"UPDATE elements SET name = ?, syntax = ?, example = ?, category_id = ?, photo = NULLIF(?, '') WHERE id = ?",
			str(data, "name"), str(data, "syntax"), str(data, "example"), num(data, "categoryId"), photo, id)
	} else {
		res, err = r.db.Exec(
			"UPDATE elements SET name = ?, syntax = ?, example = ?, category_id = ? WHERE id = ?",
			str(data, "name"), str(data, "syntax"), str(data, "example"), num(data, "categoryId"), id)
	}
	return r.updated(res, err, id)
}

func (r *ElementRepository) DisplayAll(categories *CategoryRepository) {
	for _, e := range r.All() {
		e.DisplayData(categories)
	}
}

func (r *ElementRepository) Search(query string) []*Element {
	p := likePattern(query)
	rows, err := r.db.Query("SELECT "+elementColumns+` FROM elements
		WHERE name LIKE ? ESCAPE '!' OR syntax LIKE ? ESCAPE '!' OR example LIKE ? ESCAPE '!'
		OR category_id IN (SELECT id FROM categories WHERE name LIKE ? ESCAPE '!')
		ORDER BY id`, p, p, p, p)
	check(err)
	defer rows.Close()

	result := []*Element{}
	for rows.Next() {
		e, err := scanElement(rows)
		check(err)
		result = append(result, e)
	}
	check(rows.Err())
	return result
}
