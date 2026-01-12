package models

type ICS_PiNS struct {
	ID_PINS   int    `json:"ID_pins"`
	IC_ID     int    `json:"IC_ID"`
	Name      string `json:"pin_name"`
	Direction string `json:"dirction"`
	Pin_Index int    `json:"pin_index"`
}

// Dirction constant
const (
	DirectionInput        = "Input"
	DirectionOutput       = "Output"
	DirectionBidirctional = "Bidirctional"
)
