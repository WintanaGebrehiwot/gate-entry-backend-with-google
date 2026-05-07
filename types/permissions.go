package types

// Fine-grained permissions for admins (stored in User.Permissions JSONB)
const (
	PermManageUsers     = "manage_users"
	PermManageSchedules = "manage_schedules"
	PermManageVisitors  = "manage_visitors"
	PermViewReports     = "view_reports"
	PermManageDevices   = "manage_devices"
	PermManageGates     = "manage_gates"
	PermManageAuditLogs = "manage_audit_logs"
	PermSuperAdmin      = "super_admin" // implies all permissions
)

var AllPermissions = []string{
	PermManageUsers,
	PermManageSchedules,
	PermManageVisitors,
	PermViewReports,
	PermManageDevices,
	PermManageGates,
	PermManageAuditLogs,
}