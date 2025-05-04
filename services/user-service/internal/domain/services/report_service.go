package services

import (
	"context"
	"time"

	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/domain/models"
	"github.com/google/uuid"
)

type ReportService interface {
	CreateReport(ctx context.Context, reporterID, reportedUserID uuid.UUID, reason string) (*models.Report, error)
	GetReportByID(ctx context.Context, id uuid.UUID) (*models.Report, error)
	GetReportsByReporter(ctx context.Context, reporterID uuid.UUID) ([]*models.Report, error)
	GetReportsByReportedUser(ctx context.Context, reportedUserID uuid.UUID) ([]*models.Report, error)
	GetReportsByStatus(ctx context.Context, status models.ReportStatus) ([]*models.Report, error)
	UpdateReportStatus(ctx context.Context, id uuid.UUID, status models.ReportStatus, approvedAt *time.Time) error 
	GetAllReports(ctx context.Context, offset, limit int) ([]*models.Report, int64, error)
}
