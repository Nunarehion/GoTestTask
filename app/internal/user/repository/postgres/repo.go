package postgres

import (
	"app/internal/user/models"

	"github.com/jmoiron/sqlx"
)

type UserRepo struct {
	db *sqlx.DB
}

func NewUserRepo(db *sqlx.DB) *UserRepo {
	return &UserRepo{db: db}
}

func (self *UserRepo) AddNewUser(user *models.EntUser) (int, error) {
	var id int
	stmt, err := self.db.PrepareNamed("INSERT INTO users (name, email, password_hash) VALUES (:name, :email, :password_hash) RETURNING id")
	err = stmt.QueryRow(user).Scan(&id)
	return id, err
}

func (self *UserRepo) GetUser(id int) (*models.DaoUser, error) {
	var user models.DaoUser
	err := self.db.Get(&user, "SELECT * FROM users WHERE id=$1", id)
	return &user, err
}

func (self *UserRepo) UpdateUserEmail(id int, email string) error {
	_, err := self.db.Exec("UPDATE users SET email=$1 WHERE id=$2", email, id)
	return err
}

func (self *UserRepo) SearchUserFromEmail(email string) (int, error) {
	var id int
	err := self.db.Get(&id, "SELECT id FROM users WHERE email=$1", email)
	return id, err
}
