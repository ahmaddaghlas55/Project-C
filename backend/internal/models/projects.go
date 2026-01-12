package models

import "time"

type Project struct {
	ID          int    `json:"id"`
	Owner       int    `json:"owner"`
	ProjectName string `json:"project_name"`
	Description string `json:"description"`

	// User selects this when creating project
	ProjectType string `json:"project_type"` // 'component', 'design', 'tutorial'

	// Category for filtering/sorting
	Category string `json:"category"` // 'arithmetic', 'memory', 'control', etc.

	// Visibility
	IsPublic bool `json:"is_public"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Project Types - What user selects
const (
	ProjectTypeComponent = "component" // Reusable building block (shows in component palette)
	ProjectTypeDesign    = "design"    // Full project/circuit (shows in "My Projects")
	ProjectTypeTutorial  = "tutorial"  // Learning example (shows in "Tutorials")
)

// Categories - For filtering/sorting (optional, user can pick or type their own)
const (
	CategoryArithmetic    = "arithmetic"    // Adders, ALU, etc.
	CategoryMemory        = "memory"        // RAM, registers, etc.
	CategoryControl       = "control"       // FSM, controllers
	CategorySequential    = "sequential"    // Flip-flops, counters
	CategoryCombinational = "combinational" // Logic gates, MUX
	CategoryIO            = "io"            // Display drivers, interfaces
	CategoryProcessor     = "processor"     // CPU designs
	CategoryMixed         = "mixed"         // Multiple categories
)
