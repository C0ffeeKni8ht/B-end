package models

import (
	"database/sql"
	"errors"
)

type CategoryRepository struct {
	BaseRepository
}

func NewCategoryRepository(db *sql.DB) *CategoryRepository {
	return &CategoryRepository{BaseRepository{db: db, table: "categories"}}
}

func (r *CategoryRepository) Add(data Data) (int, error) {
	return insertedID(r.db.Exec("INSERT INTO categories (name) VALUES (?)", str(data, "name")))
}

func (r *CategoryRepository) All() []*Category {
	rows, err := r.db.Query("SELECT id, name FROM categories ORDER BY id")
	check(err)
	defer rows.Close()

	result := []*Category{}
	for rows.Next() {
		var id int
		var name string
		check(rows.Scan(&id, &name))
		result = append(result, NewCategory(Data{"id": id, "name": name}))
	}
	check(rows.Err())
	return result
}

func (r *CategoryRepository) Get(id int) *Category {
	var name string
	err := r.db.QueryRow("SELECT name FROM categories WHERE id = ?", id).Scan(&name)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	check(err)
	return NewCategory(Data{"id": id, "name": name})
}

func (r *CategoryRepository) FindByID(id int) Data {
	c := r.Get(id)
	if c == nil {
		return nil
	}
	return c.GetAsArray()
}

func (r *CategoryRepository) UpdateByID(data Data) (found bool, err error) {
	id := num(data, "id")
	res, err := r.db.Exec("UPDATE categories SET name = ? WHERE id = ?", str(data, "name"), id)
	return r.updated(res, err, id)
}

func (r *CategoryRepository) DisplayAll() {
	for _, c := range r.All() {
		c.DisplayData()
	}
}

func (r *CategoryRepository) Search(query string) []*Category {
	rows, err := r.db.Query("SELECT id, name FROM categories WHERE name LIKE ? ESCAPE '!' ORDER BY id",
		likePattern(query))
	check(err)
	defer rows.Close()

	result := []*Category{}
	for rows.Next() {
		var id int
		var name string
		check(rows.Scan(&id, &name))
		result = append(result, NewCategory(Data{"id": id, "name": name}))
	}
	check(rows.Err())
	return result
}
