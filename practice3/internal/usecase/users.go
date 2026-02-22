package usecase

import (
	"practice3/internal/repository"
	"practice3/pkg/modules"
)

type UserUsecase struct {
	repo repository.UserRepository
}

func NewUserUsecase(r repository.UserRepository) *UserUsecase {
	return &UserUsecase{repo: r}
}

func (u *UserUsecase) GetAll() ([]modules.User, error) {
	return u.repo.GetAll()
}

func (u *UserUsecase) GetByID(id int) (modules.User, error) {
	return u.repo.GetByID(id)
}

func (u *UserUsecase) Create(name string) (modules.User, error) {
	return u.repo.Create(name)
}

func (u *UserUsecase) Update(id int, name string) (modules.User, error) {
	return u.repo.Update(id, name)
}

func (u *UserUsecase) DeleteByID(id int) error {
	return u.repo.DeleteByID(id)
}
