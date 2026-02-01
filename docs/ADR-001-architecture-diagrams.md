# ADR-001 — Architecture Diagrams: C4 Model & Component Structure

**Status:** Accepted  
**Date:** 2026-02-01  
**Author:** Eduardo Peláez

---

## Context

The Budget App iOS project uses Clean Architecture on the mobile side and a modular monolith on the backend. As the codebase grows, we need a consistent and maintainable way to document how the system is structured — not just for onboarding, but for making future architectural decisions with clarity.

Two questions needed answers before writing any code:

1. What framework or model do we use to document the architecture?
2. How do we define the component boundaries inside the mobile app and the backend?

---

## Decision

### 1. We use the C4 Model for architecture documentation

C4 provides four progressive levels of zoom:

- **Context** — the system from the outside. Who uses it, what external systems it talks to.
- **Container** — the deployable units: Mobile App, Backend, Database, Firebase.
- **Component** — the internal structure of a single container (e.g., the Clean Architecture layers inside the iOS app, or the modules inside the Go backend).
- **Code** — individual classes. We do not document this level; it changes too fast.

We stop at the Component level. Code-level diagrams become stale within days and add maintenance burden without proportional value.

### 2. The iOS component diagram follows Clean Architecture with 4 layers

```
┌─────────────────────────────────────────┐
│  PRESENTATION   (SwiftUI + ViewModels)  │  ← what the user sees
├─────────────────────────────────────────┤
│  DOMAIN         (Pure Swift)            │  ← business rules, Use Cases
├─────────────────────────────────────────┤
│  DATA           (Repositories + Parsing)│  ← local & remote storage, NLP
├─────────────────────────────────────────┤
│  INFRASTRUCTURE (Frameworks)            │  ← CoreData, Firebase, Networking
└─────────────────────────────────────────┘
```

Dependency arrows only point inward. Domain has no knowledge of iOS, SwiftUI, CoreData, or Firebase. This is the invariant rule — if a layer breaks this constraint, the boundary is wrong.

### 3. Cards and Installments are a single module in the backend

Cards Module and Installments Module were initially modeled as separate components. They were merged into one: **Cards Module** ("Cards and installments domain operations").

The reason is dependency strength. An installment always belongs to a card. The CardRecommenderUseCase needs installment data to calculate effective available credit. The UI always presents installments in the context of their parent card. Keeping them separate would require constant cross-module communication — a signal that the boundary was incorrectly drawn.

The backend components are now:

| Module | Responsibility |
|---|---|
| Accounts Module | Account CRUD, balance tracking |
| Cards Module | Cards, installments, and card recommender logic |
| Transactions Module | All money movements, linking (card payment from account) |
| Subscriptions Module | Recurring service subscriptions |
| Goals Module | Savings goals and progress tracking |

### 4. Firebase sits outside the Budget App system boundary

Firebase is an external Software System in the C4 diagram, not a container inside Budget App. The mobile app talks to Firebase directly for the OAuth flow (Sign in with Apple, Sign in with Google). The backend talks to Firebase to validate tokens via the Admin SDK. Neither owns Firebase — it's a third-party dependency.

---

## Consequences

**Positive:**
- C4 gives us a shared vocabulary for discussing architecture at any level of detail without ambiguity.
- Stopping at the Component level keeps documentation maintainable. We don't track individual classes.
- The Clean Architecture layers in the iOS diagram map directly to the folder structure we will use in Xcode. The diagram is not just documentation — it's the project layout.
- Merging Cards and Installments reduces cross-module calls in the backend and simplifies the API surface. The Cards module owns everything related to credit cards, including how much effective credit is available.
- Firebase being external makes it easy to reason about what we control and what we don't. If Firebase changes its API, only the Infrastructure layer (iOS) and the auth middleware (backend) are affected.

**Negative / Trade-offs:**
- A larger Cards module means more code in one place. If installments grow significantly in complexity in the future, we revisit this boundary. The criterion: if the module becomes hard to understand as a unit, we split.
- We are not documenting the Code level. New developers need to read the source to understand class-level relationships.