package models

import (
	"database/sql"
	"errors"
)

type UserRepository struct {
	BaseRepository
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{BaseRepository{db: db, table: "users"}}
}

func (r *UserRepository) FindByLogin(login string) *User {
	var id int
	var hash string
	err := r.db.QueryRow("SELECT id, password_hash FROM users WHERE login = ?", login).Scan(&id, &hash)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	check(err)
	return NewUser(Data{"id": id, "login": login, "passwordHash": hash})
}

func (r *UserRepository) Get(id int) *User {
	var login, hash string
	err := r.db.QueryRow("SELECT login, password_hash FROM users WHERE id = ?", id).Scan(&login, &hash)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	check(err)
	return NewUser(Data{"id": id, "login": login, "passwordHash": hash})
}

func (r *UserRepository) Create(login, plainPassword string) (*User, error) {
	hash, err := HashPassword(plainPassword)
	if err != nil {
		return nil, err
	}
	id, err := insertedID(r.db.Exec("INSERT INTO users (login, password_hash) VALUES (?, ?)", login, hash))
	if err != nil {
		return nil, err
	}
	return NewUser(Data{"id": id, "login": login, "passwordHash": hash}), nil
}
