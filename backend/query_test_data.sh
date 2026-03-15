#!/bin/bash

# ==============================================================================
# Simple Database Query Script for Test Data Inspection
# Usage: bash query_test_data.sh
# ==============================================================================

# Database connection settings (update as needed)
DB_HOST="${DB_HOST:-localhost}"
DB_PORT="${DB_PORT:-5432}"
DB_NAME="${DB_NAME:-projectchand}"
DB_USER="${DB_USER:-ahmadd}"

echo "========================================================================="
echo "TEST USERS"
echo "========================================================================="
psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $DB_NAME -c "
SELECT id, email, display_name, created_at 
FROM users 
WHERE email LIKE 'test_%@example.com' 
ORDER BY created_at DESC 
LIMIT 10;"

echo ""
echo "========================================================================="
echo "TEST PROJECTS"
echo "========================================================================="
psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $DB_NAME -c "
SELECT p.id, p.project_name, p.description, p.owner
FROM projects p
JOIN users u ON p.owner = u.id
WHERE u.email LIKE 'test_%@example.com'
ORDER BY p.created_at DESC;"

echo ""
echo "========================================================================="
echo "TEST ICS AND PINS"
echo "========================================================================="
psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $DB_NAME -c "
SELECT i.id as ic_id, i.name as ic_name, i.ic_number,
       ip.id as pin_id, ip.pin_name, ip.direction, ip.pin_index
FROM ics i
LEFT JOIN ics_pins ip ON i.id = ip.ic_id
JOIN users u ON i.owner = u.id
WHERE u.email LIKE 'test_%@example.com'
ORDER BY i.id, ip.pin_index;"

echo ""
echo "========================================================================="
echo "PROJECT INSTANCES AND CONNECTIONS"
echo "========================================================================="
psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $DB_NAME -c "
SELECT 
    pi.id as instance_id, 
    pi.instance_label,
    i.name as ic_name,
    COUNT(instp.id) as pin_count,
    COUNT(DISTINCT pc.id) as connections
FROM project_instances pi
JOIN ics i ON pi.ic_id = i.id
JOIN projects p ON pi.project_id = p.id
JOIN users u ON p.owner = u.id
LEFT JOIN instance_pins instp ON pi.id = instp.instance_id
LEFT JOIN project_connections pc ON (pc.from_instance_pin_id = instp.id OR pc.to_instance_pin_id = instp.id)
WHERE u.email LIKE 'test_%@example.com'
GROUP BY pi.id, pi.instance_label, i.name
ORDER BY pi.id;"

echo ""
echo "========================================================================="
echo "SUMMARY"
echo "========================================================================="
psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $DB_NAME -c "
SELECT 
    (SELECT COUNT(*) FROM users WHERE email LIKE 'test_%@example.com') as test_users,
    (SELECT COUNT(*) FROM projects p JOIN users u ON p.owner = u.id WHERE u.email LIKE 'test_%@example.com') as test_projects,
    (SELECT COUNT(*) FROM ics i JOIN users u ON i.owner = u.id WHERE u.email LIKE 'test_%@example.com') as test_ics,
    (SELECT COUNT(*) FROM ics_pins ip JOIN ics i ON ip.ic_id = i.id JOIN users u ON i.owner = u.id WHERE u.email LIKE 'test_%@example.com') as test_ic_pins;"
