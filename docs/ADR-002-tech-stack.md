# ADR-002 — Tech Stack & Backend Architecture

**Status:** Accepted  
**Date:** 2026-02-01  
**Author:** Eduardo Peláez  
**References:** [What Is a Modular Monolith — Milan Jovanović](https://www.milanjovanovic.tech/blog/what-is-a-modular-monolith)

---

## Context

Budget App needs a backend to support cloud sync (Premium feature) and a mobile app that works offline by default. The key constraints are:

- **Learning goal:** the project should expand technical skills beyond the author's usual .NET Core stack.
- **Cost:** hosting must stay under $10/month. The app needs to run profitably or at least sustainably.
- **Scalability path:** if the app grows, the architecture should allow us to scale without rewriting everything.
- **Solo developer:** no team to manage deployments, CI/CD pipelines, or distributed systems overhead.

Three major decisions needed to be made: the backend language, the backend architecture pattern, and the mobile stack.

---

## Decision

### 1. Backend language: Go

Go was chosen over .NET Core (the author's primary language) and Node.js/NestJS.

The reasoning is twofold. First, the project's goal is portfolio diversification and learning. Using .NET Core again would be the path of least resistance but would add nothing new to the skill set. Go offers a fundamentally different model: static typing with a simpler syntax, goroutines for concurrency, and a single-binary deploy with no runtime dependency.

Second, Go is operationally lightweight. A compiled Go binary consumes significantly less memory than a .NET or Node.js process. On a $5/month Railway instance, this matters. The app doesn't need to handle millions of requests — it needs to run efficiently on minimal infrastructure.

Go's ecosystem for this project maps cleanly:

| Need | Go equivalent | .NET equivalent |
|---|---|---|
| Web framework | Fiber | ASP.NET Core |
| ORM | GORM | EF Core |
| Migrations | golang-migrate | EF Migrations |
| Testing | built-in `testing` package | xUnit |

The learning curve is manageable. Go's syntax is intentionally minimal — if you know .NET, you can be productive in Go within 1-2 weeks. The trade-off is fewer abstractions, which forces you to understand what's actually happening under the hood.

### 2. Backend architecture: Modular Monolith

A modular monolith was chosen over both a traditional monolith and microservices.

A **traditional monolith** would be simpler to start but would become a mess as features grow. Without clear boundaries between modules, every change risks breaking something unrelated. This is the exact problem the project exists to solve — friction. We don't want friction in development either.

**Microservices** are the wrong tool at this stage. As Milan Jovanović summarizes, microservices introduce five core challenges: performance overhead from network serialization, difficulty reasoning about correctness in distributed systems, managing multiple independent deployments, frozen APIs that are hard to change, and slower development velocity when one change ripples across services. For a solo developer building an MVP, these costs are not justified.

A **modular monolith** gives us the structure of microservices — clear boundaries, independent modules, well-defined interfaces — without the deployment and operational complexity. The modules communicate in-process, which means no network latency, no serialization overhead, and shared database transactions.

The critical property of a modular monolith is that modules must be **loosely coupled**. Each module exposes a public API. Other modules do not reach into its internals. If two modules turn out to be very "chatty" — constantly calling each other — that's a signal the boundaries are wrong and the modules should be merged. This is exactly what happened with Cards and Installments (see ADR-001).

The backend modules are:

| Module | Owns |
|---|---|
| Accounts | Bank accounts, balances |
| Cards | Credit cards, installments, card recommender logic |
| Transactions | All money movements, card payment linking |
| Subscriptions | Recurring service subscriptions |
| Goals | Savings goals |

If the app grows and one module needs to scale independently — say Transactions during a high-usage period — we can extract it into a separate service. The modular monolith makes this extraction straightforward because the boundaries and interfaces are already defined. We don't need to guess where to cut. As Martin Fowler argues, starting with a monolith and extracting services when the need is proven is almost always better than starting with microservices speculatively.

### 3. Database: PostgreSQL

PostgreSQL was chosen as the only database in the system. It is open source, has no licensing costs, and is one of the most capable relational databases available. Railway offers a managed PostgreSQL instance included in the backend plan.

All modules share the same PostgreSQL instance but own their tables. A module should not query another module's tables directly — it should go through that module's public API. This is data isolation within a shared database, and it preserves the modular boundaries without the operational cost of separate databases.

### 4. Mobile stack: SwiftUI + Clean Architecture

The mobile app uses SwiftUI (not UIKit) and Clean Architecture (not VIPER).

SwiftUI is Apple's modern declarative UI framework. It reduces boilerplate significantly compared to UIKit and aligns with the direction Apple is pushing the platform. Previews in Xcode make iteration fast.

VIPER was originally considered because it is well-known for portfolio value. However, VIPER was designed around UIKit's imperative model. With SwiftUI's declarative paradigm, VIPER becomes overhead — you end up with layers that exist for the sake of the pattern, not because they solve a problem. Clean Architecture achieves the same separation of concerns (Presentation, Domain, Data, Infrastructure) with less ceremony and better alignment with SwiftUI's state-driven model.

The app is **offline-first**. In MVP, all data lives on-device in CoreData. The backend and cloud sync are only activated when the user opts into Premium. This means the app is fully functional without an internet connection and without a backend at all.

### 5. Authentication: Firebase Auth

Firebase Auth was chosen as the identity provider for the Premium login flow.

The app supports two sign-in methods: **Sign in with Apple** and **Sign in with Google**. Firebase Auth sits between the app and these providers — the app never talks directly to Apple or Google's OAuth endpoints. Firebase handles the entire flow and returns a token.

The Go backend validates these tokens using the Firebase Admin SDK. It does not implement its own auth logic — it trusts Firebase's token validation. This keeps the backend simple and the auth surface small.

Sign in with Apple is required by Apple when an app offers third-party login. Since we support Google, Apple Sign In is mandatory, not optional.

Firebase Auth is free up to 10,000 authentications per month — more than sufficient for this app's scale.

### 6. Hosting: Railway

Railway hosts both the Go backend and the PostgreSQL database on a single plan at approximately $5-10/month. It supports Docker-based deployments, which means the Go binary is containerized and deployed as an image.

Railway was chosen over alternatives (DigitalOcean, Fly.io, Supabase) because it offers managed Postgres + container hosting in a single platform with minimal configuration. For a solo developer, reducing the number of services to manage is a priority.

---

## Consequences

**Positive:**
- The modular monolith gives us clean boundaries now and a clear extraction path to microservices later — without paying the distributed systems cost upfront.
- Go's lightweight runtime means the backend runs efficiently on minimal infrastructure, keeping costs low.
- The offline-first mobile architecture means MVP can ship and be useful without the backend being ready. The backend only becomes relevant when sync is enabled.
- Firebase Auth removes the need to implement and maintain authentication logic. Token validation is a one-liner in the Go middleware.
- The entire stack is open source or free-tier. There are no vendor lock-in risks except Firebase Auth, which could be replaced with a self-hosted alternative (e.g., Keycloak) if needed in the future.

**Negative / Trade-offs:**
- Go is new for the author. There will be a learning curve in the first 1-2 weeks. Productivity will be lower than it would be with .NET Core initially.
- Firebase Auth is a Google dependency. If Google discontinues or changes pricing, we would need to migrate. The risk is low given Firebase's scale and adoption, but it exists.
- A modular monolith deployed as a single unit means all modules scale together. If one module becomes a bottleneck, the entire backend scales. This is acceptable at the current scale and is the exact trade-off we make consciously by choosing this pattern over microservices.
- Shared database means all modules run migrations against the same PostgreSQL instance. Migration ordering must be managed carefully as the schema grows.