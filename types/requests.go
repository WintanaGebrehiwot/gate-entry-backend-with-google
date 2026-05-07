package types

import (
	"time"

	"github.com/google/uuid"
)

// Auth
type RegisterRequest struct {
	FullName    string `json:"full_name" binding:"required"`
	Email       string `json:"email" binding:"required,email"`
	Password    string `json:"password" binding:"required,min=6"`
	PhoneNumber string `json:"phone_number"`
	EmployeeID  string `json:"employee_id" binding:"required"`
	NationalID  string `json:"national_id"` // optional
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type RefreshRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

// Users
type CreateUserRequest struct {
	FullName    string `json:"full_name" binding:"required"`
	Email       string `json:"email" binding:"required,email"`
	Password    string `json:"password"` // optional, default Hello@123456
	PhoneNumber string `json:"phone_number"`
	EmployeeID  string `json:"employee_id" binding:"required"`
	Role        string `json:"role"`
	NationalID  string `json:"national_id"`
}

type UpdatePermissionsRequest struct {
	Permissions map[string]bool `json:"permissions" binding:"required"` // e.g. {"manage_users": true}
}

// Visitors
type CreateVisitorRequest struct {
	FullName     string `json:"full_name" binding:"required"`
	PhoneNumber  string `json:"phone_number"`
	Email        string `json:"email"`
	CompanyName  string `json:"company_name"`
	IDCardNumber string `json:"id_card_number"`
	NationalID   string `json:"national_id"`
}

// Scheduling
type CreateScheduleRequest struct {
	GuardID   uuid.UUID `json:"guard_id" binding:"required"`
	GateID    uuid.UUID `json:"gate_id" binding:"required"`
	StartTime time.Time `json:"start_time" binding:"required"`
	EndTime   time.Time `json:"end_time" binding:"required"`
	Status    string    `json:"status"` // optional, default "active"
}

type UpdateScheduleRequest struct {
	StartTime *time.Time `json:"start_time"`
	EndTime   *time.Time `json:"end_time"`
	Status    *string    `json:"status"`
}