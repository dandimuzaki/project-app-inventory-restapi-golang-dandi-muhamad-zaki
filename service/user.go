package service

import (
	"errors"

	"github.com/project-app-inventory-restapi-golang/dto"
	"github.com/project-app-inventory-restapi-golang/model"
	"github.com/project-app-inventory-restapi-golang/repository"
	"github.com/project-app-inventory-restapi-golang/utils"
	"go.uber.org/zap"
)

type UserService interface {
	GetAll(q dto.UserQuery) ([]model.User, *dto.Pagination, error)
	GetByID(id int) (model.User, error)
	Create(data dto.UserRequest) error
	Update(id int, data dto.UserRequest) error
	Delete(id int) error
}

type userService struct {
	Repo repository.Repository
	Logger *zap.Logger
}

func NewUserService(repo repository.Repository, log *zap.Logger) UserService {
	return &userService{
		Repo: repo,
		Logger: log,
	}
}

func (s *userService) GetAll(q dto.UserQuery) ([]model.User, *dto.Pagination, error) {
	// Execute repo to get all users
	users, total, err := s.Repo.UserRepo.GetAll(q)
	if err != nil {
		s.Logger.Error("Error get all users service: ", zap.Error(err))
		return nil, nil, err
	}

	// Calculate total pages
	var totalPages int
	totalPages = utils.TotalPage(q.Limit, total)

	// Create pagination
	var pagination dto.Pagination

	if q.All {
		pagination = dto.Pagination{
			TotalRecords: total,
		}
	} else {
		pagination = dto.Pagination{
			CurrentPage:  &q.Page,
			Limit:        &q.Limit,
			TotalPages:   &totalPages,
			TotalRecords: total,
		}
	}

	return users, &pagination, nil
}

func (s *userService) GetByID(id int) (model.User, error) {
	user, err := s.Repo.UserRepo.GetByID(id)
	if err != nil {
		s.Logger.Error("Error get user by id service: ", zap.Error(err))
		return user, err
	}
	return user, nil
}

func (s *userService) Create(data dto.UserRequest) error {
	// Check if email is registered
	user, err := s.Repo.UserRepo.FindByEmail(data.Email)
	if user != nil {
		return errors.New("user already registered")
	}

	// Hash password
	passwordHashed := utils.HashPassword(data.Password)
	newUser := model.User{
		Name: data.Name,
		Email: data.Email,
		Password: &passwordHashed,
		Role: data.Role,
	}
	
	// Execute create user
	user, err = s.Repo.UserRepo.Create(&newUser)
	if err != nil {
		s.Logger.Error("Error create user service: ", zap.Error(err))
		return err
	}
	return nil
}

func (s *userService) Update(id int, data dto.UserRequest) error {
	user := model.User{
		Name: data.Name,
		Email: data.Email,
		Password: &data.Password,
		Role: data.Role,
	}
	err := s.Repo.UserRepo.Update(id, &user)
	if err != nil {
		s.Logger.Error("Error update user service: ", zap.Error(err))
		return err
	}
	return nil
}

func (s *userService) Delete(id int) error {
	err := s.Repo.UserRepo.Delete(id)
	if err != nil {
		s.Logger.Error("Error delete user service: ", zap.Error(err))
		return err
	}
	return nil
}