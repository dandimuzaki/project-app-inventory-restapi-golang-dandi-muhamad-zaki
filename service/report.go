package service

import (
	"github.com/project-app-inventory-restapi-golang/model"
	"github.com/project-app-inventory-restapi-golang/repository"
	"go.uber.org/zap"
)

type ReportService interface{
	GetReport() (*model.Report, error)
}

type reportService struct {
	Repo repository.Repository
	Logger *zap.Logger
}

func NewReportService(repo repository.Repository, log *zap.Logger) ReportService {
	return &reportService{
		Repo: repo,
		Logger: log,
	}
}

func (s *reportService) GetReport() (*model.Report, error) {
	report, err := s.Repo.ReportRepo.GetReport()
	if err != nil {
		s.Logger.Error("Error get report service: ", zap.Error(err))
		return nil, err
	}
	return report, nil
}