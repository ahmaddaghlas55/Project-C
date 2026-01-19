package db

import "projectchand/internal/models"

// ========================================
// CREATE PROJECT WITH INSTANCES
// ========================================

//================================================================================
// ------------- this will be used to connect Everthing for the Connections from Create, Update , DELETE etc..
//
//================================================================================

// CreateProjectWithInstances creates a project and adds initial components.
// All operations are atomic.
func CreateProjectWithInstances(project *models.Project, instances []models.ProjectInstance) error {
	// Start transaction
	// Create project
	// Create instances
	// Commit
}

// ========================================
// ADD INSTANCE WITH PINS AND CONNECTIONS
// ========================================

// AddInstanceToProject adds a component and automatically creates its pins.
// If component is an IC: copies pins from ics_pins
// If component is a project: copies interface pins
func AddInstanceToProject(instance *models.ProjectInstance) error {
	// Start transaction
	// Insert into project_instances
	// Copy pins to instance_pins
	// Commit
}

// ========================================
// CREATE CONNECTION (WIRE)
// ========================================

// CreateConnection connects two pins.
// Validates that connection is valid (output → input).
func CreateConnection(conn *models.ProjectConnection) error {
	// Validate pin directions
	// Check no duplicate connection
	// Insert connection
}

// ========================================
// SAVE PROJECT STATE (BULK)
// ========================================

// SaveProjectState saves entire project state in one transaction.
// Used when user clicks "Save" - saves all changes atomically.
func SaveProjectState(projectID int, instances []models.ProjectInstance, connections []models.ProjectConnection) error {
	// Start transaction
	// Delete old instances/connections
	// Create new instances
	// Create new connections
	// Commit
}
