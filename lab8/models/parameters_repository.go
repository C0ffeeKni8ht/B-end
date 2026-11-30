package models

import (
	"database/sql"
	"errors"
)

type ParametersRepository struct {
	BaseRepository
}

func NewParametersRepository(db *sql.DB) *ParametersRepository {
	return &ParametersRepository{BaseRepository{db: db, table: "parameters"}}
}

func (r *ParametersRepository) Add(data Data) (int, error) {
	return insertedID(r.db.Exec("INSERT INTO parameters (name, units) VALUES (?, ?)",
		str(data, "name"), str(data, "units")))
}

func (r *ParametersRepository) All() []*Parameters {
	rows, err := r.db.Query("SELECT id, name, units FROM parameters ORDER BY id")
	check(err)
	defer rows.Close()

	result := []*Parameters{}
	for rows.Next() {
		var id int
		var name, units string
		check(rows.Scan(&id, &name, &units))
		result = append(result, NewParameters(Data{"id": id, "name": name, "units": units}))
	}
	check(rows.Err())
	return result
}

func (r *ParametersRepository) Get(id int) *Parameters {
	var name, units string
	err := r.db.QueryRow("SELECT name, units FROM parameters WHERE id = ?", id).Scan(&name, &units)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	check(err)
	return NewParameters(Data{"id": id, "name": name, "units": units})
}

func (r *ParametersRepository) FindByID(id int) Data {
	p := r.Get(id)
	if p == nil {
		return nil
	}
	return p.GetAsArray()
}

func (r *ParametersRepository) UpdateByID(data Data) (found bool, err error) {
	id := num(data, "id")
	res, err := r.db.Exec("UPDATE parameters SET name = ?, units = ? WHERE id = ?",
		str(data, "name"), str(data, "units"), id)
	return r.updated(res, err, id)
}

func (r *ParametersRepository) DisplayAll() {
	for _, p := range r.All() {
		p.DisplayData()
	}
}

func (r *ParametersRepository) Search(query string) []*Parameters {
	p := likePattern(query)
	rows, err := r.db.Query(`SELECT id, name, units FROM parameters
		WHERE name LIKE ? ESCAPE '!' OR units LIKE ? ESCAPE '!' ORDER BY id`, p, p)
	check(err)
	defer rows.Close()

	result := []*Parameters{}
	for rows.Next() {
		var id int
		var name, units string
		check(rows.Scan(&id, &name, &units))
		result = append(result, NewParameters(Data{"id": id, "name": name, "units": units}))
	}
	check(rows.Err())
	return result
}
