package models

import "time"

type ProjectMember struct {
	ProjectID  int       `json:"project_id"` // ←  (FK)
	UserID     int       `json:"user_id"`    // ←  (FK)
	Permission string    `json:"permission"` // ←  (avoid confusion with user roles)
	AddedAt    time.Time `json:"added_at"`   // ← Track when added
	AddedBy    int       `json:"added_by"`   // ← Who invited them (optional but useful)
}

// Permission constants
const (
	PermissionOwner  = "owner"
	PermissionEditor = "editor"
	PermissionViewer = "viewer"
)

// -- owner   = Full control (can delete project, manage members)
// -- editor  = Can edit project (add components, wire, modify)
// -- viewer  = Read-only access (can view but not edit)
