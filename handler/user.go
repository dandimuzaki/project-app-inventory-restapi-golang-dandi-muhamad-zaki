package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/project-app-inventory-restapi-golang/dto"
	"github.com/project-app-inventory-restapi-golang/model"
	"github.com/project-app-inventory-restapi-golang/service"
	"github.com/project-app-inventory-restapi-golang/utils"
	"go.uber.org/zap"
)

type UserHandler struct {
	Service service.Service
	Logger  *zap.Logger
	Config  utils.Configuration
}

func NewUserHandler(service service.Service, log *zap.Logger, config utils.Configuration) UserHandler {
	return UserHandler{
		Service: service,
		Logger:  log,
		Config:  config,
	}
}

func (h *UserHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	// Retrieve query
	var page int = 1
	var err error
	var limit int
	pageStr := r.URL.Query().Get("page")
	if pageStr != "" {
		page, err = strconv.Atoi(pageStr)
		if err != nil {
			h.Logger.Error("Error convert string to int: ", zap.Error(err))
			utils.ResponseFailed(w, http.StatusBadRequest, "invalid query param", err.Error())
			return
		}
	}
	limitStr := r.URL.Query().Get("limit")
	if limitStr != "" {
		limit, err = strconv.Atoi(limitStr)
		if err != nil {
			h.Logger.Error("Error convert string to int: ", zap.Error(err))
			utils.ResponseFailed(w, http.StatusBadRequest, "invalid query param", err.Error())
			return
		}
	} else {
		limit = h.Config.Limit
	}
	var all bool
	allStr := r.URL.Query().Get("all")
	if allStr != "" {
		all = utils.StrToBool(allStr)
	}

	var query dto.UserQuery
	query.Page = page
	query.Limit = limit
	query.All = all

	// Execute get users
	result, pagination, err := h.Service.UserService.GetAll(query)
	if err != nil {
		h.Logger.Error("Error handling get users: ", zap.Error(err))
		utils.ResponseFailed(w, http.StatusBadRequest, "get users failed", err.Error())
		return
	}

	utils.ResponseWithPagination(w, http.StatusOK, "get users success", result, pagination)
}

func (h *UserHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	// Retrieve id
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		h.Logger.Error("Error convert string to int: ", zap.Error(err))
		utils.ResponseFailed(w, http.StatusBadRequest, "error data", err.Error())
		return
	}

	// Execute get user by id
	result, err := h.Service.UserService.GetByID(id)
	if err != nil && err.Error() == utils.ErrNotFound("user").Error() {
		h.Logger.Error("Error user not found: ", zap.Error(err))
		utils.ResponseFailed(w, http.StatusNotFound, "user not found", err.Error())
		return
	}
	if err != nil {
		h.Logger.Error("Error handling get user by id: ", zap.Error(err))
		utils.ResponseFailed(w, http.StatusBadRequest, "get user failed", err.Error())
		return
	}
	utils.ResponseSuccess(w, http.StatusOK, "get user success", result)
}

func (h *UserHandler) Create(w http.ResponseWriter, r *http.Request) {
	// Retrieve user info
	user := r.Context().Value("user").(model.User)

	var req dto.UserRequest

	// Decode request body
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.Logger.Error("Error decode request body to dto user request: ", zap.Error(err))
		utils.ResponseFailed(w, http.StatusBadRequest, "error data", nil)
		return
	}

	// Validation
	messages, err := utils.ValidateErrors(req)
	if err != nil {
		utils.ResponseFailed(w, http.StatusBadRequest, err.Error(), messages)
		return
	}

	// Validate role admin
	if user.Role == "admin" && req.Role == "super admin" {
		utils.ResponseFailed(w, http.StatusForbidden, "admin is not allowed to create user as super admin", nil)
		return
	}

	// Execute create user
	err = h.Service.UserService.Create(req)
	if err != nil {
		h.Logger.Error("Error handling create user: ", zap.Error(err))
		utils.ResponseFailed(w, http.StatusBadRequest, "create user failed", nil)
		return
	}

	utils.ResponseSuccess(w, http.StatusCreated, "create user success", nil)
}

func (h *UserHandler) UpdateUser(w http.ResponseWriter, r *http.Request) {
	// Retrieve user info
	user := r.Context().Value("user").(model.User)

	// Retrieve target user id
	userIDStr := chi.URLParam(r, "id")
	userID, err := strconv.Atoi(userIDStr)
	if err != nil {
		h.Logger.Error("Error convert string to int: ", zap.Error(err))
		utils.ResponseFailed(w, http.StatusBadRequest, "error data", nil)
		return
	}

	var req dto.UserRequest

	// Decode request body
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.Logger.Error("Error decode request body to dto user request: ", zap.Error(err))
		utils.ResponseFailed(w, http.StatusBadRequest, "error data", nil)
		return
	}

	// Validation
	messages, err := utils.ValidateErrors(req)
	if err != nil {
		utils.ResponseFailed(w, http.StatusBadRequest, err.Error(), messages)
		return
	}

	// Validate role admin
	if user.Role == "admin" && req.Role == "super admin" {
		utils.ResponseFailed(w, http.StatusForbidden, "admin is not allowed to update user role to super admin", nil)
		return
	}

	// Check user
	targetUser, err := h.Service.UserService.GetByID(userID)
	if user.Role == "admin" && targetUser.Role == "super admin" {
		utils.ResponseFailed(w, http.StatusForbidden, "admin is not allowed to update user with role super admin", nil)
		return
	}

	// Execute update user
	err = h.Service.UserService.Update(userID, req)
	if err == utils.ErrNotFound("user") {
		h.Logger.Error("Error user not found: ", zap.Error(err))
		utils.ResponseFailed(w, http.StatusNotFound, "user not found", nil)
		return
	}
	if err != nil {
		h.Logger.Error("Error handling update user: ", zap.Error(err))
		utils.ResponseFailed(w, http.StatusBadRequest, "update user failed", nil)
		return
	}

	utils.ResponseSuccess(w, http.StatusOK, "update user success", nil)
}

func (h *UserHandler) GetProfile(w http.ResponseWriter, r *http.Request) {
	// Retrieve user info
	user := r.Context().Value("user").(model.User)

	// Execute get user by id
	result, err := h.Service.UserService.GetByID(user.ID)
	if err != nil && err.Error() == utils.ErrNotFound("user").Error() {
		h.Logger.Error("Error user not found: ", zap.Error(err))
		utils.ResponseFailed(w, http.StatusNotFound, "user not found", err.Error())
		return
	}
	if err != nil {
		h.Logger.Error("Error handling get profile: ", zap.Error(err))
		utils.ResponseFailed(w, http.StatusBadRequest, "get profile failed", err.Error())
		return
	}
	utils.ResponseSuccess(w, http.StatusOK, "get profile success", result)
}

func (h *UserHandler) UpdateProfile(w http.ResponseWriter, r *http.Request) {
	// Retrieve user info
	user := r.Context().Value("user").(model.User)

	var req dto.ProfileRequest

	// Decode request body
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.Logger.Error("Error decode request body to dto user request: ", zap.Error(err))
		utils.ResponseFailed(w, http.StatusBadRequest, "error data", nil)
		return
	}

	// Validation
	messages, err := utils.ValidateErrors(req)
	if err != nil {
		utils.ResponseFailed(w, http.StatusBadRequest, err.Error(), messages)
		return
	}

	// Format update profile
	var update dto.UserRequest
	update.Name = req.Name
	update.Email = req.Email
	update.Password = req.Password
	update.Role = user.Role

	// Execute update profile
	err = h.Service.UserService.Update(user.ID, update)
	if err == utils.ErrNotFound("user") {
		h.Logger.Error("Error user not found: ", zap.Error(err))
		utils.ResponseFailed(w, http.StatusNotFound, "user not found", nil)
		return
	}
	if err != nil {
		h.Logger.Error("Error handling update profile: ", zap.Error(err))
		utils.ResponseFailed(w, http.StatusBadRequest, "update profile failed", nil)
		return
	}

	utils.ResponseSuccess(w, http.StatusOK, "update profile success", nil)
}

func (h *UserHandler) Delete(w http.ResponseWriter, r *http.Request) {
	// Retrieve user info
	user := r.Context().Value("user").(model.User)

	// Retrieve user id
	userIDStr := chi.URLParam(r, "id")
	userID, err := strconv.Atoi(userIDStr)
	if err != nil {
		h.Logger.Error("Error convert string to int: ", zap.Error(err))
		utils.ResponseFailed(w, http.StatusBadRequest, "error data", nil)
		return
	}

	// Check user
	targetUser, err := h.Service.UserService.GetByID(userID)
	if user.Role == "admin" && targetUser.Role == "super admin" {
		utils.ResponseFailed(w, http.StatusForbidden, "admin is not allowed to delete user with role super admin", nil)
		return
	}

	// Execute delete user
	err = h.Service.UserService.Delete(userID)
	if err != nil && err.Error() == utils.ErrNotFound("item").Error() {
		h.Logger.Error("Error user not found: ", zap.Error(err))
		utils.ResponseFailed(w, http.StatusNotFound, "user not found", nil)
		return
	}
	if err != nil {
		h.Logger.Error("Error handling delete user: ", zap.Error(err))
		utils.ResponseFailed(w, http.StatusBadRequest, "delete user failed", nil)
		return
	}

	utils.ResponseSuccess(w, http.StatusOK, "delete user success", nil)
}