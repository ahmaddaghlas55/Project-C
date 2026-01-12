package models

import "time"

type ProjectConnection struct {
	ID              int       `json:"id"`
	ProjectID       int       `json:"project_id"`
	FromInstancePin int       `json:"from_instance_pin_id"` // Source pin (output)
	ToInstancePin   int       `json:"to_instance_pin_id"`   // Destination pin (input)
	CreatedAt       time.Time `json:"created_at"`
}
