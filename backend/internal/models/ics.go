package models

import "time"

type ICS struct {
	ID                 int        `json:"id"`
	Owner              int        `json:"owner"`
	Name               string     `json:"name"`
	Description        string     `json:"description"`
	Family             string     `json:"family"`
	IC_number          int        `json:"ic_number"`
	Pin_Count          int        `json:"pin_count"`
	Logic_code         string     `json:"logic_code"`
	Syntax_valid       bool       `json:"syntax_valid"`
	VerificationStatus string     `json:"verification_status"`
	VerifiedAt         *time.Time `json:"verified_at"`
	Created_AT         time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`
	Shape              string     `json:"shape"`
}

const (
	VerificationPrivate  = "private"
	VerificationVerified = "verified"
	VerificationPublic   = "public"
)

const (
	ShapeGeneral       = "general"
	ShapeALU           = "alu"
	ShapeControl       = "control"
	ShapeDACandADC     = "dac_adc"
	ShapeCapacitor     = "capacitor"
	ShapeResistor      = "resistor"
	Shape7Segment      = "7segment"
	ShapeLED           = "led"
	ShapeDiode         = "diode"
	ShapePotentiometer = "potentiometer"
	ShapeInductor      = "inductor"
	ShapeUserDefined   = "user_defined"
)
