package db

import (
	"context"
	"fmt"
	"log"

	"projectchand/internal/models"
	"time"
)

//========================================
// CREATE - Add Member
// ========================================

// AddMemberToProject adds a user as a collaborator to a project.
// The addedBy parameter is the user ID of who is adding this member (for audit trail).
// Default permission is 'viewer' if not specified.
// Returns an error if the user is already a member.
func AddMemberToProject(ctx context.Context, projectID int, userID int, permission string, addedBy int) error {
	//validate permission
	validatePermissions := map[string]bool{
		models.PermissionOwner:  true,
		models.PermissionEditor: true,
		models.PermissionViewer: true,
	}

	if !validatePermissions[permission] {
		return fmt.Errorf("invalid permission: %s", permission)
	}

	query := `
	INSERT INTO project_members (project_id,user_id,permission,added_by)
	VALUES ($1,$2,$3,$4)
	`
	_, err := Pool.Exec(ctx, query, projectID, userID, permission, addedBy)
	if err != nil {
		return fmt.Errorf("failed to add member: %w", err)
	}
	log.Printf("User %d added to project %d with permission '%s' by user %d", userID, projectID, permission, addedBy)
	return nil

}

// ========================================
// READ - Get All Members
// ========================================

// GetProjectMembers retrieves all members of a project with their details.
// Returns an empty slice if the project has no additional members.
// Note: The project owner is stored in projects.owner, not in project_members.
func GetProjectMembers(ctx context.Context, projectID int) ([]models.ProjectMember, error) {
	query := `
		SELECT project_id, user_id,permission,added_by,added_at
		FROM project_members 
		WHERE project_id = $1
		ORDER BY added_at ASC
	`
	rows, err := Pool.Query(ctx, query, projectID)

	if err != nil {
		return nil, fmt.Errorf("failed to get project members: %w", err)
	}
	var projectMembers []models.ProjectMember
	defer rows.Close()
	for rows.Next() {
		var member models.ProjectMember
		err := rows.Scan(&member.ProjectID, &member.UserID, &member.Permission, &member.AddedBy, &member.AddedAt)
		if err != nil {
			return nil, err
		}
		projectMembers = append(projectMembers, member)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate project members: %w", err)
	}
	return projectMembers, nil
}

// GetProjectMembersWithDetails retrieves members with user information.
// Returns member data joined with user details (email, display_name).
// forgot to add befoer
type MemberWithDetails struct {
	ProjectID   int       `json:"project_id"`
	UserID      int       `json:"user_id"`
	Email       string    `json:"email"`
	DisplayName string    `json:"display_name"`
	Permission  string    `json:"permission"`
	AddedBy     int       `json:"added_by"`
	AddedAt     time.Time `json:"added_at"`
}

// GetProjectMembersWithDetails retrieves members with user information.
// Returns member data joined with user details (email, display_name).
func GetProjectMembersWithDetails(ctx context.Context, projectID int) ([]MemberWithDetails, error) {
	query := `
		SELECT pm.project_id, pm.user_id, u.email, u.display_name, 
		    pm.permission, pm.added_by, pm.added_at
		FROM project_members pm
		JOIN users u ON pm.user_id = u.id
		WHERE pm.project_id = $1
		ORDER BY pm.added_at ASC
	`

	rows, err := Pool.Query(ctx, query, projectID)
	if err != nil {
		return nil, fmt.Errorf("failed to get project members: %w", err)
	}
	defer rows.Close()

	var members []MemberWithDetails
	for rows.Next() {
		var m MemberWithDetails
		err := rows.Scan(&m.ProjectID, &m.UserID, &m.Email, &m.DisplayName,
			&m.Permission, &m.AddedBy, &m.AddedAt)
		if err != nil {
			return nil, err
		}
		members = append(members, m)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate project members: %w", err)
	}

	return members, nil
}

//========================================
// READ - Get Member Permission
// ========================================

// GetMemberPermission retrieves the permission level of a user for a project.
// Returns empty string and error if the user is not a member.
// Note: This does NOT check if user is the project owner (check projects.owner separately).
func GetMemberPermission(ctx context.Context, projectID int, userID int) (string, error) {
	var permission string
	query := `
	SELECT permission
	FROM project_members 
	WHERE project_id = $1 AND user_id = $2
	`
	err := Pool.QueryRow(ctx, query, projectID, userID).Scan(&permission)

	if err != nil {
		return "", fmt.Errorf("user is not a member of this project: %w", err)
	}
	return permission, nil

}

// ========================================
// READ - Get User's Projects
// ========================================

// GetUserProjects retrieves all projects where the user is a member.
// Does NOT include projects the user owns (check projects.owner separately).
// Returns an empty slice if the user is not a member of any projects.
func GetUserProject(ctx context.Context, userID int) ([]int, error) {
	query := `
		SELECT project_id
		FROM project_members 
		WHERE user_id = $1 
		ORDER BY added_at DESC
	`
	rows, err := Pool.Query(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user projects: %w", err)
	}

	defer rows.Close()
	var projectIDs []int

	for rows.Next() {
		var projectID int
		if err := rows.Scan(&projectID); err != nil {
			return nil, err
		}
		projectIDs = append(projectIDs, projectID)

	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate user projects: %w", err)
	}

	return projectIDs, nil
}

// ========================================
// READ - Permission Checks
// ========================================

// IsMember checks if a user has ANY access to a project.
// Returns true if user is a member (any permission level).
//
//	Note:
//
//	Does NOT check if user is the owner.
func IsMember(ctx context.Context, projectID int, userID int) (bool, error) {
	query := `
	SELECT EXISTS(SELECT 1 FROM project_members WHERE project_id = $1 AND user_id = $2)
	`
	var exists bool
	err := Pool.QueryRow(ctx, query, projectID, userID).Scan(&exists)

	if err != nil {
		return false, fmt.Errorf("failed to check member: %w", err)
	}
	return exists, nil

}

// IsProjectOwner checks if a user is the owner of a project.
// This checks the projects.owner field, NOT the project_members table.
func IsProjectOwner(ctx context.Context, projectID int, userID int) (bool, error) {
	query := `
        SELECT EXISTS(SELECT 1 FROM projects 
                      WHERE id = $1 AND owner = $2)
    `

	var isOwner bool
	err := Pool.QueryRow(ctx, query, projectID, userID).Scan(&isOwner)

	if err != nil {
		return false, fmt.Errorf("failed to check owner: %w", err)
	}

	return isOwner, nil
}

// CanEdit checks if a user can edit a project (owner or editor permission).
// Returns true if user is owner OR has editor/owner permission as member.
func CanEdit(ctx context.Context, projectID int, userID int) (bool, error) {

	//check if owner "can always edit :)"
	isOwner, err := IsProjectOwner(ctx, projectID, userID)
	if err != nil {
		return false, err
	}
	if isOwner {
		return true, nil
	}

	//check member permission
	permission, err := GetMemberPermission(ctx, projectID, userID)

	if err != nil {
		return false, err // not a member
	}
	return permission == models.PermissionEditor || permission == models.PermissionOwner, nil
}

// CanView checks if a user can view a project.
// Returns true if user is owner OR has any member permission.
func CanView(ctx context.Context, projectID int, userID int) (bool, error) {
	// check if owner
	isOwner, err := IsProjectOwner(ctx, projectID, userID)
	if err != nil {
		return false, err
	}
	if isOwner {
		return true, nil
	}

	//check if member (any permission)
	isMember, err := IsMember(ctx, projectID, userID)
	return isMember, err

}

// ========================================
// UPDATE - Change Permission
// ========================================

// UpdateMemberPermission
//
//	changes the permission level of a project member.
//
// Only the project owner should be able to do this.
// Returns an error if the user is not a member.
func UpdateMemberPermission(ctx context.Context, projectID int, userID int, newPermission string) error {
	validatePermissions := map[string]bool{
		models.PermissionOwner:  true,
		models.PermissionEditor: true,
		models.PermissionViewer: true,
	}
	if !validatePermissions[newPermission] {
		return fmt.Errorf("invalid permission: %s", newPermission)
	}
	query := `
		UPDATE project_members 
		SET permission = $1 
		WHERE project_id = $2 AND user_id = $3
	`
	result, err := Pool.Exec(ctx, query, newPermission, projectID, userID)
	if err != nil {
		return fmt.Errorf("failed to update permission: %w", err)
	}
	RowsAffected := result.RowsAffected()
	userName, err2 := GetUserByID(ctx, userID)
	//won't happen we already make sure before
	if err2 != nil {

		log.Printf("owner Not found :%v", err2)
	}

	if RowsAffected == 0 {
		return fmt.Errorf("user is not a member of this project: %d %s", userID, userName.DisplayName)
	}
	log.Printf("user %d '%s' permission updated to '%s'in project %d", userID, userName.DisplayName, newPermission, projectID)
	return nil
}

// ========================================
// DELETE - Remove Member
// ========================================

// RemoveMemberFromProject removes a user from a project's collaborators.
// Only the project owner should be able to do this.
// Returns an error if the user is not a member.
func RemoveMemberFromProject(ctx context.Context, projectID int, userID int) error {
	query := `
		DELETE FROM project_members
		WHERE project_id = $1 AND user_id = $2
	`

	result, err := Pool.Exec(ctx, query, projectID, userID)
	if err != nil {
		return fmt.Errorf("failed to remove member: %w", err)
	}

	rowsAffected := result.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("user is not a member of this project")
	}

	log.Printf("User %d removed from project %d", userID, projectID)
	return nil
}

// RemoveProjectMember is an alias for RemoveMemberFromProject
func RemoveProjectMember(ctx context.Context, projectID int, userID int) error {
	return RemoveMemberFromProject(ctx, projectID, userID)
}

// UpdateProjectMemberPermission is an alias for UpdateMemberPermission
func UpdateProjectMemberPermission(ctx context.Context, projectID int, userID int, permission string) error {
	return UpdateMemberPermission(ctx, projectID, userID, permission)
}
