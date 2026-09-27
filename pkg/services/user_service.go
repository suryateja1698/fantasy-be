package services

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"net/mail"
	"os"
	"regexp"
	"time"
	"unicode"

	"github.com/go-kit/log"
	"github.com/go-kit/log/level"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	"github.com/suryateja1698/fantasy-be/pkg/models"
	"github.com/suryateja1698/fantasy-be/pkg/repositories"
)

// UserService describes the User service.
type UserService interface {
	RegisterUser(ctx context.Context, email, username, password, reenterPassword, country, teamName string) (*models.User, error)
	LoginUser(ctx context.Context, email, password string) (string, string, error)
	RefreshUser(ctx context.Context, refreshToken string) (string, string, error)
	LogoutUser(ctx context.Context, refreshToken string) error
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

func (s *userService) LoginUser(ctx context.Context, email, password string) (string, string, error) {
	user, err := s.repo.GetUserByEmail(ctx, email)
	if err != nil {
		if err.Error() == "user not found" {
			return "", "", errors.New("account not found")
		}
		return "", "", err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return "", "", errors.New("incorrect password")
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		return "", "", errors.New("internal server error")
	}

	// Generate Access Token (6 hours)
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id":  user.ID,
		"is_admin": user.IsAdmin,
		"exp":      time.Now().Add(6 * time.Hour).Unix(),
	})
	accessToken, err := token.SignedString([]byte(jwtSecret))
	if err != nil {
		level.Error(s.logger).Log("msg", "failed to sign token", "err", err)
		return "", "", err
	}

	// Generate Refresh Token
	b := make([]byte, 32)
	_, err = rand.Read(b)
	if err != nil {
		return "", "", err
	}
	refreshToken := base64.URLEncoding.EncodeToString(b)

	// Save Refresh Token (24 hours)
	session := &models.Session{
		UserID:       user.ID,
		RefreshToken: refreshToken,
		ExpiresAt:    time.Now().Add(24 * time.Hour),
	}
	if err := s.repo.CreateSession(ctx, session); err != nil {
		level.Error(s.logger).Log("msg", "failed to create session", "err", err)
		return "", "", err
	}

	return accessToken, refreshToken, nil
}

func (s *userService) RefreshUser(ctx context.Context, refreshToken string) (string, string, error) {
	session, err := s.repo.GetSessionByRefreshToken(ctx, refreshToken)
	if err != nil {
		return "", "", errors.New("invalid refresh token")
	}

	if session.ExpiresAt.Before(time.Now()) {
		s.repo.DeleteSession(ctx, refreshToken)
		return "", "", errors.New("refresh token expired")
	}

	// Delete old session
	if err := s.repo.DeleteSession(ctx, refreshToken); err != nil {
		return "", "", err
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		return "", "", errors.New("internal server error")
	}

	// Get user to fetch latest IsAdmin status
	user, err := s.repo.GetUserByID(ctx, session.UserID)
	if err != nil {
		return "", "", err
	}

	// Generate new Access Token (6 hours)
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id":  session.UserID,
		"is_admin": user.IsAdmin,
		"exp":      time.Now().Add(6 * time.Hour).Unix(),
	})
	newAccessToken, err := token.SignedString([]byte(jwtSecret))
	if err != nil {
		return "", "", err
	}

	// Generate new Refresh Token
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", "", err
	}
	newRefreshToken := base64.URLEncoding.EncodeToString(b)

	// Save new Refresh Token (24 hours)
	newSession := &models.Session{
		UserID:       session.UserID,
		RefreshToken: newRefreshToken,
		ExpiresAt:    time.Now().Add(24 * time.Hour),
	}
	if err := s.repo.CreateSession(ctx, newSession); err != nil {
		return "", "", err
	}

	return newAccessToken, newRefreshToken, nil
}

func (s *userService) LogoutUser(ctx context.Context, refreshToken string) error {
	if refreshToken == "" {
		return nil // Nothing to logout if no token
	}
	return s.repo.DeleteSession(ctx, refreshToken)
}
