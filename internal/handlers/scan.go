package handlers

import (
	"encoding/json"
	"gate_entry/internal/models"
	"net/http"

	"gorm.io/gorm"
)

// 1. RegisterGuard - POST /api/v1/guards/register
func RegisterGuard(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var guard models.Guard
		json.NewDecoder(r.Body).Decode(&guard)
		guard.IsActive = false // Requires Admin activation
		db.Create(&guard)
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(guard)
	}
}

// 2. ActivateGuard - PUT /api/v1/admin/guards/active
func ActivateGuard(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			GuardID  uint
			IsActive bool
		}
		json.NewDecoder(r.Body).Decode(&req)
		db.Model(&models.Guard{}).Where("id = ?", req.GuardID).Update("is_active", req.IsActive)
		w.WriteHeader(http.StatusOK)
	}
}

// 3. VerifyQR - POST /api/v1/scan/verify
// Decodes QR and checks if the device is 'approved'
func VerifyQR(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			QRData  string
			GuardID uint
			GateID  uint
		}
		json.NewDecoder(r.Body).Decode(&req)

		var device models.Device
		// Only fetch if approved. If pending or rejected, this will fail.
		err := db.Preload("Owner").Where("qr_code_data = ? AND status = ?", req.QRData, "approved").First(&device).Error

		if err != nil {
			// Phase 7 Metrics: Log the unauthorized attempt
			db.Create(&models.UnauthorizedScan{
				GuardID:       req.GuardID,
				GateID:        req.GateID,
				ScannedData:   req.QRData,
				FailureReason: "Invalid QR or Device Not Approved",
			})
			http.Error(w, "Access Denied: Invalid or Unapproved Device", http.StatusUnauthorized)
			return
		}

		json.NewEncoder(w).Encode(device)
	}
}

// 4. LogMovement - POST /api/v1/scan/log
// Persists the IN/OUT action to the database
func LogMovement(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var log models.MovementLog
		if err := json.NewDecoder(r.Body).Decode(&log); err != nil {
			http.Error(w, "Invalid log data", http.StatusBadRequest)
			return
		}
		db.Create(&log)
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(log)
	}
}
