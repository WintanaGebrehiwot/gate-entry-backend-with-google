package handlers

import (
	"fmt"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"gate_entry/internal/config"
	"gate_entry/internal/helpers"
	"gate_entry/internal/middleware"
	"gate_entry/internal/models"
	"gate_entry/internal/repository"
	"gate_entry/internal/response"
	"gate_entry/types"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// ---------- helper: convert model → response ----------
func deviceToResponse(d *models.Device) types.DeviceResponse {
	resp := types.DeviceResponse{
		ID:           d.ID,
		OwnerID:      d.OwnerID,
		OwnerType:    d.OwnerType,
		DeviceType:   d.DeviceType,
		AssetTag:     d.AssetTag,
		Brand:        d.Brand,
		Model:        d.Model,
		SerialNumber: d.SerialNumber,
		QRToken:      d.QRToken,
		Status:       d.Status,
		FrontPhotoURL: d.FrontPhotoURL,  
		BackPhotoURL:  d.BackPhotoURL,
		CreatedAt:    d.CreatedAt.Format(time.RFC3339),
		UpdatedAt:    d.UpdatedAt.Format(time.RFC3339),
	}
	if d.RejectionReason != "" {
		resp.RejectionReason = d.RejectionReason
	}
	return resp
}

// ListDevicesHandler godoc
// @Summary      List devices
// @Description  Returns a paginated list of devices, optionally filtered by status
// @Tags         devices
// @Produce      json
// @Param        page     query     int     false  "Page number"            default(1)
// @Param        limit    query     int     false  "Items per page"         default(20)
// @Param        status   query     string  false  "Filter by device status"
// @Success      200      {object}  response.ApiResponse{data=[]types.DeviceResponse}
// @Failure      500      {object}  response.ApiResponse
// @Security     BearerAuth
// @Router       /api/v1/devices [get]
func ListDevicesHandler(deviceRepo repository.DeviceRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		pagination := helpers.GetPagination(c)
		status := c.Query("status")

		var devices []models.Device
		var total int64
		var err error

		if status != "" {
			devices, total, err = deviceRepo.ListByStatusWithCount(c.Request.Context(), status, pagination.Limit, (pagination.Page-1)*pagination.Limit)
		} else {
			devices, total, err = deviceRepo.ListWithCount(c.Request.Context(), pagination.Limit, (pagination.Page-1)*pagination.Limit)
		}
		if err != nil {
			response.InternalError(c, "Failed to fetch devices")
			return
		}

		out := make([]types.DeviceResponse, len(devices))
		for i, d := range devices {
			out[i] = deviceToResponse(&d)
		}

		metaMap := helpers.BuildPaginationMeta(pagination, int(total))
		paginationMeta := response.PaginationMeta{
			Page:       metaMap["page"].(int),
			Limit:      metaMap["limit"].(int),
			TotalItems: metaMap["totalItems"].(int),
			TotalPages: metaMap["totalPages"].(int),
			HasNext:    metaMap["hasNext"].(bool),
			HasPrev:    metaMap["hasPrev"].(bool),
		}

		response.PaginatedSuccess(c, "Devices fetched", out, paginationMeta)
	}
}

// ListPendingDevicesHandler godoc
// @Summary      List devices pending approval
// @Description  Returns a paginated list of devices with status "pending_approval"
// @Tags         devices
// @Produce      json
// @Param        page   query     int  false  "Page number"     default(1)
// @Param        limit  query     int  false  "Items per page"  default(20)
// @Success      200    {object}  response.ApiResponse{data=[]types.DeviceResponse}
// @Failure      500    {object}  response.ApiResponse
// @Security     BearerAuth
// @Router       /api/v1/devices/pending [get]
func ListPendingDevicesHandler(deviceRepo repository.DeviceRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		pagination := helpers.GetPagination(c)
		devices, total, err := deviceRepo.ListByStatusWithCount(c.Request.Context(), "pending_approval", pagination.Limit, (pagination.Page-1)*pagination.Limit)
		if err != nil {
			response.InternalError(c, "Failed to fetch pending devices")
			return
		}
		out := make([]types.DeviceResponse, len(devices))
		for i, d := range devices {
			out[i] = deviceToResponse(&d)
		}
		metaMap := helpers.BuildPaginationMeta(pagination, int(total))
		paginationMeta := response.PaginationMeta{
			Page:       metaMap["page"].(int),
			Limit:      metaMap["limit"].(int),
			TotalItems: metaMap["totalItems"].(int),
			TotalPages: metaMap["totalPages"].(int),
			HasNext:    metaMap["hasNext"].(bool),
			HasPrev:    metaMap["hasPrev"].(bool),
		}
		response.PaginatedSuccess(c, "Pending devices fetched", out, paginationMeta)
	}
}

// RegisterDeviceHandler godoc
// @Summary      Register a new device
// @Description  Creates a new device record with status "pending_approval".
// @Description  Accepts either JSON (with URLs) or multipart/form-data (with file uploads).
// @Tags         devices
// @Accept       json,multipart/form-data
// @Produce      json
// @Param        request      body      models.Device  false  "Device details (JSON mode)"
// @Param        owner_type   formData  string         false  "owner_type (employee/visitor)"
// @Param        device_type  formData  string         false  "Device type"
// @Param        asset_tag    formData  string         false  "Asset tag"
// @Param        brand        formData  string         false  "Brand"
// @Param        model        formData  string         false  "Model"
// @Param        serial_number formData string         false  "Serial number"
// @Param        qr_token     formData  string         false  "QR token (auto‑generated if omitted)"
// @Param        front_photo  formData  file           false  "Front photo (multipart only)"
// @Param        back_photo   formData  file           false  "Back photo (multipart only)"
// @Success      201          {object}  response.ApiResponse{data=types.DeviceResponse}
// @Failure      400          {object}  response.ApiResponse
// @Failure      500          {object}  response.ApiResponse
// @Security     BearerAuth
// @Router       /api/v1/devices [post]
func RegisterDeviceHandler(
	deviceRepo repository.DeviceRepository,
	cfg *config.Config,
) gin.HandlerFunc {
	return func(c *gin.Context) {
		contentType := c.GetHeader("Content-Type")
		var device models.Device

		// Owner from token
		if userIDStr, ok := middleware.GetUserID(c); ok {
			if uid, err := uuid.Parse(userIDStr); err == nil {
				device.OwnerID = uid
			}
		}
		device.Status = "pending_approval"
		device.CreatedAt = time.Now()
		device.UpdatedAt = time.Now()

		// ---- JSON mode (existing behaviour) ----
		if contentType == "application/json" {
			if err := c.ShouldBindJSON(&device); err != nil {
				response.ValidationError(c, err.Error(), "")
				return
			}
			if device.QRToken == nil {
				token := uuid.New().String()
				device.QRToken = &token
			}
			if err := deviceRepo.Create(c.Request.Context(), &device); err != nil {
				response.InternalError(c, "Failed to register device")
				return
			}
			response.Created(c, "Device registered", deviceToResponse(&device))
			return
		}

		// ---- Multipart form-data mode ----
		if err := c.Request.ParseMultipartForm(32 << 20); err != nil {
			response.ValidationError(c, "Failed to parse form data: "+err.Error(), "")
			return
		}

		// Text fields
		device.OwnerType = c.PostForm("owner_type")
		device.DeviceType = c.PostForm("device_type")
		if assetTag := c.PostForm("asset_tag"); assetTag != "" {
			device.AssetTag = &assetTag
		}
		device.Brand = c.PostForm("brand")
		device.Model = c.PostForm("model")
		device.SerialNumber = c.PostForm("serial_number")
		if qrToken := c.PostForm("qr_token"); qrToken != "" {
			device.QRToken = &qrToken
		} else {
			token := uuid.New().String()
			device.QRToken = &token
		}

		// Create upload directory
		uploadPath := cfg.UploadPath + "/devices"
		if err := os.MkdirAll(uploadPath, 0755); err != nil {
			response.InternalError(c, "Failed to create upload directory")
			return
		}

		saveFile := func(fileHeader *multipart.FileHeader) (string, error) {
			if fileHeader == nil {
				return "", nil
			}
			ext := filepath.Ext(fileHeader.Filename)
			if ext == "" {
				ext = ".jpg"
			}
			filename := uuid.New().String() + ext
			dst := filepath.Join(uploadPath, filename)
			if err := c.SaveUploadedFile(fileHeader, dst); err != nil {
				return "", err
			}
			url := fmt.Sprintf("%s/uploads/devices/%s", cfg.BaseURL, filename)
			return url, nil
		}

		if frontFile, err := c.FormFile("front_photo"); err == nil {
			url, err := saveFile(frontFile)
			if err != nil {
				response.InternalError(c, "Failed to save front photo")
				return
			}
			device.FrontPhotoURL = url
		}
		if backFile, err := c.FormFile("back_photo"); err == nil {
			url, err := saveFile(backFile)
			if err != nil {
				response.InternalError(c, "Failed to save back photo")
				return
			}
			device.BackPhotoURL = url
		}

		if err := deviceRepo.Create(c.Request.Context(), &device); err != nil {
			response.InternalError(c, "Failed to register device")
			return
		}
		response.Created(c, "Device registered", deviceToResponse(&device))
	}
}

// GetDeviceHandler godoc
// @Summary      Get device by ID
// @Tags         devices
// @Produce      json
// @Param        id   path      string  true  "Device ID"
// @Success      200  {object}  response.ApiResponse{data=types.DeviceResponse}
// @Failure      400  {object}  response.ApiResponse
// @Failure      404  {object}  response.ApiResponse
// @Security     BearerAuth
// @Router       /api/v1/devices/{id} [get]
func GetDeviceHandler(deviceRepo repository.DeviceRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		idStr := c.Param("id")
		id, err := uuid.Parse(idStr)
		if err != nil {
			response.ValidationError(c, "Invalid device ID", "id")
			return
		}
		device, err := deviceRepo.GetByID(c.Request.Context(), id)
		if err != nil || device == nil {
			response.NotFound(c, "Device not found")
			return
		}
		response.Success(c, "Device fetched", deviceToResponse(device))
	}
}

// UpdateDeviceHandler godoc
// @Summary      Full update of a device (admin only)
// @Tags         devices
// @Accept       json
// @Produce      json
// @Param        id       path      string         true  "Device ID"
// @Param        request  body      models.Device  true  "Device fields to update"
// @Success      200      {object}  response.ApiResponse{data=types.DeviceResponse}
// @Failure      400      {object}  response.ApiResponse
// @Failure      404      {object}  response.ApiResponse
// @Security     BearerAuth
// @Router       /api/v1/devices/{id} [put]
func UpdateDeviceHandler(deviceRepo repository.DeviceRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		idStr := c.Param("id")
		id, err := uuid.Parse(idStr)
		if err != nil {
			response.ValidationError(c, "Invalid device ID", "id")
			return
		}
		device, err := deviceRepo.GetByID(c.Request.Context(), id)
		if err != nil || device == nil {
			response.NotFound(c, "Device not found")
			return
		}

		var updates models.Device
		if err := c.ShouldBindJSON(&updates); err != nil {
			response.ValidationError(c, err.Error(), "")
			return
		}

		device.AssetTag = updates.AssetTag
		device.Brand = updates.Brand
		device.Model = updates.Model
		device.FrontPhotoURL = updates.FrontPhotoURL
		device.BackPhotoURL = updates.BackPhotoURL
		device.Status = updates.Status

		if userIDStr, ok := middleware.GetUserID(c); ok {
			if uid, err := uuid.Parse(userIDStr); err == nil {
				device.UpdatedBy = &uid
			}
		}

		if err := deviceRepo.Update(c.Request.Context(), device); err != nil {
			response.InternalError(c, "Failed to update device")
			return
		}
		response.Success(c, "Device updated", deviceToResponse(device))
	}
}

// PatchDeviceHandler godoc
// @Summary      Partial update of a device
// @Description  Updates only the provided fields (e.g., photos, asset tag)
// @Tags         devices
// @Accept       json
// @Produce      json
// @Param        id       path      string  true  "Device ID"
// @Param        request  body      object  true  "Fields to update (any subset of device fields)"
// @Success      200      {object}  response.ApiResponse{data=types.DeviceResponse}
// @Failure      400      {object}  response.ApiResponse
// @Failure      404      {object}  response.ApiResponse
// @Security     BearerAuth
// @Router       /api/v1/devices/{id} [patch]
func PatchDeviceHandler(deviceRepo repository.DeviceRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		idStr := c.Param("id")
		id, err := uuid.Parse(idStr)
		if err != nil {
			response.ValidationError(c, "Invalid device ID", "id")
			return
		}
		var updates map[string]interface{}
		if err := c.ShouldBindJSON(&updates); err != nil {
			response.ValidationError(c, err.Error(), "")
			return
		}
		if err := deviceRepo.UpdateFields(c.Request.Context(), id, updates); err != nil {
			response.InternalError(c, "Update failed")
			return
		}
		updated, _ := deviceRepo.GetByID(c.Request.Context(), id)
		response.Success(c, "Device updated", deviceToResponse(updated))
	}
}

// ApproveDeviceHandler godoc
// @Summary      Approve a pending device
// @Description  Changes device status to "approved" and logs the action
// @Tags         devices
// @Produce      json
// @Param        id   path      string  true  "Device ID"
// @Success      200  {object}  response.ApiResponse{data=types.DeviceResponse}
// @Failure      400  {object}  response.ApiResponse
// @Failure      404  {object}  response.ApiResponse
// @Security     BearerAuth
// @Router       /api/v1/devices/{id}/approve [post]
func ApproveDeviceHandler(deviceRepo repository.DeviceRepository, auditRepo repository.AuditLogRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		idStr := c.Param("id")
		id, err := uuid.Parse(idStr)
		if err != nil {
			response.ValidationError(c, "Invalid device ID", "id")
			return
		}
		device, err := deviceRepo.GetByID(c.Request.Context(), id)
		if err != nil || device == nil {
			response.NotFound(c, "Device not found")
			return
		}
		if device.Status != "pending_approval" {
			response.ValidationError(c, "Device is not pending approval", "status")
			return
		}

		approverIDStr, _ := middleware.GetUserID(c)
		approverID, err := uuid.Parse(approverIDStr)
		if err != nil {
			response.InternalError(c, "Invalid approver ID")
			return
		}
		now := time.Now()
		device.Status = "approved"
		device.ApprovedBy = &approverID
		device.ApprovedAt = &now

		if err := deviceRepo.Update(c.Request.Context(), device); err != nil {
			response.InternalError(c, "Failed to approve device")
			return
		}

		auditRepo.Create(c.Request.Context(), &models.AuditLog{
			ActorID:    &approverID,
			Action:     "approve_device",
			TargetType: "device",
			TargetID:   &device.ID,
		})

		response.Success(c, "Device approved", deviceToResponse(device))
	}
}

// RejectDeviceHandler godoc
// @Summary      Reject a pending device
// @Description  Changes device status to "rejected", records the reason, and logs the action
// @Tags         devices
// @Accept       json
// @Produce      json
// @Param        id       path      string  true  "Device ID"
// @Param        request  body      object{rejection_reason=string}  true  "Rejection reason"
// @Success      200      {object}  response.ApiResponse{data=types.DeviceResponse}
// @Failure      400      {object}  response.ApiResponse
// @Failure      404      {object}  response.ApiResponse
// @Security     BearerAuth
// @Router       /api/v1/devices/{id}/reject [post]
func RejectDeviceHandler(deviceRepo repository.DeviceRepository, auditRepo repository.AuditLogRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		idStr := c.Param("id")
		id, err := uuid.Parse(idStr)
		if err != nil {
			response.ValidationError(c, "Invalid device ID", "id")
			return
		}
		device, err := deviceRepo.GetByID(c.Request.Context(), id)
		if err != nil || device == nil {
			response.NotFound(c, "Device not found")
			return
		}
		if device.Status != "pending_approval" {
			response.ValidationError(c, "Device is not pending approval", "status")
			return
		}

		var req struct {
			Reason string `json:"rejection_reason" binding:"required"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			response.ValidationError(c, err.Error(), "rejection_reason")
			return
		}

		approverIDStr, _ := middleware.GetUserID(c)
		approverID, err := uuid.Parse(approverIDStr)
		if err != nil {
			response.InternalError(c, "Invalid approver ID")
			return
		}
		now := time.Now()
		device.Status = "rejected"
		device.ApprovedBy = &approverID
		device.ApprovedAt = &now
		device.RejectionReason = req.Reason

		if err := deviceRepo.Update(c.Request.Context(), device); err != nil {
			response.InternalError(c, "Failed to reject device")
			return
		}

		auditRepo.Create(c.Request.Context(), &models.AuditLog{
			ActorID:    &approverID,
			Action:     "reject_device",
			TargetType: "device",
			TargetID:   &device.ID,
			Details:    models.JSONB{"reason": req.Reason},
		})

		response.Success(c, "Device rejected", deviceToResponse(device))
	}
}

// GenerateStickerHandler godoc
// @Summary      Generate device sticker
// @Description  Returns an HTML page with device sticker (QR code and asset tag)
// @Tags         devices
// @Produce      html
// @Param        id   path      string  true  "Device ID"
// @Success      200  {string}  html    "Sticker HTML"
// @Failure      400  {object}  response.ApiResponse
// @Failure      404  {object}  response.ApiResponse
// @Failure      500  {object}  response.ApiResponse
// @Security     BearerAuth
// @Router       /api/v1/devices/{id}/sticker [get]
func GenerateStickerHandler(deviceRepo repository.DeviceRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		idStr := c.Param("id")
		id, err := uuid.Parse(idStr)
		if err != nil {
			response.ValidationError(c, "Invalid device ID", "id")
			return
		}
		device, err := deviceRepo.GetByID(c.Request.Context(), id)
		if err != nil || device == nil {
			response.NotFound(c, "Device not found")
			return
		}

		assetTag := "N/A"
		if device.AssetTag != nil {
			assetTag = *device.AssetTag
		}
		qrToken := "N/A"
		if device.QRToken != nil {
			qrToken = *device.QRToken
		}

		c.Header("Content-Type", "text/html")
		c.String(http.StatusOK, `<html>
<head><title>Device Sticker</title></head>
<body>
<h1>Device Sticker</h1>
<p><strong>Asset Tag:</strong> %s</p>
<p><strong>QR Token:</strong> %s</p>
<small>Device ID: %s</small>
</body>
</html>`, assetTag, qrToken, device.ID)
	}
}