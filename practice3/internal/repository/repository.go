package repository

import "practice3/pkg/modules"

type UserRepository interface {
	GetAll() ([]modules.User, error)
}
