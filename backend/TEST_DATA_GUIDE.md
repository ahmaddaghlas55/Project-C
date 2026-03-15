# Test Data Inspection Guide

## Overview
The test script now **preserves all test data** in the database after running, allowing you to inspect and query the data.

## Running Tests Without Cleanup

```bash
cd backend
bash test_all_repos.sh
```

The script will display the created IDs at the end:
```
Created Test Data IDs:
  User 1 ID: 54
  User 2 ID: 55
  Project ID: 19
  IC ID: 21
  ...
```

## Querying Test Data

### Option 1: Use the SQL Script (psql)
```bash
psql -h localhost -U your_username -d project_chand -f inspect_test_data.sql
```

### Option 2: Use the Bash Query Script
```bash
bash query_test_data.sh
```

### Option 3: Manual Queries

**View all test users:**
```sql
SELECT * FROM users WHERE email LIKE 'test_%@example.com';
```

**View test projects:**
```sql
SELECT p.*, u.email 
FROM projects p 
JOIN users u ON p.owner = u.id 
WHERE u.email LIKE 'test_%@example.com';
```

**View test ICs with pins:**
```sql
SELECT i.id, i.name, ip.pin_name, ip.direction, ip.pin_index
FROM ics i
LEFT JOIN ics_pins ip ON i.id = ip.ic_id
JOIN users u ON i.owner = u.id
WHERE u.email LIKE 'test_%@example.com'
ORDER BY i.id, ip.pin_index;
```

**View project instances:**
```sql
SELECT pi.*, p.project_name, i.name as ic_name
FROM project_instances pi
JOIN projects p ON pi.project_id = p.id
JOIN ics i ON pi.ic_id = i.id
JOIN users u ON p.owner = u.id
WHERE u.email LIKE 'test_%@example.com';
```

**View connections:**
```sql
SELECT pc.*, p.project_name
FROM project_connections pc
JOIN projects p ON pc.project_id = p.id
JOIN users u ON p.owner = u.id
WHERE u.email LIKE 'test_%@example.com';
```

## Manually Cleaning Up Test Data

When you want to clean up test data:

```sql
-- Delete in reverse order (respecting foreign keys)
DELETE FROM project_connections WHERE project_id IN (
    SELECT id FROM projects p JOIN users u ON p.owner = u.id 
    WHERE u.email LIKE 'test_%@example.com'
);

DELETE FROM instance_pins WHERE instance_id IN (
    SELECT id FROM project_instances pi 
    JOIN projects p ON pi.project_id = p.id 
    JOIN users u ON p.owner = u.id 
    WHERE u.email LIKE 'test_%@example.com'
);

DELETE FROM project_instances WHERE project_id IN (
    SELECT id FROM projects p JOIN users u ON p.owner = u.id 
    WHERE u.email LIKE 'test_%@example.com'
);

DELETE FROM ic_pin_layout WHERE pin_id IN (
    SELECT ip.id FROM ics_pins ip 
    JOIN ics i ON ip.ic_id = i.id 
    JOIN users u ON i.owner = u.id 
    WHERE u.email LIKE 'test_%@example.com'
);

DELETE FROM ics_pins WHERE ic_id IN (
    SELECT id FROM ics i JOIN users u ON i.owner = u.id 
    WHERE u.email LIKE 'test_%@example.com'
);

DELETE FROM project_members WHERE project_id IN (
    SELECT id FROM projects p JOIN users u ON p.owner = u.id 
    WHERE u.email LIKE 'test_%@example.com'
);

DELETE FROM projects WHERE owner IN (
    SELECT id FROM users WHERE email LIKE 'test_%@example.com'
);

DELETE FROM ics WHERE owner IN (
    SELECT id FROM users WHERE email LIKE 'test_%@example.com'
);

DELETE FROM users WHERE email LIKE 'test_%@example.com';
```

## Re-enabling Cleanup

To re-enable automatic cleanup, edit `test_all_repos.sh` line ~900:
```bash
# Change this:
# cleanup

# Back to:
cleanup
```
