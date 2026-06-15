# Project Chand Audit Report

## Executive Summary

| Layer | Score | Why |
|---|---|---|
| Backend/API | **Yellow** | Compiles and serves CRUD, but auth/JWT, service-layer orchestration, and validation are missing. |
| Database/Migrations | **Red** | The schema bootstrap is broken on a clean apply and not safely re-runnable. |
| Compiler | **Red** | No `compiler/` code exists. |
| Frontend | **Red** | `frontend/` and `frontend/src/` are empty. |
| Docs | **Yellow** | README is aspirational; `docs/` is empty and structure drifts from reality. |

Project Chand is currently a backend CRUD prototype, not the full hardware-emulation platform described in the README. The Go backend compiles, but auth/JWT, service-layer orchestration, compiler code, frontend code, and automated Go tests are missing or only stubbed. The biggest risks are the hard-coded database credentials, the broken schema bootstrap script, and public mutation routes that trust caller-supplied IDs.

## Roadmap Reality Check

| README item | Actual state |
|---|---|
| Database schema & backend foundation | **Partial** — backend compiles and CRUD exists, but auth, services, and migration hygiene are not production-ready. |
| HDL compiler (lexer → parser → codegen) | **Not started** — no `compiler/` directory or compiler packages. |
| Simulation engine | **Not started** — no simulation code. |
| Circuit GUI builder | **Not started** — `frontend/` is empty. |
| ISA definition system | **Not started** — no code. |
| Custom assembler | **Not started** — no code. |
| Community sharing + admin verification | **Partial** — schema and some repo helpers exist, but no JWT/auth middleware or protected routes. |

The README structure tree also drifts: `compiler/` is listed but absent, `docs/` is empty, and the only schema file lives at `backend/migrations/SQLTables.sql` instead of the documented root `db/migrations/`.

## Critical Issues

1. **All mutating routes are public and trust caller-supplied IDs.** `main.go` exposes register/login/CRUD endpoints without JWT or auth middleware, and delete/update routes rely on user-supplied `owner_id` / `project_id` query params (`backend/cmd/api/main.go:27-99, 187-248, 300-361, 575-698, 763-839`; `backend/internal/middleware/admin.go:9-24`; `backend/go.mod:5-9`).

2. **The schema script fails on a clean database and is not rerunnable.** `CREATE INDEX idx_user_role_role_id` runs before `user_role` exists, and enum types are created without matching drops (`backend/migrations/SQLTables.sql:13-31, 40-42`).

3. **The ACL helper is broken.** `IsMember` uses `SELECT EXSIST(...)`, which will error at runtime, so `CanVeiw`/future access checks fail (`backend/internal/db/project_member_repo.go:196-203, 254-269`).

4. **Database credentials are hard-coded in source.** The DSN is embedded directly in `db.go` instead of being configured (`backend/internal/db/db.go:14-25`).

5. **Workbench integrity is not enforced.** Connection creation does not validate pin direction or that pins belong to the target project, so invalid cross-project wires can be stored (`backend/internal/db/project_connections_repo.go:17-42`; `backend/migrations/SQLTables.sql:310-336`).

## Code Quality Findings

- **`backend/cmd/api/main.go:15-844`** is a single 800+ line handler file; transport, validation, and persistence are all mixed together. Several delete routes ignore parse errors (`243-245`, `356-358`, `611-613`, `692-694`, `781-783`, `833-835`), `r.Run(":8080")` ignores its error, and the login path never issues a token or updates `last_login_at` (`67-99`, `176-190` in `user_repo.go`).

- **`backend/internal/db/*.go`** repeats `context.Background()` everywhere, so request cancellation/timeouts never propagate. None of the list queries check `rows.Err()` (`user_repo.go:156-174`, `projects_repo.go:86-102`, `ic_pins_repo.go:142-159`, `project_member_repo.go:62-78`), and most errors are wrapped with `%v`, which loses error chains.

- **`backend/internal/models/*.go`** has inconsistent JSON tags and naming: `User` uses tags like `json:"User"`, `ICS` has `Verfied_AT` and `update_at`, `ICS_PiNS` emits uppercase keys, and `user_role.go` defines an unused unexported type (`user.go:5-13`, `ics.go:5-43`, `ic_pins.go:5-20`, `role.go:2-13`, `user_role.go:1-5`).

- **Repository naming is noisy and inconsistent.** Examples: `GetProjectsByCategorty`, `GetMemberPremission`, `UpdateMemberPeemission`, `CanVeiw`, and `GetRoleByID(userID int)` (`projects_repo.go:149`, `project_member_repo.go:134, 282, 256`, `role_repo.go:34-48`). `IsAdmin` also hard-codes role ID `2` instead of using the role constants (`user_role_repo.go:80-85, 175-186`).

- **Several repo helpers are dead/unwired.** `GetPublicProjects`, `GetPublicComponents`, `SearchProject`, `UpdateProjectVisibility`, `GetMyComponents`, `GetUserRole`, `GetUserByRole`, `MakeUserAdmin`, `RemoveAdminRole`, `UpdateICVerificationStatus`, `UpdateICSyntaxValid`, `GenerateDefaultLayout`, `ValidateICLayout`, and `GetProjectMembersWithDetails` are defined but never called by `main.go`.

- **`backend/internal/db/ics_repo.go:10-11`** still carries a `TODO`/temporary placeholder comment even though the file already has working functions.

- **`backend/migrations/SQLTables.sql:1-352`** is a destructive bootstrap script, not a proper ordered migration chain.

- **Testing / dependencies:** `go test ./...` compiles all 5 packages but reports `[no test files]` everywhere. `backend/test_api.sh` and `backend/test_all_repos.sh` are valid shell smoke tests (`bash -n` clean), but they are manual and only cover the API surface; component-project paths (`component_project_id`) are not exercised. `go mod tidy` produced no changes, so the module graph is currently clean.

## TODOs & Stubs Inventory

- `TODO.md:5-24` — service-layer TODOs for IC, project, and workbench operations.
- `TODO.md:26-43` — API endpoint wiring TODOs.
- `TODO.md:45-63` — performance/testing/docs TODOs.
- `backend/internal/db/ics_repo.go:10-11` — leftover TODO/temporary placeholder comment.
- `README.md:62-68, 81, 88-102` — WIP/TBD placeholders for compiler/frontend and status text that doesn’t match the codebase.
- No `FIXME` or `panic("not implemented")` markers were found.

## Quick Wins

- Move the DB DSN and server port to environment variables.
- Fix `SQLTables.sql` ordering and add missing `DROP TYPE IF EXISTS` statements so it can be applied more than once.
- Rename typoed helpers/fields (`EXSIST`, `Premission`, `Peemission`, `CanVeiw`, `Verfied_AT`, `GetProjectsByCategorty`).
- Add `rows.Err()` checks and thread request contexts into repo calls.
- Call `UpdateLastLogin` on successful login and seed/assign a default `user` role.
- Split `main.go` into route handlers plus a service layer.

## Recommended Next Steps

1. **Implement real auth** (JWT/session + middleware) and protect every mutating route.
2. **Extract the service layer** and make IC/project/workbench create flows transactional.
3. **Replace the schema bootstrap with ordered migrations** and fix the current SQL script.
4. **Add automated tests** for the API and the component-project path.
5. **Align README/docs with reality** or add the missing compiler/frontend skeletons.
