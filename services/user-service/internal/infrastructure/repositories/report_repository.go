package repositories

import (
	"fmt"
	"time"

	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/domain/models"
	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/domain/repositories"
	logging "github.com/Acad600-TPA/WEB-PL-242/services/user-service/pkg/logging"
	"github.com/google/uuid"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type reportRepository struct {
	db     *gorm.DB
	logger *zap.Logger
}

func NewReportRepository(db *gorm.DB) repositories.ReportRepository {
	return &reportRepository{
		db:     db,
		logger: logging.GetLogger().Named("ReportRepository"),
	}
}

func (r *reportRepository) CreateReport(report *models.Report) (*models.Report, error) {
	r.logger.Debug("Creating report", zap.Any("reportInput", report))
	result := r.db.Create(report)
	if result.Error != nil {
		r.logger.Error("Failed to create report", zap.Error(result.Error))
		return nil, fmt.Errorf("failed to create report: %w", result.Error)
	}
	r.logger.Info("Report created successfully", zap.String("reportID", report.ID.String()))
	return report, nil
}

func (r *reportRepository) FindReportByID(id uuid.UUID) (*models.Report, error) {
	var report models.Report
	r.logger.Debug("Finding report by ID", zap.String("reportID", id.String()))
	result := r.db.Where("id = ?", id).First(&report)
	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			r.logger.Warn("Report not found by ID", zap.String("reportID", id.String()))
			return nil, result.Error // Return gorm.ErrRecordNotFound
		}
		r.logger.Error("Failed to find report by ID", zap.String("reportID", id.String()), zap.Error(result.Error))
		return nil, fmt.Errorf("failed to find report by ID %s: %w", id, result.Error)
	}
	r.logger.Debug("Report found by ID", zap.String("reportID", id.String()))
	return &report, nil
}

func (r *reportRepository) FindReportsByReporter(reporterID uuid.UUID) ([]*models.Report, error) {
	var reports []*models.Report
	r.logger.Debug("Finding reports by reporter ID", zap.String("reporterID", reporterID.String()))
	result := r.db.Where("reporter_id = ?", reporterID).Find(&reports)
	if result.Error != nil {
		r.logger.Error("Failed to find reports by reporter ID", zap.String("reporterID", reporterID.String()), zap.Error(result.Error))
		return nil, fmt.Errorf("failed to find reports by reporter ID %s: %w", reporterID, result.Error)
	}
	r.logger.Debug("Found reports by reporter ID", zap.String("reporterID", reporterID.String()), zap.Int("count", len(reports)))
	return reports, nil
}

func (r *reportRepository) FindReportsByReportedUser(reportedUserID uuid.UUID) ([]*models.Report, error) {
	var reports []*models.Report
	r.logger.Debug("Finding reports by reported user ID", zap.String("reportedUserID", reportedUserID.String()))
	result := r.db.Where("reported_user_id = ?", reportedUserID).Find(&reports)
	if result.Error != nil {
		r.logger.Error("Failed to find reports by reported user ID", zap.String("reportedUserID", reportedUserID.String()), zap.Error(result.Error))
		return nil, fmt.Errorf("failed to find reports by reported user ID %s: %w", reportedUserID, result.Error)
	}
	r.logger.Debug("Found reports by reported user ID", zap.String("reportedUserID", reportedUserID.String()), zap.Int("count", len(reports)))
	return reports, nil
}

func (r *reportRepository) FindReportsByStatus(status models.ReportStatus) ([]*models.Report, error) {
	var reports []*models.Report
	r.logger.Debug("Finding reports by status", zap.String("status", string(status)))
	result := r.db.Where("status = ?", status).Find(&reports)
	if result.Error != nil {
		r.logger.Error("Failed to find reports by status", zap.String("status", string(status)), zap.Error(result.Error))
		return nil, fmt.Errorf("failed to find reports by status %s: %w", status, result.Error)
	}
	r.logger.Debug("Found reports by status", zap.String("status", string(status)), zap.Int("count", len(reports)))
	return reports, nil
}

func (r *reportRepository) UpdateReportStatus(id uuid.UUID, status models.ReportStatus, approvedAt *time.Time) error {
	r.logger.Debug("Updating report status", zap.String("reportID", id.String()), zap.String("newStatus", string(status)))
	updates := map[string]interface{}{"status": status}
	if status == models.ReportStatusApproved && approvedAt != nil {
		updates["approved_at"] = approvedAt
	} else if status != models.ReportStatusApproved {
		updates["approved_at"] = gorm.Expr("NULL")
	}

	result := r.db.Model(&models.Report{}).Where("id = ?", id).Updates(updates)
	if result.Error != nil {
		r.logger.Error("Failed to update report status", zap.String("reportID", id.String()), zap.Error(result.Error))
		return fmt.Errorf("failed to update report status for ID %s: %w", id, result.Error)
	}
	if result.RowsAffected == 0 {
		r.logger.Warn("Report not found for status update", zap.String("reportID", id.String()))
		return gorm.ErrRecordNotFound 
	}
	r.logger.Info("Report status updated successfully", zap.String("reportID", id.String()), zap.String("newStatus", string(status)))
	return nil
}

func (r *reportRepository) GetAllReports(offset, limit int) ([]*models.Report, int64, error) {
	var reports []*models.Report
	var totalCount int64
	r.logger.Debug("Getting all reports", zap.Int("offset", offset), zap.Int("limit", limit))

	countResult := r.db.Model(&models.Report{}).Count(&totalCount)
	if countResult.Error != nil {
		r.logger.Error("Failed to count all reports", zap.Error(countResult.Error))
		return nil, 0, fmt.Errorf("failed to count all reports: %w", countResult.Error)
	}

	result := r.db.Order("created_at DESC").Offset(offset).Limit(limit).Find(&reports)
	if result.Error != nil {
		r.logger.Error("Failed to get all reports", zap.Error(result.Error))
		return nil, 0, fmt.Errorf("failed to get all reports: %w", result.Error)
	}

	r.logger.Debug("Retrieved all reports successfully", zap.Int("retrievedCount", len(reports)), zap.Int64("totalCount", totalCount))
	return reports, totalCount, nil
}
