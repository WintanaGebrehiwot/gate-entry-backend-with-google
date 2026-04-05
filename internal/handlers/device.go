package handlers

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"gate_entry/internal/models"
	"net/http"
	"time"

	"gorm.io/gorm"
)

// 1. RegisterDevice - POST /api/v1/devices/register
// Employees submit their hardware details for the first time.
func RegisterDevice(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var device models.Device
		if err := json.NewDecoder(r.Body).Decode(&device); err != nil {
			http.Error(w, "Invalid input", http.StatusBadRequest)
			return
		}

		// Initial state is always pending
		device.Status = "pending"

		if err := db.Create(&device).Error; err != nil {
			http.Error(w, "Failed to register device", http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(device)
	}
}

// 2. GetDeviceStatus - GET /api/v1/devices/status/:id
// Allows employees to see if their device is pending, approved, or rejected.
func GetDeviceStatus(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.URL.Query().Get("id")
		var device models.Device
		if err := db.First(&device, id).Error; err != nil {
			http.Error(w, "Device not found", http.StatusNotFound)
			return
		}
		json.NewEncoder(w).Encode(device)
	}
}

// 3. UpdateDevice - PUT /api/v1/devices/update
// Allows employees to fix details of a 'rejected' device and resubmit.
func UpdateDevice(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var input models.Device
		json.NewDecoder(r.Body).Decode(&input)

		var device models.Device
		if err := db.First(&device, input.ID).Error; err != nil {
			http.Error(w, "Device not found", http.StatusNotFound)
			return
		}

		// Update fields and reset status to pending for re-review
		device.Brand = input.Brand
		device.Model = input.Model
		device.SerialNumber = input.SerialNumber
		device.Status = "pending"

		db.Save(&device)
		json.NewEncoder(w).Encode(device)
	}
}

// 4. GetPendingDevices - GET /api/v1/admin/devices/pending
// Admin Portal: List all devices that need review.
func GetPendingDevices(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var devices []models.Device
		db.Where("status = ?", "pending").Find(&devices)
		json.NewEncoder(w).Encode(devices)
	}
}

// 5. ReviewDevice - POST /api/v1/admin/review
// Admin action: Approve (generate QR) or Reject (provide reason).
func ReviewDevice(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			DeviceID uint   `json:"device_id"`
			Action   string `json:"action"` // "approve" or "reject"
			Reason   string `json:"reason"`
			AdminID  uint   `json:"admin_id"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid request", http.StatusBadRequest)
			return
		}

		var device models.Device
		if err := db.First(&device, req.DeviceID).Error; err != nil {
			http.Error(w, "Device not found", http.StatusNotFound)
			return
		}

		if req.Action == "approve" {
			device.Status = "approved"
			// Phase 4: Generate a secure hash for the QR Code
			dataString := fmt.Sprintf("%d-%s-%d", device.ID, device.SerialNumber, time.Now().Unix())
			hash := sha256.Sum256([]byte(dataString))
			device.QRCodeData = fmt.Sprintf("%x", hash)
		} else {
			device.Status = "rejected"
			device.RejectReason = req.Reason
		}

		device.ReviewedBy = &req.AdminID
		db.Save(&device)

		// Phase 8: Audit Logging the decision
		db.Create(&models.AuditLog{
			UserID:   req.AdminID,
			Event:    "Device_" + req.Action,
			TargetID: device.ID,
			Details:  fmt.Sprintf("Device %s review completed", device.SerialNumber),
		})

		json.NewEncoder(w).Encode(device)
	}
}
