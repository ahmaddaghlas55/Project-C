package db

import (
	"context"
	"fmt"
	"log"

	"projectchand/internal/models"
)

// CreateIc creates a new IC in the database with the provided details.
// The owner field must be set before calling this function.
// Returns an error if the IC name already exists or database operation fails.
func CreateIc(ctx context.Context, ic *models.ICS) error {
	query := `
	INSERT INTO ics
	(
		owner, name, description, family, ic_number,
		pin_count, logic_code, syntax_valid,
		verification_status,shape
	) 
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)	
		RETURNING id,created_at,updated_at
	`

	log.Printf("creating IC: name=%s,owner=%d", ic.Name, ic.Owner)
	err := Pool.QueryRow(ctx, query,
		ic.Owner,              // $1
		ic.Name,               // $2
		ic.Description,        // $3
		ic.Family,             // $4
		ic.IC_number,          // $5
		ic.Pin_Count,          // $6
		ic.Logic_code,         // $7
		ic.Syntax_valid,       // $8
		ic.VerificationStatus, // $9
		ic.Shape).             // $10
		Scan(&ic.ID, &ic.Created_AT, &ic.UpdatedAt)

	if err != nil {
		log.Printf("DataBase error : %v", err)
		return fmt.Errorf("failed to create IC: %w", err)
	}
	log.Printf("IC created successfully with ID: %d at %s", ic.ID, ic.Created_AT.Format("2006-01-02 15:04:05"))
	return nil
}

// GetIcByID retrieves a single IC from the database by its unique ID.
// Returns nil and an error if no IC with the given ID exists.
func GetIcByID(ctx context.Context, ID int) (*models.ICS, error) {
	ic := &models.ICS{}

	query := `
		SELECT id,owner,name,description,family,ic_number,pin_count,
		logic_code,syntax_valid,verification_status,shape
		from ics 
		where id = $1
	`
	err := Pool.QueryRow(ctx, query, ID).Scan(&ic.ID, &ic.Owner, &ic.Name, &ic.Description, &ic.Family,
		&ic.IC_number, &ic.Pin_Count, &ic.Logic_code, &ic.Syntax_valid, &ic.VerificationStatus, &ic.Shape)

	if err != nil {
		return nil, fmt.Errorf("failed to get IC: %w", err)
	}
	return ic, nil
}

// UpdateIC updates user-editable fields of an existing IC.
// Fields updated: name, description, family, ic_number, pin_count, logic_code, shape.
// Fields NOT updated: syntax_valid (use UpdateICSyntaxValid), verification_status (use UpdateICVerificationStatus).
// Returns an error if the IC is not found.
func UpdateIC(ctx context.Context, ic *models.ICS) error {
	query := `
		UPDATE ics 
		SET name = $1,
		description = $2,
		family =  $3,
		ic_number = $4,
		pin_count = $5,
		logic_code = $6,
		shape = $7,
		updated_at = CURRENT_TIMESTAMP
		where id = $8
	`
	result, err := Pool.Exec(ctx, query,
		ic.Name,        //$1
		ic.Description, //$2
		ic.Family,      //$3
		ic.IC_number,   //$4
		ic.Pin_Count,   //$5
		ic.Logic_code,  //$6
		ic.Shape,       //$7
		ic.ID)          //$8

	if err != nil {
		return fmt.Errorf("failed to update IC: %w", err)
	}
	RowsAffected := result.RowsAffected()
	if RowsAffected == 0 {
		return fmt.Errorf("IC not found: %d", ic.ID)

	}
	log.Printf("IC updated successfully: ID:%d", ic.ID)
	return nil
}

//=============================================================

// UpdateICVerificationStatus updates the verification status of an IC (admin only).
// Valid status values:
//   - private
//   - verified
//   - public
//
// When set to 'verified' or 'public',
//
//	the verified_at timestamp is automatically set.
//
// Returns an error if the status is invalid or IC is not found.

func UpdateICVerificationStatus(ctx context.Context, icID int, status string) error {
	// Validate status
	validStatuses := map[string]bool{
		"private":  true,
		"verified": true,
		"public":   true,
	}

	if !validStatuses[status] {
		return fmt.Errorf("invalid verification status: %s", status)
	}

	query := `
		UPDATE ics
		SET verification_status = $1,
		    verified_at = CASE 
		        WHEN $1 = 'verified' OR $1 = 'public' THEN CURRENT_TIMESTAMP 
		        ELSE NULL 
		    END,
		    updated_at = CURRENT_TIMESTAMP
		WHERE id = $2
	`

	result, err := Pool.Exec(ctx, query, status, icID)
	if err != nil {
		return fmt.Errorf("failed to update verification status: %w", err)
	}

	rowsAffected := result.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("IC not found: id=%d", icID)
	}

	log.Printf("IC verification status updated: ID=%d, status=%s", icID, status)
	return nil
}

// UpdateICSyntaxValid updates the syntax validation status of an IC.
// This should only be called by the compiler/validator after syntax checking.
// Set isValid to true if the logic code is syntactically correct, false otherwise.
func UpdateICSyntaxValid(ctx context.Context, icID int, isValid bool) error {
	query := `
		UPDATE ics
		SET syntax_valid = $1,
		    updated_at = CURRENT_TIMESTAMP
		WHERE id = $2
	`

	result, err := Pool.Exec(ctx, query, isValid, icID)
	if err != nil {
		return fmt.Errorf("failed to update syntax validation: %w", err)
	}

	rowsAffected := result.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("IC not found: id=%d", icID)
	}

	log.Printf("IC syntax validation updated: ID=%d, valid=%t", icID, isValid)
	return nil
}

// DeleteIC permanently removes an IC from the database.
// Only the owner can delete the IC. Returns an error if:
//   - IC not found
//   - User is not the owner (permission denied)
//   - Database operation fails
func DeleteIC(ctx context.Context, id int, ownerID int) error {
	// First check if IC exists and user owns it
	var actualOwner int
	checkQuery := `SELECT owner FROM ics WHERE id = $1`
	err := Pool.QueryRow(ctx, checkQuery, id).Scan(&actualOwner)

	if err != nil {
		return fmt.Errorf("IC not found: %w", err)
	}

	if actualOwner != ownerID {
		return fmt.Errorf("permission denied: you don't own this IC")
	}

	// Delete the IC
	deleteQuery := `DELETE FROM ics WHERE id = $1`
	_, err = Pool.Exec(ctx, deleteQuery, id)

	if err != nil {
		return fmt.Errorf("failed to delete IC: %w", err)
	}

	log.Printf("IC deleted successfully: ID=%d by owner=%d", id, ownerID)
	return nil
}

// GetAllICSByOwner retrieves all ICs owned by a specific user.
// Returns an empty slice if the user has no ICs.
// Results are ordered by creation date (newest first).
func GetAllICSByOwner(ctx context.Context, ownerID int) ([]models.ICS, error) {
	query := `
		SELECT id, owner, name, description, family, ic_number, pin_count, 
		       logic_code, syntax_valid, verification_status, shape, 
		       created_at, updated_at
		FROM ics
		WHERE owner = $1
		ORDER BY created_at DESC
	`

	rows, err := Pool.Query(ctx, query, ownerID)
	if err != nil {
		return nil, fmt.Errorf("failed to get ICs: %w", err)
	}
	defer rows.Close()

	var ics []models.ICS
	for rows.Next() {
		var ic models.ICS
		err := rows.Scan(&ic.ID, &ic.Owner, &ic.Name, &ic.Description, &ic.Family,
			&ic.IC_number, &ic.Pin_Count, &ic.Logic_code, &ic.Syntax_valid,
			&ic.VerificationStatus, &ic.Shape, &ic.Created_AT, &ic.UpdatedAt)
		if err != nil {
			return nil, err
		}
		ics = append(ics, ic)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate ICs: %w", err)
	}

	return ics, nil
}

// GetPublicICS retrieves all ICs that are publicly available.
// Returns ICs with verification_status of 'public' or 'verified'.
// Results are ordered by name alphabetically.
func GetPublicICS(ctx context.Context) ([]models.ICS, error) {
	query := `
		SELECT id, owner, name, description, family, ic_number, pin_count,
		       shape, verification_status, created_at
		FROM ics
		WHERE verification_status IN ('public', 'verified')
		ORDER BY name ASC
	`

	rows, err := Pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to get public ICs: %w", err)
	}
	defer rows.Close()

	var ics []models.ICS
	for rows.Next() {
		var ic models.ICS
		err := rows.Scan(&ic.ID, &ic.Owner, &ic.Name, &ic.Description, &ic.Family,
			&ic.IC_number, &ic.Pin_Count, &ic.Shape, &ic.VerificationStatus, &ic.Created_AT)
		if err != nil {
			return nil, err
		}
		ics = append(ics, ic)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate public ICs: %w", err)
	}

	return ics, nil
}

// SearchICSByName searches for ICs by name (case-insensitive partial match).
// Only searches within the user's own ICs if ownerID is provided.
// Set ownerID to 0 to search all public ICs.
func SearchICSByName(ctx context.Context, searchTerm string, ownerID int) ([]models.ICS, error) {

	var query string
	var args []interface{}

	if ownerID > 0 {
		// Search user's own ICs
		query = `
			SELECT id, owner, name, description, pin_count, shape, verification_status
			FROM ics
			WHERE owner = $1 AND name ILIKE $2
			ORDER BY name ASC
		`
		args = []interface{}{ownerID, "%" + searchTerm + "%"}
	} else {
		// Search public ICs
		query = `
			SELECT id, owner, name, description, pin_count, shape, verification_status
			FROM ics
			WHERE verification_status IN ('public', 'verified') AND name ILIKE $1
			ORDER BY name ASC
		`
		args = []interface{}{"%" + searchTerm + "%"}
	}

	rows, err := Pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to search ICs: %w", err)
	}
	defer rows.Close()

	var ics []models.ICS
	for rows.Next() {
		var ic models.ICS
		err := rows.Scan(&ic.ID, &ic.Owner, &ic.Name, &ic.Description,
			&ic.Pin_Count, &ic.Shape, &ic.VerificationStatus)
		if err != nil {
			return nil, err
		}
		ics = append(ics, ic)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate ICs: %w", err)
	}

	return ics, nil
}
