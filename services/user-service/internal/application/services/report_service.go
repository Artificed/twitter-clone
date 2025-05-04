package services

import (
	"context"
	"fmt"
	"time"

	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/domain/models"
	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/domain/repositories"
	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/domain/services"
	logging "github.com/Acad600-TPA/WEB-PL-242/services/user-service/pkg/logging"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type reportService struct {
	reportRepo repositories.ReportRepository
	logger     *zap.Logger
}

func NewReportService(reportRepo repositories.ReportRepository) services.ReportService {
	return &reportService{
		reportRepo: reportRepo,
		logger:     logging.GetLogger().Named("ReportService"),
	}
}

func (s *reportService) CreateReport(ctx context.Context, reporterID, reportedUserID uuid.UUID, reason string) (*models.Report, error) {
	s.logger.Debug("Attempting to create report",
		zap.String("reporterID", reporterID.String()),
		zap.String("reportedUserID", reportedUserID.String()))

	if reporterID == reportedUserID {
		s.logger.Warn("User attempted to report themselves", zap.String("userID", reporterID.String()))
		return nil, fmt.Errorf("cannot report yourself")
	}

	if reason == "" {
		return nil, fmt.Errorf("report reason cannot be empty")
	}

	report := &models.Report{
		ID:             uuid.New(),
		ReporterID:     reporterID,
		ReportedUserID: reportedUserID,
		Reason:         reason,
		Status:         models.ReportStatusPending, 
		CreatedAt:      time.Now().UTC(),
	}

	createdReport, err := s.reportRepo.CreateReport(report)
	if err != nil {
		s.logger.Error("Failed to create report via repository", zap.Error(err))
		return nil, fmt.Errorf("failed to create report: %w", err)
	}

	s.logger.Info("Report created successfully", zap.String("reportID", createdReport.ID.String()))
	return createdReport, nil
}

func (s *reportService) GetReportByID(ctx context.Context, id uuid.UUID) (*models.Report, error) {
	s.logger.Debug("Getting report by ID", zap.String("reportID", id.String()))
	report, err := s.reportRepo.FindReportByID(id)
	if err != nil {
		s.logger.Warn("Failed to get report by ID", zap.String("reportID", id.String()), zap.Error(err))
		return nil, err
	}
	return report, nil
}

func (s *reportService) GetReportsByReporter(ctx context.Context, reporterID uuid.UUID) ([]*models.Report, error) {
	s.logger.Debug("Getting reports by reporter ID", zap.String("reporterID", reporterID.String()))
	reports, err := s.reportRepo.FindReportsByReporter(reporterID)
	if err != nil {
		s.logger.Error("Failed to get reports by reporter ID", zap.String("reporterID", reporterID.String()), zap.Error(err))
		return nil, fmt.Errorf("failed to get reports by reporter %s: %w", reporterID, err)
	}
	return reports, nil
}

func (s *reportService) GetReportsByReportedUser(ctx context.Context, reportedUserID uuid.UUID) ([]*models.Report, error) {
	s.logger.Debug("Getting reports by reported user ID", zap.String("reportedUserID", reportedUserID.String()))
	reports, err := s.reportRepo.FindReportsByReportedUser(reportedUserID)
	if err != nil {
		s.logger.Error("Failed to get reports by reported user ID", zap.String("reportedUserID", reportedUserID.String()), zap.Error(err))
		return nil, fmt.Errorf("failed to get reports for reported user %s: %w", reportedUserID, err)
	}
	return reports, nil
}

func (s *reportService) GetReportsByStatus(ctx context.Context, status models.ReportStatus) ([]*models.Report, error) {
	s.logger.Debug("Getting reports by status", zap.String("status", string(status)))
	if status != models.ReportStatusPending && status != models.ReportStatusApproved && status != models.ReportStatusRejected {
		return nil, fmt.Errorf("invalid report status: %s", status)
	}
	reports, err := s.reportRepo.FindReportsByStatus(status)
	if err != nil {
		s.logger.Error("Failed to get reports by status", zap.String("status", string(status)), zap.Error(err))
		return nil, fmt.Errorf("failed to get reports by status %s: %w", status, err)
	}
	return reports, nil
}

func (s *reportService) UpdateReportStatus(ctx context.Context, id uuid.UUID, status models.ReportStatus, approvedAt *time.Time) error {
	s.logger.Debug("Updating report status", zap.String("reportID", id.String()), zap.String("newStatus", string(status)))

	if status != models.ReportStatusPending && status != models.ReportStatusApproved && status != models.ReportStatusRejected {
		return fmt.Errorf("invalid target report status: %s", status)
	}

	var finalApprovedAt *time.Time
	if status == models.ReportStatusApproved {
		if approvedAt == nil {
			now := time.Now().UTC()
			finalApprovedAt = &now
		} else {
			finalApprovedAt = approvedAt
		}
	}

	err := s.reportRepo.UpdateReportStatus(id, status, finalApprovedAt)
	if err != nil {
		s.logger.Error("Failed to update report status via repository", zap.String("reportID", id.String()), zap.Error(err))
		return fmt.Errorf("failed to update report status for %s: %w", id, err)
	}

	s.logger.Info("Report status updated successfully", zap.String("reportID", id.String()), zap.String("newStatus", string(status)))
	return nil
}

func (s *reportService) GetAllReports(ctx context.Context, offset, limit int) ([]*models.Report, int64, error) {
	s.logger.Debug("Getting all reports", zap.Int("offset", offset), zap.Int("limit", limit))
	if limit <= 0 {
		limit = 10 
	}
	if offset < 0 {
		offset = 0
	}

	reports, totalCount, err := s.reportRepo.GetAllReports(offset, limit)
	if err != nil {
		s.logger.Error("Failed to get all reports via repository", zap.Error(err))
		return nil, 0, fmt.Errorf("failed to get all reports: %w", err)
	}

	s.logger.Debug("Retrieved reports successfully", zap.Int("count", len(reports)), zap.Int64("total", totalCount))
	return reports, totalCount, nil
}
