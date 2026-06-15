package models

import "time"

type ICPinLayout struct {
	ID        int       `json:"id"`
	PinID     int       `json:"pin_id"`
	X         int       `json:"x"`
	Y         int       `json:"y"`
	Side      string    `json:"side"`
	SideIndex int       `json:"side_index"`
	CreatedAt time.Time `json:"created_at"`
}

const (
	SideTop    = "top"
	SideBottom = "bottom"
	SideLeft   = "left"
	SideRight  = "right"
)
