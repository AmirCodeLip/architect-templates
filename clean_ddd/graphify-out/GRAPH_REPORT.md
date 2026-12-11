# Graph Report - clean_ddd  (2026-12-11)

## Corpus Check
- 56 files · ~8,433 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 1 file(s) not represented in the graph (top: .mmd 1)

## Summary
- 304 nodes · 686 edges · 16 communities (12 shown, 4 thin omitted)
- Extraction: 93% EXTRACTED · 7% INFERRED · 0% AMBIGUOUS · INFERRED: 47 edges (avg confidence: 0.82)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `20a8f168`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- User
- Add New Feature
- IUserRepository
- aggregate_root.go
- register_user_handler.go
- main.go
- role.go
- Value Objects in DDD with Go
- Add New Feature
- AI Development Instructions
- Agent instructions
- AI Development Instructions
- copilot-instructions.md
- clean_ddd_module
- AI Development Instructions
- .Issue

## God Nodes (most connected - your core abstractions)
1. `User` - 25 edges
2. `Permission` - 15 edges
3. `UserID` - 13 edges
4. `RoleID` - 12 edges
5. `IUserRepository` - 12 edges
6. `Email` - 11 edges
7. `MemoryUserRepo` - 11 edges
8. `TestRegisterAndLoginEndpoints()` - 10 edges
9. `Phone` - 9 edges
10. `LoginUserHandler` - 8 edges

## Surprising Connections (you probably didn't know these)
- `LoginUserHandler` --references--> `IUserRepository`  [EXTRACTED]
  application/users/login_user_handler.go → domain/users/user_repository.go
- `RegisterUserHandler` --references--> `IUserRepository`  [EXTRACTED]
  application/users/register_user_handler.go → domain/users/user_repository.go
- `NewMemoryRoleRepo()` --references--> `RoleRepository`  [EXTRACTED]
  persistence/memory/roles/memory_role_repo.go → domain/roles/role_repository.go
- `MemoryRoleRepo` --references--> `RoleID`  [EXTRACTED]
  persistence/memory/roles/memory_role_repo.go → domain/roles/value_objects/role_id.go
- `NewLoginUserHandler()` --references--> `IUserRepository`  [EXTRACTED]
  application/users/login_user_handler.go → domain/users/user_repository.go

## Import Cycles
- None detected.

## Communities (16 total, 4 thin omitted)

### Community 0 - "User"
Cohesion: 0.08
Nodes (23): RegisterUserCommand, NewAccessService(), User, RoleRepository, NewUser(), TestNewUserPreservesID(), NewEmail(), GetIdentifier() (+15 more)

### Community 1 - "Add New Feature"
Cohesion: 0.15
Nodes (12): 1. Read Project Instructions, 2. Collect Input Variables, 3. Validate Inputs, 4. Implementation, 5. Verify, Add New Feature, Example, Expected Output (+4 more)

### Community 2 - "IUserRepository"
Cohesion: 0.08
Nodes (23): apiTestPasswordHasher, requestJSON(), TestRegisterAndLoginEndpoints(), NewLoginHandler(), LoginHandler, NewUserHandler(), RegisterRoutes(), UserHandler (+15 more)

### Community 3 - "aggregate_root.go"
Cohesion: 0.14
Nodes (8): NewAggregateRoot(), ExampleAggregateRoot(), newBaseEvent(), NewOrder(), baseEvent, DomainEvent, Order, OrderSubmitted

### Community 5 - "main.go"
Cohesion: 0.08
Nodes (12): HealthCheck(), NewGinEngine(), NewHTTPServer(), main(), requiredSecret(), NewJWTTokenIssuer(), TestJWTTokenIssuerSignsExpiringUserToken(), TestNewJWTTokenIssuerRejectsWeakConfiguration() (+4 more)

### Community 6 - "role.go"
Cohesion: 0.10
Nodes (13): NewPolicy(), OwnershipRule(), TenantRule(), CheckContext, Permission, Policy, Rule, NewPermission() (+5 more)

### Community 7 - "Value Objects in DDD with Go"
Cohesion: 0.14
Nodes (13): 1. The Problem with Primitive Types, 2. The Solution: Typed Value Objects, 3.1. Validation During Construction, 3.2. Multiple Related Fields, 3.3. Domain Behavior, 3. When to Wrap a Value in a Struct, 4. Decision Guide, 5. Equality (+5 more)

### Community 8 - "Add New Feature"
Cohesion: 0.15
Nodes (12): 1. Read Project Instructions, 2. Collect Input Variables, 3. Validate Inputs, 4. Implementation, 5. Verify, Add New Feature, Example, Expected Output (+4 more)

### Community 9 - "AI Development Instructions"
Cohesion: 0.50
Nodes (3): AI Development Instructions, Application Layer, Project Architecture Rules

### Community 10 - "Agent instructions"
Cohesion: 0.33
Nodes (5): Agent instructions, Graphify, Important Rules, Read All Sub Rules, When implementing a new feature, use the following variable:

### Community 11 - "AI Development Instructions"
Cohesion: 0.50
Nodes (3): AI Development Instructions, Domain Layer, Project Architecture Rules

### Community 14 - "AI Development Instructions"
Cohesion: 0.50
Nodes (3): AI Development Instructions, Persistence Layer, Project Architecture Rules

## Knowledge Gaps
- **1 isolated node(s):** `clean_ddd_module`
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 81 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **4 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `User` connect `User` to `aggregate_root.go`, `register_user_handler.go`?**
  _High betweenness centrality (0.070) - this node is a cross-community bridge._
- **What connects `clean_ddd_module` to the rest of the system?**
  _1 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `User` be split into smaller, more focused modules?**
  _Cohesion score 0.07597895967270601 - nodes in this community are weakly interconnected._
- **Why does `Permission` connect `role.go` to `User`?**
  _High betweenness centrality (0.042) - this node is a cross-community bridge._
- **Should `IUserRepository` be split into smaller, more focused modules?**
  _Cohesion score 0.08333333333333333 - nodes in this community are weakly interconnected._
- **Why does `UserID` connect `User` to `register_user_handler.go`?**
  _High betweenness centrality (0.028) - this node is a cross-community bridge._
- **Should `aggregate_root.go` be split into smaller, more focused modules?**
  _Cohesion score 0.1383399209486166 - nodes in this community are weakly interconnected._