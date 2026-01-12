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
