package userService

import (
	"context"
	"fmt"
	"github.com/sirupsen/logrus"
	"strconv"
	"task4/domain"
	"task4/internal/cache"
	"task4/internal/kafka"
	_ "task4/internal/kafka"
)

type UserService interface {
	CreateUser(ctx context.Context, user *domain.User) error
	GetAllUsers(ctx context.Context) ([]domain.User, error)
	GetUserByID(id string) (domain.User, error)
	UpdateUser(ctx context.Context, id, email, password string) (domain.User, error)
	DeleteUser(ctx context.Context, id string) error
}

type userService struct {
	repo       UserRepository
	userSender *kafka.UserSender
	cache      *cache.Service
}

func NewUserService(u UserRepository, us *kafka.UserSender, cache *cache.Service) UserService {
	return &userService{repo: u, userSender: us, cache: cache}
}

func (us *userService) CreateUser(ctx context.Context, user *domain.User) error {
	if err := us.repo.CreateUser(user); err != nil {
		return err
	}
	if err := us.userSender.Send(strconv.Itoa(user.ID), user.CreatedAt); err != nil {
		fmt.Printf("Kafka error %v\n", err)
	}
	us.cache.ClearUsers(ctx)
	return nil
}

func (us *userService) GetAllUsers(ctx context.Context) ([]domain.User, error) {
	users, err := us.cache.GetUsers(ctx)
	if err == nil && len(users) > 0 {
		logrus.Info("[users] Successfully retrieved users from Redis cache")
		return users, err
	}
	if err != nil {
		logrus.Warnf("[users] Cache unavailable or empty: %v", err)
	}

	usersDB, err := us.repo.GetAllUsers()
	if err != nil {
		logrus.Errorf("[users] Failed to fetch users from DB: %v", err)
		return nil, err
	}
	logrus.Info("[users] Retrieved from Postgres")

	us.cache.CacheUsers(ctx, usersDB)
	return usersDB, nil
}

func (us *userService) GetUserByID(id string) (domain.User, error) {
	return us.repo.GetUserByID(id)
}

func (us *userService) UpdateUser(ctx context.Context, id, email, password string) (domain.User, error) {
	existing, err := us.repo.GetUserByID(id)
	if err != nil {
		return domain.User{}, err
	}

	existing.Email = email
	existing.Password = password

	if err := us.repo.UpdateUser(existing); err != nil {
		return domain.User{}, err
	}
	us.cache.ClearUsers(ctx)
	return existing, nil
}

func (us *userService) DeleteUser(ctx context.Context, id string) error {
	us.cache.ClearUsers(ctx)
	return us.repo.DeleteUser(id)
}
