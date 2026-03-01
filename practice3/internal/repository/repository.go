package repository

import "practice3/pkg/modules"

type UserRepository interface {
	GetAll() ([]modules.User, error)
	GetByID(id int) (modules.User, error)
	Create(name string) (modules.User, error)
	Update(id int, name string) (modules.User, error)
	DeleteByID(id int) error
}
