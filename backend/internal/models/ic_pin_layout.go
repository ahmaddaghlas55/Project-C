package models

type ICPinLayout struct {
	ID        int    `json:"id"`
	PinID     int    `json:"pin_id"`     // Foreign key to ics_pins
	X         int    `json:"x"`          // X coordinate for rendering
	Y         int    `json:"y"`          // Y coordinate for rendering
	Side      string `json:"side"`       // Which side of chip
	SideIndex int    `json:"side_index"` // Position on that side (1, 2, 3...)
}

// Pin side constants
const (
	SideTop    = "top"
	SideBottom = "bottom"
	SideLeft   = "left"
	SideRight  = "right"
)
