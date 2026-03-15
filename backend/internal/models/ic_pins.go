package models

import "time"

type ICS_PiNS struct {
	ID_PINS    int       `json:"ID_pins"`
	IC_ID      int       `json:"IC_ID"`
	Name       string    `json:"pin_name"`
	Direction  string    `json:"direction"`
	Pin_Index  int       `json:"pin_index"`
	Created_AT time.Time `json:"created_at"`
}

// Dirction constant
const (
	DirectionInput         = "input"
	DirectionOutput        = "output"
	DirectionBidirectional = "bidirectional"
)
