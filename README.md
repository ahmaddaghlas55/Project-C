# Project Chand ⚡

> *Design it. Wire it. Run it.*

**Project Chand** is a web-based hardware emulation platform that allows users to design, simulate, and program their own custom processors entirely from scratch.

Users define their own Integrated Circuit (IC) components using a custom Hardware Description Language (HDL) — a simplified subset of SystemVerilog — and compose them visually through an interactive circuit builder. From basic logic gates to full ALUs and control units, every component is built bottom-up by the user.

Once a processor is assembled, users can define their own custom Instruction Set Architecture (ISA) and write assembly code that runs directly on the processor they designed — closing the full loop from hardware definition to software execution.

---

## What You Can Do

| Feature | Description |
|---|---|
| 🔧 **Define ICs** | Write gate-level logic in a custom HDL |
| 🖥️ **Build Visually** | Wire components together in an interactive circuit GUI |
| ⚙️ **Simulate** | Run your circuit and see signals propagate in real time |
| 🧠 **Design a CPU** | Compose components bottom-up into a full processor |
| 📝 **Define an ISA** | Create your own custom instruction set |
| 🚀 **Run Assembly** | Write and execute assembly on the processor you built |

---

## How It Works

```
Write HDL for each gate/component
           ↓
Drag, drop and wire them in the GUI
           ↓
System generates top-level HDL automatically
           ↓
Compiler simulates the full circuit
           ↓
Define your ISA → write assembly → run it
           ↓
Your processor executes your own code ⚡
```

---

## Community & Sharing

Users can publish their components and circuit designs to a global shared library, making them available for the entire community to use and build upon. All shared components go through an **admin verification process** to ensure they are functionally correct before becoming publicly available — keeping the library reliable and trustworthy.

---

## Project Structure

```
project-c-hand/
├── backend/                  # REST API (Go + Gin + PostgreSQL)
│   ├── cmd/api/main.go       # Entry point
│   ├── internal/
│   │   ├── auth/             # Authentication & password hashing
│   │   ├── db/               # Database repositories
│   │   ├── middleware/       # Gin middleware (admin, auth)
│   │   └── models/           # Data models
│   └── migrations/           # SQL schema
├── compiler/                 # HDL compiler & simulation engine (WIP)
│   ├── internal/
│   │   ├── lexer/
│   │   ├── parser/
│   │   ├── ast/
│   │   └── codegen/
├── frontend/                 # Circuit GUI + HDL editor + visualizer (WIP)
├── docs/                     # Architecture, HDL spec, design decisions
└── db/                       # Database migrations
```

---

## Tech Stack

| Layer | Technology |
|---|---|
| Backend | Go, Gin, PostgreSQL (pgx) |
| Compiler | Go, goyacc |
| Frontend | TBD |
| Auth | JWT, bcrypt |

---

## Status

> 🚧 **Active Development** — Backend foundation complete. Compiler and frontend in progress.

This is a Computer Engineering graduation project combining hardware description, compiler design, full stack web development, and computer architecture into a single cohesive system.

---

## Roadmap

- [x] Database schema & backend foundation
- [ ] HDL compiler (lexer → parser → codegen)
- [ ] Simulation engine
- [ ] Circuit GUI builder
- [ ] ISA definition system
- [ ] Custom assembler
- [ ] Community sharing + admin verification