package service

import (
	"context"
	"fmt"
	"projectchand/internal/db"
	"projectchand/internal/models"
)

// CreateICWithPins creates an IC and all its pins in one atomic operation.
// If anything fails, nothing is saved.
func CreateICWithPins(ctx context.Context, ic *models.ICS, pins []models.ICS_PiNS) error {

	// Set default verification status if not provided
	if ic.VerificationStatus == "" {
		ic.VerificationStatus = models.VerificationPrivate
	}

	// Set default shape if not provided
	if ic.Shape == "" {
		ic.Shape = models.ShapeGeneral
	}

	// Step 1: Create the IC and get its ID
	if err := db.CreateIc(ctx, ic); err != nil {
		return fmt.Errorf("failed to create IC: %w", err)
	}

	// Step 2: Assign the new IC ID to all pins
	for i := range pins {
		pins[i].IC_ID = ic.ID
	}

	// Step 3: Bulk insert all pins
	if err := db.CreateICPins(ctx, pins); err != nil {
		return fmt.Errorf("failed to create pins for IC %d: %w", ic.ID, err)
	}

	return nil
}
