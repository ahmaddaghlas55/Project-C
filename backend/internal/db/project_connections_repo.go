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

// CreateConnection creates a new connection between two instance pins.
// The ProjectID, FromInstancePin, and ToInstancePin fields must be set.
// Returns an error if the connection already exists or database operation fails.
func CreateConnection(ctx context.Context, conn *models.ProjectConnection) error {
	query := `
		INSERT INTO project_connections (project_id, from_instance_pin_id, to_instance_pin_id)
		VALUES ($1, $2, $3)
		RETURNING id, created_at
	`

	log.Printf("Creating connection: project_id=%d, from_pin=%d, to_pin=%d",
		conn.ProjectID, conn.FromInstancePin, conn.ToInstancePin)

	err := Pool.QueryRow(ctx, query,
		conn.ProjectID,
		conn.FromInstancePin,
		conn.ToInstancePin).
		Scan(&conn.ID, &conn.CreatedAt)

	if err != nil {
		log.Printf("Database error: %v", err)
		return fmt.Errorf("failed to create connection: %w", err)
	}

	log.Printf("Connection created successfully with ID: %d at %s",
		conn.ID, conn.CreatedAt.Format("2006-01-02 15:04:05"))
	return nil
}

//========================================
// READ - By Project
//========================================

// GetConnectionsByProject retrieves all connections in a specific project.
// Returns an empty slice if the project has no connections.
// Results are ordered by creation date (oldest first).
func GetConnectionsByProject(ctx context.Context, projectID int) ([]models.ProjectConnection, error) {
	query := `
		SELECT id, project_id, from_instance_pin_id, to_instance_pin_id, created_at
		FROM project_connections
		WHERE project_id = $1
		ORDER BY created_at ASC
	`

	rows, err := Pool.Query(ctx, query, projectID)
	if err != nil {
		return nil, fmt.Errorf("failed to get connections: %w", err)
	}
	defer rows.Close()

	var connections []models.ProjectConnection
	for rows.Next() {
		var conn models.ProjectConnection
		err := rows.Scan(&conn.ID, &conn.ProjectID, &conn.FromInstancePin,
			&conn.ToInstancePin, &conn.CreatedAt)
		if err != nil {
			return nil, err
		}
		connections = append(connections, conn)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate connections: %w", err)
	}

	return connections, nil
}

//========================================
// READ - Single
//========================================

// GetConnectionByID retrieves a single connection by its unique ID.
// Returns nil and an error if no connection with the given ID exists.
func GetConnectionByID(ctx context.Context, connID int) (*models.ProjectConnection, error) {
	conn := &models.ProjectConnection{}

	query := `
		SELECT id, project_id, from_instance_pin_id, to_instance_pin_id, created_at
		FROM project_connections
		WHERE id = $1
	`

	err := Pool.QueryRow(ctx, query, connID).
		Scan(&conn.ID, &conn.ProjectID, &conn.FromInstancePin,
			&conn.ToInstancePin, &conn.CreatedAt)

	if err != nil {
		return nil, fmt.Errorf("connection not found: %w", err)
	}

	return conn, nil
}

//========================================
// DELETE - Single (with ownership check)
//========================================

// DeleteConnection deletes a specific connection.
// Verifies that the connection belongs to the specified project before deletion.
// Returns an error if the connection is not found or doesn't belong to the project.
func DeleteConnection(ctx context.Context, connID int, projectID int) error {
	// Check if connection exists and belongs to this project
	var actualProjectID int
	checkQuery := `SELECT project_id FROM project_connections WHERE id = $1`
	err := Pool.QueryRow(ctx, checkQuery, connID).Scan(&actualProjectID)
	if err != nil {
		return fmt.Errorf("connection not found: %w", err)
	}

	if actualProjectID != projectID {
		return fmt.Errorf("permission denied: connection doesn't belong to this project")
	}

	// Delete connection
	deleteQuery := `DELETE FROM project_connections WHERE id = $1`
	_, err = Pool.Exec(ctx, deleteQuery, connID)
	if err != nil {
		return fmt.Errorf("failed to delete connection: %w", err)
	}

	log.Printf("Connection deleted successfully: ID=%d from project ID=%d", connID, projectID)
	return nil
}

//========================================
// DELETE - By Project
//========================================

// DeleteConnectionsByProject deletes all connections in a specific project.
// This is used when a project is deleted to clean up its connections.
// Returns an error if the deletion fails.
func DeleteConnectionsByProject(ctx context.Context, projectID int) error {
	query := `DELETE FROM project_connections WHERE project_id = $1`

	result, err := Pool.Exec(ctx, query, projectID)
	if err != nil {
		return fmt.Errorf("failed to delete project connections: %w", err)
	}

	rowsAffected := result.RowsAffected()
	log.Printf("Deleted %d connections for project ID=%d", rowsAffected, projectID)
	return nil
}
