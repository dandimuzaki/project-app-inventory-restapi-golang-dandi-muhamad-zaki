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

type RackHandler struct {
	Service service.Service
	Logger  *zap.Logger
	Config  utils.Configuration
}

func NewRackHandler(service service.Service, log *zap.Logger, config utils.Configuration) RackHandler {
	return RackHandler{
		Service: service,
		Logger:  log,
		Config:  config,
	}
}

func (h *RackHandler) GetAll(w http.ResponseWriter, r *http.Request) {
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

	// Execute get racks
	result, pagination, err := h.Service.RackService.GetAll(page, limit, all)
	if err != nil {
		h.Logger.Error("Error handling get racks: ", zap.Error(err))
		utils.ResponseFailed(w, http.StatusBadRequest, "get racks failed", err.Error())
		return
	}

	utils.ResponseWithPagination(w, http.StatusOK, "get racks success", result, pagination)
}

func (h *RackHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	// Retrieve id
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		h.Logger.Error("Error convert string to int: ", zap.Error(err))
		utils.ResponseFailed(w, http.StatusBadRequest, "error data", err.Error())
		return
	}

	// Execute get rack by id
	result, err := h.Service.RackService.GetByID(id)
	if err != nil && err.Error() == utils.ErrNotFound("rack").Error() {
		h.Logger.Error("Error rack not found: ", zap.Error(err))
		utils.ResponseFailed(w, http.StatusNotFound, "rack not found", err.Error())
		return
	}
	if err != nil {
		h.Logger.Error("Error handling get Rack by id: ", zap.Error(err))
		utils.ResponseFailed(w, http.StatusBadRequest, "get rack failed", err.Error())
		return
	}
	utils.ResponseSuccess(w, http.StatusOK, "get rack success", result)
}

func (h *RackHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req dto.RackRequest

	// Decode request body
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.Logger.Error("Error decode request body to dto rack request: ", zap.Error(err))
		utils.ResponseFailed(w, http.StatusBadRequest, "error data", err.Error())
		return
	}

	// Validation
	messages, err := utils.ValidateErrors(req)
	if err != nil {
		utils.ResponseFailed(w, http.StatusBadRequest, err.Error(), messages)
		return
	}

	// Execute create rack
	result, err := h.Service.RackService.Create(req)
	if err != nil {
		h.Logger.Error("Error handling create Rack: ", zap.Error(err))
		utils.ResponseFailed(w, http.StatusBadRequest, "create rack failed", err.Error())
		return
	}

	utils.ResponseSuccess(w, http.StatusCreated, "create rack success", result)
}

func (h *RackHandler) Update(w http.ResponseWriter, r *http.Request) {
	// Retrieve id
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		h.Logger.Error("Error convert string to int: ", zap.Error(err))
		utils.ResponseFailed(w, http.StatusBadRequest, "error data", err.Error())
		return
	}

	var req dto.RackRequest

	// Decode request body
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.Logger.Error("Error decode request body to dto rack request: ", zap.Error(err))
		utils.ResponseFailed(w, http.StatusBadRequest, "error data", err.Error())
		return
	}

	// Validation
	messages, err := utils.ValidateErrors(req)
	if err != nil {
		utils.ResponseFailed(w, http.StatusBadRequest, err.Error(), messages)
		return
	}

	// Execute update rack
	err = h.Service.RackService.Update(id, req)
	if err != nil && err.Error() == utils.ErrNotFound("rack").Error() {
		h.Logger.Error("Error rack not found: ", zap.Error(err))
		utils.ResponseFailed(w, http.StatusNotFound, "rack not found", err.Error())
		return
	}
	if err != nil {
		h.Logger.Error("Error handling update rack: ", zap.Error(err))
		utils.ResponseFailed(w, http.StatusBadRequest, "update rack failed", err.Error())
		return
	}

	utils.ResponseSuccess(w, http.StatusOK, "update rack success", nil)
}

func (h *RackHandler) Delete(w http.ResponseWriter, r *http.Request) {
	// Retrieve id
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		h.Logger.Error("Error convert string to int: ", zap.Error(err))
		utils.ResponseFailed(w, http.StatusBadRequest, "error data", err.Error())
		return
	}

	// Execute delete rack
	err = h.Service.RackService.Delete(id)
	if err != nil && err.Error() == utils.ErrNotFound("rack").Error() {
		h.Logger.Error("Error rack not found: ", zap.Error(err))
		utils.ResponseFailed(w, http.StatusNotFound, "rack not found", err.Error())
		return
	}
	if err != nil {
		h.Logger.Error("Error handling delete rack: ", zap.Error(err))
		utils.ResponseFailed(w, http.StatusBadRequest, "delete rack failed", err.Error())
		return
	}

	utils.ResponseSuccess(w, http.StatusOK, "delete rack success", nil)
}