package handlers

import (
	"context"
	"fmt"

	"gate_entry/internal/repository"
)

// validateUniqueFields checks that email, phone, and national ID are not
// already used by any user (employee) or visitor.
func validateUniqueFields(ctx context.Context,
	userRepo repository.UserRepository,
	visitorRepo repository.VisitorRepository,
	email, phone, nationalID string) error {

	if email != "" {
		u, _ := userRepo.GetByEmail(ctx, email)
		if u != nil {
			return fmt.Errorf("email already registered by an employee")
		}
		v, _ := visitorRepo.GetByEmail(ctx, email)
		if v != nil {
			return fmt.Errorf("email already registered by a visitor")
		}
	}

	if phone != "" {
		u, _ := userRepo.GetByPhoneNumber(ctx, phone)
		if u != nil {
			return fmt.Errorf("phone number already registered by an employee")
		}
		v, _ := visitorRepo.GetByPhoneNumber(ctx, phone)
		if v != nil {
			return fmt.Errorf("phone number already registered by a visitor")
		}
	}

	if nationalID != "" {
		u, _ := userRepo.GetByNationalID(ctx, nationalID)
		if u != nil {
			return fmt.Errorf("national ID already registered by an employee")
		}
		v, _ := visitorRepo.GetByNationalID(ctx, nationalID)
		if v != nil {
			return fmt.Errorf("national ID already registered by a visitor")
		}
	}

	return nil
}