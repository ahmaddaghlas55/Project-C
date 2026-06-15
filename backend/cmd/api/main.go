package main

import (
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"

	"projectchand/internal/auth"
	"projectchand/internal/db"
	"projectchand/internal/middleware"
	"projectchand/internal/models"
	"projectchand/internal/service"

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
	authMiddleware := middleware.AuthMiddleware()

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

		if err := db.CreateUser(c.Request.Context(), &user); err != nil {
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
		user, err := db.GetUserByEmail(c.Request.Context(), req.Email)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
			return
		}

		// Check password
		if !auth.CheckPassword(req.Password, user.PasswordHash) {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
			return
		}

		if err := db.UpdateLastLogin(c.Request.Context(), user.ID); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update last login"})
			return
		}

		roles, err := db.GetUserRoles(c.Request.Context(), user.ID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to load user role"})
			return
		}

		role := "user"
		for _, r := range roles {
			if strings.EqualFold(r.Name, "admin") {
				role = "admin"
				break
			}
		}

		token, err := auth.GenerateToken(user.ID, role)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate token"})
			return
		}

		// Login successful
		c.JSON(http.StatusOK, gin.H{
			"message":      "Login successful",
			"id":           user.ID,
			"email":        user.Email,
			"display_name": user.DisplayName,
			"role":         role,
			"token":        token,
		})
	})

	// Get user by ID
	r.GET("/users/:id", func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
			return
		}

		user, err := db.GetUserByID(c.Request.Context(), id)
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

	// ========================================================================
	// PROJECTS ENDPOINTS
	// ========================================================================

	// Get Projects by Owner
	r.GET("/projects/by-owner/:user_id", func(c *gin.Context) {
		userID, err := strconv.Atoi(c.Param("user_id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
			return
		}
		projects, err := db.GetAllProjectsByOwner(c.Request.Context(), userID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch projects"})
			return
		}
		c.JSON(http.StatusOK, projects)
	})

	// Get Project Instances by Project ID (nested route - BEFORE /projects/:id)
	r.GET("/projects/:project_id/instances", func(c *gin.Context) {
		projectID, err := strconv.Atoi(c.Param("project_id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid project ID"})
			return
		}
		instances, err := db.GetInstancesByProject(c.Request.Context(), projectID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch instances"})
			return
		}
		c.JSON(http.StatusOK, instances)
	})

	// Get Connections by Project ID (nested route - BEFORE /projects/:id)
	r.GET("/projects/:project_id/connections", func(c *gin.Context) {
		projectID, err := strconv.Atoi(c.Param("project_id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid project ID"})
			return
		}
		connections, err := db.GetConnectionsByProject(c.Request.Context(), projectID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch connections"})
			return
		}
		c.JSON(http.StatusOK, connections)
	})

	// Get Project Members (nested route - BEFORE /projects/:id)
	r.GET("/projects/:project_id/members", func(c *gin.Context) {
		projectID, err := strconv.Atoi(c.Param("project_id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid project ID"})
			return
		}
		members, err := db.GetProjectMembers(c.Request.Context(), projectID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch members"})
			return
		}
		c.JSON(http.StatusOK, members)
	})

	// Create Project
	r.POST("/projects", authMiddleware, func(c *gin.Context) {
		var project models.Project
		if err := c.ShouldBindJSON(&project); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		project.Owner = c.GetInt("userID")
		if err := db.CreateProject(c.Request.Context(), &project); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create project"})
			return
		}
		c.JSON(http.StatusCreated, project)
	})

	// Get Project by ID
	r.GET("/projects/:project_id", func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("project_id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid project ID"})
			return
		}
		project, err := db.GetProjectByID(c.Request.Context(), id)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Project not found"})
			return
		}
		c.JSON(http.StatusOK, project)
	})

	// Update Project
	r.PUT("/projects/:project_id", authMiddleware, func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("project_id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid project ID"})
			return
		}
		var project models.Project
		if err := c.ShouldBindJSON(&project); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		project.ID = id
		if err := db.UpdateProject(c.Request.Context(), &project); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update project"})
			return
		}
		c.JSON(http.StatusOK, project)
	})

	// Delete Project
	r.DELETE("/projects/:project_id", authMiddleware, func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("project_id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid project ID"})
			return
		}
		ownerID := c.GetInt("userID")
		if err := db.DeleteProject(c.Request.Context(), id, ownerID); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete project"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "Project deleted successfully"})
	})

	// ========================================================================
	// ICS ENDPOINTS
	// ========================================================================

	// Get ICs by Owner
	r.GET("/ics/by-owner/:user_id", func(c *gin.Context) {
		userID, err := strconv.Atoi(c.Param("user_id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
			return
		}
		ics, err := db.GetAllICSByOwner(c.Request.Context(), userID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch ICs"})
			return
		}
		c.JSON(http.StatusOK, ics)
	})

	// Get IC Pins by IC ID (nested route - BEFORE /ics/:id)
	r.GET("/ics/:ic_id/pins", func(c *gin.Context) {
		icID, err := strconv.Atoi(c.Param("ic_id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid IC ID"})
			return
		}
		pins, err := db.GetAllPinsForIC(c.Request.Context(), icID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch pins"})
			return
		}
		c.JSON(http.StatusOK, pins)
	})

	// Get Pins with Layout by IC ID (nested route - BEFORE /ics/:id)
	r.GET("/ics/:ic_id/pins-with-layout", func(c *gin.Context) {
		icID, err := strconv.Atoi(c.Param("ic_id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid IC ID"})
			return
		}
		pins, err := db.GetPinsWithLayoutForIC(c.Request.Context(), icID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch pins with layout"})
			return
		}
		c.JSON(http.StatusOK, pins)
	})

	// Create IC
	r.POST("/ics", authMiddleware, func(c *gin.Context) {
		var req struct {
			IC   models.ICS        `json:"ic"`
			Pins []models.ICS_PiNS `json:"pins"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		req.IC.Owner = c.GetInt("userID")
		if err := service.CreateICWithPins(c.Request.Context(), &req.IC, req.Pins); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create IC"})
			return
		}
		c.JSON(http.StatusCreated, gin.H{
			"ic":   req.IC,
			"pins": req.Pins,
		})
	})

	// Get IC by ID
	r.GET("/ics/:ic_id", func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("ic_id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid IC ID"})
			return
		}
		ic, err := db.GetIcByID(c.Request.Context(), id)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "IC not found"})
			return
		}
		c.JSON(http.StatusOK, ic)
	})

	// Update IC
	r.PUT("/ics/:ic_id", authMiddleware, func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("ic_id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid IC ID"})
			return
		}
		var ic models.ICS
		if err := c.ShouldBindJSON(&ic); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		ic.ID = id
		if err := db.UpdateIC(c.Request.Context(), &ic); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update IC"})
			return
		}
		c.JSON(http.StatusOK, ic)
	})

	// Delete IC
	r.DELETE("/ics/:ic_id", authMiddleware, func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("ic_id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid IC ID"})
			return
		}
		ownerID := c.GetInt("userID")
		if err := db.DeleteIC(c.Request.Context(), id, ownerID); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete IC"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "IC deleted successfully"})
	})

	// ========================================================================
	// IC PINS ENDPOINTS
	// ========================================================================

	// Get IC Pin Layout by Pin ID (nested route - BEFORE /ic-pins/:id)
	r.GET("/ic-pins/:pin_id/layout", func(c *gin.Context) {
		pinID, err := strconv.Atoi(c.Param("pin_id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid pin ID"})
			return
		}
		layout, err := db.GetPinLayoutByPinID(c.Request.Context(), pinID)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Pin layout not found"})
			return
		}
		c.JSON(http.StatusOK, layout)
	})

	// Create IC Pin
	r.POST("/ic-pins", authMiddleware, func(c *gin.Context) {
		var pin models.ICS_PiNS
		if err := c.ShouldBindJSON(&pin); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if err := db.CreateICPin(c.Request.Context(), &pin); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create IC pin"})
			return
		}
		c.JSON(http.StatusCreated, pin)
	})

	// Get IC Pin by ID
	r.GET("/ic-pins/:pin_id", func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("pin_id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid pin ID"})
			return
		}
		pin, err := db.GetICPinByID(c.Request.Context(), id)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Pin not found"})
			return
		}
		c.JSON(http.StatusOK, pin)
	})

	// Update IC Pin
	r.PUT("/ic-pins/:pin_id", authMiddleware, func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("pin_id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid pin ID"})
			return
		}
		var pin models.ICS_PiNS
		if err := c.ShouldBindJSON(&pin); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		pin.ID = id
		if err := db.UpdateICPin(c.Request.Context(), &pin); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update pin"})
			return
		}
		c.JSON(http.StatusOK, pin)
	})

	// Delete IC Pin
	r.DELETE("/ic-pins/:pin_id", authMiddleware, func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("pin_id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid pin ID"})
			return
		}
		if err := db.DeleteICPin(c.Request.Context(), id); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete pin"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "Pin deleted successfully"})
	})

	// ========================================================================
	// IC PIN LAYOUT ENDPOINTS
	// ========================================================================

	// Create IC Pin Layout
	r.POST("/ic-pin-layouts", authMiddleware, func(c *gin.Context) {
		var layout models.ICPinLayout
		if err := c.ShouldBindJSON(&layout); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if err := db.CreatePinLayout(c.Request.Context(), &layout); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create pin layout"})
			return
		}
		c.JSON(http.StatusCreated, layout)
	})

	// Update IC Pin Layout
	r.PUT("/ic-pin-layouts/:id", authMiddleware, func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid layout ID"})
			return
		}
		var layout models.ICPinLayout
		if err := c.ShouldBindJSON(&layout); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		layout.ID = id
		if err := db.UpdatePinLayout(c.Request.Context(), &layout); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update pin layout"})
			return
		}
		c.JSON(http.StatusOK, layout)
	})

	// Delete IC Pin Layout
	r.DELETE("/ic-pin-layouts/:id", authMiddleware, func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid layout ID"})
			return
		}
		if err := db.DeletePinLayout(c.Request.Context(), id); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete pin layout"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "Pin layout deleted successfully"})
	})

	// ========================================================================
	// PROJECT INSTANCES ENDPOINTS
	// ========================================================================

	// Get Instance Pins by Instance ID (nested route - BEFORE /project-instances/:id)
	r.GET("/project-instances/:instance_id/pins", func(c *gin.Context) {
		instanceID, err := strconv.Atoi(c.Param("instance_id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid instance ID"})
			return
		}
		pins, err := db.GetInstancePinsByInstance(c.Request.Context(), instanceID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch instance pins"})
			return
		}
		c.JSON(http.StatusOK, pins)
	})

	// Delete Instance Pins by Instance (nested route - BEFORE /project-instances/:id)
	r.DELETE("/project-instances/:instance_id/pins", authMiddleware, func(c *gin.Context) {
		instanceID, err := strconv.Atoi(c.Param("instance_id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid instance ID"})
			return
		}
		if err := db.DeleteInstancePinsByInstance(c.Request.Context(), instanceID); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete instance pins"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "Instance pins deleted successfully"})
	})

	// Update Instance Position (nested route - BEFORE /project-instances/:instance_id)
	r.PUT("/project-instances/:instance_id/position", authMiddleware, func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("instance_id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid instance ID"})
			return
		}
		var req struct {
			X        int `json:"x"`
			Y        int `json:"y"`
			Rotation int `json:"rotation"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if err := db.UpdateInstancePosition(c.Request.Context(), id, req.X, req.Y, req.Rotation); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update position"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "Position updated successfully"})
	})

	// Update Instance Label (nested route - BEFORE /project-instances/:instance_id)
	r.PUT("/project-instances/:instance_id/label", authMiddleware, func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("instance_id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid instance ID"})
			return
		}
		var req struct {
			Label string `json:"label"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if err := db.UpdateInstanceLabel(c.Request.Context(), id, req.Label); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update label"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "Label updated successfully"})
	})

	// Create Project Instance
	r.POST("/project-instances", authMiddleware, func(c *gin.Context) {
		var instance models.ProjectInstance
		if err := c.ShouldBindJSON(&instance); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if err := db.CreateInstance(c.Request.Context(), &instance); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create instance"})
			return
		}
		c.JSON(http.StatusCreated, instance)
	})

	// Get Project Instance by ID
	r.GET("/project-instances/:instance_id", func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("instance_id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid instance ID"})
			return
		}
		instance, err := db.GetInstanceByID(c.Request.Context(), id)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Instance not found"})
			return
		}
		c.JSON(http.StatusOK, instance)
	})

	// Delete Project Instance
	r.DELETE("/project-instances/:instance_id", authMiddleware, func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("instance_id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid instance ID"})
			return
		}
		projectID, _ := strconv.Atoi(c.Query("project_id"))
		if err := db.DeleteInstance(c.Request.Context(), id, projectID); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete instance"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "Instance deleted successfully"})
	})

	// ========================================================================
	// INSTANCE PINS ENDPOINTS
	// ========================================================================

	// Create Instance Pin
	r.POST("/instance-pins", authMiddleware, func(c *gin.Context) {
		var pin models.InstancePin
		if err := c.ShouldBindJSON(&pin); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if err := db.CreateInstancePin(c.Request.Context(), &pin); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create instance pin"})
			return
		}
		c.JSON(http.StatusCreated, pin)
	})

	// Get Instance Pin by ID
	r.GET("/instance-pins/:id", func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid pin ID"})
			return
		}
		pin, err := db.GetInstancePinByID(c.Request.Context(), id)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Instance pin not found"})
			return
		}
		c.JSON(http.StatusOK, pin)
	})

	// ========================================================================
	// PROJECT CONNECTIONS ENDPOINTS
	// ========================================================================

	// Create Connection
	r.POST("/project-connections", authMiddleware, func(c *gin.Context) {
		var conn models.ProjectConnection
		if err := c.ShouldBindJSON(&conn); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if err := db.CreateConnection(c.Request.Context(), &conn); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create connection"})
			return
		}
		c.JSON(http.StatusCreated, conn)
	})

	// Get Connection by ID
	r.GET("/project-connections/:id", func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid connection ID"})
			return
		}
		conn, err := db.GetConnectionByID(c.Request.Context(), id)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Connection not found"})
			return
		}
		c.JSON(http.StatusOK, conn)
	})

	// Delete Connection
	r.DELETE("/project-connections/:id", authMiddleware, func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid connection ID"})
			return
		}
		projectID, _ := strconv.Atoi(c.Query("project_id"))
		if err := db.DeleteConnection(c.Request.Context(), id, projectID); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete connection"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "Connection deleted successfully"})
	})

	// ========================================================================
	// ROLES ENDPOINTS
	// ========================================================================

	// Create Role
	r.POST("/roles", authMiddleware, func(c *gin.Context) {
		var role models.Role
		if err := c.ShouldBindJSON(&role); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if err := db.CreateRole(c.Request.Context(), &role); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create role"})
			return
		}
		c.JSON(http.StatusCreated, role)
	})

	// Get All Roles
	r.GET("/roles", func(c *gin.Context) {
		roles, err := db.GetAllRoles(c.Request.Context())
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch roles"})
			return
		}
		c.JSON(http.StatusOK, roles)
	})

	// Get Role by ID
	r.GET("/roles/:id", func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid role ID"})
			return
		}
		role, err := db.GetRoleByID(c.Request.Context(), id)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Role not found"})
			return
		}
		c.JSON(http.StatusOK, role)
	})

	// ========================================================================
	// USER ROLES ENDPOINTS
	// ========================================================================

	// Get User Roles
	r.GET("/user-roles/:user_id", func(c *gin.Context) {
		userID, err := strconv.Atoi(c.Param("user_id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
			return
		}
		roles, err := db.GetUserRoles(c.Request.Context(), userID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch user roles"})
			return
		}
		c.JSON(http.StatusOK, roles)
	})

	// Assign Role to User
	r.POST("/user-roles", authMiddleware, func(c *gin.Context) {
		var req struct {
			UserID int `json:"user_id" binding:"required"`
			RoleID int `json:"role_id" binding:"required"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if err := db.AssignRoleToUser(c.Request.Context(), req.UserID, req.RoleID); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to assign role"})
			return
		}
		c.JSON(http.StatusCreated, gin.H{"message": "Role assigned successfully"})
	})

	// Remove Role from User
	r.DELETE("/user-roles", authMiddleware, func(c *gin.Context) {
		userID := c.GetInt("userID")
		roleID, _ := strconv.Atoi(c.Query("role_id"))
		if err := db.RemoveRoleFromUser(c.Request.Context(), userID, roleID); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to remove role"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "Role removed successfully"})
	})

	// ========================================================================
	// PROJECT MEMBERS ENDPOINTS
	// ========================================================================

	// Add Project Member
	r.POST("/project-members", authMiddleware, func(c *gin.Context) {
		var req struct {
			ProjectID  int    `json:"project_id" binding:"required"`
			UserID     int    `json:"user_id" binding:"required"`
			Permission string `json:"permission" binding:"required"`
			AddedBy    int    `json:"added_by"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		req.AddedBy = c.GetInt("userID")
		if err := db.AddMemberToProject(c.Request.Context(), req.ProjectID, req.UserID, req.Permission, req.AddedBy); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to add project member"})
			return
		}
		c.JSON(http.StatusCreated, gin.H{"message": "Member added successfully"})
	})

	// Update Project Member Permission
	r.PUT("/project-members", authMiddleware, func(c *gin.Context) {
		var req struct {
			ProjectID  int    `json:"project_id" binding:"required"`
			UserID     int    `json:"user_id" binding:"required"`
			Permission string `json:"permission" binding:"required"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if err := db.UpdateProjectMemberPermission(c.Request.Context(), req.ProjectID, req.UserID, req.Permission); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update permission"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "Permission updated successfully"})
	})

	// Remove Project Member
	r.DELETE("/project-members", authMiddleware, func(c *gin.Context) {
		projectID, _ := strconv.Atoi(c.Query("project_id"))
		userID := c.GetInt("userID")
		if rawUserID := c.Query("user_id"); rawUserID != "" {
			parsedUserID, err := strconv.Atoi(rawUserID)
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
				return
			}
			userID = parsedUserID
		}
		if err := db.RemoveProjectMember(c.Request.Context(), projectID, userID); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to remove member"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "Member removed successfully"})
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = os.Getenv("SERVER_PORT")
	}
	if port == "" {
		port = "8080"
	}

	log.Printf("🚀 Server starting on :%s", port)
	r.Run(":" + port)
}
