package db

import (
	"context"
	"fmt"
	"log"
	"projectchand/internal/models"
)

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
		log.Printf("Database error: %v", err) // ← This will show the actual error
		return fmt.Errorf("failed to create user: %v", err)
	}

	log.Printf("User created successfully with ID: %d", u.ID)
	return nil
}

// ========================================================================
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

// ========================================================================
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

//========================================================================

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

//========================================================================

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

//========================================================================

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

//========================================================================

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

//========================================================================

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
