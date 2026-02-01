# ADR-003 — Modular Monolith Implementation Strategy

**Status:** Accepted  
**Date:** 2026-02-01  
**Author:** Eduardo Peláez  
**References:** [Milan Jovanović: What Is a Modular Monolith?](https://www.milanjovanovic.tech/blog/what-is-a-modular-monolith), [Standard Go Project Layout](https://github.com/golang-standards/project-layout)

---

## Context

In ADR-002, we decided to use a Modular Monolith architecture. However, "Modular Monolith" is a high-level pattern; it does not specify *how* to organize the code in Go to prevent accidental coupling.

Without strict architectural guidelines and compiler enforcement, a Modular Monolith often degrades into a "Big Ball of Mud" where modules are tightly coupled, defeating the purpose of the architecture.

We need to decide:
1.  How to structure the project directories (Go Standard vs others).
2.  How to physically enforce module boundaries using the Go compiler.
3.  How modules interact with the database to prevent data leaking.
4.  How modules communicate with each other.

---

## Decision

### 1. Project Function: Standard Go Layout (`cmd/` vs `src/`)

We adopt the **Standard Go Project Layout**.
- **`cmd/`**: Contains the main applications/entry points (e.g., `cmd/api/main.go`). This clearly separates *executables* from *library code*.
- **`internal/`**: Contains the application logic.
- We explicitly **reject** the usage of a root `src/` folder, as it is non-standard in the Go ecosystem and mimics Java/C# conventions that do not align with Go tools.

### 2. Module Encapsulation: The `internal/` Barrier

To enforce strict modularity, we leverage Go's internal package mechanism **inside each module**.

Structure:
```text
internal/modules/accounts/
├── internal/       <-- PRIVATE
│   ├── domain/
│   ├── application/
│   └── infrastructure/
├── public.go       <-- PUBLIC INTERFACE
└── module.go       <-- CONSTRUCTOR
```

- **Rule**: No module can import another module's `internal/` package. The Go compiler physically prevents this.
- **Consequence**: Users *must* use the public API defined in `public.go`. This makes accidental coupling impossible.

### 3. Data Isolation: Level 2 (Postgres Schemas)

We adopt **Level 2 Data Isolation (Logical Isolation via Schemas)**.

- **Strategy**: Instead of a single shared `public` schema or separate physical databases (Microservices style), we use **one database instance** but assign **separate Schemas** to each module.
- **Mapping**:
    - `modules/accounts` -> Schema: `accounts` (Table: `accounts.users`)
    - `modules/cards` -> Schema: `cards` (Table: `cards.credit_cards`)
- **Constraint**: **No Foreign Keys across schemas**. Modules must not rely on database-level referential integrity across boundaries. Consistency is managed eventually or via application logic.

### 4. Inter-Module Communication: Synchronous Public API

For the MVP, modules communicate **synchronously** via method calls exposed in their `public.go` interfaces.

- **Interface Pattern**: Each module defines a `ModuleAPI` interface.
- **Dependency Injection**: The `main.go` rewires these dependencies. If `Transactions` needs `Accounts`, it receives `accounts.ModuleAPI` in its constructor.

*Note: Event-based communication (Asynchronous) is deferred for future iterations.*

---

## Consequences

**Positive:**
- **Compiler-Enforced Safety**: It is impossible to bypass boundaries "by accident". A developer cannot import `accounts/internal/domain` from `cards`.
- **Clear Contracts**: The `public.go` file acts as self-documentation for what a module exposes.
- **Microservices Ready**: Because data is isolated by schema and logic is isolated by `internal`, extracting a module (e.g., `cards`) to a separate microservice in the future is significantly easier.
- ** idiomatic Go**: The project structure looks familiar to Go developers (`cmd`, `internal`, `pkg`).

**Negative / Trade-offs:**
- **Boilerplate**: Every new module requires creating `public.go`, `module.go`, and the `internal/` nesting.
- **Deep Imports**: Internal imports can get long (`budget-app-golang/internal/modules/accounts/internal/domain`).
- **schema Management**: Managing migrations for multiple schemas is more complex than a single default schema.
