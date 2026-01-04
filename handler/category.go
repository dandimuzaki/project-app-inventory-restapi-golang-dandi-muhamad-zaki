package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/project-app-inventory-restapi-golang/dto"
	"github.com/project-app-inventory-restapi-golang/service"
	"github.com/project-app-inventory-restapi-golang/utils"
	"go.uber.org/zap"
)

type CategoryHandler struct {
	Service service.Service
	Logger  *zap.Logger
	Config  utils.Configuration
}

func NewCategoryHandler(service service.Service, log *zap.Logger, config utils.Configuration) CategoryHandler {
	return CategoryHandler{
		Service: service,
		Logger:  log,
		Config:  config,
	}
}

func (h *CategoryHandler) GetAll(w http.ResponseWriter, r *http.Request) {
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

	// Execute get categories
	result, pagination, err := h.Service.CategoryService.GetAll(page, limit, all)
	if err != nil {
		h.Logger.Error("Error handling get categories: ", zap.Error(err))
		utils.ResponseFailed(w, http.StatusBadRequest, "get categories failed", err.Error())
		return
	}

	utils.ResponseWithPagination(w, http.StatusOK, "get categories success", result, pagination)
}

func (h *CategoryHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	// Retrieve id
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		h.Logger.Error("Error convert string to int: ", zap.Error(err))
		utils.ResponseFailed(w, http.StatusBadRequest, "error data", err.Error())
		return
	}

	// Execute get categories
	result, err := h.Service.CategoryService.GetByID(id)
	if err != nil && err.Error() == utils.ErrNotFound("category").Error() {
		h.Logger.Error("Error category not found: ", zap.Error(err))
		utils.ResponseFailed(w, http.StatusNotFound, "category not found", err.Error())
		return
	}
	if err != nil {
		h.Logger.Error("Error handling get category by id: ", zap.Error(err))
		utils.ResponseFailed(w, http.StatusBadRequest, "get category failed", err.Error())
		return
	}
	utils.ResponseSuccess(w, http.StatusOK, "get category success", result)
}

func (h *CategoryHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req dto.CategoryRequest

	// Decode request body
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.Logger.Error("Error decode request body to dto category request: ", zap.Error(err))
		utils.ResponseFailed(w, http.StatusBadRequest, "error data", err.Error())
		return
	}

	// Validation
	messages, err := utils.ValidateErrors(req)
	if err != nil {
		utils.ResponseFailed(w, http.StatusBadRequest, err.Error(), messages)
		return
	}

	// Execute create Category
	result, err := h.Service.CategoryService.Create(req)
	if err != nil {
		h.Logger.Error("Error handling create category: ", zap.Error(err))
		utils.ResponseFailed(w, http.StatusBadRequest, "create category failed", err.Error())
		return
	}

	utils.ResponseSuccess(w, http.StatusOK, "create category success", result)
}

func (h *CategoryHandler) Update(w http.ResponseWriter, r *http.Request) {
	// Retrieve id
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		h.Logger.Error("Error convert string to int: ", zap.Error(err))
		utils.ResponseFailed(w, http.StatusBadRequest, "error data", err.Error())
		return
	}

	var req dto.CategoryRequest

	// Decode request body
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.Logger.Error("Error decode request body to dto category request: ", zap.Error(err))
		utils.ResponseFailed(w, http.StatusBadRequest, "error data", err.Error())
		return
	}

	// Validation
	messages, err := utils.ValidateErrors(req)
	if err != nil {
		utils.ResponseFailed(w, http.StatusBadRequest, err.Error(), messages)
		return
	}

	// Execute update Category
	err = h.Service.CategoryService.Update(id, req)
	if err != nil && err.Error() == utils.ErrNotFound("category").Error() {
		h.Logger.Error("Error category not found: ", zap.Error(err))
		utils.ResponseFailed(w, http.StatusNotFound, "category not found", err.Error())
		return
	}
	if err != nil {
		h.Logger.Error("Error handling update category: ", zap.Error(err))
		utils.ResponseFailed(w, http.StatusBadRequest, "update category failed", err.Error())
		return
	}

	utils.ResponseSuccess(w, http.StatusCreated, "update category success", nil)
}

func (h *CategoryHandler) Delete(w http.ResponseWriter, r *http.Request) {
	// Retrieve id
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		h.Logger.Error("Error convert string to int: ", zap.Error(err))
		utils.ResponseFailed(w, http.StatusBadRequest, "error data", err.Error())
		return
	}

	// Execute delete Category
	err = h.Service.CategoryService.Delete(id)
	if err != nil && err.Error() == utils.ErrNotFound("category").Error() {
		h.Logger.Error("Error category not found: ", zap.Error(err))
		utils.ResponseFailed(w, http.StatusNotFound, "category not found", err.Error())
		return
	}
	if err != nil {
		h.Logger.Error("Error handling delete category: ", zap.Error(err))
		utils.ResponseFailed(w, http.StatusBadRequest, "delete category failed", err.Error())
		return
	}

	utils.ResponseSuccess(w, http.StatusOK, "delete category success", nil)
}