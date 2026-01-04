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

type ItemHandler struct {
	Service service.Service
	Logger  *zap.Logger
	Config  utils.Configuration
}

func NewItemHandler(service service.Service, log *zap.Logger, config utils.Configuration) ItemHandler {
	return ItemHandler{
		Service: service,
		Logger:  log,
		Config:  config,
	}
}

func (h *ItemHandler) GetAll(w http.ResponseWriter, r *http.Request) {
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

	// Initiate dto item query
	var query dto.ItemQuery
	query.Page = page
	query.Limit = limit
	query.All = all

	// Execute get items
	result, pagination, err := h.Service.ItemService.GetAll(query)
	if err != nil {
		h.Logger.Error("Error handling get items: ", zap.Error(err))
		utils.ResponseFailed(w, http.StatusBadRequest, "get items failed", err.Error())
		return
	}

	utils.ResponseWithPagination(w, http.StatusOK, "get items success", result, pagination)
}

func (h *ItemHandler) GetLowStock(w http.ResponseWriter, r *http.Request) {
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

	// Retrieve threshold
	var threshold int
	thresholdStr := r.URL.Query().Get("threshold")
	if thresholdStr != "" {
		threshold, err = strconv.Atoi(thresholdStr)
		if err != nil {
			h.Logger.Error("Error convert string to int: ", zap.Error(err))
			utils.ResponseFailed(w, http.StatusBadRequest, "invalid query param", err.Error())
			return
		}
	} else {
		threshold = h.Config.Threshold
	}

	// Initiate dto item query
	var query dto.ItemQuery
	query.Page = page
	query.Limit = limit
	query.All = all
	query.Threshold = &threshold

	// Execute get items
	result, pagination, err := h.Service.ItemService.GetAll(query)
	if err != nil {
		h.Logger.Error("Error handling get items: ", zap.Error(err))
		utils.ResponseFailed(w, http.StatusBadRequest, "get items failed", err.Error())
		return
	}

	utils.ResponseWithPagination(w, http.StatusOK, "get items success", result, pagination)
}

func (h *ItemHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	// Retrieve id
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		h.Logger.Error("Error convert string to int: ", zap.Error(err))
		utils.ResponseFailed(w, http.StatusBadRequest, "error data", err.Error())
		return
	}

	// Execute get item by id
	result, err := h.Service.ItemService.GetByID(id)
	if err != nil && err.Error() == utils.ErrNotFound("item").Error() {
		h.Logger.Error("Error item not found: ", zap.Error(err))
		utils.ResponseFailed(w, http.StatusNotFound, "item not found", err.Error())
		return
	}
	if err != nil {
		h.Logger.Error("Error handling get item by id: ", zap.Error(err))
		utils.ResponseFailed(w, http.StatusBadRequest, "get item failed", err.Error())
		return
	}
	utils.ResponseSuccess(w, http.StatusOK, "get item success", result)
}

func (h *ItemHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req dto.ItemRequest

	// Decode request body
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.Logger.Error("Error decode request body to dto item request: ", zap.Error(err))
		utils.ResponseFailed(w, http.StatusBadRequest, "error data", err.Error())
		return
	}

	// Validation
	messages, err := utils.ValidateErrors(req)
	if err != nil {
		utils.ResponseFailed(w, http.StatusBadRequest, err.Error(), messages)
		return
	}

	// Execute create item
	result, err := h.Service.ItemService.Create(req)
	if err != nil {
		h.Logger.Error("Error handling create item: ", zap.Error(err))
		utils.ResponseFailed(w, http.StatusBadRequest, "create item failed", err.Error())
		return
	}

	utils.ResponseSuccess(w, http.StatusCreated, "create item success", result)
}

func (h *ItemHandler) Update(w http.ResponseWriter, r *http.Request) {
	// Retrieve id
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		h.Logger.Error("Error convert string to int: ", zap.Error(err))
		utils.ResponseFailed(w, http.StatusBadRequest, "error data", err.Error())
		return
	}

	var req dto.ItemRequest

	// Decode request body
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.Logger.Error("Error decode request body to dto item request: ", zap.Error(err))
		utils.ResponseFailed(w, http.StatusBadRequest, "error data", err.Error())
		return
	}

	// Validation
	messages, err := utils.ValidateErrors(req)
	if err != nil {
		utils.ResponseFailed(w, http.StatusBadRequest, err.Error(), messages)
		return
	}

	// Execute update item
	err = h.Service.ItemService.Update(id, req)
	if err != nil && err.Error() == utils.ErrNotFound("item").Error() {
		h.Logger.Error("Error item not found: ", zap.Error(err))
		utils.ResponseFailed(w, http.StatusNotFound, "item not found", err.Error())
		return
	}
	if err != nil {
		h.Logger.Error("Error handling update item: ", zap.Error(err))
		utils.ResponseFailed(w, http.StatusBadRequest, "update item failed", err.Error())
		return
	}

	utils.ResponseSuccess(w, http.StatusOK, "update item success", nil)
}

func (h *ItemHandler) Delete(w http.ResponseWriter, r *http.Request) {
	// Retrieve id
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		h.Logger.Error("Error convert string to int: ", zap.Error(err))
		utils.ResponseFailed(w, http.StatusBadRequest, "error data", err.Error())
		return
	}

	// Execute delete item
	err = h.Service.ItemService.Delete(id)
	if err != nil && err.Error() == utils.ErrNotFound("item").Error() {
		h.Logger.Error("Error item not found: ", zap.Error(err))
		utils.ResponseFailed(w, http.StatusNotFound, "item not found", err.Error())
		return
	}
	if err != nil {
		h.Logger.Error("Error handling delete item: ", zap.Error(err))
		utils.ResponseFailed(w, http.StatusBadRequest, "delete item failed", err.Error())
		return
	}

	utils.ResponseSuccess(w, http.StatusOK, "delete item success", nil)
}