package models

type InstancePin struct {
	ID         int    `json:"id"`
	InstanceID int    `json:"instance_id"`
	ICPinID    int    `json:"ic_pin_id"` // Reference to the original pin definition
	PinLabel   string `json:"pin_label"` // For display (copied from ics_pins.pin_name)
	Direction  string `json:"direction"` // input/output/bidirectional (copied from ics_pins)
}
