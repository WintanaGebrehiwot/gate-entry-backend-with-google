package handlers

import (
	"gate_entry/internal/repository"
	"gate_entry/internal/response"

	"github.com/gin-gonic/gin"
)

// DashboardStatsHandler godoc
// @Summary      Get dashboard statistics
// @Description  Returns counts of pending devices, active visits, and today's scans
// @Tags         dashboard
// @Produce      json
// @Success      200  {object}  response.ApiResponse{data=object{pending_devices=int,active_visits=int,today_scans=int}}
// @Failure      500  {object}  response.ApiResponse
// @Security     BearerAuth
// @Router       /api/v1/dashboard/stats [get]
func DashboardStatsHandler(deviceRepo repository.DeviceRepository, visitRepo repository.VisitRepository, scanRepo repository.ScanEventRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		pendingDevices, _ := deviceRepo.CountByStatus(c.Request.Context(), "pending_approval")
		activeVisits, _ := visitRepo.CountActive(c.Request.Context())
		todayScans, _ := scanRepo.CountToday(c.Request.Context())

		response.Success(c, "Dashboard stats", gin.H{
			"pending_devices": pendingDevices,
			"active_visits":   activeVisits,
			"today_scans":     todayScans,
		})
	}
}

// RecentScansHandler godoc
// @Summary      Get recent scan events
// @Description  Returns the latest 50 scan events
// @Tags         dashboard
// @Produce      json
// @Success      200  {object}  response.ApiResponse{data=[]models.ScanEvent}
// @Failure      500  {object}  response.ApiResponse
// @Security     BearerAuth
// @Router       /api/v1/dashboard/recent-scans [get]
func RecentScansHandler(scanRepo repository.ScanEventRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		events, err := scanRepo.ListRecent(c.Request.Context(), 50)
		if err != nil {
			response.InternalError(c, "Failed to fetch recent scans")
			return
		}
		response.Success(c, "Recent scans", events)
	}
}