package models

import "time"

type ICS_PiNS struct {
	ID         int       `json:"id"`
	IC_ID      int       `json:"ic_id"`
	Name       string    `json:"pin_name"`
	Direction  string    `json:"direction"`
	Pin_Index  int       `json:"pin_index"`
	Created_AT time.Time `json:"created_at"`
}

const (
	DirectionInput         = "input"
	DirectionOutput        = "output"
	DirectionBidirectional = "bidirectional"
)
