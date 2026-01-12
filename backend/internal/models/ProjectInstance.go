package models

import "time"

type ProjectInstance struct {
	ID                 int       `json:"id"`
	ProjectID          int       `json:"project_id"`
	ICID               *int      `json:"ic_id,omitempty"`                // NULL if it's a component project
	ComponentProjectID *int      `json:"component_project_id,omitempty"` // NULL if it's an IC
	InstanceLabel      string    `json:"instance_label"`                 // User's name for this instance
	PositionX          int       `json:"position_x"`                     // X position on canvas
	PositionY          int       `json:"position_y"`                     // Y position on canvas
	Rotation           int       `json:"rotation"`                       // Rotation angle (0, 90, 180, 270)
	CreatedAt          time.Time `json:"created_at"`
}
