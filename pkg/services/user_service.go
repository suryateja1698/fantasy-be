package services

import (
	"context"
	"errors"

	"github.com/go-kit/log"
	"github.com/go-kit/log/level"
	"golang.org/x/crypto/bcrypt"

	"github.com/suryateja1698/fantasy-be/pkg/models"
	"github.com/suryateja1698/fantasy-be/pkg/repositories"
)

// UserService describes the User service.
type UserService interface {
	RegisterUser(ctx context.Context, email, username, password, reenterPassword, country, teamName string) (*models.User, error)
	GetUser(ctx context.Context, id uint) (*models.User, error)
}

type userService struct {
	repo   repositories.UserRepository
	logger log.Logger
}

// NewUserService creates a new user service.
func NewUserService(repo repositories.UserRepository, logger log.Logger) UserService {
	return &userService{
		repo:   repo,
		logger: logger,
	}
}

func (s *userService) RegisterUser(ctx context.Context, email, username, password, reenterPassword, country, teamName string) (*models.User, error) {
	if password != reenterPassword {
		level.Warn(s.logger).Log("msg", "registration failed", "err", "passwords do not match", "email", email)
		return nil, errors.New("passwords do not match")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		level.Error(s.logger).Log("msg", "failed to hash password", "err", err)
		return nil, err
	}

	user := &models.User{
		Email:    email,
		Username: username,
		Password: string(hashedPassword),
		Country:  country,
		TeamName: teamName,
		IsAdmin:  false,
	}

	if err := s.repo.CreateUser(ctx, user); err != nil {
		level.Error(s.logger).Log("msg", "failed to create user in db", "err", err, "email", email)
		return nil, err
	}

	level.Info(s.logger).Log("msg", "user registered successfully", "email", email)
	return user, nil
}

func (s *userService) GetUser(ctx context.Context, id uint) (*models.User, error) {
	return s.repo.GetUserByID(ctx, id)
}
