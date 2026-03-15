-- ==============================================================================
-- SQL Script to Inspect Test Data Created by test_all_repos.sh
-- Run with: psql -h localhost -U postgres -d project_chand -f inspect_test_data.sql
-- ==============================================================================

\echo '========================================================================='
\echo 'TEST USERS'
\echo '========================================================================='
SELECT id, email, display_name, created_at 
FROM users 
WHERE email LIKE 'test_%@example.com' 
ORDER BY created_at DESC 
LIMIT 10;

\echo ''
\echo '========================================================================='
\echo 'TEST PROJECTS'
\echo '========================================================================='
SELECT p.id, p.project_name, p.description, p.project_type, p.category, 
       u.email as owner_email
FROM projects p
JOIN users u ON p.owner = u.id
WHERE u.email LIKE 'test_%@example.com'
ORDER BY p.created_at DESC 
LIMIT 10;

\echo ''
\echo '========================================================================='
\echo 'TEST ICS'
\echo '========================================================================='
SELECT i.id, i.name, i.description, i.family, i.ic_number, i.pin_count,
       u.email as owner_email
FROM ics i
JOIN users u ON i.owner = u.id
WHERE u.email LIKE 'test_%@example.com'
ORDER BY i.created_at DESC 
LIMIT 10;

\echo ''
\echo '========================================================================='
\echo 'IC PINS'
\echo '========================================================================='
SELECT ip.id, ip.ic_id, i.name as ic_name, ip.pin_name, 
       ip.direction, ip.pin_index
FROM ics_pins ip
JOIN ics i ON ip.ic_id = i.id
JOIN users u ON i.owner = u.id
WHERE u.email LIKE 'test_%@example.com'
ORDER BY ip.ic_id, ip.pin_index
LIMIT 20;

\echo ''
\echo '========================================================================='
\echo 'IC PIN LAYOUTS'
\echo '========================================================================='
SELECT ipl.id, ipl.pin_id, ip.pin_name, ipl.x, ipl.y, 
       ipl.side, ipl.side_index
FROM ic_pin_layout ipl
JOIN ics_pins ip ON ipl.pin_id = ip.id
JOIN ics i ON ip.ic_id = i.id
JOIN users u ON i.owner = u.id
WHERE u.email LIKE 'test_%@example.com'
ORDER BY ipl.pin_id
LIMIT 20;

\echo ''
\echo '========================================================================='
\echo 'PROJECT INSTANCES'
\echo '========================================================================='
SELECT pi.id, pi.project_id, p.project_name, pi.ic_id, i.name as ic_name,
       pi.instance_label, pi.position_x, pi.position_y, pi.rotation
FROM project_instances pi
JOIN projects p ON pi.project_id = p.id
JOIN ics i ON pi.ic_id = i.id
JOIN users u ON p.owner = u.id
WHERE u.email LIKE 'test_%@example.com'
ORDER BY pi.id
LIMIT 20;

\echo ''
\echo '========================================================================='
\echo 'INSTANCE PINS'
\echo '========================================================================='
SELECT instp.id, instp.instance_id, pi.instance_label, 
       instp.ic_pin_id, ip.pin_name, instp.pin_label, instp.direction
FROM instance_pins instp
JOIN project_instances pi ON instp.instance_id = pi.id
JOIN ics_pins ip ON instp.ic_pin_id = ip.id
JOIN projects p ON pi.project_id = p.id
JOIN users u ON p.owner = u.id
WHERE u.email LIKE 'test_%@example.com'
ORDER BY instp.instance_id
LIMIT 20;

\echo ''
\echo '========================================================================='
\echo 'PROJECT CONNECTIONS'
\echo '========================================================================='
SELECT pc.id, pc.project_id, p.project_name,
       pc.from_instance_pin_id, ip1.pin_label as from_pin,
       pc.to_instance_pin_id, ip2.pin_label as to_pin
FROM project_connections pc
JOIN projects p ON pc.project_id = p.id
LEFT JOIN instance_pins ip1 ON pc.from_instance_pin_id = ip1.id
LEFT JOIN instance_pins ip2 ON pc.to_instance_pin_id = ip2.id
JOIN users u ON p.owner = u.id
WHERE u.email LIKE 'test_%@example.com'
ORDER BY pc.id
LIMIT 20;

\echo ''
\echo '========================================================================='
\echo 'PROJECT MEMBERS'
\echo '========================================================================='
SELECT pm.project_id, p.project_name, pm.user_id, u.email as member_email,
       pm.permission, pm.added_at, u2.email as added_by_email
FROM project_members pm
JOIN projects p ON pm.project_id = p.id
JOIN users u ON pm.user_id = u.id
JOIN users u2 ON pm.added_by = u2.id
WHERE u2.email LIKE 'test_%@example.com'
ORDER BY pm.added_at DESC
LIMIT 20;

\echo ''
\echo '========================================================================='
\echo 'SUMMARY - Record Counts for Test Data'
\echo '========================================================================='
SELECT 
    (SELECT COUNT(*) FROM users WHERE email LIKE 'test_%@example.com') as test_users,
    (SELECT COUNT(*) FROM projects p JOIN users u ON p.owner = u.id WHERE u.email LIKE 'test_%@example.com') as test_projects,
    (SELECT COUNT(*) FROM ics i JOIN users u ON i.owner = u.id WHERE u.email LIKE 'test_%@example.com') as test_ics,
    (SELECT COUNT(*) FROM ics_pins ip JOIN ics i ON ip.ic_id = i.id JOIN users u ON i.owner = u.id WHERE u.email LIKE 'test_%@example.com') as test_ic_pins,
    (SELECT COUNT(*) FROM project_instances pi JOIN projects p ON pi.project_id = p.id JOIN users u ON p.owner = u.id WHERE u.email LIKE 'test_%@example.com') as test_instances,
    (SELECT COUNT(*) FROM project_connections pc JOIN projects p ON pc.project_id = p.id JOIN users u ON p.owner = u.id WHERE u.email LIKE 'test_%@example.com') as test_connections;
