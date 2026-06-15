package db

import (
	"context"
	"fmt"
	"log"

	"projectchand/internal/models"
)

// ========================================
// ASSIGN ROLE TO USER
// ========================================

// AssignRoleToUser assigns a role to a user.
// Common use: AssignRoleToUser(userID, 2) to make someone an admin (role_id=2).
// Does nothing if the user already has this role.
func AssignRoleToUser(ctx context.Context, userID int, roleID int) error {
	query := `
		INSERT INTO user_role (user_id, role_id)
		VALUES ($1, $2)
		ON CONFLICT (user_id, role_id) DO NOTHING
	`
	_, err := Pool.Exec(ctx, query, userID, roleID)
	if err != nil {
		return fmt.Errorf("failed to assign role: %w", err)
	}
	log.Printf("Role %d assigned to user %d", roleID, userID)
	return nil
}

// ========================================
// REMOVE ROLE FROM USER
// ========================================

// RemoveRoleFromUser removes a role from a user.
//
// Common use: RemoveRoleFromUser(userID, 2) to remove admin role.
//
// Returns an error if the user doesn't have this role.
func RemoveRoleFromUser(ctx context.Context, userID int, roleID int) error {
	query := `DELETE FROM user_role WHERE user_id = $1 AND role_id = $2`

	result, err := Pool.Exec(ctx, query, userID, roleID)
	if err != nil {
		return fmt.Errorf("failed to remove role: %w", err)
	}
	rowsAffected := result.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("user does not have this role")
	}
	log.Printf("Role %d removed from user %d", roleID, userID)
	return nil
}

// ========================================
// CHECK IF USER HAS ROLE
// ========================================

// HasRole checks if a user has a specific role.
// Returns true if the user has the role, false otherwise.
func HasRole(ctx context.Context, userID int, roleID int) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM user_role WHERE user_id = $1 AND role_id = $2)`

	var exists bool
	err := Pool.QueryRow(ctx, query, userID, roleID).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("failed to check role: %w", err)
	}
	return exists, nil
}

//========================================
// CHECK IF USER IS ADMIN
// ========================================

// IsAdmin checks if a user has the admin role (role_id = 2).
// This is a convenience function for the most common role check.
func IsAdmin(ctx context.Context, userID int) (bool, error) {
	const AdminRoleID = 2
	return HasRole(ctx, userID, AdminRoleID)
}

// ========================================
// GET USER'S ROLES
// ========================================

// GetUserRole returns all role IDs assigned to a user.
// Returns an empty slice if the user has no roles.
func GetUserRole(ctx context.Context, userID int) ([]int, error) {
	query := `SELECT role_id FROM user_role WHERE user_id = $1`

	rows, err := Pool.Query(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user roles: %w", err)
	}
	defer rows.Close()

	var roleIDs []int
	for rows.Next() {
		var roleID int
		if err := rows.Scan(&roleID); err != nil {
			return nil, err
		}
		roleIDs = append(roleIDs, roleID)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate user roles: %w", err)
	}
	return roleIDs, nil
}

//========================================
// GET ALL USERS WITH A SPECIFIC ROLE
// ========================================

// GetUsersByRole returns all user IDs that have a specific role.
// Common use: GetUsersByRole(2) to get all admins.
func GetUserByRole(ctx context.Context, roleID int) ([]int, error) {
	query := `SELECT user_id FROM user_role WHERE role_id = $1`

	rows, err := Pool.Query(ctx, query, roleID)
	if err != nil {
		return nil, fmt.Errorf("failed to get users by role: %w", err)
	}
	defer rows.Close()

	var userIDs []int
	for rows.Next() {
		var userID int
		if err := rows.Scan(&userID); err != nil {
			return nil, err
		}
		userIDs = append(userIDs, userID)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate users by role: %w", err)
	}
	return userIDs, nil
}

// GetUserRoles returns all roles (with details) assigned to a user.
// Returns the actual Role objects, not just IDs.
func GetUserRoles(ctx context.Context, userID int) ([]models.Role, error) {
	query := `
		SELECT r.id, r.name 
		FROM role r
		INNER JOIN user_role ur ON r.id = ur.role_id
		WHERE ur.user_id = $1
		ORDER BY r.id
	`

	rows, err := Pool.Query(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user roles: %w", err)
	}
	defer rows.Close()

	var roles []models.Role
	for rows.Next() {
		var role models.Role
		if err := rows.Scan(&role.ID, &role.Name); err != nil {
			return nil, err
		}
		roles = append(roles, role)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate user roles: %w", err)
	}
	return roles, nil
}

//========================================
// MAKE USER ADMIN (CONVENIENCE)
// ========================================

// MakeUserAdmin assigns the admin role to a user.
// This is a convenience wrapper around AssignRoleToUser
func MakeUserAdmin(ctx context.Context, userID int) error {
	const AdminRoleID = 2
	return AssignRoleToUser(ctx, userID, AdminRoleID)
}

// RemoveAdminRole removes the admin role from a user.
// This is a convenience wrapper around RemoveRoleFromUser.
func RemoveAdminRole(ctx context.Context, userID int) error {
	const AdminRoleID = 2
	return RemoveRoleFromUser(ctx, userID, AdminRoleID)
}
