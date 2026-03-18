package models

type EntUser struct {
	Name     string `db:"name"`
	Email    string `db:"email"`
	Password []byte `db:"password_hash"`
}
