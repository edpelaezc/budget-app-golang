# budget-app-golang



## Tech stack

- Go 1.22.2
- Fiber v2.26.2
- GORM v2.31.1
- Golang Migrate v4.14.1
- Firebase Admin SDK v11.1.0
- Railway v1.0.0       



## Backend Architecture

The backend follows a **Modular Monolith** architecture based on [Milan Jovanović's principles](https://www.milanjovanovic.tech/blog/what-is-a-modular-monolith). It is designed to provide the boundaries of microservices with the simplicity of a monolithic deployment.

### Key Architectural Decisions

1.  **Modular Structure**:
    - The application is a **Single Go Module**.
    - Functional modules (e.g., `accounts`, `cards`) are isolated Go packages adjacent to each other.
    - **Strict Boundaries**: We use `internal/` folders inside each module to enforce encapsulation. The Go compiler physically prevents Module A from importing Module B's internal logic.
    - **Public API**: Each module exposes a `public.go` interface that defines the contracts for synchronous communication (method calls).

2.  **Project Layout**:
    - Standard Go Project Layout:
        - `cmd/api/main.go`: Entry point (Composition Root).
        - `internal/modules/`: Contains the business modules.
        - `internal/platform/`: Shared technical concerns (Database, Logger).

3.  **Data Isolation (Level 2)**:
    - We use **Logical Isolation via Schemas**.
    - Each module owns its own PostgreSQL Schema (e.g., `accounts.users`, `cards.credit_cards`).
    - No cross-schema foreign keys. Modules communicate via the Public API, not by joining tables.

### Modules

| Module | Responsibility |
|---|---|
| **Accounts** | Bank accounts management and balance tracking. |
| **Cards** | Credit cards, installments, and "card recommender" logic. |
| **Transactions** | Money movements (income/expense) and linking payments to cards. |
| **Subscriptions** | Recurring payments management. |
| **Goals** | Savings goals and progress tracking. |


## C4 Diagrams

### System Context Diagram
![alt text](docs/assets/image.png)

### Container diagram
![alt text](docs/assets/image-1.png)

### Component diagram
![alt text](docs/assets/image-2.png)