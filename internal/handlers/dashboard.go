package handlers

import (
	"gate_entry/internal/repository"
	"gate_entry/internal/response"

	"github.com/gin-gonic/gin"
)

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