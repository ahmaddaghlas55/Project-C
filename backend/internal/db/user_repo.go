package db

import (
	"context"
	"fmt"
	"log"
	"projectchand/internal/models"
)

// CreateUser inserts a new user into the database and returns the generated ID and timestamps.
// It takes a User model with email, password_hash, display_name, and profile_image_url,
// executes an INSERT query, and populates the ID, created_at, and last_login_at fields
// from the database response.
func CreateUser(u *models.User) error {
	ctx := context.Background()
	query := `
		INSERT INTO users (email, password_hash, display_name, profile_image_url) 
		VALUES ($1, $2, $3, $4) 
		RETURNING id, created_at, last_login_at
	`

	log.Printf("Executing query with values: email=%s, display_name=%s", u.Email, u.DisplayName)

	err := Pool.QueryRow(ctx, query,
		u.Email, u.PasswordHash, u.DisplayName, u.Profile_Image_URL).
		Scan(&u.ID, &u.Created_AT, &u.Last_login_At)

	if err != nil {
		log.Printf("Database error: %v", err)
		return fmt.Errorf("failed to create user: %v", err)
	}

	log.Printf("User created successfully with ID: %d", u.ID)
	return nil
}

// GetUserByID retrieves a single user from the database by their unique ID.
// Returns a pointer to the User model if found, or an error if the user doesn't exist
// or if there's a database error.
func GetUserByID(id int) (*models.User, error) {
	ctx := context.Background()
	u := &models.User{}
	query := `
		SELECT id, email, password_hash, display_name, profile_image_url, created_at, last_login_at 
		FROM users 
		WHERE id = $1
	`
	err := Pool.QueryRow(ctx, query, id).
		Scan(&u.ID, &u.Email, &u.PasswordHash, &u.DisplayName, &u.Profile_Image_URL, &u.Created_AT, &u.Last_login_At)

	if err != nil {
		return nil, fmt.Errorf("failed to get user: %v", err)
	}
	return u, nil
}

// GetUserByEmail retrieves a single user from the database by their email address.
// This is commonly used during login to verify credentials. Returns a pointer to the
// User model if found, or an error if the email doesn't exist in the database.
func GetUserByEmail(email string) (*models.User, error) {
	ctx := context.Background()
	u := &models.User{}
	query := `
		SELECT id, email, password_hash, display_name, profile_image_url, created_at, last_login_at 
		FROM users 
		WHERE email = $1
	`
	err := Pool.QueryRow(ctx, query, email).
		Scan(&u.ID, &u.Email, &u.PasswordHash, &u.DisplayName, &u.Profile_Image_URL, &u.Created_AT, &u.Last_login_At)

	if err != nil {
		return nil, fmt.Errorf("user not found: %v", err)
	}
	return u, nil
}

// UpdateUser modifies an existing user's profile information in the database.
// It updates the display_name and profile_image_url fields for the user matching
// the provided ID. Does not modify email, password, or timestamp fields.
func UpdateUser(u *models.User) error {
	ctx := context.Background()

	query := `
		UPDATE users
		SET display_name = $1, profile_image_url = $2
		WHERE id = $3
	`

	_, err := Pool.Exec(ctx, query, u.DisplayName, u.Profile_Image_URL, u.ID)

	if err != nil {
		return fmt.Errorf("failed to update user: %v", err)
	}

	log.Printf("User updated successfully: ID=%d", u.ID)
	return nil
}

// UpdateUserPassword changes a user's password hash in the database.
// This is a separate function from UpdateUser to ensure password changes are
// handled explicitly and securely. Takes the user ID and the new hashed password.
func UpdateUserPassword(userID int, newPasswordHash string) error {
	ctx := context.Background()

	query := `
		UPDATE users
		SET password_hash = $1
		WHERE id = $2
	`

	_, err := Pool.Exec(ctx, query, newPasswordHash, userID)

	if err != nil {
		return fmt.Errorf("failed to update password: %v", err)
	}

	log.Printf("Password updated for user ID=%d", userID)
	return nil
}

// DeleteUser permanently removes a user from the database by their ID.
// Returns an error if the user doesn't exist (no rows affected) or if there's
// a database error. This operation cannot be undone.
func DeleteUser(id int) error {
	ctx := context.Background()

	query := `DELETE FROM users WHERE id = $1`

	result, err := Pool.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete user: %v", err)
	}

	// Check if user was actually deleted
	rowsAffected := result.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("user not found: id=%d", id)
	}

	log.Printf("User deleted: ID=%d", id)
	return nil
}

// GetAllUsers retrieves all users from the database ordered by creation date (newest first).
// Note: This function does NOT return password hashes for security reasons.
// Returns a slice of User models or an error if the query fails.
func GetAllUsers() ([]models.User, error) {
	ctx := context.Background()

	query := `
		SELECT id, email, display_name, profile_image_url, created_at, last_login_at
		FROM users
		ORDER BY created_at DESC
	`

	rows, err := Pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to get users: %v", err)
	}
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		var u models.User
		err := rows.Scan(&u.ID, &u.Email, &u.DisplayName, &u.Profile_Image_URL,
			&u.Created_AT, &u.Last_login_At)
		if err != nil {
			return nil, err
		}
		users = append(users, u)
	}

	return users, nil
}

// UpdateLastLogin updates the last_login_at timestamp for a user to the current time.
// This is typically called after successful authentication to track user activity.
// Takes the user ID and returns an error if the update fails.
func UpdateLastLogin(userID int) error {
	ctx := context.Background()

	query := `
		UPDATE users
		SET last_login_at = CURRENT_TIMESTAMP
		WHERE id = $1
	`

	_, err := Pool.Exec(ctx, query, userID)
	return err
}
