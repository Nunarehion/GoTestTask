package models

import "time"

type DaoUser struct {
	ID        int `db:"id"`
	EntUser   `db:""`
	CreatedAt time.Time `db:"created_at"`
	UpdatedAt time.Time `db:"updated_at"`
}
