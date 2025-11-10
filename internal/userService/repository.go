package userService

import (
	"gorm.io/gorm"
	"task4/domain"
)

// work update
type UserRepository interface {
	CreateUser(user *domain.User) error
	GetAllUsers() ([]domain.User, error)
	GetUserByID(id string) (domain.User, error)
	UpdateUser(user domain.User) error
	DeleteUser(id string) error
}

type userRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) UserRepository {
	return &userRepository{db: db}
}

func (u *userRepository) CreateUser(user *domain.User) error {
	return u.db.Create(&user).Error
}

func (u *userRepository) GetAllUsers() ([]domain.User, error) {
	var users []domain.User
	err := u.db.Find(&users).Error
	return users, err
}

func (u *userRepository) GetUserByID(id string) (domain.User, error) {
	var user domain.User
	err := u.db.First(&user, "id = ?", id).Error
	return user, err
}

func (u *userRepository) UpdateUser(user domain.User) error {
	return u.db.Save(&user).Error
}

func (u *userRepository) DeleteUser(id string) error {
	return u.db.Delete(&domain.User{}, "id = ?", id).Error
}
