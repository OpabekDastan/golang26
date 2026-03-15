package repository

import (
	"database/sql"
	"fmt"
)

type User struct {
	ID        int    `json:"id"`
	Name      string `json:"name"`
	Email     string `json:"email"`
	Gender    string `json:"gender"`
	BirthDate string `json:"birth_date"`
}

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) GetUsers(limit int, offset int, name string, email string, orderBy string) ([]User, error) {

	query := `
	SELECT id, name, email, gender, birth_date
	FROM users
	WHERE 1=1
	`

	args := []interface{}{}
	argID := 1

	if name != "" {
		query += fmt.Sprintf(" AND name ILIKE $%d", argID)
		args = append(args, "%"+name+"%")
		argID++
	}

	if email != "" {
		query += fmt.Sprintf(" AND email ILIKE $%d", argID)
		args = append(args, "%"+email+"%")
		argID++
	}

	if orderBy == "" {
		orderBy = "id"
	}

	query += fmt.Sprintf(" ORDER BY %s", orderBy)

	query += fmt.Sprintf(" LIMIT $%d OFFSET $%d", argID, argID+1)

	args = append(args, limit, offset)

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var users []User

	for rows.Next() {

		var u User

		err := rows.Scan(
			&u.ID,
			&u.Name,
			&u.Email,
			&u.Gender,
			&u.BirthDate,
		)

		if err != nil {
			return nil, err
		}

		users = append(users, u)
	}

	return users, nil
}

func (r *Repository) GetCommonFriends(user1 int, user2 int) ([]User, error) {

	query := `
	SELECT u.id, u.name, u.email, u.gender, u.birth_date
	FROM user_friends f1
	JOIN user_friends f2 ON f1.friend_id = f2.friend_id
	JOIN users u ON u.id = f1.friend_id
	WHERE f1.user_id = $1
	AND f2.user_id = $2
	`

	rows, err := r.db.Query(query, user1, user2)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var users []User

	for rows.Next() {

		var u User

		err := rows.Scan(
			&u.ID,
			&u.Name,
			&u.Email,
			&u.Gender,
			&u.BirthDate,
		)

		if err != nil {
			return nil, err
		}

		users = append(users, u)
	}

	return users, nil
}
