package models

import (
	"database/sql"
	"errors"
	"strings"
)

type DBError struct{ Err error }

func (e DBError) Error() string { return "помилка бази даних: " + e.Err.Error() }
func (e DBError) Unwrap() error { return e.Err }

func check(err error) {
	if err != nil {
		panic(DBError{err})
	}
}

type BaseRepository struct {
	db    *sql.DB
	table string
}

func (r *BaseRepository) DeleteByID(id int) (found bool, err error) {
	res, err := r.db.Exec("DELETE FROM "+r.table+" WHERE id = ?", id)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n > 0, err
}

func (r *BaseRepository) exists(id int) (bool, error) {
	var one int
	err := r.db.QueryRow("SELECT 1 FROM "+r.table+" WHERE id = ?", id).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

func (r *BaseRepository) updated(res sql.Result, err error, id int) (found bool, e error) {
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return false, err
	}
	if n > 0 {
		return true, nil
	}
	return r.exists(id)
}

func insertedID(res sql.Result, err error) (int, error) {
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	return int(id), err
}

func likePattern(query string) string {
	r := strings.NewReplacer("!", "!!", "%", "!%", "_", "!_")
	return "%" + r.Replace(query) + "%"
}
