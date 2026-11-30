package models

import "strconv"

type User struct {
	BaseEntity
	login        string
	passwordHash string
}

type UserView struct {
	ID    int    `json:"id"`
	Login string `json:"login"`
}

func NewUser(data Data) *User {
	return &User{
		BaseEntity:   BaseEntity{id: num(data, "id")},
		login:        str(data, "login"),
		passwordHash: str(data, "passwordHash"),
	}
}

func (u *User) Login() string        { return u.login }
func (u *User) PasswordHash() string { return u.passwordHash }

func (u *User) GetAsArray() Data {
	return Data{"id": u.id, "login": u.login, "passwordHash": u.passwordHash}
}

func (u *User) UpdateData(data Data) {
	u.login = str(data, "login")
	u.passwordHash = str(data, "passwordHash")
}

func (u *User) ToRow() []string {
	return []string{strconv.Itoa(u.id), u.login, u.passwordHash}
}

func (u *User) ToArray() UserView { return UserView{ID: u.id, Login: u.login} }
