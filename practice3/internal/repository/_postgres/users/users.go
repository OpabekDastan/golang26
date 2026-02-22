package users

import (
	"practice3/pkg/modules"

	"github.com/jmoiron/sqlx"
)

type UserRepo struct {
	db *sqlx.DB
}

func NewUserRepo(db *sqlx.DB) *UserRepo {
	return &UserRepo{db: db}
}

func (r *UserRepo) GetAll() ([]modules.User, error) {
	var users []modules.User

	query := `SELECT id, name FROM users`

	err := r.db.Select(&users, query)
	if err != nil {
		return nil, err
	}

	return users, nil
}
func (r *UserRepo) Create(name string) (modules.User, error) {
	var u modules.User

	query := `INSERT INTO users (name) VALUES ($1) RETURNING id, name`
	err := r.db.Get(&u, query, name)
	if err != nil {
		return modules.User{}, err
	}

	return u, nil
}

func (r *UserRepo) GetByID(id int) (modules.User, error) {
	var u modules.User
	query := `SELECT id, name FROM users WHERE id = $1`
	err := r.db.Get(&u, query, id)
	if err != nil {
		return modules.User{}, err
	}
	return u, nil
}

func (r *UserRepo) DeleteByID(id int) error {
	query := `DELETE FROM users WHERE id = $1`
	_, err := r.db.Exec(query, id)
	return err
}
func (r *UserRepo) Update(id int, name string) (modules.User, error) {
	var u modules.User
	query := `UPDATE users SET name=$1 WHERE id=$2 RETURNING id, name`
	err := r.db.Get(&u, query, name, id)
	if err != nil {
		return modules.User{}, err
	}
	return u, nil
}
