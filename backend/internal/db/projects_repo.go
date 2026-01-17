package db

import (
	"context"
	"fmt"
	"log"
	"projectchand/internal/models"
)

//========================================
// CREATE
// ========================================

// CreateProject creates a new project in the database.
// The owner field must be set before calling this function.
// Returns an error if project name already exists for this user.
func CreateProject(p *models.Project) error {
	ctx := context.Background()

	query := `
		INSERT INTO projectes (owner , project_name , description,project_type,category,is_public)
		VALUES ($1,$2,$3,$4,$5,$5)
		RETURNING id, created_at , updated_at
	`
	log.Printf("Creating project : name %s,owner=%d,type=%s", p.ProjectName, p.Owner, p.ProjectType)
	err := Pool.QueryRow(ctx, query,
		p.Owner,                                            // $1
		p.ProjectName,                                      // $2
		p.Description,                                      // $3
		p.ProjectType,                                      // $4
		p.Category,                                         // $5
		p.IsPublic).Scan(&p.ID, &p.CreatedAt, &p.UpdatedAt) // $6

	if err != nil {
		log.Printf("DataBase error : %v", err)
		return fmt.Errorf("failed to create project: %v", err)
	}
	log.Printf("Project created successfully with ID: %d at %s", p.ID, p.CreatedAt.Format("2006-01-02 15:04:05"))
	return nil
}

//========================================
// READ - Single
// ========================================

// GetProjectByID retrieves a single project by its unique ID.
// Returns nil and an error if no project with the given ID exists.
func GetProjectByID(projID int) (*models.Project, error) {
	ctx := context.Background()
	p := &models.Project{}

	query := `
	SELECT id, owner, project_name, description, project_type, 
		    category, is_public, created_at, updated_at
		FROM projects
		WHERE id = $1
	`

	err := Pool.QueryRow(ctx, query, projID).
		Scan(&p.ID, &p.Owner, &p.ProjectName, &p.Description, &p.ProjectType,
			&p.Category, &p.IsPublic, &p.CreatedAt, &p.UpdatedAt)

	if err != nil {
		return nil, fmt.Errorf("project not found : %v", err)
	}
	return p, nil
}

//========================================
// READ - List (By Owner)
// ========================================

// GetAllProjectsByOwner retrieves all projects owned by a specific user.
// Returns an empty slice if the user has no projects.
// Results are ordered by creation date (newest first).
func GetAllProjectsByOwner(ownerID int) ([]models.Project, error) {
	ctx := context.Background()

	query := `
	SELECT id, owner, project_name, description, project_type, 
		    category, is_public, created_at, updated_at
		FROM projects
		WHERE owner = $1
		ORDER BY created_at DESC
	`
	rows, err := Pool.Query(ctx, query, ownerID)

	if err != nil {
		return nil, fmt.Errorf("failed to get projects: %v", err)
	}
	defer rows.Close()
	var projects []models.Project
	for rows.Next() {
		var p models.Project
		err := rows.Scan(&p.ID, &p.Owner, &p.ProjectName, &p.Description, &p.ProjectType,
			&p.Category, &p.IsPublic, &p.CreatedAt, &p.UpdatedAt)
		if err != nil {
			return nil, err
		}
		projects = append(projects, p)
	}
	return projects, nil
}

//========================================
// READ - List (By Type)
// ========================================

// GetProjectsByCategory retrieves projects filtered by category and owner.
// Category examples: 'arithmetic', 'memory', 'control', etc.
// Returns an empty slice if no projects match.
func GetProjectByType(ownerID int, projectType string) ([]models.Project, error) {
	ctx := context.Background()

	query := `
		SELECT id, owner, project_name, description, project_type, 
		    category, is_public, created_at, updated_at
		FROM projects
		WHERE owner = $1 AND project_type = $2
		ORDER BY created_at DESC
	`
	rows, err := Pool.Query(ctx, query, ownerID, projectType)
	if err != nil {
		return nil, fmt.Errorf("failed to get Projects by type: %v", err)
	}
	defer rows.Close()
	var projects []models.Project
	for rows.Next() {

		var p models.Project
		err := rows.Scan(&p.ID, &p.Owner, &p.ProjectName, &p.Description, &p.ProjectType,
			&p.Category, &p.IsPublic, &p.CreatedAt, &p.UpdatedAt)
		if err != nil {
			return nil, err
		}

		projects = append(projects, p)
	}
	return projects, nil
}

// ========================================
// READ - List (By Category)
// ========================================

// GetProjectsByCategory retrieves projects filtered by category and owner.
// Category examples: 'arithmetic', 'memory', 'control', etc.
// Returns an empty slice if no projects match.
func GetProjectsByCategorty(ownerID int, category string) ([]models.Project, error) {
	ctx := context.Background()

	query := `
		SELECT id, owner ,project_name , description , project_type,
		category , is_public , created_at , updated_at
		FROM projects
		WHERE owner = $1 AND category = $2
		ORDER BY created_at DESC
	`
	rows, err := Pool.Query(ctx, query, ownerID, category)

	if err != nil {
		return nil, fmt.Errorf("failed to get projects by category:%v", err)
	}
	defer rows.Close() // turn off statment after func returns data (clean up)
	var projects []models.Project
	for rows.Next() {
		var p models.Project
		err := rows.Scan(&p.ID, &p.Owner, &p.ProjectName, &p.Description, &p.ProjectType,
			&p.Category, &p.IsPublic, &p.CreatedAt, &p.UpdatedAt)
		if err != nil {
			return nil, err
		}
		projects = append(projects, p)
	}
	return projects, nil
}

// ========================================
// READ - Public Projects
// ========================================

// GetPublicProjects retrieves all publicly available projects.
// Used for browsing the community library of shared projects.
// Results are ordered by name alphabetically.
func GetPublicProjects() ([]models.Project, error) {
	ctx := context.Background()

	query := `
		SELECT id, owner, project_name, description, project_type, 
		       category, created_at
		FROM projects
		WHERE is_public = true
		ORDER BY project_name ASC
	`

	rows, err := Pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to get public projects: %v", err)
	}
	defer rows.Close()

	var projects []models.Project
	for rows.Next() {
		var p models.Project
		err := rows.Scan(&p.ID, &p.Owner, &p.ProjectName, &p.Description,
			&p.ProjectType, &p.Category, &p.CreatedAt)
		if err != nil {
			return nil, err
		}
		projects = append(projects, p)
	}

	return projects, nil
}

//========================================
// READ - Public Components (Reusable)
// ========================================

// GetPublicComponents retrieves all public projects marked as reusable components.
// These are projects that can be dragged into other projects.
// Results are ordered by category and name.
func GetPublicComponents() ([]models.Project, error) {
	ctx := context.Background()

	query := `
		SELECT id, owner, project_name, description, category, created_at
		FROM projects
		WHERE is_public = true AND project_type = 'component'
		ORDER BY category, project_name ASC
	`

	rows, err := Pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to get public components: %v", err)
	}
	defer rows.Close()

	var projects []models.Project
	for rows.Next() {
		var p models.Project
		err := rows.Scan(&p.ID, &p.Owner, &p.ProjectName, &p.Description,
			&p.Category, &p.CreatedAt)
		if err != nil {
			return nil, err
		}
		projects = append(projects, p)
	}

	return projects, nil
}

// ========================================
// READ - Search
// ========================================

// SearchProjects searches for projects by name (case-insensitive partial match).
//   - If ownerID > 0: searches only that user's projects
//   - If ownerID = 0: searches all public projects
func SearchProject(searchTerm string, ownerID int) ([]models.Project, error) {

	ctx := context.Background()

	var query string
	var args []interface{}
	if ownerID > 0 {
		//search user own projects
		query = `
		SELECT id, owner, project_name, description, project_type, category, is_public
			FROM projects
			WHERE owner = $1 AND project_name ILIKE $2
			ORDER BY project_name ASC
		`
		args = []interface{}{ownerID, "%" + searchTerm + "%"}
	} else {
		// search public projects
		query = `
			SELECT id, owner, project_name, description, project_type, category
			FROM projects
			WHERE is_public = true AND project_name ILIKE $1
			ORDER BY project_name ASC
		`
		args = []interface{}{"%" + searchTerm + "%"}
	}
	rows, err := Pool.Query(ctx, query, args...)

	if err != nil {
		return nil, fmt.Errorf("faild to search for projects:%v", err)
	}
	defer rows.Close()

	var projects []models.Project
	for rows.Next() {
		var p models.Project
		if ownerID > 0 {
			err := rows.Scan(&p.ID, &p.Owner, &p.ProjectName, &p.Description,
				&p.ProjectType, &p.Category, &p.IsPublic)
			if err != nil {
				return nil, err
			}
		} else {
			err := rows.Scan(&p.ID, &p.Owner, &p.ProjectName, &p.Description,
				&p.ProjectType, &p.Category)
			if err != nil {
				return nil, err
			}
		}
		projects = append(projects, p)
	}
	return projects, nil
}

// ========================================
// UPDATE
// ========================================

// UpdateProject updates user-editable fields of an existing project
//
// (mata data about the project)
//
// Fields updated:
//   - project_name
//   - description
//   - project_type
//   - category
//
// Fields NOT updated:
//   - owner
//   - is_public (use UpdateProjectVisibility)
//
// Returns an error if the project is not found.
func UpdateProject(p *models.Project) error {
	ctx := context.Background()

	query := `
		UPDATE projects
		SET project_name = $1,
		    description = $2,
		    project_type = $3,
		    category = $4,
		    updated_at = CURRENT_TIMESTAMP
		WHERE id = $5
	`
	result, err := Pool.Exec(ctx, query,
		p.ProjectName, // $1
		p.Description, // $2
		p.ProjectType, // $3
		p.Category,    // $4
		p.ID)          // $5

	if err != nil {
		return fmt.Errorf("faild to update project: %v", err)
	}

	rowAffected := result.RowsAffected()
	if rowAffected == 0 {
		return fmt.Errorf("project not found: ID= %d", p.ID)
	}
	log.Printf("Project Updated successfully: ID= %d", p.ID)
	return nil

}

//========================================
// UPDATE - Visibility
// ========================================

// UpdateProjectVisibility changes the public/private status of a project.
// Set isPublic to true to make project visible to all users.
// Set isPublic to false to make project private (owner only).
func UpdateProjectVisibility(projectID int, isPublic bool) error {
	ctx := context.Background()

	query := `
		UPDATE projects
		SET is_public = $1,
		    updated_at = CURRENT_TIMESTAMP
		WHERE id = $2
	`

	result, err := Pool.Exec(ctx, query, isPublic, projectID)
	if err != nil {
		return fmt.Errorf("failed to update project visibility: %v", err)
	}

	rowsAffected := result.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("project not found: id=%d", projectID)
	}

	log.Printf("Project visibility updated: ID=%d, public=%t", projectID, isPublic)
	return nil
}

// ========================================
// DELETE
// ========================================

func DeleteProject(ID int, ownerID int) error {
	ctx := context.Background()
	//check id proj exsist and user own it
	var actualOwner int
	checkQuery := `SELECT owner FROM projects WHERE id =$1`
	err := Pool.QueryRow(ctx, checkQuery, ID).Scan(&actualOwner)
	if err != nil {
		return fmt.Errorf("project not found: %v", err)
	}
	if actualOwner != ownerID {
		return fmt.Errorf("permission denied: you don't own this project")
	}
	//DELETE Project
	DeleteQuery := `DELETE FROM projects WHERE id = $1`
	_, err = Pool.Exec(ctx, DeleteQuery, ID)
	if err != nil {
		return fmt.Errorf("Failed to delete Project %v", err)
	}
	ownerName, err2 := GetUserByID(ownerID)
	//won't happen we already make sure before
	if err2 != nil {

		log.Printf("owner Not found :%v", err2)
	}

	log.Printf("Project Deleted succsessfuly ID=%d by owner : %s", ID, ownerName.DisplayName)

	return nil

}

// ========================================
// UTILITY - Get User's Components
// ========================================

// GetMyComponents retrieves all reusable components owned by a user.
// These are projects with type='component' that can be used in other projects.
// Results are grouped by category for easy browsing.
func GetMyComponents(ownerID int) ([]models.Project, error) {
	ctx := context.Background()

	query := `
		SELECT id, owner, project_name, description, category, created_at
		FROM projects
		WHERE owner = $1 AND project_type = 'component'
		ORDER BY category, project_name ASC
	`

	rows, err := Pool.Query(ctx, query, ownerID)
	if err != nil {
		return nil, fmt.Errorf("failed to get components: %v", err)
	}
	defer rows.Close()

	var projects []models.Project
	for rows.Next() {
		var p models.Project
		err := rows.Scan(&p.ID, &p.Owner, &p.ProjectName, &p.Description,
			&p.Category, &p.CreatedAt)
		if err != nil {
			return nil, err
		}
		projects = append(projects, p)
	}

	return projects, nil
}
