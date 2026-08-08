package auth

import (
	"go-fiber-api/internal/role"
	"go-fiber-api/internal/user"

	"gorm.io/gorm"
)

type Repository interface {
	CreateUser(u *user.User) error
	FindByUsername(username string) (*user.User, error)
	FindByEmail(email string) (*user.User, error)
	FindByID(id uint) (*user.User, error)
	FindDefaultRole() (*role.Role, error)
}

type repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &repository{db: db}
}

func (r *repository) CreateUser(u *user.User) error {
	return r.db.Create(u).Error
}

func (r *repository) FindByUsername(username string) (*user.User, error) {
	var u user.User
	err := r.db.Preload("Role").Where("username = ?", username).First(&u).Error
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *repository) FindByEmail(email string) (*user.User, error) {
	var u user.User
	err := r.db.Preload("Role").Where("email = ?", email).First(&u).Error
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *repository) FindByID(id uint) (*user.User, error) {
	var u user.User
	err := r.db.Preload("Role").First(&u, id).Error
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *repository) FindDefaultRole() (*role.Role, error) {
	var ro role.Role
	err := r.db.Where("name = ?", "user").First(&ro).Error
	if err != nil {
		err = r.db.First(&ro).Error
		if err != nil {
			return nil, err
		}
	}
	return &ro, nil
}
