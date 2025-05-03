package repositories

import (
	"time"

	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/domain/models"
	"github.com/google/uuid"
)

type ReportRepository interface {
	CreateReport(report *models.Report) (*models.Report, error)
	FindReportByID(id uuid.UUID) (*models.Report, error)
	FindReportsByReporter(reporterID uuid.UUID) ([]*models.Report, error)
	FindReportsByReportedUser(reportedUserID uuid.UUID) ([]*models.Report, error)
	FindReportsByStatus(status models.ReportStatus) ([]*models.Report, error)
	UpdateReportStatus(id uuid.UUID, status models.ReportStatus, approvedAt *time.Time) error
	GetAllReports(offset, limit int) ([]*models.Report, int64, error) 
}
