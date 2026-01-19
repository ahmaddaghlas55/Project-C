# BACKEND OPTIMIZATION TODO

## High-Level Service Files (Create These)

### ✅ Phase 1: IC Management
  - [ ] Create `internal/db/ic_service.go`
  - [ ] CreateICWithPins() - Atomic IC + pins creation
  - [ ] UpdateICWithPins() - Atomic IC + pins update
  - [ ] CloneIC() - Copy IC with all pins
  - [ ] DeleteICComplete() - Remove IC and all data

### ✅ Phase 2: Project Management
  - [ ] Create `internal/db/project_service.go`
  - [ ] CreateProjectWithInstances() - Create project + initial components
  - [ ] AddInstanceToProjectWithPins() - Add component + auto-create pins
  - [ ] SaveProjectState() - Save all changes atomically
  - [ ] CloneProject() - Duplicate entire project

### ✅ Phase 3: Workbench Operations
  - [ ] Create `internal/db/workbench_service.go`
  - [ ] CreateConnection() - Connect two pins (with validation)
  - [ ] MoveInstance() - Update position
  - [ ] DeleteInstanceWithConnections() - Remove component + wires
  - [ ] ValidateCircuit() - Check for errors before save

## API Endpoints (Update These)

### IC Endpoints
- [ ] POST /ics - Use CreateICWithPins()
- [ ] PUT /ics/:id - Use UpdateICWithPins()
- [ ] POST /ics/:id/clone - Use CloneIC()
- [ ] DELETE /ics/:id - Use DeleteICComplete()

### Project Endpoints
- [ ] POST /projects - Use CreateProjectWithInstances()
- [ ] PUT /projects/:id/save - Use SaveProjectState()
- [ ] POST /projects/:id/clone - Use CloneProject()

### Workbench Endpoints
- [ ] POST /projects/:id/instances - Use AddInstanceToProjectWithPins()
- [ ] POST /projects/:id/connections - Use CreateConnection()
- [ ] DELETE /projects/:id/instances/:inst_id - Use DeleteInstanceWithConnections()
- [ ] POST /projects/:id/validate - Use ValidateCircuit()

## Performance Optimizations

- [ ] Use transactions for all multi-step operations
- [ ] Implement bulk operations where possible
- [ ] Add connection pooling configuration
- [ ] Cache frequently accessed ICs (later, with Redis)

## Testing

- [ ] Test CreateICWithPins rollback on pin error
- [ ] Test SaveProjectState with large projects
- [ ] Test concurrent project edits (locking?)
- [ ] Performance test bulk operations

## Documentation

- [ ] Document service layer in README
- [ ] Add examples for each service function
- [ ] Create architecture diagram (repos vs services)
```

---

## 📊 Architecture - Two Layers
```
┌─────────────────────────────────────┐
│  API Endpoints (main.go)            │
│  - Simple handlers                  │
│  - Call service layer               │
└──────────────┬──────────────────────┘
               ↓
┌─────────────────────────────────────┐
│  SERVICE LAYER                      │  ← NEW! High-level operations
│  - ic_service.go                    │
│  - project_service.go               │
│  - workbench_service.go             │
│  - Combines multiple repo calls     │
│  - Uses transactions                │
└──────────────┬──────────────────────┘
               ↓
┌─────────────────────────────────────┐
│  REPOSITORY LAYER                   │  ← Existing! Low-level CRUD
│  - ics_repo.go                      │
│  - ics_pins_repo.go                 │
│  - projects_repo.go                 │
│  - Simple database operations       │
└─────────────────────────────────────┘