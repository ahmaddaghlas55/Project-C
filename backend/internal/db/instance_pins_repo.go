package db

import (
	"context"
	"fmt"
	"log"
	"projectchand/internal/models"
)

//========================================
// CREATE
//========================================

// CreateInstancePin creates a new instance pin in the database.
// This creates a pin for a specific instance of an IC or component.
// The InstanceID and ICPinID fields must be set before calling this function.
// Returns an error if the pin already exists or database operation fails.
func CreateInstancePin(pin *models.InstancePin) error {
	ctx := context.Background()

	query := `
		INSERT INTO instance_pins (instance_id, ic_pin_id, pin_label, direction)
		VALUES ($1, $2, $3, $4)
		RETURNING id
	`

	log.Printf("Creating instance pin: instance_id=%d, ic_pin_id=%d, label=%s",
		pin.InstanceID, pin.ICPinID, pin.PinLabel)

	err := Pool.QueryRow(ctx, query,
		pin.InstanceID, // $1
		pin.ICPinID,    // $2
		pin.PinLabel,   // $3
		pin.Direction). // $4
		Scan(&pin.ID)

	if err != nil {
		log.Printf("Database error: %v", err)
		return fmt.Errorf("failed to create instance pin: %v", err)
	}

	log.Printf("Instance pin created successfully with ID: %d", pin.ID)
	return nil
}

//========================================
// READ - By Instance
//========================================

// GetInstancePinsByInstance retrieves all pins for a specific instance.
// Returns an empty slice if the instance has no pins.
// Results are ordered by pin ID.
func GetInstancePinsByInstance(instanceID int) ([]models.InstancePin, error) {
	ctx := context.Background()

	query := `
		SELECT id, instance_id, ic_pin_id, pin_label, direction
		FROM instance_pins
		WHERE instance_id = $1
		ORDER BY id ASC
	`

	rows, err := Pool.Query(ctx, query, instanceID)
	if err != nil {
		return nil, fmt.Errorf("failed to get instance pins: %v", err)
	}
	defer rows.Close()

	var pins []models.InstancePin
	for rows.Next() {
		var pin models.InstancePin
		err := rows.Scan(&pin.ID, &pin.InstanceID, &pin.ICPinID,
			&pin.PinLabel, &pin.Direction)
		if err != nil {
			return nil, err
		}
		pins = append(pins, pin)
	}

	return pins, nil
}

//========================================
// READ - Single
//========================================

// GetInstancePinByID retrieves a single instance pin by its unique ID.
// Returns nil and an error if no pin with the given ID exists.
func GetInstancePinByID(pinID int) (*models.InstancePin, error) {
	ctx := context.Background()
	pin := &models.InstancePin{}

	query := `
		SELECT id, instance_id, ic_pin_id, pin_label, direction
		FROM instance_pins
		WHERE id = $1
	`

	err := Pool.QueryRow(ctx, query, pinID).
		Scan(&pin.ID, &pin.InstanceID, &pin.ICPinID,
			&pin.PinLabel, &pin.Direction)

	if err != nil {
		return nil, fmt.Errorf("instance pin not found: %v", err)
	}

	return pin, nil
}

//========================================
// DELETE - By Instance
//========================================

// DeleteInstancePinsByInstance deletes all pins for a specific instance.
// This is used when an instance is deleted to clean up its pins.
// Returns an error if the deletion fails.
func DeleteInstancePinsByInstance(instanceID int) error {
	ctx := context.Background()

	query := `DELETE FROM instance_pins WHERE instance_id = $1`

	result, err := Pool.Exec(ctx, query, instanceID)
	if err != nil {
		return fmt.Errorf("failed to delete instance pins: %v", err)
	}

	rowsAffected := result.RowsAffected()
	log.Printf("Deleted %d instance pins for instance ID=%d", rowsAffected, instanceID)
	return nil
}
