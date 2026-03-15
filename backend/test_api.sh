#!/bin/bash

# API Testing Script
# Tests all endpoints with curl commands

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
CYAN='\033[0;36m'
MAGENTA='\033[0;35m'
NC='\033[0m' # No Color
BOLD='\033[1m'

# API base URL
BASE_URL="http://localhost:8080"

# Test counters
PASSED=0
FAILED=0
TOTAL=0

# Helper function to extract JSON field value
get_json_value() {
    local json="$1"
    local field="$2"
    echo "$json" | grep -o "\"$field\":[^,}]*" | sed "s/\"$field\"://g" | sed 's/^"//g' | sed 's/"$//g' | sed 's/}$//g'
}

# Separator
print_separator() {
    echo -e "${CYAN}════════════════════════════════════════════════════════════════${NC}"
}

print_header() {
    echo -e "\n${BOLD}${MAGENTA}$1${NC}"
    print_separator
}

print_test() {
    echo -e "${YELLOW}TEST $TOTAL:${NC} $1"
}

print_request() {
    echo -e "${CYAN}REQUEST:${NC} $1"
}

print_response() {
    echo -e "${BLUE}RESPONSE:${NC}"
    echo "$1"
}

print_pass() {
    PASSED=$((PASSED + 1))
    echo -e "${GREEN}✅ PASS${NC}\n"
}

print_fail() {
    FAILED=$((FAILED + 1))
    echo -e "${RED}❌ FAIL${NC} - $1\n"
}

# Check if server is running
echo -e "${BOLD}Checking if API server is running...${NC}"
if ! curl -s "$BASE_URL" > /dev/null 2>&1; then
    echo -e "${RED}❌ ERROR: API server is not running at $BASE_URL${NC}"
    echo -e "${YELLOW}Please start the server first with: cd backend && go run cmd/api/main.go${NC}"
    exit 1
fi
echo -e "${GREEN}✓ Server is running${NC}\n"

# Store test data
USER_EMAIL="test_$(date +%s)@example.com"
USER_PASSWORD="testpass123"
USER_DISPLAY_NAME="Test User $(date +%H%M%S)"
USER_ID=""

#=============================================================================
# TEST 1: User Registration
#=============================================================================
TOTAL=$((TOTAL + 1))
print_header "TEST $TOTAL: User Registration (POST /register)"
print_test "Register a new user"

REQUEST_DATA="{\"email\":\"$USER_EMAIL\",\"password\":\"$USER_PASSWORD\",\"display_name\":\"$USER_DISPLAY_NAME\"}"
print_request "POST $BASE_URL/register"
echo -e "${CYAN}BODY:${NC} $REQUEST_DATA"

RESPONSE=$(curl -s -X POST "$BASE_URL/register" \
    -H "Content-Type: application/json" \
    -d "$REQUEST_DATA")

print_response "$RESPONSE"

# Check if registration was successful
USER_ID=$(get_json_value "$RESPONSE" "id")
RESPONSE_EMAIL=$(get_json_value "$RESPONSE" "email")

if [ -n "$USER_ID" ] && [ "$RESPONSE_EMAIL" = "$USER_EMAIL" ]; then
    print_pass
    echo -e "${GREEN}Captured User ID: $USER_ID${NC}\n"
else
    print_fail "Email mismatch or missing user ID"
fi

#=============================================================================
# TEST 2: User Registration - Duplicate Email (Should Fail)
#=============================================================================
TOTAL=$((TOTAL + 1))
print_header "TEST $TOTAL: User Registration - Duplicate Email (Should Fail)"
print_test "Try to register with same email again"

print_request "POST $BASE_URL/register"
echo -e "${CYAN}BODY:${NC} $REQUEST_DATA"

RESPONSE=$(curl -s -X POST "$BASE_URL/register" \
    -H "Content-Type: application/json" \
    -d "$REQUEST_DATA")

print_response "$RESPONSE"

# Check if registration failed (should return error)
ERROR=$(get_json_value "$RESPONSE" "error")
if [ -n "$ERROR" ]; then
    print_pass
else
    print_fail "Should have returned an error for duplicate email"
fi

#=============================================================================
# TEST 3: User Registration - Invalid Email
#=============================================================================
TOTAL=$((TOTAL + 1))
print_header "TEST $TOTAL: User Registration - Invalid Email (Should Fail)"
print_test "Try to register with invalid email"

INVALID_REQUEST="{\"email\":\"notanemail\",\"password\":\"testpass123\",\"display_name\":\"Test\"}"
print_request "POST $BASE_URL/register"
echo -e "${CYAN}BODY:${NC} $INVALID_REQUEST"

RESPONSE=$(curl -s -X POST "$BASE_URL/register" \
    -H "Content-Type: application/json" \
    -d "$INVALID_REQUEST")

print_response "$RESPONSE"

ERROR=$(get_json_value "$RESPONSE" "error")
if [ -n "$ERROR" ]; then
    print_pass
else
    print_fail "Should have returned validation error"
fi

#=============================================================================
# TEST 4: User Registration - Short Password
#=============================================================================
TOTAL=$((TOTAL + 1))
print_header "TEST $TOTAL: User Registration - Short Password (Should Fail)"
print_test "Try to register with password < 6 characters"

SHORT_PASS_REQUEST="{\"email\":\"short@example.com\",\"password\":\"12345\",\"display_name\":\"Test\"}"
print_request "POST $BASE_URL/register"
echo -e "${CYAN}BODY:${NC} $SHORT_PASS_REQUEST"

RESPONSE=$(curl -s -X POST "$BASE_URL/register" \
    -H "Content-Type: application/json" \
    -d "$SHORT_PASS_REQUEST")

print_response "$RESPONSE"

ERROR=$(get_json_value "$RESPONSE" "error")
if [ -n "$ERROR" ]; then
    print_pass
else
    print_fail "Should have returned validation error for short password"
fi

#=============================================================================
# TEST 5: User Login - Success
#=============================================================================
TOTAL=$((TOTAL + 1))
print_header "TEST $TOTAL: User Login - Success (POST /login)"
print_test "Login with valid credentials"

LOGIN_DATA="{\"email\":\"$USER_EMAIL\",\"password\":\"$USER_PASSWORD\"}"
print_request "POST $BASE_URL/login"
echo -e "${CYAN}BODY:${NC} $LOGIN_DATA"

RESPONSE=$(curl -s -X POST "$BASE_URL/login" \
    -H "Content-Type: application/json" \
    -d "$LOGIN_DATA")

print_response "$RESPONSE"

MESSAGE=$(get_json_value "$RESPONSE" "message")
RESPONSE_ID=$(get_json_value "$RESPONSE" "id")

if [ "$MESSAGE" = "Login successful" ] && [ "$RESPONSE_ID" = "$USER_ID" ]; then
    print_pass
else
    print_fail "Login message or user ID mismatch"
fi

#=============================================================================
# TEST 6: User Login - Wrong Password
#=============================================================================
TOTAL=$((TOTAL + 1))
print_header "TEST $TOTAL: User Login - Wrong Password (Should Fail)"
print_test "Try to login with wrong password"

WRONG_LOGIN="{\"email\":\"$USER_EMAIL\",\"password\":\"wrongpassword\"}"
print_request "POST $BASE_URL/login"
echo -e "${CYAN}BODY:${NC} $WRONG_LOGIN"

RESPONSE=$(curl -s -X POST "$BASE_URL/login" \
    -H "Content-Type: application/json" \
    -d "$WRONG_LOGIN")

print_response "$RESPONSE"

ERROR_MSG=$(get_json_value "$RESPONSE" "error")
if [ "$ERROR_MSG" = "Invalid credentials" ]; then
    print_pass
else
    print_fail "Expected 'Invalid credentials' error"
fi

#=============================================================================
# TEST 7: User Login - Non-existent User
#=============================================================================
TOTAL=$((TOTAL + 1))
print_header "TEST $TOTAL: User Login - Non-existent User (Should Fail)"
print_test "Try to login with non-existent email"

NONEXIST_LOGIN="{\"email\":\"nonexistent@example.com\",\"password\":\"password123\"}"
print_request "POST $BASE_URL/login"
echo -e "${CYAN}BODY:${NC} $NONEXIST_LOGIN"

RESPONSE=$(curl -s -X POST "$BASE_URL/login" \
    -H "Content-Type: application/json" \
    -d "$NONEXIST_LOGIN")

print_response "$RESPONSE"

ERROR=$(get_json_value "$RESPONSE" "error")
if [ -n "$ERROR" ]; then
    print_pass
else
    print_fail "Should have returned an error"
fi

#=============================================================================
# TEST 8: Get User by ID - Success
#=============================================================================
TOTAL=$((TOTAL + 1))
print_header "TEST $TOTAL: Get User by ID - Success (GET /users/:id)"
print_test "Get user details by ID"

print_request "GET $BASE_URL/users/$USER_ID"

RESPONSE=$(curl -s -X GET "$BASE_URL/users/$USER_ID")

print_response "$RESPONSE"

RESPONSE_ID=$(get_json_value "$RESPONSE" "id")
RESPONSE_EMAIL=$(get_json_value "$RESPONSE" "email")

if [ "$RESPONSE_ID" = "$USER_ID" ] && [ "$RESPONSE_EMAIL" = "$USER_EMAIL" ]; then
    print_pass
else
    print_fail "User data mismatch"
fi

#=============================================================================
# TEST 9: Get User by ID - Not Found
#=============================================================================
TOTAL=$((TOTAL + 1))
print_header "TEST $TOTAL: Get User by ID - Not Found (Should Fail)"
print_test "Try to get non-existent user"

FAKE_ID=999999
print_request "GET $BASE_URL/users/$FAKE_ID"

RESPONSE=$(curl -s -X GET "$BASE_URL/users/$FAKE_ID")

print_response "$RESPONSE"

ERROR_MSG=$(get_json_value "$RESPONSE" "error")
if [ "$ERROR_MSG" = "User not found" ]; then
    print_pass
else
    print_fail "Expected 'User not found' error"
fi

#=============================================================================
# TEST 10: Get User by ID - Invalid ID Format
#=============================================================================
TOTAL=$((TOTAL + 1))
print_header "TEST $TOTAL: Get User by ID - Invalid ID Format (Should Fail)"
print_test "Try to get user with invalid ID format"

print_request "GET $BASE_URL/users/invalid"

RESPONSE=$(curl -s -X GET "$BASE_URL/users/invalid")

print_response "$RESPONSE"

ERROR_MSG=$(get_json_value "$RESPONSE" "error")
if [ "$ERROR_MSG" = "Invalid user ID" ]; then
    print_pass
else
    print_fail "Expected 'Invalid user ID' error"
fi

#=============================================================================
# SUMMARY
#=============================================================================
echo ""
print_separator
echo -e "${BOLD}${MAGENTA}TEST SUMMARY${NC}"
print_separator
echo -e "${BOLD}Total Tests:${NC} $TOTAL"
echo -e "${GREEN}${BOLD}Passed:${NC} $PASSED"
echo -e "${RED}${BOLD}Failed:${NC} $FAILED"
print_separator

if [ $FAILED -eq 0 ]; then
    echo -e "${GREEN}${BOLD}🎉 ALL TESTS PASSED! 🎉${NC}\n"
    exit 0
else
    echo -e "${RED}${BOLD}⚠️  SOME TESTS FAILED ⚠️${NC}\n"
    exit 1
fi
