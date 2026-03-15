package db

import (
	"context"
	"fmt"
	"log"
	"projectchand/internal/models"
)

//===============================================
// CREATE - CREATE ROLE
//===============================================

// CreateRole creates a new role in the database.
func CreateRole(r *models.Role) error {
	ctx := context.Background()
	query := `INSERT INTO role (name) VALUES ($1) RETURNING id`
	
	log.Printf("Creating role: %s", r.Name)
	err := Pool.QueryRow(ctx, query, r.Name).Scan(&r.ID)
	if err != nil {
		log.Printf("Failed to create role: %v", err)
		return fmt.Errorf("failed to create role: %w", err)
	}
	
	log.Printf("Role created successfully with ID: %d", r.ID)
	return nil
}

//===============================================
// READ - GET ROLE BY ID
//===============================================

// GetRoleByID retrieves a single role by its ID.
// Returns an error if the role does not exist.
func GetRoleByID(userID int) (*models.Role, error) {
	ctx := context.Background()
	r := &models.Role{}

	query := `SELECT id ,name FROM role WHERE id = $1`

	err := Pool.QueryRow(ctx, query, userID).Scan(&r.ID, &r.Name)

	if err != nil {
		return nil, fmt.Errorf("Role not found id =%d", userID)
	}
	return r, nil
}

//===============================================
// READ - GET ALL ROLE
//===============================================

// GetAllRoles retrieves all available roles from the database.
// Typically returns:
//
//   - {1, "user"}
//   - {2, "admin"}
//
// Used for displaying role options in admin panels or forms.
func GetAllRoles() ([]models.Role, error) {
	ctx := context.Background()
	query := `SELECT id, name FROM role ORDER BY id`

	rows, err := Pool.Query(ctx, query)

	if err != nil {
		return nil, fmt.Errorf("failed to get roles %v", err)
	}
	defer rows.Close()

	var roles []models.Role

	for rows.Next() {
		var r models.Role
		if err := rows.Scan(&r.ID, &r.Name); err != nil {
			return nil, err
		}
		roles = append(roles, r)
	}
	return roles, nil
}

//=======================================
// READ - Get Role by Name
// ========================================

// GetRoleByName retrieves a role by its name (e.g., "admin", "user").
// Returns an error if the role does not exist.
func GetRoleByName(name string) (*models.Role, error) {
	ctx := context.Background()
	r := &models.Role{}

	query := `SELECT id ,name FROM role WHERE name = $1`

	err := Pool.QueryRow(ctx, query, name).Scan(&r.ID, &r.Name)
	if err != nil {
		return nil, fmt.Errorf("Role Not Fount Name:%s", name)
	}
	return r, nil
}

//========================================
// UTILITY - Get Role ID by Name
// ========================================

// GetRoleIDByName is a convenience function that returns just the role ID.
// Useful when you need to assign a role by name.
// Example: GetRoleIDByName("admin") returns 2
func GetRoleIDByName(name string) (int, error) {
	role, err := GetRoleByName(name)
	if err != nil {
		return 0, err
	}
	return role.ID, nil
}
