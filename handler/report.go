package handler

import (
	"net/http"

	"github.com/project-app-inventory-restapi-golang/service"
	"github.com/project-app-inventory-restapi-golang/utils"
	"go.uber.org/zap"
)

type ReportHandler struct {
	Service service.Service
	Logger *zap.Logger
	Config utils.Configuration
}

func NewReportHandler(service service.Service, log *zap.Logger, config utils.Configuration) ReportHandler {
	return ReportHandler{
		Service: service,
		Logger: log,
		Config: config,
	}
}

func (h *ReportHandler) GetReport(w http.ResponseWriter, r *http.Request) {
	report, err := h.Service.ReportService.GetReport()
	if err != nil {
		h.Logger.Error("Error handling get report", zap.Error(err))
		utils.ResponseFailed(w, http.StatusBadRequest, "get report failed", err.Error())
		return
	}

	utils.ResponseSuccess(w, http.StatusOK, "get report success", report)
}