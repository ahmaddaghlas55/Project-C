package main

import (
	"log"
	"net/http"
	"strconv"

	"projectchand/internal/auth"
	"projectchand/internal/db"
	"projectchand/internal/models"

	"github.com/gin-gonic/gin"
)

func main() {
	// Connect to database
	if err := db.Connect(); err != nil {
		log.Fatal("Database connection failed:", err)
	}
	defer db.Close()

	log.Println("✅ Database connected successfully")

	r := gin.Default()

	// Registration endpoint
	r.POST("/register", func(c *gin.Context) {
		var req struct {
			Email       string `json:"email" binding:"required,email"`
			Password    string `json:"password" binding:"required,min=6"`
			DisplayName string `json:"display_name" binding:"required"`
		}

		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// Hash password
		hashedPassword, err := auth.HashPassword(req.Password)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to hash password"})
			return
		}

		// Create user
		user := models.User{
			Email:        req.Email,
			PasswordHash: hashedPassword,
			DisplayName:  req.DisplayName,
		}

		if err := db.CreateUser(&user); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create user"})
			return
		}

		// Return user without password
		c.JSON(http.StatusCreated, gin.H{
			"id":           user.ID,
			"email":        user.Email,
			"display_name": user.DisplayName,
			"created_at":   user.Created_AT,
		})
	})

	// Login endpoint
	r.POST("/login", func(c *gin.Context) {
		var req struct {
			Email    string `json:"email" binding:"required,email"`
			Password string `json:"password" binding:"required"`
		}

		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// Get user from database
		user, err := db.GetUserByEmail(req.Email)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
			return
		}

		// Check password
		if !auth.CheckPassword(req.Password, user.PasswordHash) {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
			return
		}

		// Login successful
		c.JSON(http.StatusOK, gin.H{
			"message":      "Login successful",
			"id":           user.ID,
			"email":        user.Email,
			"display_name": user.DisplayName,
		})
	})

	// Get user by ID
	r.GET("/users/:id", func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
			return
		}

		user, err := db.GetUserByID(id)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"id":           user.ID,
			"email":        user.Email,
			"display_name": user.DisplayName,
			"created_at":   user.Created_AT,
		})
	})

	log.Println("🚀 Server starting on :8080")
	r.Run(":8080")
}
