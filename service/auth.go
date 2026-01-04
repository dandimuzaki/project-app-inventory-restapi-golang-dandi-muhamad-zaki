package service

import (
	"errors"

	"github.com/project-app-inventory-restapi-golang/dto"
	"github.com/project-app-inventory-restapi-golang/model"
	"github.com/project-app-inventory-restapi-golang/repository"
	"github.com/project-app-inventory-restapi-golang/utils"
	"go.uber.org/zap"
)

type AuthService interface {
	Login(email, password string) (*dto.AuthResponse, error)
	Register(data dto.RegisterRequest) (*dto.AuthResponse, error)
	ValidateToken(token string) (*int, error)
	Logout(token string) error
}

type authService struct {
	Repo repository.Repository
	Logger *zap.Logger
}

func NewAuthService(repo repository.Repository, log *zap.Logger) AuthService {
	return &authService{
		Repo: repo,
		Logger: log,
	}
}

func (s *authService) Login(email, password string) (*dto.AuthResponse, error) {
	// Find user by email
	user, err := s.Repo.UserRepo.FindByEmail(email)
	if err == utils.ErrNotFound("user") {
		s.Logger.Error("User not found: ", zap.Error(err))
		return nil, err
	}

	if err != nil {
		s.Logger.Error("Error find user by email: ", zap.Error(err))
		return nil, err
	}

	// Check password
	if !utils.CheckPassword(password, *user.Password) {
		s.Logger.Error("Incorrect password: ", zap.Error(err))
		return nil, errors.New("incorrect password")
	}

	// Record session
	token, err := s.Repo.SessionRepo.Create(user.ID)
	if err != nil {
		s.Logger.Error("Error create token: ", zap.Error(err))
		return nil, errors.New("token error")
	}
	
	res := dto.AuthResponse{
		Name: user.Name,
		Email: user.Email,
		Role: user.Role,
		Token: token,
	}

	return &res, nil
}

func (s *authService) Register(data dto.RegisterRequest) (*dto.AuthResponse, error) {
	// Check if email is registered
	user, err := s.Repo.UserRepo.FindByEmail(data.Email)
	if user != nil {
		return nil, errors.New("user already registered")
	}

	// Hash password
	passwordHashed := utils.HashPassword(data.Password)
	newUser := model.User{
		Name: data.Name,
		Email: data.Email,
		Password: &passwordHashed,
		Role: "staff",
	}
	
	// Execute create user
	user, err = s.Repo.UserRepo.Create(&newUser)
	if err != nil {
		s.Logger.Error("Error create user service: ", zap.Error(err))
		return nil, err
	}

	// Record session
	token, err := s.Repo.SessionRepo.Create(user.ID)
	res := dto.AuthResponse{
		Name: user.Name,
		Email: user.Email,
		Role: user.Role,
		Token: token,
	}

	return &res, nil
}

func (s *authService) ValidateToken(token string) (*int, error) {
	// Validate token to authorize user
	userID, err := s.Repo.SessionRepo.ValidateToken(token)
	if err != nil {
		s.Logger.Error("Error validate token service: ", zap.Error(err))
		return nil, err
	}

	return userID, nil
}

func (s *authService) Logout(token string) error {
	err := s.Repo.SessionRepo.Revoke(token)
	if err != nil {
		s.Logger.Error("Error logout service: ", zap.Error(err))
		return err
	}
	return nil
}