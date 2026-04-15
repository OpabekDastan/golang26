package repo

import (
	"practice7/internal/entity"

	"gorm.io/gorm"
)

type UserRepo struct {
	Db *gorm.DB
}

func (r *UserRepo) CreateUser(u *entity.User) error {
	return r.Db.Create(u).Error
}

func (r *UserRepo) GetByUsername(name string) (*entity.User, error) {
	var u entity.User
	err := r.Db.Where("username = ?", name).First(&u).Error
	return &u, err
}

func (r *UserRepo) GetByID(id string) (*entity.User, error) {
	var u entity.User
	err := r.Db.Where("id = ?", id).First(&u).Error
	return &u, err
}

func (r *UserRepo) UpdateRole(id, role string) error {
	return r.Db.Model(&entity.User{}).Where("id = ?", id).Update("role", role).Error
}
