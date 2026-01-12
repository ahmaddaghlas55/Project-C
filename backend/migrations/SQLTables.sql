DROP TABLE IF EXISTS users CASCADE;

CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    email VARCHAR(250) UNIQUE NOT NULL,
    password_hash VARCHAR(250) NOT NULL, 
    display_name VARCHAR(250) NOT NULL,
    profile_image_url TEXT, 
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    last_login_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
--================================================================
DROP TABLE IF EXISTS role CASCADE; -- just for the start remove later !! 
-- Create the enum type
CREATE TYPE role_type AS ENUM ('user', 'admin');

CREATE TABLE role (
    id SERIAL PRIMARY KEY,
    name role_type UNIQUE NOT NULL 
);

-- Insert the fixed roles
INSERT INTO role (name) VALUES ('user'), ('admin');
CREATE INDEX idx_user_role_role_id ON user_role(role_id);
--============================================================================
DROP TABLE IF EXISTS User_Role CASCADE; -- just for the start remove later !!
CREATE TABLE user_role (
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    role_id INTEGER NOT NULL REFERENCES role(id) ON DELETE CASCADE,
    assigned_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (user_id, role_id)
);

CREATE INDEX idx_user_role_user_id ON user_role(user_id);
--============================================================================

DROP TABLE IF EXISTS ics  CASCADE; -- just for the start remove later !!


CREATE TYPE verification_status AS ENUM ('private', 'verified','public');

CREATE TYPE shape_type AS ENUM (
    'general',
    'alu',
    'control',
    'dac_adc',
    'capacitor',
    'resistor',
    '7segment',
    'led',
    'diode',
    'potentiometer',
    'inductor',
    'user_defined'
);

CREATE TABLE ics (
    id SERIAL PRIMARY KEY,
    owner INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name VARCHAR(250) UNIQUE NOT NULL,
    description TEXT,
    family TEXT,
    ic_number INTEGER NOT NULL,
    pin_count INTEGER NOT NULL, 
    logic_code TEXT NOT NULL, 
    syntax_valid BOOLEAN DEFAULT false, 
    verification_status verification_status DEFAULT 'private', 
    verified_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    shape shape_type DEFAULT 'general'
);
CREATE INDEX idx_ics_owner ON ics(owner);
CREATE INDEX idx_ics_verification_status ON ics(verification_status);
--=================================================================

DROP TABLE IF EXISTS ics_pins CASCADE;

DROP TYPE IF EXISTS pin_direction CASCADE;

CREATE TYPE pin_direction AS ENUM ('input', 'output', 'bidirectional');

CREATE TABLE ics_pins (
    id SERIAL PRIMARY KEY,
    ic_id INTEGER NOT NULL REFERENCES ics(id) ON DELETE CASCADE,
    pin_name VARCHAR(100) NOT NULL,
    direction pin_direction NOT NULL,
    pin_index INTEGER NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    
    -- Ensure unique pin index per IC
    UNIQUE(ic_id, pin_index),
    
    -- Ensure pin_index is positive
    CHECK (pin_index > 0)
);
CREATE INDEX idx_ics_pins_ic_id ON ics_pins(ic_id);
CREATE INDEX idx_ics_pins_direction ON ics_pins(direction);
--=========================================================================

DROP TABLE IF EXISTS ic_pin_layout CASCADE;

DROP TYPE IF EXISTS pin_side CASCADE;

CREATE TYPE pin_side AS ENUM ('top', 'bottom', 'left', 'right');

CREATE TABLE ic_pin_layout (
    id SERIAL PRIMARY KEY,
    pin_id INTEGER NOT NULL REFERENCES ics_pins(id) ON DELETE CASCADE,
    x INTEGER NOT NULL,              -- X coordinate (pixels or relative units)
    y INTEGER NOT NULL,              -- Y coordinate
    side pin_side NOT NULL,          -- Which side of the chip
    side_index INTEGER NOT NULL,     -- Position on that side (1st, 2nd, 3rd pin)
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    
    -- Each pin should have only one layout position
    UNIQUE(pin_id),
    
    -- Validate coordinates are non-negative
    CHECK (x >= 0),
    CHECK (y >= 0),
    CHECK (side_index > 0)
);

CREATE INDEX idx_ic_pin_layout_pin_id ON ic_pin_layout(pin_id);

--================================================================================================
DROP TYPE IF EXISTS project_type CASCADE;
DROP TYPE IF EXISTS project_category CASCADE;

CREATE TYPE project_type AS ENUM ('component', 'design', 'tutorial');

-- Optional: make category an ENUM too for consistency
CREATE TYPE project_category AS ENUM (
    'arithmetic', 'memory', 'control', 'sequential', 
    'combinational', 'io', 'processor', 'mixed'
);

CREATE TABLE projects (
    id SERIAL PRIMARY KEY,
    owner INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    project_name VARCHAR(250) NOT NULL,
    description TEXT,
    
    -- User selects type when creating
    project_type project_type DEFAULT 'design',
    
    -- User selects category (optional)
    category project_category,
    
    -- Visibility
    is_public BOOLEAN DEFAULT false,
    
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    
    UNIQUE(owner, project_name)
);

CREATE INDEX idx_projects_owner ON projects(owner);
CREATE INDEX idx_projects_type ON projects(project_type);
CREATE INDEX idx_projects_category ON projects(category);
CREATE INDEX idx_projects_public ON projects(is_public);

--=============================================================================================
-- PROJECT MEMBERS TABLE
-- Allows multiple users to collaborate on the same project
DROP TABLE IF EXISTS project_members CASCADE;
DROP TYPE IF EXISTS member_permission CASCADE;

CREATE TYPE member_permission AS ENUM ('owner', 'editor', 'viewer');

CREATE TABLE project_members (
    -- Foreign key to projects table
    -- ON DELETE CASCADE = when project is deleted, remove all members
    project_id INTEGER NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    -- Foreign key to users table
    -- ON DELETE CASCADE = when user is deleted, remove their memberships
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    -- What can this user do in the project?
    -- Defaults to 'viewer' for safety
    permission member_permission DEFAULT 'viewer',
    -- Track who invited this member (for audit/history)
    added_by INTEGER REFERENCES users(id) ON DELETE SET NULL,
    added_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    -- Composite primary key: a user can only be added once per project
    PRIMARY KEY (project_id, user_id)
);
-- INDEXES 
CREATE INDEX idx_project_members_user ON project_members(user_id);
CREATE INDEX idx_project_members_permission ON project_members(permission);

--=================================================================================
-- ================================================================
-- PROJECT INSTANCES TABLE
-- Represents a component (IC or another project) placed in a project
-- This is where hierarchy happens - projects can contain other projects!
-- ================================================================

DROP TABLE IF EXISTS project_instances CASCADE;

CREATE TABLE project_instances (
    -- Primary key
    id SERIAL PRIMARY KEY,
    
    -- Which project is this instance part of?
    -- ON DELETE CASCADE = when project is deleted, remove all its instances
    project_id INTEGER NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    
    -- What is this instance? (Either an IC OR a component project)
    -- Option 1: It's an IC from the library (e.g., AND gate, 74HC595)
    ic_id INTEGER REFERENCES ics(id) ON DELETE CASCADE,
    
    -- Option 2: It's another user's project used as a component (e.g., Half Adder)
    component_project_id INTEGER REFERENCES projects(id) ON DELETE CASCADE,
    
    -- User's label for this instance (e.g., "Adder1", "Register_A", "MyALU")
    -- Multiple instances can use the same IC/component but have different labels
    instance_label VARCHAR(250) NOT NULL,
    
    -- Visual position on the schematic canvas (for frontend editor)
    position_x INTEGER DEFAULT 0,
    position_y INTEGER DEFAULT 0,
    
    -- Rotation in degrees (0, 90, 180, 270)
    rotation INTEGER DEFAULT 0,
    
    -- When was this instance added to the project?
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    
    -- Business rules:
    -- 1. Must reference EITHER an IC OR a component project, not both
    -- 2. Each instance label must be unique within the project
    CHECK (
        (ic_id IS NOT NULL AND component_project_id IS NULL) OR
        (ic_id IS NULL AND component_project_id IS NOT NULL)
    ),
    
    -- Unique label per project (can't have two "Adder1" in same project)
    UNIQUE(project_id, instance_label)
);

-- ================================================================
-- INDEXES FOR PERFORMANCE
-- ================================================================

-- Speed up "get all instances in this project"
CREATE INDEX idx_project_instances_project ON project_instances(project_id);

-- Speed up "find all uses of this IC"
CREATE INDEX idx_project_instances_ic ON project_instances(ic_id);

-- Speed up "find all uses of this component"
CREATE INDEX idx_project_instances_component ON project_instances(component_project_id);

--=============================================================================================
-- ================================================================
-- INSTANCE PINS TABLE
-- Each instance has pins that can be connected
-- This links an instance to the actual pins it has
-- ================================================================

DROP TABLE IF EXISTS instance_pins CASCADE;

CREATE TABLE instance_pins (
    -- Primary key
    id SERIAL PRIMARY KEY,
    
    -- Which instance does this pin belong to?
    -- ON DELETE CASCADE = when instance is deleted, delete all its pins
    instance_id INTEGER NOT NULL REFERENCES project_instances(id) ON DELETE CASCADE,
    
    -- Reference to the original pin definition from ics_pins table
    -- This tells us which physical pin of the IC this represents
    -- ON DELETE CASCADE = if the IC pin is deleted, remove this instance pin
    ic_pin_id INTEGER NOT NULL REFERENCES ics_pins(id) ON DELETE CASCADE,
    
    -- Cached pin information (copied from ics_pins for performance)
    -- We copy these so we don't have to JOIN every time
    pin_label VARCHAR(100) NOT NULL,  -- e.g., "A", "B", "OUTPUT", "VCC"
    direction pin_direction NOT NULL,  -- input, output, or bidirectional
    
    -- When was this pin created?
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    
    -- Each instance can only have each pin once
    -- (can't have pin #1 appear twice on the same instance)
    UNIQUE(instance_id, ic_pin_id)
);

-- ================================================================
-- INDEXES FOR PERFORMANCE
-- ================================================================

-- Speed up "get all pins for this instance"
CREATE INDEX idx_instance_pins_instance ON instance_pins(instance_id);

-- Speed up "find which instances use this pin definition"
CREATE INDEX idx_instance_pins_ic_pin ON instance_pins(ic_pin_id);

--============================================================================
-- ================================================================
-- PROJECT CONNECTIONS TABLE
-- Represents wires connecting pins between instances
-- This is how components are wired together in a circuit
-- ================================================================

DROP TABLE IF EXISTS project_connections CASCADE;

CREATE TABLE project_connections (
    -- Primary key
    id SERIAL PRIMARY KEY,
    
    -- Which project does this connection belong to?
    -- ON DELETE CASCADE = when project is deleted, delete all connections
    project_id INTEGER NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    
    -- Source pin (where the signal comes FROM - typically an output)
    -- ON DELETE CASCADE = if the source pin is deleted, remove this connection
    from_instance_pin_id INTEGER NOT NULL REFERENCES instance_pins(id) ON DELETE CASCADE,
    
    -- Destination pin (where the signal goes TO - typically an input)
    -- ON DELETE CASCADE = if the destination pin is deleted, remove this connection
    to_instance_pin_id INTEGER NOT NULL REFERENCES instance_pins(id) ON DELETE CASCADE,
    
    -- When was this connection created?
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    
    -- Business rules:
    -- 1. Can't connect a pin to itself
    -- 2. Can't have duplicate connections (same from/to pair)
    CHECK (from_instance_pin_id != to_instance_pin_id),
    
    -- Prevent duplicate wires between same two pins
    UNIQUE(from_instance_pin_id, to_instance_pin_id)
);

-- ================================================================
-- INDEXES FOR PERFORMANCE
-- ================================================================

-- Speed up "get all connections in this project"
CREATE INDEX idx_project_connections_project ON project_connections(project_id);

-- Speed up "find all connections FROM this pin"
CREATE INDEX idx_project_connections_from ON project_connections(from_instance_pin_id);

-- Speed up "find all connections TO this pin"
CREATE INDEX idx_project_connections_to ON project_connections(to_instance_pin_id);


