package db

import (
	"context"
	"fmt"
	"log"
	"projectchand/internal/models"
)

// ========================================
// CREATE - Single Pin
// ========================================

// CreateICPin adds a single pin to an IC.
// The Pin_Index must be unique for this IC.
// Returns an error if Pin_Index already exists for this IC.
// Use this function When you want to add a new pin into an
// existing IC
// to add a whole IC use
//
//	CreateICPins()
func CreateICPin(ctx context.Context, pin *models.ICS_PiNS) error {

	query := `
		INSERT INTO ics_pins (ic_id, pin_name, direction, pin_index)
		VALUES ($1, $2, $3, $4)
		RETURNING id, created_at
	`

	log.Printf("Creating pin: ic_id=%d, name=%s, index=%d", pin.IC_ID, pin.Name, pin.Pin_Index)

	err := Pool.QueryRow(ctx, query,
		pin.IC_ID,
		pin.Name,
		pin.Direction,
		pin.Pin_Index).
		Scan(&pin.ID, &pin.Created_AT)

	if err != nil {
		log.Printf("Database error: %v", err)
		return fmt.Errorf("failed to create IC pin: %w", err)
	}

	log.Printf("IC pin created successfully with ID: %d", pin.ID)
	return nil
}

// ========================================
// CREATE - Bulk Insert (Multiple Pins)
// ========================================

// CreateICPins adds multiple pins to an IC in a single transaction.
// This is much faster than calling CreateICPin multiple times.
// All pins are added or none (atomic operation)
// Use this function when you want to add the Whole IC.
func CreateICPins(ctx context.Context, pins []models.ICS_PiNS) error {

	if len(pins) == 0 {
		return nil
	}

	tx, err := Pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to start transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	query := `
		INSERT INTO ics_pins (ic_id, pin_name, direction, pin_index)
		VALUES ($1, $2, $3, $4)
		RETURNING id, created_at
	`

	for i := range pins {
		err := tx.QueryRow(ctx, query,
			pins[i].IC_ID,
			pins[i].Name,
			pins[i].Direction,
			pins[i].Pin_Index).
			Scan(&pins[i].ID, &pins[i].Created_AT)

		if err != nil {
			return fmt.Errorf("failed to create pin %s: %w", pins[i].Name, err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	log.Printf("Created %d pins for IC %d", len(pins), pins[0].IC_ID)
	return nil
}

// ========================================
// READ - Single Pin
// ========================================

func GetICPinByID(ctx context.Context, id int) (*models.ICS_PiNS, error) {
	pin := &models.ICS_PiNS{}

	query := `
		SELECT id, ic_id, pin_name, direction, pin_index, created_at
		FROM ics_pins
		WHERE id = $1
	`

	err := Pool.QueryRow(ctx, query, id).
		Scan(&pin.ID, &pin.IC_ID, &pin.Name, &pin.Direction, &pin.Pin_Index, &pin.Created_AT)

	if err != nil {
		return nil, fmt.Errorf("IC pin not found: %w", err)
	}

	return pin, nil
}

// ========================================
// READ - All Pins for an IC
// ========================================

func GetAllPinsForIC(ctx context.Context, icID int) ([]models.ICS_PiNS, error) {

	query := `
		SELECT id, ic_id, pin_name, direction, pin_index, created_at
		FROM ics_pins
		WHERE ic_id = $1
		ORDER BY pin_index ASC
	`

	rows, err := Pool.Query(ctx, query, icID)
	if err != nil {
		return nil, fmt.Errorf("failed to get IC pins: %w", err)
	}
	defer rows.Close()

	var pins []models.ICS_PiNS
	for rows.Next() {
		var pin models.ICS_PiNS
		err := rows.Scan(&pin.ID, &pin.IC_ID, &pin.Name, &pin.Direction,
			&pin.Pin_Index, &pin.Created_AT)
		if err != nil {
			return nil, err
		}
		pins = append(pins, pin)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate IC pins: %w", err)
	}

	return pins, nil
}

// ========================================
// READ - Pins by Direction
// ========================================

func GetPinsByDirection(ctx context.Context, icID int, direction string) ([]models.ICS_PiNS, error) {

	validDirections := map[string]bool{
		models.DirectionInput:         true,
		models.DirectionOutput:        true,
		models.DirectionBidirectional: true,
	}

	if !validDirections[direction] {
		return nil, fmt.Errorf("invalid direction: %s", direction)
	}

	query := `
		SELECT id, ic_id, pin_name, direction, pin_index, created_at
		FROM ics_pins
		WHERE ic_id = $1 AND direction = $2
		ORDER BY pin_index ASC
	`

	rows, err := Pool.Query(ctx, query, icID, direction)
	if err != nil {
		return nil, fmt.Errorf("failed to get pins by direction: %w", err)
	}
	defer rows.Close()

	var pins []models.ICS_PiNS
	for rows.Next() {
		var pin models.ICS_PiNS
		err := rows.Scan(&pin.ID, &pin.IC_ID, &pin.Name, &pin.Direction,
			&pin.Pin_Index, &pin.Created_AT)
		if err != nil {
			return nil, err
		}
		pins = append(pins, pin)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate pins by direction: %w", err)
	}

	return pins, nil
}

// ========================================
// READ - Count Pins
// ========================================

func CountPinsForIC(ctx context.Context, icID int) (int, error) {

	query := `SELECT COUNT(*) FROM ics_pins WHERE ic_id = $1`

	var count int
	err := Pool.QueryRow(ctx, query, icID).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to count pins: %w", err)
	}

	return count, nil
}

// ========================================
// UPDATE
// ========================================

func UpdateICPin(ctx context.Context, pin *models.ICS_PiNS) error {

	query := `
		UPDATE ics_pins
		SET pin_name = $1,
		    direction = $2,
		    pin_index = $3
		WHERE id = $4
	`

	result, err := Pool.Exec(ctx, query,
		pin.Name,
		pin.Direction,
		pin.Pin_Index,
		pin.ID)

	if err != nil {
		return fmt.Errorf("failed to update IC pin: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("IC pin not found: id=%d", pin.ID)
	}

	log.Printf("IC pin updated successfully: ID=%d", pin.ID)
	return nil
}

// ========================================
// DELETE - Single Pin
// ========================================

func DeleteICPin(ctx context.Context, id int) error {

	query := `DELETE FROM ics_pins WHERE id = $1`

	result, err := Pool.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete IC pin: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("IC pin not found: id=%d", id)
	}

	log.Printf("IC pin deleted successfully: ID=%d", id)
	return nil
}

// ========================================
// DELETE - All Pins for IC
// ========================================

func DeleteAllPinsForIC(ctx context.Context, icID int) error {

	query := `DELETE FROM ics_pins WHERE ic_id = $1`

	result, err := Pool.Exec(ctx, query, icID)
	if err != nil {
		return fmt.Errorf("failed to delete IC pins: %w", err)
	}

	log.Printf("Deleted %d pins for IC %d", result.RowsAffected(), icID)
	return nil
}

// ========================================
// UTILITY - Validate Pin Configuration
// ========================================

func ValidatePinConfiguration(ctx context.Context, icID int, expectedPinCount int) (bool, error) {
	pins, err := GetAllPinsForIC(ctx, icID)
	if err != nil {
		return false, err
	}

	if len(pins) != expectedPinCount {
		return false, fmt.Errorf("expected %d pins, got %d", expectedPinCount, len(pins))
	}

	for i, pin := range pins {
		expectedIndex := i + 1
		if pin.Pin_Index != expectedIndex {
			return false, fmt.Errorf("pin index mismatch: expected %d, got %d", expectedIndex, pin.Pin_Index)
		}
	}

	return true, nil
}
