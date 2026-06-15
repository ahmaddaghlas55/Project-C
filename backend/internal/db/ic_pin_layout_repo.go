package db

import (
	"context"
	"fmt"
	"log"
	"projectchand/internal/models"
)

// ========================================
// CREATE - Single Layout
// ========================================

// CreatePinLayout creates a layout position for a single pin.
// Each pin can only have ONE layout (enforced by UNIQUE constraint on pin_id).
// Returns an error if pin already has a layout.
//
// Parameters:
//   - layout: Pointer to ICPinLayout struct with PinID, X, Y, Side, SideIndex set
//
// The function sets:
//   - ID (returned from database)
//
// Returns:
//   - error: nil on success, error message if creation fails
func CreatePinLayout(ctx context.Context, layout *models.ICPinLayout) error {

	// Validate side value against allowed constants
	validSides := map[string]bool{
		models.SideTop:    true,
		models.SideBottom: true,
		models.SideLeft:   true,
		models.SideRight:  true,
	}

	if !validSides[layout.Side] {
		return fmt.Errorf("invalid side: %s", layout.Side)
	}

	query := `
		INSERT INTO ic_pin_layout (pin_id, x, y, side, side_index)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at
	`

	log.Printf("Creating pin layout: pin_id=%d, side=%s, index=%d",
		layout.PinID, layout.Side, layout.SideIndex)

	// Execute insert and get generated ID
	err := Pool.QueryRow(ctx, query,
		layout.PinID,      // $1 - Foreign key to ics_pins
		layout.X,          // $2 - X coordinate for rendering
		layout.Y,          // $3 - Y coordinate for rendering
		layout.Side,       // $4 - Which side: top/bottom/left/right
		layout.SideIndex). // $5 - Position on that side (1st, 2nd, 3rd...)
		Scan(&layout.ID, &layout.CreatedAt)

	if err != nil {
		log.Printf("Database error: %v", err)
		return fmt.Errorf("failed to create pin layout: %w", err)
	}

	log.Printf("Pin layout created successfully with ID: %d", layout.ID)
	return nil
}

// CreatePinLayouts creates multiple layouts in a single transaction.
func CreatePinLayouts(ctx context.Context, layouts []models.ICPinLayout) error {

	if len(layouts) == 0 {
		return nil
	}

	tx, err := Pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to start transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	query := `
		INSERT INTO ic_pin_layout (pin_id, x, y, side, side_index)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at
	`

	for i := range layouts {
		err := tx.QueryRow(ctx, query,
			layouts[i].PinID,
			layouts[i].X,
			layouts[i].Y,
			layouts[i].Side,
			layouts[i].SideIndex).
			Scan(&layouts[i].ID, &layouts[i].CreatedAt)

		if err != nil {
			return fmt.Errorf("failed to create layout for pin %d: %w", layouts[i].PinID, err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

// GetPinLayoutByID retrieves a pin layout by its ID.
func GetPinLayoutByID(ctx context.Context, id int) (*models.ICPinLayout, error) {
	layout := &models.ICPinLayout{}

	query := `
		SELECT id, pin_id, x, y, side, side_index
		FROM ic_pin_layout
		WHERE id = $1
	`

	err := Pool.QueryRow(ctx, query, id).
		Scan(&layout.ID, &layout.PinID, &layout.X, &layout.Y,
			&layout.Side, &layout.SideIndex)

	if err != nil {
		return nil, fmt.Errorf("pin layout not found: %w", err)
	}

	return layout, nil
}

// GetPinLayoutByPinID retrieves the layout for a specific pin.
func GetPinLayoutByPinID(ctx context.Context, pinID int) (*models.ICPinLayout, error) {
	layout := &models.ICPinLayout{}

	query := `
		SELECT id, pin_id, x, y, side, side_index
		FROM ic_pin_layout
		WHERE pin_id = $1
	`

	err := Pool.QueryRow(ctx, query, pinID).
		Scan(&layout.ID, &layout.PinID, &layout.X, &layout.Y,
			&layout.Side, &layout.SideIndex)

	if err != nil {
		return nil, fmt.Errorf("layout not found for pin %d: %w", pinID, err)
	}

	return layout, nil
}

// GetAllLayoutsForIC retrieves all pin layouts for an IC, ordered by side and position.
func GetAllLayoutsForIC(ctx context.Context, icID int) ([]models.ICPinLayout, error) {

	query := `
		SELECT pl.id, pl.pin_id, pl.x, pl.y, pl.side, pl.side_index
		FROM ic_pin_layout pl
		JOIN ics_pins ip ON pl.pin_id = ip.id
		WHERE ip.ic_id = $1
		ORDER BY 
			CASE pl.side
				WHEN 'top' THEN 1
				WHEN 'right' THEN 2
				WHEN 'bottom' THEN 3
				WHEN 'left' THEN 4
			END,
			pl.side_index ASC
	`

	rows, err := Pool.Query(ctx, query, icID)
	if err != nil {
		return nil, fmt.Errorf("failed to get IC pin layouts: %w", err)
	}
	defer rows.Close()

	var layouts []models.ICPinLayout
	for rows.Next() {
		var layout models.ICPinLayout
		err := rows.Scan(&layout.ID, &layout.PinID, &layout.X, &layout.Y,
			&layout.Side, &layout.SideIndex)
		if err != nil {
			return nil, err
		}
		layouts = append(layouts, layout)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate IC pin layouts: %w", err)
	}

	return layouts, nil
}

// GetLayoutsBySide retrieves all pin layouts on a specific side of an IC.
func GetLayoutsBySide(ctx context.Context, icID int, side string) ([]models.ICPinLayout, error) {

	validSides := map[string]bool{
		models.SideTop:    true,
		models.SideBottom: true,
		models.SideLeft:   true,
		models.SideRight:  true,
	}

	if !validSides[side] {
		return nil, fmt.Errorf("invalid side: %s", side)
	}

	query := `
		SELECT pl.id, pl.pin_id, pl.x, pl.y, pl.side, pl.side_index
		FROM ic_pin_layout pl
		JOIN ics_pins ip ON pl.pin_id = ip.id
		WHERE ip.ic_id = $1 AND pl.side = $2
		ORDER BY pl.side_index ASC
	`

	rows, err := Pool.Query(ctx, query, icID, side)
	if err != nil {
		return nil, fmt.Errorf("failed to get layouts by side: %w", err)
	}
	defer rows.Close()

	var layouts []models.ICPinLayout
	for rows.Next() {
		var layout models.ICPinLayout
		err := rows.Scan(&layout.ID, &layout.PinID, &layout.X, &layout.Y,
			&layout.Side, &layout.SideIndex)
		if err != nil {
			return nil, err
		}
		layouts = append(layouts, layout)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate layouts by side: %w", err)
	}

	return layouts, nil
}

// PinWithLayout combines pin information with layout for rendering.
type PinWithLayout struct {
	PinID     int    `json:"pin_id"`
	PinName   string `json:"pin_name"`
	Direction string `json:"direction"`
	PinIndex  int    `json:"pin_index"`
	X         int    `json:"x"`
	Y         int    `json:"y"`
	Side      string `json:"side"`
	SideIndex int    `json:"side_index"`
}

// GetPinsWithLayoutForIC retrieves all pins with their layout information for an IC.
func GetPinsWithLayoutForIC(ctx context.Context, icID int) ([]PinWithLayout, error) {

	query := `
		SELECT 
			ip.id as pin_id,
			ip.pin_name,
			ip.direction,
			ip.pin_index,
			pl.x,
			pl.y,
			pl.side,
			pl.side_index
		FROM ics_pins ip
		LEFT JOIN ic_pin_layout pl ON ip.id = pl.pin_id
		WHERE ip.ic_id = $1
		ORDER BY ip.pin_index ASC
	`

	rows, err := Pool.Query(ctx, query, icID)
	if err != nil {
		return nil, fmt.Errorf("failed to get pins with layout: %w", err)
	}
	defer rows.Close()

	var pins []PinWithLayout
	for rows.Next() {
		var pin PinWithLayout
		err := rows.Scan(&pin.PinID, &pin.PinName, &pin.Direction, &pin.PinIndex,
			&pin.X, &pin.Y, &pin.Side, &pin.SideIndex)
		if err != nil {
			return nil, err
		}
		pins = append(pins, pin)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate pins with layout: %w", err)
	}

	return pins, nil
}

// UpdatePinLayout updates the position and side of an existing pin layout.
func UpdatePinLayout(ctx context.Context, layout *models.ICPinLayout) error {

	validSides := map[string]bool{
		models.SideTop:    true,
		models.SideBottom: true,
		models.SideLeft:   true,
		models.SideRight:  true,
	}

	if !validSides[layout.Side] {
		return fmt.Errorf("invalid side: %s", layout.Side)
	}

	query := `
		UPDATE ic_pin_layout
		SET x = $1, y = $2, side = $3, side_index = $4
		WHERE id = $5
	`

	result, err := Pool.Exec(ctx, query,
		layout.X,
		layout.Y,
		layout.Side,
		layout.SideIndex,
		layout.ID)

	if err != nil {
		return fmt.Errorf("failed to update pin layout: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("pin layout not found: id=%d", layout.ID)
	}

	return nil
}

// DeletePinLayout removes a pin layout by ID.
func DeletePinLayout(ctx context.Context, id int) error {

	query := `DELETE FROM ic_pin_layout WHERE id = $1`

	result, err := Pool.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete pin layout: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("pin layout not found: id=%d", id)
	}

	return nil
}

// DeleteAllLayoutsForIC removes all pin layouts for an IC.
func DeleteAllLayoutsForIC(ctx context.Context, icID int) error {

	query := `
		DELETE FROM ic_pin_layout
		WHERE pin_id IN (SELECT id FROM ics_pins WHERE ic_id = $1)
	`

	_, err := Pool.Exec(ctx, query, icID)
	if err != nil {
		return fmt.Errorf("failed to delete IC pin layouts: %w", err)
	}

	return nil
}

// GenerateDefaultLayout creates a standard DIP layout with pins on left and right sides.
func GenerateDefaultLayout(ctx context.Context, icID int, chipWidth int, chipHeight int) error {
	pins, err := GetAllPinsForIC(ctx, icID)
	if err != nil {
		return err
	}

	totalPins := len(pins)
	if totalPins == 0 {
		return fmt.Errorf("IC has no pins")
	}

	pinsPerSide := (totalPins + 1) / 2
	spacing := chipHeight / (pinsPerSide + 1)

	var layouts []models.ICPinLayout

	for i, pin := range pins {
		var layout models.ICPinLayout
		layout.PinID = pin.ID

		if i < pinsPerSide {
			layout.Side = models.SideLeft
			layout.SideIndex = i + 1
			layout.X = 0
			layout.Y = spacing * (i + 1)
		} else {
			sidePos := i - pinsPerSide
			layout.Side = models.SideRight
			layout.SideIndex = sidePos + 1
			layout.X = chipWidth
			layout.Y = spacing * (sidePos + 1)
		}

		layouts = append(layouts, layout)
	}

	return CreatePinLayouts(ctx, layouts)
}

// ValidateICLayout checks if all pins have layouts and no duplicate positions exist.
func ValidateICLayout(ctx context.Context, icID int) (bool, error) {
	pins, err := GetAllPinsForIC(ctx, icID)
	if err != nil {
		return false, err
	}

	layouts, err := GetAllLayoutsForIC(ctx, icID)
	if err != nil {
		return false, err
	}

	if len(pins) != len(layouts) {
		return false, fmt.Errorf("not all pins have layouts: %d pins, %d layouts",
			len(pins), len(layouts))
	}

	positions := make(map[string]bool)
	for _, layout := range layouts {
		key := fmt.Sprintf("%s-%d", layout.Side, layout.SideIndex)
		if positions[key] {
			return false, fmt.Errorf("duplicate position: %s", key)
		}
		positions[key] = true
	}

	return true, nil
}
