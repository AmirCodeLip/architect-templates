# Graph Report - clean_ddd  (2026-12-09)

## Corpus Check
- 41 files · ~5,283 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 1 file(s) not represented in the graph (top: .mmd 1)

## Summary
- 220 nodes · 464 edges · 14 communities (11 shown, 3 thin omitted)
- Extraction: 95% EXTRACTED · 5% INFERRED · 0% AMBIGUOUS · INFERRED: 24 edges (avg confidence: 0.84)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `dbc2edb7`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- User
- Role
- main.go
- aggregate_root.go
- password_hasher.go
- role.go
- Value Objects in DDD with Go
- Airport
- policy.go
- Agent instructions
- AI Development Instructions
- copilot-instructions.md
- clean_ddd_module

## God Nodes (most connected - your core abstractions)
1. `User` - 23 edges
2. `Role` - 21 edges
3. `Permission` - 15 edges
4. `UserID` - 13 edges
5. `RoleID` - 12 edges
6. `Email` - 11 edges
7. `MemoryUserRepo` - 11 edges
8. `UserRepository` - 10 edges
9. `Phone` - 9 edges
10. `AggregateRoot` - 9 edges

## Surprising Connections (you probably didn't know these)
- `NewMemoryRoleRepo()` --references--> `RoleRepository`  [EXTRACTED]
  persistence/memory/roles/memory_role_repo.go → domain/roles/role_repository.go
- `UserHandler` --references--> `RegisterUserHandler`  [EXTRACTED]
  api/register_handler.go → application/users/register_user_handler.go
- `NewUserHandler()` --references--> `RegisterUserHandler`  [EXTRACTED]
  api/register_handler.go → application/users/register_user_handler.go
- `main()` --calls--> `NewHMACPasswordHasher()`  [EXTRACTED]
  cmd/main.go → pkg/password_hasher.go
- `TestSaveRole()` --calls--> `NewRole()`  [EXTRACTED]
  persistence.tests/roles_test/service_test.go → domain/roles/domain_models/role.go

## Import Cycles
- None detected.

## Communities (14 total, 3 thin omitted)

### Community 0 - "User"
Cohesion: 0.10
Nodes (16): User, NewUser(), NewEmail(), GetIdentifier(), ParseIdentifier(), NewPhone(), GenerateUserID(), NewUserID() (+8 more)

### Community 1 - "Role"
Cohesion: 0.12
Nodes (9): NewAccessService(), Permission, Role, NewRole(), RoleRepository, NewRoleId(), MemoryRoleRepo, AccessService (+1 more)

### Community 2 - "main.go"
Cohesion: 0.10
Nodes (9): HealthCheck(), NewUserHandler(), UserHandler, RegisterUserCommand, main(), NewGinEngine(), RegisterRoutes(), NewHTTPServer() (+1 more)

### Community 3 - "aggregate_root.go"
Cohesion: 0.13
Nodes (8): eg(), AggregateRoot, newBaseEvent(), NewOrder(), baseEvent, DomainEvent, Order, OrderSubmitted

### Community 5 - "password_hasher.go"
Cohesion: 0.15
Nodes (8): NewRegisterUserHandler(), UserRepository, NewMemoryUserRepo(), HMACPasswordHasher, PasswordHasher, main(), NewHMACPasswordHasher(), RegisterUserHandler

### Community 6 - "role.go"
Cohesion: 0.19
Nodes (4): NewPermission(), NewMemoryRoleRepo(), TestSaveRole(), TestAccessCheck()

### Community 7 - "Value Objects in DDD with Go"
Cohesion: 0.14
Nodes (13): 1. The Problem with Primitive Types, 2. The Solution: Typed Value Objects, 3.1. Validation During Construction, 3.2. Multiple Related Fields, 3.3. Domain Behavior, 3. When to Wrap a Value in a Struct, 4. Decision Guide, 5. Equality (+5 more)

### Community 8 - "Airport"
Cohesion: 0.25
Nodes (3): AirportRepository, Airport, NewAirport()

### Community 9 - "policy.go"
Cohesion: 0.48
Nodes (6): NewPolicy(), OwnershipRule(), TenantRule(), CheckContext, Policy, Rule

### Community 10 - "Agent instructions"
Cohesion: 0.33
Nodes (5): Agent instructions, Graphify, Important Rules, Read All Sub Rules, When implementing a new feature, use the following variable:

### Community 11 - "AI Development Instructions"
Cohesion: 0.50
Nodes (3): AI Development Instructions, Domain Layer, Project Architecture Rules

## Knowledge Gaps
- **1 isolated node(s):** `clean_ddd_module`
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 56 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **3 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `User` connect `User` to `Role`, `aggregate_root.go`, `register_user_handler.go`?**
  _High betweenness centrality (0.127) - this node is a cross-community bridge._
- **What connects `clean_ddd_module` to the rest of the system?**
  _1 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `User` be split into smaller, more focused modules?**
  _Cohesion score 0.09957325746799431 - nodes in this community are weakly interconnected._
- **Why does `Role` connect `Role` to `User`, `aggregate_root.go`, `role.go`?**
  _High betweenness centrality (0.115) - this node is a cross-community bridge._
- **Should `Role` be split into smaller, more focused modules?**
  _Cohesion score 0.12477718360071301 - nodes in this community are weakly interconnected._
- **Why does `Permission` connect `Role` to `policy.go`, `role.go`?**
  _High betweenness centrality (0.058) - this node is a cross-community bridge._
- **Should `main.go` be split into smaller, more focused modules?**
  _Cohesion score 0.10114942528735632 - nodes in this community are weakly interconnected._