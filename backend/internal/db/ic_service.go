package db

import (
	"context"
	"fmt"
	"log"
	"projectchand/internal/models"
)

// ================================================================
// IC SERVICE - HIGH-LEVEL OPERATIONS
// Combines multiple repository functions into single atomic operations
//	this is a basic idea there is a lot missing
// ================================================================

//================================================================
//							- what should this file DO ?
//	- this file will have a way to connect the ics_repo.go with ic_pins_repo.go
// 	- so instaed of calling alot of functions to create one IC i will connet them here
// 	- to have a one function call to do everything SO
//	-- have a function to create a new IC - PINs + logic + shape
//	-- another TO Update same stuff ^^^^^^^^^^^^^^^^^^^^^^^^^^^
//	-- another TO Delete ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
//  !- for a single pin there is no need here on ic_pins_repo.go  will do it
//
//================================================================

// ========================================
// CREATE IC WITH PINS (ATOMIC)
// ========================================

// CreateICWithPins creates an IC and all its pins in a single transaction.
// If any operation fails, everything is rolled back.
// This is the recommended way to create a complete IC.
func CreateICWithPins(ic *models.ICS, pins []models.ICS_PiNS) error {
	ctx := context.Background()

	// Start transaction
	tx, err := Pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to start transaction: %v", err)
	}
	defer tx.Rollback(ctx)

	// Step 1: Create IC
	icQuery := `
		INSERT INTO ics (owner, name, description, family, ic_number, pin_count, 
		                 logic_code, syntax_valid, verification_status, shape)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		RETURNING id, created_at, updated_at
	`

	err = tx.QueryRow(ctx, icQuery,
		ic.Owner, ic.Name, ic.Description, ic.Family, ic.IC_number,
		ic.Pin_Count, ic.Logic_code, ic.Syntax_valid,
		ic.VerificationStatus, ic.Shape).
		Scan(&ic.ID, &ic.Created_AT, &ic.Updated_AT)

	if err != nil {
		return fmt.Errorf("failed to create IC: %v", err)
	}

	log.Printf("IC created in transaction: ID=%d, name=%s", ic.ID, ic.Name)

	// Step 2: Create all pins
	if len(pins) > 0 {
		pinQuery := `
			INSERT INTO ics_pins (ic_id, pin_name, direction, pin_index)
			VALUES ($1, $2, $3, $4)
			RETURNING id, created_at
		`

		for i := range pins {
			// Set IC_ID for each pin
			pins[i].IC_ID = ic.ID

			err := tx.QueryRow(ctx, pinQuery,
				pins[i].IC_ID,
				pins[i].Name,
				pins[i].Direction,
				pins[i].Pin_Index).
				Scan(&pins[i].ID_PINS, &pins[i].Created_AT)

			if err != nil {
				return fmt.Errorf("failed to create pin '%s': %v", pins[i].Name, err)
			}
		}

		log.Printf("Created %d pins for IC %d", len(pins), ic.ID)
	}

	// Step 3: Commit transaction
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit transaction: %v", err)
	}

	log.Printf("IC with pins created successfully: ID=%d", ic.ID)
	return nil
}

// ========================================
// UPDATE IC WITH PINS (ATOMIC)
// ========================================

// UpdateICWithPins updates an IC and replaces all its pins in a single transaction.
// Old pins are deleted and new pins are created.
// Use this when user redesigns the IC's pinout.
func UpdateICWithPins(ic *models.ICS, newPins []models.ICS_PiNS) error {
	ctx := context.Background()

	tx, err := Pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to start transaction: %v", err)
	}
	defer tx.Rollback(ctx)

	// Step 1: Update IC metadata
	updateICQuery := `
		UPDATE ics
		SET name = $1, description = $2, family = $3, ic_number = $4,
		    pin_count = $5, logic_code = $6, shape = $7, updated_at = CURRENT_TIMESTAMP
		WHERE id = $8
	`

	result, err := tx.Exec(ctx, updateICQuery,
		ic.Name, ic.Description, ic.Family, ic.IC_number,
		ic.Pin_Count, ic.Logic_code, ic.Shape, ic.ID)

	if err != nil {
		return fmt.Errorf("failed to update IC: %v", err)
	}

	rowsAffected := result.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("IC not found: id=%d", ic.ID)
	}

	// Step 2: Delete old pins
	_, err = tx.Exec(ctx, `DELETE FROM ics_pins WHERE ic_id = $1`, ic.ID)
	if err != nil {
		return fmt.Errorf("failed to delete old pins: %v", err)
	}

	// Step 3: Create new pins
	if len(newPins) > 0 {
		pinQuery := `
			INSERT INTO ics_pins (ic_id, pin_name, direction, pin_index)
			VALUES ($1, $2, $3, $4)
			RETURNING id, created_at
		`

		for i := range newPins {
			newPins[i].IC_ID = ic.ID

			err := tx.QueryRow(ctx, pinQuery,
				newPins[i].IC_ID,
				newPins[i].Name,
				newPins[i].Direction,
				newPins[i].Pin_Index).
				Scan(&newPins[i].ID_PINS, &newPins[i].Created_AT)

			if err != nil {
				return fmt.Errorf("failed to create pin '%s': %v", newPins[i].Name, err)
			}
		}
	}

	// Step 4: Commit
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit transaction: %v", err)
	}

	log.Printf("IC updated with new pins: ID=%d", ic.ID)
	return nil
}

// ========================================
// DELETE IC (CASCADE)
// ========================================

// DeleteICComplete removes an IC and all related data.
// This cascades to pins, layouts, instances, and connections automatically.
// Includes ownership check.
func DeleteICComplete(icID int, ownerID int) error {
	// Just use the existing DeleteIC function (already has ownership check)
	return DeleteIC(icID, ownerID)
}

// ========================================
// CLONE IC
// ========================================

// CloneIC creates a copy of an IC with all its pins.
// The new IC gets a new name and belongs to the specified owner.
func CloneIC(originalICID int, newOwnerID int, newName string) (*models.ICS, error) {
	ctx := context.Background()

	// Get original IC
	originalIC, err := GetIcByID(originalICID)
	if err != nil {
		return nil, fmt.Errorf("original IC not found: %v", err)
	}

	// Get original pins
	originalPins, err := GetAllPinsForIC(originalICID)
	if err != nil {
		return nil, fmt.Errorf("failed to get original pins: %v", err)
	}

	// Create new IC with copied data
	newIC := models.ICS{
		Owner:              newOwnerID,
		Name:               newName,
		Description:        originalIC.Description + " (cloned)",
		Family:             originalIC.Family,
		IC_number:          originalIC.IC_number,
		Pin_Count:          originalIC.Pin_Count,
		Logic_code:         originalIC.Logic_code,
		Shape:              originalIC.Shape,
		VerificationStatus: "private", // Reset to private
	}

	// Copy pin data (without IDs)
	newPins := make([]models.ICS_PiNS, len(originalPins))
	for i, pin := range originalPins {
		newPins[i] = models.ICS_PiNS{
			Name:      pin.Name,
			Direction: pin.Direction,
			Pin_Index: pin.Pin_Index,
		}
	}

	// Create IC with pins atomically
	err = CreateICWithPins(&newIC, newPins)
	if err != nil {
		return nil, fmt.Errorf("failed to clone IC: %v", err)
	}

	log.Printf("IC cloned: original=%d, new=%d", originalICID, newIC.ID)
	return &newIC, nil
}
