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

// CreateInstance creates a new instance in a project.
// Either ICID or ComponentProjectID must be set (but not both).
// The ProjectID and InstanceLabel fields must be set before calling.
// Returns an error if the instance already exists or database operation fails.
func CreateInstance(ctx context.Context, inst *models.ProjectInstance) error {
	query := `
		INSERT INTO project_instances (project_id, ic_id, component_project_id, 
			instance_label, position_x, position_y, rotation)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, created_at
	`

	log.Printf("Creating instance: project_id=%d, label=%s, x=%d, y=%d",
		inst.ProjectID, inst.InstanceLabel, inst.PositionX, inst.PositionY)

	err := Pool.QueryRow(ctx, query,
		inst.ProjectID,
		inst.ICID,
		inst.ComponentProjectID,
		inst.InstanceLabel,
		inst.PositionX,
		inst.PositionY,
		inst.Rotation).
		Scan(&inst.ID, &inst.CreatedAt)

	if err != nil {
		log.Printf("Database error: %v", err)
		return fmt.Errorf("failed to create instance: %w", err)
	}

	log.Printf("Instance created successfully with ID: %d at %s",
		inst.ID, inst.CreatedAt.Format("2006-01-02 15:04:05"))
	return nil
}

//========================================
// READ - By Project
//========================================

// GetInstancesByProject retrieves all instances in a specific project.
// Returns an empty slice if the project has no instances.
// Results are ordered by creation date (oldest first).
func GetInstancesByProject(ctx context.Context, projectID int) ([]models.ProjectInstance, error) {
	query := `
		SELECT id, project_id, ic_id, component_project_id, instance_label,
			position_x, position_y, rotation, created_at
		FROM project_instances
		WHERE project_id = $1
		ORDER BY created_at ASC
	`

	rows, err := Pool.Query(ctx, query, projectID)
	if err != nil {
		return nil, fmt.Errorf("failed to get instances: %w", err)
	}
	defer rows.Close()

	var instances []models.ProjectInstance
	for rows.Next() {
		var inst models.ProjectInstance
		err := rows.Scan(&inst.ID, &inst.ProjectID, &inst.ICID,
			&inst.ComponentProjectID, &inst.InstanceLabel,
			&inst.PositionX, &inst.PositionY, &inst.Rotation, &inst.CreatedAt)
		if err != nil {
			return nil, err
		}
		instances = append(instances, inst)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate instances: %w", err)
	}

	return instances, nil
}

//========================================
// READ - Single
//========================================

// GetInstanceByID retrieves a single instance by its unique ID.
// Returns nil and an error if no instance with the given ID exists.
func GetInstanceByID(ctx context.Context, instanceID int) (*models.ProjectInstance, error) {
	inst := &models.ProjectInstance{}

	query := `
		SELECT id, project_id, ic_id, component_project_id, instance_label,
			position_x, position_y, rotation, created_at
		FROM project_instances
		WHERE id = $1
	`

	err := Pool.QueryRow(ctx, query, instanceID).
		Scan(&inst.ID, &inst.ProjectID, &inst.ICID,
			&inst.ComponentProjectID, &inst.InstanceLabel,
			&inst.PositionX, &inst.PositionY, &inst.Rotation, &inst.CreatedAt)

	if err != nil {
		return nil, fmt.Errorf("instance not found: %w", err)
	}

	return inst, nil
}

//========================================
// UPDATE - Position
//========================================

// UpdateInstancePosition updates the position and rotation of an instance.
// Used when user moves or rotates an instance on the canvas.
// Returns an error if the instance is not found.
func UpdateInstancePosition(ctx context.Context, instanceID int, x, y, rotation int) error {
	query := `
		UPDATE project_instances
		SET position_x = $1,
		    position_y = $2,
		    rotation = $3
		WHERE id = $4
	`

	result, err := Pool.Exec(ctx, query,
		x,
		y,
		rotation,
		instanceID)

	if err != nil {
		return fmt.Errorf("failed to update instance position: %w", err)
	}

	rowsAffected := result.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("instance not found: id=%d", instanceID)
	}

	log.Printf("Instance position updated: ID=%d, x=%d, y=%d, rotation=%d",
		instanceID, x, y, rotation)
	return nil
}

//========================================
// UPDATE - Label
//========================================

// UpdateInstanceLabel updates the user-defined label of an instance.
// Used when user renames an instance on the canvas.
// Returns an error if the instance is not found.
func UpdateInstanceLabel(ctx context.Context, instanceID int, label string) error {
	query := `
		UPDATE project_instances
		SET instance_label = $1
		WHERE id = $2
	`

	result, err := Pool.Exec(ctx, query,
		label,
		instanceID)

	if err != nil {
		return fmt.Errorf("failed to update instance label: %w", err)
	}

	rowsAffected := result.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("instance not found: id=%d", instanceID)
	}

	log.Printf("Instance label updated: ID=%d, label=%s", instanceID, label)
	return nil
}

//========================================
// DELETE - Single (with ownership check)
//========================================

// DeleteInstance deletes a specific instance.
// Verifies that the instance belongs to the specified project before deletion.
// Returns an error if the instance is not found or doesn't belong to the project.
func DeleteInstance(ctx context.Context, instanceID int, projectID int) error {
	// Check if instance exists and belongs to this project
	var actualProjectID int
	checkQuery := `SELECT project_id FROM project_instances WHERE id = $1`
	err := Pool.QueryRow(ctx, checkQuery, instanceID).Scan(&actualProjectID)
	if err != nil {
		return fmt.Errorf("instance not found: %w", err)
	}

	if actualProjectID != projectID {
		return fmt.Errorf("permission denied: instance doesn't belong to this project")
	}

	// Delete instance
	deleteQuery := `DELETE FROM project_instances WHERE id = $1`
	_, err = Pool.Exec(ctx, deleteQuery, instanceID)
	if err != nil {
		return fmt.Errorf("failed to delete instance: %w", err)
	}

	log.Printf("Instance deleted successfully: ID=%d from project ID=%d", instanceID, projectID)
	return nil
}
