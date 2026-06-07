package service

import (
	"fmt"

	"github.com/alexey/rubank/internal/security"
	"github.com/alexey/rubank/internal/models"
	"github.com/alexey/rubank/internal/repository"
	"github.com/sirupsen/logrus"
)

type AuthService struct {
	users     *repository.UserRepository
	jwtSecret string
}

func NewAuthService(users *repository.UserRepository, jwtSecret string) *AuthService {
	return &AuthService{users: users, jwtSecret: jwtSecret}
}

func (s *AuthService) Register(req *models.RegisterRequest) (*models.User, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}

	exists, err := s.users.ExistsByEmail(req.Email)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, fmt.Errorf("%w: email already registered", models.ErrConflict)
	}

	exists, err = s.users.ExistsByUsername(req.Username)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, fmt.Errorf("%w: username already taken", models.ErrConflict)
	}

	hash, err := security.HashPassword(req.Password)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}

	user := &models.User{
		Email:        req.Email,
		Username:     req.Username,
		PasswordHash: hash,
	}
	if err = s.users.Create(user); err != nil {
		return nil, err
	}

	logrus.WithField("user_id", user.ID).Info("user registered")
	return user, nil
}

func (s *AuthService) Login(req *models.LoginRequest) (string, error) {
	if err := req.Validate(); err != nil {
		return "", err
	}

	user, err := s.users.GetByEmail(req.Email)
	if err != nil {
		return "", fmt.Errorf("%w: invalid credentials", models.ErrForbidden)
	}

	if err = security.CheckPassword(user.PasswordHash, req.Password); err != nil {
		return "", fmt.Errorf("%w: invalid credentials", models.ErrForbidden)
	}

	token, err := security.GenerateJWT(user.ID, s.jwtSecret)
	if err != nil {
		return "", fmt.Errorf("generate token: %w", err)
	}

	logrus.WithField("user_id", user.ID).Info("user logged in")
	return token, nil
}
