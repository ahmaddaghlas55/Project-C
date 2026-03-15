#!/bin/bash

# ==============================================================================
# Comprehensive API Test Script for All Repositories
# Tests CRUD operations for all database repositories through API endpoints
# ==============================================================================

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
CYAN='\033[0;36m'
MAGENTA='\033[0;35m'
NC='\033[0m' # No Color
BOLD='\033[1m'

# Counters
TOTAL_TESTS=0
PASSED_TESTS=0
FAILED_TESTS=0

# Base URL
BASE_URL="http://localhost:8080"

# Storage for created IDs (for cleanup and dependencies)
USER_ID=""
USER_ID_2=""
PROJECT_ID=""
IC_ID=""
IC_PIN_ID=""
IC_PIN_LAYOUT_ID=""
PROJECT_INSTANCE_ID=""
INSTANCE_PIN_ID=""
CONNECTION_ID=""
ROLE_ID=""
PROJECT_MEMBER_USER_ID=""

# ==============================================================================
# Helper Functions
# ==============================================================================

# Function to extract JSON field value (simple grep/sed approach, no jq needed)
get_json_value() {
    local json="$1"
    local field="$2"
    echo "$json" | grep -o "\"$field\":[^,}]*" | sed "s/\"$field\"://;s/\"//g;s/ //g"
}

# Function to print test header
print_test_header() {
    echo ""
    echo -e "${BOLD}${MAGENTA}========================================================================${NC}"
    echo -e "${BOLD}${MAGENTA}$1${NC}"
    echo -e "${BOLD}${MAGENTA}========================================================================${NC}"
}

# Function to print test name
print_test() {
    echo ""
    echo -e "${YELLOW}▶ $1${NC}"
    TOTAL_TESTS=$((TOTAL_TESTS + 1))
}

# Function to print request
print_request() {
    echo -e "${CYAN}REQUEST: $1${NC}"
}

# Function to print response
print_response() {
    echo -e "${BLUE}RESPONSE: $1${NC}"
}

# Function to print success
print_success() {
    echo -e "${GREEN}✅ PASS${NC}"
    PASSED_TESTS=$((PASSED_TESTS + 1))
}

# Function to print failure
print_failure() {
    echo -e "${RED}❌ FAIL: $1${NC}"
    FAILED_TESTS=$((FAILED_TESTS + 1))
}

# Function to check if server is running
check_server() {
    echo -e "${CYAN}Checking if server is running at $BASE_URL...${NC}"
    if ! curl -s "$BASE_URL/users/1" > /dev/null 2>&1; then
        echo -e "${RED}❌ Server is not running!${NC}"
        echo -e "${YELLOW}Please start the server first:${NC}"
        echo -e "${CYAN}cd backend && go run cmd/api/main.go${NC}"
        exit 1
    fi
    echo -e "${GREEN}✅ Server is running${NC}"
}

# ==============================================================================
# Test Functions
# ==============================================================================

# ------------------------------------------------------------------------------
# USERS - Create test users for dependencies
# ------------------------------------------------------------------------------
test_users() {
    print_test_header "USERS (Setup)"
    
    # Create User 1
    print_test "Create User 1 (for project ownership)"
    REQUEST='{"email":"test_all_'$(date +%s)'@example.com","password":"password123","display_name":"Test User 1"}'
    print_request "POST /register"
    RESPONSE=$(curl -s -X POST "$BASE_URL/register" \
        -H "Content-Type: application/json" \
        -d "$REQUEST")
    print_response "$RESPONSE"
    
    USER_ID=$(get_json_value "$RESPONSE" "id")
    if [ -n "$USER_ID" ] && [ "$USER_ID" != "null" ]; then
        print_success
    else
        print_failure "Failed to create user 1"
        exit 1
    fi
    
    # Create User 2 (for project member tests)
    print_test "Create User 2 (for project member)"
    REQUEST='{"email":"test_member_'$(date +%s)'@example.com","password":"password123","display_name":"Test User 2"}'
    print_request "POST /register"
    RESPONSE=$(curl -s -X POST "$BASE_URL/register" \
        -H "Content-Type: application/json" \
        -d "$REQUEST")
    print_response "$RESPONSE"
    
    USER_ID_2=$(get_json_value "$RESPONSE" "id")
    if [ -n "$USER_ID_2" ] && [ "$USER_ID_2" != "null" ]; then
        print_success
    else
        print_failure "Failed to create user 2"
        exit 1
    fi
}

# ------------------------------------------------------------------------------
# PROJECTS
# ------------------------------------------------------------------------------
test_projects() {
    print_test_header "PROJECTS CRUD"
    
    # CREATE Project
    print_test "CREATE Project"
    REQUEST="{\"owner\":$USER_ID,\"project_name\":\"Test Project\",\"description\":\"Test Description\",\"project_type\":\"design\",\"category\":\"arithmetic\",\"is_public\":true}"
    print_request "POST /projects"
    RESPONSE=$(curl -s -X POST "$BASE_URL/projects" \
        -H "Content-Type: application/json" \
        -d "$REQUEST")
    print_response "$RESPONSE"
    
    PROJECT_ID=$(get_json_value "$RESPONSE" "id")
    if [ -n "$PROJECT_ID" ] && [ "$PROJECT_ID" != "null" ]; then
        print_success
    else
        print_failure "Failed to create project"
        return
    fi
    
    # READ Project by ID
    print_test "READ Project by ID"
    print_request "GET /projects/$PROJECT_ID"
    RESPONSE=$(curl -s -X GET "$BASE_URL/projects/$PROJECT_ID")
    print_response "$RESPONSE"
    
    FETCHED_ID=$(get_json_value "$RESPONSE" "id")
    if [ "$FETCHED_ID" == "$PROJECT_ID" ]; then
        print_success
    else
        print_failure "Project ID mismatch"
    fi
    
    # READ Projects by Owner
    print_test "READ Projects by Owner"
    print_request "GET /projects/by-owner/$USER_ID"
    RESPONSE=$(curl -s -X GET "$BASE_URL/projects/by-owner/$USER_ID")
    print_response "$RESPONSE"
    
    if echo "$RESPONSE" | grep -q "\"id\":$PROJECT_ID"; then
        print_success
    else
        print_failure "Project not found in owner's projects"
    fi
    
    # UPDATE Project
    print_test "UPDATE Project"
    REQUEST="{\"id\":$PROJECT_ID,\"owner\":$USER_ID,\"project_name\":\"Updated Project\",\"description\":\"Updated Description\",\"project_type\":\"component\",\"category\":\"memory\",\"is_public\":false}"
    print_request "PUT /projects/$PROJECT_ID"
    RESPONSE=$(curl -s -X PUT "$BASE_URL/projects/$PROJECT_ID" \
        -H "Content-Type: application/json" \
        -d "$REQUEST")
    print_response "$RESPONSE"
    
    if echo "$RESPONSE" | grep -q "Updated Project"; then
        print_success
    else
        print_failure "Failed to update project"
    fi
}

# ------------------------------------------------------------------------------
# ICS (Integrated Circuits)
# ------------------------------------------------------------------------------
test_ics() {
    print_test_header "ICS (Integrated Circuits) CRUD"
    
    # CREATE IC
    print_test "CREATE IC"
    REQUEST="{\"owner\":$USER_ID,\"name\":\"Test IC\",\"description\":\"Test IC Description\",\"family\":\"TTL\",\"IC_number\":7400,\"Pin_Count\":14,\"logic_code\":\"test code\",\"syntax_valid\":true,\"verification_status\":\"private\",\"shape\":\"general\"}"
    print_request "POST /ics"
    RESPONSE=$(curl -s -X POST "$BASE_URL/ics" \
        -H "Content-Type: application/json" \
        -d "$REQUEST")
    print_response "$RESPONSE"
    
    IC_ID=$(get_json_value "$RESPONSE" "ID")
    if [ -n "$IC_ID" ] && [ "$IC_ID" != "null" ]; then
        print_success
    else
        print_failure "Failed to create IC"
        return
    fi
    
    # READ IC by ID
    print_test "READ IC by ID"
    print_request "GET /ics/$IC_ID"
    RESPONSE=$(curl -s -X GET "$BASE_URL/ics/$IC_ID")
    print_response "$RESPONSE"
    
    FETCHED_ID=$(get_json_value "$RESPONSE" "ID")
    if [ "$FETCHED_ID" == "$IC_ID" ]; then
        print_success
    else
        print_failure "IC ID mismatch"
    fi
    
    # READ ICs by Owner
    print_test "READ ICs by Owner"
    print_request "GET /ics/by-owner/$USER_ID"
    RESPONSE=$(curl -s -X GET "$BASE_URL/ics/by-owner/$USER_ID")
    print_response "$RESPONSE"
    
    if echo "$RESPONSE" | grep -q "\"ID\":$IC_ID"; then
        print_success
    else
        print_failure "IC not found in owner's ICs"
    fi
    
    # UPDATE IC
    print_test "UPDATE IC"
    REQUEST="{\"ID\":$IC_ID,\"owner\":$USER_ID,\"name\":\"Updated IC\",\"description\":\"Updated Description\",\"family\":\"CMOS\",\"IC_number\":4011,\"Pin_Count\":14,\"logic_code\":\"updated code\",\"syntax_valid\":true,\"verification_status\":\"public\",\"shape\":\"alu\"}"
    print_request "PUT /ics/$IC_ID"
    RESPONSE=$(curl -s -X PUT "$BASE_URL/ics/$IC_ID" \
        -H "Content-Type: application/json" \
        -d "$REQUEST")
    print_response "$RESPONSE"
    
    if echo "$RESPONSE" | grep -q "Updated IC"; then
        print_success
    else
        print_failure "Failed to update IC"
    fi
}

# ------------------------------------------------------------------------------
# IC PINS
# ------------------------------------------------------------------------------
test_ic_pins() {
    print_test_header "IC PINS CRUD"
    
    # CREATE IC Pin
    print_test "CREATE IC Pin"
    REQUEST="{\"IC_ID\":$IC_ID,\"pin_name\":\"VCC\",\"direction\":\"input\",\"pin_index\":1}"
    print_request "POST /ic-pins"
    RESPONSE=$(curl -s -X POST "$BASE_URL/ic-pins" \
        -H "Content-Type: application/json" \
        -d "$REQUEST")
    print_response "$RESPONSE"
    
    IC_PIN_ID=$(get_json_value "$RESPONSE" "ID_pins")
    if [ -n "$IC_PIN_ID" ] && [ "$IC_PIN_ID" != "null" ]; then
        print_success
    else
        print_failure "Failed to create IC pin"
        return
    fi
    
    # READ IC Pin by ID
    print_test "READ IC Pin by ID"
    print_request "GET /ic-pins/$IC_PIN_ID"
    RESPONSE=$(curl -s -X GET "$BASE_URL/ic-pins/$IC_PIN_ID")
    print_response "$RESPONSE"
    
    FETCHED_ID=$(get_json_value "$RESPONSE" "ID_pins")
    if [ "$FETCHED_ID" == "$IC_PIN_ID" ]; then
        print_success
    else
        print_failure "IC Pin ID mismatch"
    fi
    
    # READ IC Pins by IC ID
    print_test "READ IC Pins by IC ID"
    print_request "GET /ics/$IC_ID/pins"
    RESPONSE=$(curl -s -X GET "$BASE_URL/ics/$IC_ID/pins")
    print_response "$RESPONSE"
    
    if echo "$RESPONSE" | grep -q "\"ID_pins\":$IC_PIN_ID"; then
        print_success
    else
        print_failure "IC Pin not found in IC's pins"
    fi
    
    # UPDATE IC Pin
    print_test "UPDATE IC Pin"
    REQUEST="{\"ID_pins\":$IC_PIN_ID,\"IC_ID\":$IC_ID,\"pin_name\":\"GND\",\"direction\":\"output\",\"pin_index\":2}"
    print_request "PUT /ic-pins/$IC_PIN_ID"
    RESPONSE=$(curl -s -X PUT "$BASE_URL/ic-pins/$IC_PIN_ID" \
        -H "Content-Type: application/json" \
        -d "$REQUEST")
    print_response "$RESPONSE"
    
    if echo "$RESPONSE" | grep -q "GND"; then
        print_success
    else
        print_failure "Failed to update IC pin"
    fi
}

# ------------------------------------------------------------------------------
# IC PIN LAYOUT
# ------------------------------------------------------------------------------
test_ic_pin_layout() {
    print_test_header "IC PIN LAYOUT CRUD"
    
    # CREATE IC Pin Layout
    print_test "CREATE IC Pin Layout"
    REQUEST="{\"pin_id\":$IC_PIN_ID,\"x\":10,\"y\":20,\"side\":\"top\",\"side_index\":1}"
    print_request "POST /ic-pin-layouts"
    RESPONSE=$(curl -s -X POST "$BASE_URL/ic-pin-layouts" \
        -H "Content-Type: application/json" \
        -d "$REQUEST")
    print_response "$RESPONSE"
    
    IC_PIN_LAYOUT_ID=$(get_json_value "$RESPONSE" "id")
    if [ -n "$IC_PIN_LAYOUT_ID" ] && [ "$IC_PIN_LAYOUT_ID" != "null" ]; then
        print_success
    else
        print_failure "Failed to create IC pin layout"
        return
    fi
    
    # READ IC Pin Layout by Pin ID
    print_test "READ IC Pin Layout by Pin ID"
    print_request "GET /ic-pins/$IC_PIN_ID/layout"
    RESPONSE=$(curl -s -X GET "$BASE_URL/ic-pins/$IC_PIN_ID/layout")
    print_response "$RESPONSE"
    
    FETCHED_ID=$(get_json_value "$RESPONSE" "id")
    if [ "$FETCHED_ID" == "$IC_PIN_LAYOUT_ID" ]; then
        print_success
    else
        print_failure "IC Pin Layout ID mismatch"
    fi
    
    # READ Pins with Layout by IC ID
    print_test "READ Pins with Layout by IC ID"
    print_request "GET /ics/$IC_ID/pins-with-layout"
    RESPONSE=$(curl -s -X GET "$BASE_URL/ics/$IC_ID/pins-with-layout")
    print_response "$RESPONSE"
    
    if echo "$RESPONSE" | grep -q "\"pin_id\":$IC_PIN_ID"; then
        print_success
    else
        print_failure "IC Pin Layout not found in pins with layout"
    fi
    
    # UPDATE IC Pin Layout
    print_test "UPDATE IC Pin Layout"
    REQUEST="{\"id\":$IC_PIN_LAYOUT_ID,\"pin_id\":$IC_PIN_ID,\"x\":30,\"y\":40,\"side\":\"bottom\",\"side_index\":2}"
    print_request "PUT /ic-pin-layouts/$IC_PIN_LAYOUT_ID"
    RESPONSE=$(curl -s -X PUT "$BASE_URL/ic-pin-layouts/$IC_PIN_LAYOUT_ID" \
        -H "Content-Type: application/json" \
        -d "$REQUEST")
    print_response "$RESPONSE"
    
    if echo "$RESPONSE" | grep -q "\"x\":30"; then
        print_success
    else
        print_failure "Failed to update IC pin layout"
    fi
}

# ------------------------------------------------------------------------------
# PROJECT INSTANCES
# ------------------------------------------------------------------------------
test_project_instances() {
    print_test_header "PROJECT INSTANCES CRUD"
    
    # CREATE Project Instance
    print_test "CREATE Project Instance"
    REQUEST="{\"project_id\":$PROJECT_ID,\"ic_id\":$IC_ID,\"instance_label\":\"U1\",\"position_x\":100,\"position_y\":200,\"rotation\":0}"
    print_request "POST /project-instances"
    RESPONSE=$(curl -s -X POST "$BASE_URL/project-instances" \
        -H "Content-Type: application/json" \
        -d "$REQUEST")
    print_response "$RESPONSE"
    
    PROJECT_INSTANCE_ID=$(get_json_value "$RESPONSE" "id")
    if [ -n "$PROJECT_INSTANCE_ID" ] && [ "$PROJECT_INSTANCE_ID" != "null" ]; then
        print_success
    else
        print_failure "Failed to create project instance"
        return
    fi
    
    # READ Project Instance by ID
    print_test "READ Project Instance by ID"
    print_request "GET /project-instances/$PROJECT_INSTANCE_ID"
    RESPONSE=$(curl -s -X GET "$BASE_URL/project-instances/$PROJECT_INSTANCE_ID")
    print_response "$RESPONSE"
    
    FETCHED_ID=$(get_json_value "$RESPONSE" "id")
    if [ "$FETCHED_ID" == "$PROJECT_INSTANCE_ID" ]; then
        print_success
    else
        print_failure "Project Instance ID mismatch"
    fi
    
    # READ Project Instances by Project ID
    print_test "READ Project Instances by Project ID"
    print_request "GET /projects/$PROJECT_ID/instances"
    RESPONSE=$(curl -s -X GET "$BASE_URL/projects/$PROJECT_ID/instances")
    print_response "$RESPONSE"
    
    if echo "$RESPONSE" | grep -q "\"id\":$PROJECT_INSTANCE_ID"; then
        print_success
    else
        print_failure "Project Instance not found in project's instances"
    fi
    
    # UPDATE Instance Position
    print_test "UPDATE Instance Position"
    REQUEST="{\"x\":150,\"y\":250,\"rotation\":90}"
    print_request "PUT /project-instances/$PROJECT_INSTANCE_ID/position"
    RESPONSE=$(curl -s -X PUT "$BASE_URL/project-instances/$PROJECT_INSTANCE_ID/position" \
        -H "Content-Type: application/json" \
        -d "$REQUEST")
    print_response "$RESPONSE"
    
    if echo "$RESPONSE" | grep -q "Position updated successfully"; then
        print_success
    else
        print_failure "Failed to update instance position"
    fi
    
    # UPDATE Instance Label
    print_test "UPDATE Instance Label"
    REQUEST="{\"label\":\"U2\"}"
    print_request "PUT /project-instances/$PROJECT_INSTANCE_ID/label"
    RESPONSE=$(curl -s -X PUT "$BASE_URL/project-instances/$PROJECT_INSTANCE_ID/label" \
        -H "Content-Type: application/json" \
        -d "$REQUEST")
    print_response "$RESPONSE"
    
    if echo "$RESPONSE" | grep -q "Label updated successfully"; then
        print_success
    else
        print_failure "Failed to update instance label"
    fi
}

# ------------------------------------------------------------------------------
# INSTANCE PINS
# ------------------------------------------------------------------------------
test_instance_pins() {
    print_test_header "INSTANCE PINS CRUD"
    
    # CREATE Instance Pin
    print_test "CREATE Instance Pin"
    REQUEST="{\"instance_id\":$PROJECT_INSTANCE_ID,\"ic_pin_id\":$IC_PIN_ID,\"pin_label\":\"VCC\",\"direction\":\"input\"}"
    print_request "POST /instance-pins"
    RESPONSE=$(curl -s -X POST "$BASE_URL/instance-pins" \
        -H "Content-Type: application/json" \
        -d "$REQUEST")
    print_response "$RESPONSE"
    
    INSTANCE_PIN_ID=$(get_json_value "$RESPONSE" "id")
    if [ -n "$INSTANCE_PIN_ID" ] && [ "$INSTANCE_PIN_ID" != "null" ]; then
        print_success
    else
        print_failure "Failed to create instance pin"
        return
    fi
    
    # READ Instance Pin by ID
    print_test "READ Instance Pin by ID"
    print_request "GET /instance-pins/$INSTANCE_PIN_ID"
    RESPONSE=$(curl -s -X GET "$BASE_URL/instance-pins/$INSTANCE_PIN_ID")
    print_response "$RESPONSE"
    
    FETCHED_ID=$(get_json_value "$RESPONSE" "id")
    if [ "$FETCHED_ID" == "$INSTANCE_PIN_ID" ]; then
        print_success
    else
        print_failure "Instance Pin ID mismatch"
    fi
    
    # READ Instance Pins by Instance ID
    print_test "READ Instance Pins by Instance ID"
    print_request "GET /project-instances/$PROJECT_INSTANCE_ID/pins"
    RESPONSE=$(curl -s -X GET "$BASE_URL/project-instances/$PROJECT_INSTANCE_ID/pins")
    print_response "$RESPONSE"
    
    if echo "$RESPONSE" | grep -q "\"id\":$INSTANCE_PIN_ID"; then
        print_success
    else
        print_failure "Instance Pin not found in instance's pins"
    fi
}

# ------------------------------------------------------------------------------
# PROJECT CONNECTIONS
# ------------------------------------------------------------------------------
test_project_connections() {
    print_test_header "PROJECT CONNECTIONS CRUD"
    
    # First, create a second IC pin
    print_test "CREATE Second IC Pin for Connection Test"
    REQUEST="{\"IC_ID\":$IC_ID,\"pin_name\":\"OUTPUT\",\"direction\":\"output\",\"pin_index\":3}"
    print_request "POST /ic-pins"
    RESPONSE=$(curl -s -X POST "$BASE_URL/ic-pins" \
        -H "Content-Type: application/json" \
        -d "$REQUEST")
    print_response "$RESPONSE"c
    
    IC_PIN_ID_2=$(get_json_value "$RESPONSE" "ID_pins")
    if [ -n "$IC_PIN_ID_2" ] && [ "$IC_PIN_ID_2" != "null" ]; then
        print_success
    else
        print_failure "Failed to create second IC pin"
        return
    fi
    
    # Create second instance pin using the second IC pin
    print_test "CREATE Second Instance Pin for Connection"
    REQUEST="{\"instance_id\":$PROJECT_INSTANCE_ID,\"ic_pin_id\":$IC_PIN_ID_2,\"pin_label\":\"OUTPUT\",\"direction\":\"output\"}"
    print_request "POST /instance-pins"
    RESPONSE=$(curl -s -X POST "$BASE_URL/instance-pins" \
        -H "Content-Type: application/json" \
        -d "$REQUEST")
    print_response "$RESPONSE"
    
    INSTANCE_PIN_ID_2=$(get_json_value "$RESPONSE" "id")
    if [ -n "$INSTANCE_PIN_ID_2" ] && [ "$INSTANCE_PIN_ID_2" != "null" ]; then
        print_success
    else
        print_failure "Failed to create second instance pin"
        return
    fi
    
    # CREATE Connection (connect the two different pins)
    print_test "CREATE Connection"
    REQUEST="{\"project_id\":$PROJECT_ID,\"from_instance_pin_id\":$INSTANCE_PIN_ID_2,\"to_instance_pin_id\":$INSTANCE_PIN_ID}"
    print_request "POST /project-connections"
    RESPONSE=$(curl -s -X POST "$BASE_URL/project-connections" \
        -H "Content-Type: application/json" \
        -d "$REQUEST")
    print_response "$RESPONSE"
    
    CONNECTION_ID=$(get_json_value "$RESPONSE" "id")
    if [ -n "$CONNECTION_ID" ] && [ "$CONNECTION_ID" != "null" ]; then
        print_success
    else
        print_failure "Failed to create connection"
        return
    fi
    
    # READ Connection by ID
    print_test "READ Connection by ID"
    print_request "GET /project-connections/$CONNECTION_ID"
    RESPONSE=$(curl -s -X GET "$BASE_URL/project-connections/$CONNECTION_ID")
    print_response "$RESPONSE"
    
    FETCHED_ID=$(get_json_value "$RESPONSE" "id")
    if [ "$FETCHED_ID" == "$CONNECTION_ID" ]; then
        print_success
    else
        print_failure "Connection ID mismatch"
    fi
    
    # READ Connections by Project ID
    print_test "READ Connections by Project ID"
    print_request "GET /projects/$PROJECT_ID/connections"
    RESPONSE=$(curl -s -X GET "$BASE_URL/projects/$PROJECT_ID/connections")
    print_response "$RESPONSE"
    
    if echo "$RESPONSE" | grep -q "\"id\":$CONNECTION_ID"; then
        print_success
    else
        print_failure "Connection not found in project's connections"
    fi
}

# ------------------------------------------------------------------------------
# ROLES
# ------------------------------------------------------------------------------
test_roles() {
    print_test_header "ROLES CRUD"
    
    # Get existing role (read only, not creating new ones)
    print_test "READ All Roles"
    print_request "GET /roles"
    RESPONSE=$(curl -s -X GET "$BASE_URL/roles")
    print_response "$RESPONSE"
    
    # Check if roles exist
    if [ "$RESPONSE" == "null" ] || [ -z "$RESPONSE" ]; then
        echo -e "${YELLOW}⚠ Skipping role tests - no roles found in database${NC}"
        echo -e "${YELLOW}   Roles should be pre-populated in the database${NC}"
        return
    fi
    
    ROLE_ID=$(echo "$RESPONSE" | grep -o "\"ID\":[0-9]*" | head -1 | grep -o "[0-9]*")
    if [ -n "$ROLE_ID" ] && [ "$ROLE_ID" != "null" ]; then
        print_success
    else
        print_failure "Failed to parse role ID from response"
        return
    fi
    
    # READ Role by ID
    print_test "READ Role by ID"
    print_request "GET /roles/$ROLE_ID"
    RESPONSE=$(curl -s -X GET "$BASE_URL/roles/$ROLE_ID")
    print_response "$RESPONSE"
    
    FETCHED_ID=$(get_json_value "$RESPONSE" "ID")
    if [ "$FETCHED_ID" == "$ROLE_ID" ]; then
        print_success
    else
        print_failure "Role ID mismatch"
    fi
}

# ------------------------------------------------------------------------------
# USER ROLES
# ------------------------------------------------------------------------------
test_user_roles() {
    print_test_header "USER ROLES CRUD"
    
    # Check if we have a role ID (from previous test)
    if [ -z "$ROLE_ID" ] || [ "$ROLE_ID" == "null" ]; then
        echo -e "${YELLOW}⚠ Skipping user role tests - no role ID available${NC}"
        return
    fi
    
    # CREATE User Role (Assign Role to User)
    print_test "CREATE User Role (Assign Role to User)"
    REQUEST="{\"user_id\":$USER_ID,\"role_id\":$ROLE_ID}"
    print_request "POST /user-roles"
    RESPONSE=$(curl -s -X POST "$BASE_URL/user-roles" \
        -H "Content-Type: application/json" \
        -d "$REQUEST")
    print_response "$RESPONSE"
    
    if echo "$RESPONSE" | grep -q "Role assigned successfully"; then
        print_success
    else
        print_failure "Failed to assign role to user"
        return
    fi
    
    # READ User Roles
    print_test "READ User Roles"
    print_request "GET /user-roles/$USER_ID"
    RESPONSE=$(curl -s -X GET "$BASE_URL/user-roles/$USER_ID")
    print_response "$RESPONSE"
    
    if echo "$RESPONSE" | grep -q "\"ID\":$ROLE_ID"; then
        print_success
    else
        print_failure "Role not found in user's roles"
    fi
}

# ------------------------------------------------------------------------------
# PROJECT MEMBERS
# ------------------------------------------------------------------------------
test_project_members() {
    print_test_header "PROJECT MEMBERS CRUD"
    
    # CREATE Project Member
    print_test "CREATE Project Member"
    REQUEST="{\"project_id\":$PROJECT_ID,\"user_id\":$USER_ID_2,\"permission\":\"editor\",\"added_by\":$USER_ID}"
    print_request "POST /project-members"
    RESPONSE=$(curl -s -X POST "$BASE_URL/project-members" \
        -H "Content-Type: application/json" \
        -d "$REQUEST")
    print_response "$RESPONSE"
    
    if echo "$RESPONSE" | grep -q "Member added successfully"; then
        print_success
    else
        print_failure "Failed to add project member"
        return
    fi
    
    # READ Project Members
    print_test "READ Project Members"
    print_request "GET /projects/$PROJECT_ID/members"
    RESPONSE=$(curl -s -X GET "$BASE_URL/projects/$PROJECT_ID/members")
    print_response "$RESPONSE"
    
    if echo "$RESPONSE" | grep -q "\"user_id\":$USER_ID_2"; then
        print_success
    else
        print_failure "Member not found in project members"
    fi
    
    # UPDATE Project Member Permission
    print_test "UPDATE Project Member Permission"
    REQUEST="{\"project_id\":$PROJECT_ID,\"user_id\":$USER_ID_2,\"permission\":\"viewer\"}"
    print_request "PUT /project-members"
    RESPONSE=$(curl -s -X PUT "$BASE_URL/project-members" \
        -H "Content-Type: application/json" \
        -d "$REQUEST")
    print_response "$RESPONSE"
    
    if echo "$RESPONSE" | grep -q "Permission updated successfully"; then
        print_success
    else
        print_failure "Failed to update project member permission"
    fi
}

# ==============================================================================
# CLEANUP - Delete all test data in reverse order
# ==============================================================================
cleanup() {
    print_test_header "CLEANUP - Deleting Test Data"
    
    # Delete Project Member
    if [ -n "$USER_ID_2" ] && [ -n "$PROJECT_ID" ]; then
        print_test "DELETE Project Member"
        print_request "DELETE /project-members?project_id=$PROJECT_ID&user_id=$USER_ID_2"
        RESPONSE=$(curl -s -X DELETE "$BASE_URL/project-members?project_id=$PROJECT_ID&user_id=$USER_ID_2")
        print_response "$RESPONSE"
        if echo "$RESPONSE" | grep -q "Member removed successfully"; then
            print_success
        else
            print_failure "Failed to delete project member"
        fi
    fi
    
    # Delete User Role
    if [ -n "$USER_ID" ] && [ -n "$ROLE_ID" ] && [ "$ROLE_ID" != "null" ]; then
        print_test "DELETE User Role"
        print_request "DELETE /user-roles?user_id=$USER_ID&role_id=$ROLE_ID"
        RESPONSE=$(curl -s -X DELETE "$BASE_URL/user-roles?user_id=$USER_ID&role_id=$ROLE_ID")
        print_response "$RESPONSE"
        if echo "$RESPONSE" | grep -q "Role removed successfully"; then
            print_success
        else
            print_failure "Failed to delete user role"
        fi
    fi
    
    # Delete Connection
    if [ -n "$CONNECTION_ID" ] && [ -n "$PROJECT_ID" ]; then
        print_test "DELETE Connection"
        print_request "DELETE /project-connections/$CONNECTION_ID?project_id=$PROJECT_ID"
        RESPONSE=$(curl -s -X DELETE "$BASE_URL/project-connections/$CONNECTION_ID?project_id=$PROJECT_ID")
        print_response "$RESPONSE"
        if echo "$RESPONSE" | grep -q "Connection deleted successfully"; then
            print_success
        else
            print_failure "Failed to delete connection"
        fi
    fi
    
    # Delete Instance Pins
    if [ -n "$PROJECT_INSTANCE_ID" ]; then
        print_test "DELETE Instance Pins"
        print_request "DELETE /project-instances/$PROJECT_INSTANCE_ID/pins"
        RESPONSE=$(curl -s -X DELETE "$BASE_URL/project-instances/$PROJECT_INSTANCE_ID/pins")
        print_response "$RESPONSE"
        if echo "$RESPONSE" | grep -q "Instance pins deleted successfully"; then
            print_success
        else
            print_failure "Failed to delete instance pins"
        fi
    fi
    
    # Delete Project Instance
    if [ -n "$PROJECT_INSTANCE_ID" ] && [ -n "$PROJECT_ID" ]; then
        print_test "DELETE Project Instance"
        print_request "DELETE /project-instances/$PROJECT_INSTANCE_ID?project_id=$PROJECT_ID"
        RESPONSE=$(curl -s -X DELETE "$BASE_URL/project-instances/$PROJECT_INSTANCE_ID?project_id=$PROJECT_ID")
        print_response "$RESPONSE"
        if echo "$RESPONSE" | grep -q "Instance deleted successfully"; then
            print_success
        else
            print_failure "Failed to delete project instance"
        fi
    fi
    
    # Delete IC Pin Layout
    if [ -n "$IC_PIN_LAYOUT_ID" ]; then
        print_test "DELETE IC Pin Layout"
        print_request "DELETE /ic-pin-layouts/$IC_PIN_LAYOUT_ID"
        RESPONSE=$(curl -s -X DELETE "$BASE_URL/ic-pin-layouts/$IC_PIN_LAYOUT_ID")
        print_response "$RESPONSE"
        if echo "$RESPONSE" | grep -q "Pin layout deleted successfully"; then
            print_success
        else
            print_failure "Failed to delete IC pin layout"
        fi
    fi
    
    # Delete IC Pin
    if [ -n "$IC_PIN_ID" ]; then
        print_test "DELETE IC Pin"
        print_request "DELETE /ic-pins/$IC_PIN_ID"
        RESPONSE=$(curl -s -X DELETE "$BASE_URL/ic-pins/$IC_PIN_ID")
        print_response "$RESPONSE"
        if echo "$RESPONSE" | grep -q "Pin deleted successfully"; then
            print_success
        else
            print_failure "Failed to delete IC pin"
        fi
    fi
    
    # Delete Project
    if [ -n "$PROJECT_ID" ] && [ -n "$USER_ID" ]; then
        print_test "DELETE Project"
        print_request "DELETE /projects/$PROJECT_ID?owner_id=$USER_ID"
        RESPONSE=$(curl -s -X DELETE "$BASE_URL/projects/$PROJECT_ID?owner_id=$USER_ID")
        print_response "$RESPONSE"
        if echo "$RESPONSE" | grep -q "Project deleted successfully"; then
            print_success
        else
            print_failure "Failed to delete project"
        fi
    fi
    
    # Delete IC
    if [ -n "$IC_ID" ] && [ -n "$USER_ID" ]; then
        print_test "DELETE IC"
        print_request "DELETE /ics/$IC_ID?owner_id=$USER_ID"
        RESPONSE=$(curl -s -X DELETE "$BASE_URL/ics/$IC_ID?owner_id=$USER_ID")
        print_response "$RESPONSE"
        if echo "$RESPONSE" | grep -q "IC deleted successfully"; then
            print_success
        else
            print_failure "Failed to delete IC"
        fi
    fi
    
    # Note: Not deleting users, roles to avoid affecting other tests
    echo -e "${CYAN}Note: Users and roles are not deleted to avoid affecting other tests${NC}"
}

# ==============================================================================
# Main Execution
# ==============================================================================

main() {
    echo ""
    echo -e "${BOLD}${CYAN}╔════════════════════════════════════════════════════════════════════════╗${NC}"
    echo -e "${BOLD}${CYAN}║                                                                        ║${NC}"
    echo -e "${BOLD}${CYAN}║   COMPREHENSIVE API TEST SUITE FOR ALL REPOSITORIES                    ║${NC}"
    echo -e "${BOLD}${CYAN}║                                                                        ║${NC}"
    echo -e "${BOLD}${CYAN}╚════════════════════════════════════════════════════════════════════════╝${NC}"
    echo ""
    
    # Check if server is running
    check_server
    
    # Run all tests
    test_users
    test_projects
    test_ics
    test_ic_pins
    test_ic_pin_layout
    test_project_instances
    test_instance_pins
    test_project_connections
    test_roles
    test_user_roles
    test_project_members
    
    # Cleanup - DISABLED to keep test data in database for inspection
    # cleanup
    
    echo ""
    echo -e "${YELLOW}========================================================================${NC}"
    echo -e "${YELLOW}⚠️  CLEANUP DISABLED - Test data remains in database for inspection${NC}"
    echo -e "${YELLOW}========================================================================${NC}"
    echo -e "${CYAN}Created Test Data IDs:${NC}"
    echo -e "${CYAN}  User 1 ID: ${BOLD}$USER_ID${NC}"
    echo -e "${CYAN}  User 2 ID: ${BOLD}$USER_ID_2${NC}"
    echo -e "${CYAN}  Project ID: ${BOLD}$PROJECT_ID${NC}"
    echo -e "${CYAN}  IC ID: ${BOLD}$IC_ID${NC}"
    echo -e "${CYAN}  IC Pin ID: ${BOLD}$IC_PIN_ID${NC}"
    echo -e "${CYAN}  IC Pin Layout ID: ${BOLD}$IC_PIN_LAYOUT_ID${NC}"
    echo -e "${CYAN}  Project Instance ID: ${BOLD}$PROJECT_INSTANCE_ID${NC}"
    echo -e "${CYAN}  Instance Pin ID: ${BOLD}$INSTANCE_PIN_ID${NC}"
    echo -e "${CYAN}  Connection ID: ${BOLD}$CONNECTION_ID${NC}"
    echo ""
    
    # Print final summary
    echo ""
    echo -e "${BOLD}${MAGENTA}========================================================================${NC}"
    echo -e "${BOLD}${MAGENTA}FINAL TEST SUMMARY${NC}"
    echo -e "${BOLD}${MAGENTA}========================================================================${NC}"
    echo -e "${CYAN}Total Tests: ${BOLD}$TOTAL_TESTS${NC}"
    echo -e "${GREEN}Passed: ${BOLD}$PASSED_TESTS ✅${NC}"
    echo -e "${RED}Failed: ${BOLD}$FAILED_TESTS ❌${NC}"
    echo ""
    
    if [ $FAILED_TESTS -eq 0 ]; then
        echo -e "${BOLD}${GREEN}🎉 ALL TESTS PASSED! 🎉${NC}"
        echo ""
        exit 0
    else
        echo -e "${BOLD}${RED}❌ SOME TESTS FAILED ❌${NC}"
        echo ""
        exit 1
    fi
}

# Run main function
main
