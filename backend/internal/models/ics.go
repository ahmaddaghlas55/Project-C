package models

import "time"

type ICS struct {
	ID                 int       `json:"ID"`
	Owner              int       `json:"owner"`
	Name               string    `json:"name"`
	Description        string    `json:"description"`
	Family             string    `json:"family"`
	IC_number          int       `json:"IC_number"`
	Pin_Count          int       `json:"Pin_Count"`
	Logic_code         string    `json:"logic_code"`
	Syntax_valid       bool      `json:"syntax_valid"`
	VerificationStatus string    `json:"verification_status"`
	Verfied_AT         time.Time `json:"verfied_at"`
	Created_AT         time.Time `json:"created_at"`
	Updated_AT         time.Time `json:"update_at"`
	Shape              string    `json:"shape"`
}

// Verification Status constants
const (
	VerificationPrivate  = "private"
	VerificationVerified = "verified"
	VerificationPublic   = "public"
)

// Shape constants (for frontend rendering)
const (
	ShapeGeneral       = "general"       // General IC shape
	ShapeALU           = "alu"           // Arithmetic Logic Unit
	ShapeControl       = "control"       // Control unit
	ShapeDACandADC     = "dac_adc"       // Digital-to-Analog / Analog-to-Digital Converter
	ShapeCapacitor     = "capacitor"     // Capacitor
	ShapeResistor      = "resistor"      // Resistor
	Shape7Segment      = "7segment"      // 7-Segment Display
	ShapeLED           = "led"           // LED
	ShapeDiode         = "diode"         // Diode
	ShapePotentiometer = "potentiometer" // Potentiometer
	ShapeInductor      = "inductor"      // Inductor
	ShapeUserDefined   = "user_defined"  // User-defined custom shape
)
