package models

import (
	"database/sql"
	"errors"
)

type ElementParametersRepository struct {
	BaseRepository
}

func NewElementParametersRepository(db *sql.DB) *ElementParametersRepository {
	return &ElementParametersRepository{BaseRepository{db: db, table: "element_parameters"}}
}

func (r *ElementParametersRepository) Add(data Data) (int, error) {
	return insertedID(r.db.Exec(
		"INSERT INTO element_parameters (element_id, parameter_id, value) VALUES (?, ?, ?)",
		num(data, "elementId"), num(data, "parameterId"), str(data, "value")))
}

func (r *ElementParametersRepository) All() []*ElementParameters {
	rows, err := r.db.Query("SELECT id, element_id, parameter_id, value FROM element_parameters ORDER BY id")
	check(err)
	defer rows.Close()

	result := []*ElementParameters{}
	for rows.Next() {
		var id, elementID, parameterID int
		var value string
		check(rows.Scan(&id, &elementID, &parameterID, &value))
		result = append(result, NewElementParameters(Data{
			"id": id, "elementId": elementID, "parameterId": parameterID, "value": value,
		}))
	}
	check(rows.Err())
	return result
}

func (r *ElementParametersRepository) Get(id int) *ElementParameters {
	var elementID, parameterID int
	var value string
	err := r.db.QueryRow("SELECT element_id, parameter_id, value FROM element_parameters WHERE id = ?", id).
		Scan(&elementID, &parameterID, &value)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	check(err)
	return NewElementParameters(Data{
		"id": id, "elementId": elementID, "parameterId": parameterID, "value": value,
	})
}

func (r *ElementParametersRepository) FindByID(id int) Data {
	ep := r.Get(id)
	if ep == nil {
		return nil
	}
	return ep.GetAsArray()
}

func (r *ElementParametersRepository) UpdateByID(data Data) (found bool, err error) {
	id := num(data, "id")
	res, err := r.db.Exec(
		"UPDATE element_parameters SET element_id = ?, parameter_id = ?, value = ? WHERE id = ?",
		num(data, "elementId"), num(data, "parameterId"), str(data, "value"), id)
	return r.updated(res, err, id)
}

func (r *ElementParametersRepository) DisplayAll(elements *ElementRepository, parameters *ParametersRepository) {
	for _, ep := range r.All() {
		ep.DisplayData(elements, parameters)
	}
}

func (r *ElementParametersRepository) DeleteByElementID(elementID int) (int, error) {
	return affected(r.db.Exec("DELETE FROM element_parameters WHERE element_id = ?", elementID))
}

func (r *ElementParametersRepository) DeleteByParameterID(parameterID int) (int, error) {
	return affected(r.db.Exec("DELETE FROM element_parameters WHERE parameter_id = ?", parameterID))
}

func affected(res sql.Result, err error) (int, error) {
	if err != nil {
		return 0, err
	}
	n, err := res.RowsAffected()
	return int(n), err
}

func (r *ElementParametersRepository) Search(query string) []*ElementParameters {
	p := likePattern(query)
	rows, err := r.db.Query(`SELECT id, element_id, parameter_id, value FROM element_parameters
		WHERE value LIKE ? ESCAPE '!'
		OR element_id IN (SELECT id FROM elements WHERE name LIKE ? ESCAPE '!')
		OR parameter_id IN (SELECT id FROM parameters WHERE name LIKE ? ESCAPE '!')
		ORDER BY id`, p, p, p)
	check(err)
	defer rows.Close()

	result := []*ElementParameters{}
	for rows.Next() {
		var id, elementID, parameterID int
		var value string
		check(rows.Scan(&id, &elementID, &parameterID, &value))
		result = append(result, NewElementParameters(Data{
			"id": id, "elementId": elementID, "parameterId": parameterID, "value": value,
		}))
	}
	check(rows.Err())
	return result
}
