package services

import (
	"context"
	"errors"
	"net/mail"
	"regexp"
	"unicode"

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
	// Format validations
	if _, err := mail.ParseAddress(email); err != nil {
		return nil, errors.New("invalid email format")
	}

	if len(password) < 6 || len(password) >= 15 {
		return nil, errors.New("password must be between 6 and 14 characters")
	}
	var hasUpper, hasLower, hasNumber, hasSymbol bool
	for _, char := range password {
		if unicode.IsUpper(char) {
			hasUpper = true
		} else if unicode.IsLower(char) {
			hasLower = true
		} else if unicode.IsNumber(char) {
			hasNumber = true
		} else if unicode.IsPunct(char) || unicode.IsSymbol(char) {
			hasSymbol = true
		}
	}
	if !hasUpper || !hasLower || !hasNumber || !hasSymbol {
		return nil, errors.New("password must contain at least 1 uppercase, 1 lowercase, 1 number, and 1 symbol")
	}

	if password != reenterPassword {
		level.Warn(s.logger).Log("msg", "registration failed", "err", "passwords do not match", "email", email)
		return nil, errors.New("passwords do not match")
	}

	if len(username) >= 15 {
		return nil, errors.New("username must be less than 15 characters")
	}
	usernameRegex := regexp.MustCompile(`^[a-zA-Z0-9]+$`)
	if !usernameRegex.MatchString(username) {
		return nil, errors.New("username cannot contain symbols")
	}

	if len(teamName) >= 15 {
		return nil, errors.New("team name must be less than 15 characters")
	}
	teamNameRegex := regexp.MustCompile(`^[a-zA-Z0-9\s]+$`)
	if !teamNameRegex.MatchString(teamName) {
		return nil, errors.New("team name cannot contain symbols")
	}

	// Uniqueness validations
	if _, err := s.repo.GetUserByEmail(ctx, email); err == nil {
		return nil, errors.New("email is already registered")
	} else if err.Error() != "user not found" {
		return nil, err
	}

	if _, err := s.repo.GetUserByUsername(ctx, username); err == nil {
		return nil, errors.New("username is already taken")
	} else if err.Error() != "user not found" {
		return nil, err
	}

	if _, err := s.repo.GetUserByTeamName(ctx, teamName); err == nil {
		return nil, errors.New("team name is already taken")
	} else if err.Error() != "user not found" {
		return nil, err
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
