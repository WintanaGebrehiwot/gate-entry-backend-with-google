package handlers

import (
	"encoding/json"
	"gate_entry/internal/models"
	"net/http"

	"gorm.io/gorm"
)

// 1. GetDashboardStats - GET /api/v1/admin/metrics
// Provides data for the Admin Portal dashboard cards
func GetDashboardStats(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var stats struct {
			TotalDevices      int64 `json:"total_devices"`
			PendingApprovals  int64 `json:"pending_approvals"`
			UnauthorizedScans int64 `json:"unauthorized_scans"`
			ActiveGuards      int64 `json:"active_guards"`
		}

		db.Model(&models.Device{}).Count(&stats.TotalDevices)
		db.Model(&models.Device{}).Where("status = ?", "pending").Count(&stats.PendingApprovals)
		db.Model(&models.UnauthorizedScan{}).Count(&stats.UnauthorizedScans)
		db.Model(&models.Guard{}).Where("is_active = ?", true).Count(&stats.ActiveGuards)

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(stats)
	}
}

// 2. GetAuditLogs - GET /api/v1/admin/audit-logs
// Tracks system actions (Phase 8: Hardening)
func GetAuditLogs(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var logs []models.AuditLog
		// Fetch latest 100 logs
		db.Order("timestamp desc").Limit(100).Find(&logs)

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(logs)
	}
}

// 3. GetMovementLogs - GET /api/v1/admin/logs/movement
func GetMovementLogs(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var logs []models.MovementLog
		db.Preload("Device").Preload("Gate").Order("timestamp desc").Find(&logs)
		json.NewEncoder(w).Encode(logs)
	}
}

// ToggleGuardStatus handles PUT /api/v1/admin/guards/active
func ToggleGuardStatus(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// TODO: Implement logic to activate/deactivate a guard
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"message": "Guard toggle logic not yet implemented"}`))
	}
}
