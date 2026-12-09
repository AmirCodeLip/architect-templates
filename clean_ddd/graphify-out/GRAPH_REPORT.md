# Graph Report - clean_ddd  (2026-12-09)

## Corpus Check
- 44 files · ~5,430 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 1 file(s) not represented in the graph (top: .mmd 1)

## Summary
- 228 nodes · 485 edges · 14 communities (11 shown, 3 thin omitted)
- Extraction: 95% EXTRACTED · 5% INFERRED · 0% AMBIGUOUS · INFERRED: 25 edges (avg confidence: 0.84)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `d5ae9960`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- User
- Permission
- main.go
- aggregate_root.go
- register_user_handler.go
- main.go
- role.go
- Value Objects in DDD with Go
- Airport
- EmailIdentifier
- Agent instructions
- AI Development Instructions
- copilot-instructions.md
- clean_ddd_module

## God Nodes (most connected - your core abstractions)
1. `User` - 23 edges
2. `Permission` - 15 edges
3. `UserID` - 13 edges
4. `RoleID` - 12 edges
5. `MemoryUserRepo` - 11 edges
6. `Email` - 11 edges
7. `AggregateRoot` - 10 edges
8. `UserRepository` - 10 edges
9. `Phone` - 9 edges
10. `NewUser()` - 8 edges

## Surprising Connections (you probably didn't know these)
- `RegisterUserHandler` --references--> `UserRepository`  [EXTRACTED]
  application/users/register_user_handler.go → domain/users/user_repository.go
- `main()` --calls--> `NewHMACPasswordHasher()`  [EXTRACTED]
  cmd/main.go → infrastructure/security/password_hasher.go
- `User` --embeds--> `AggregateRoot`  [EXTRACTED]
  domain/users/domain_models/user.go → pkg/aggregate_root.go
- `NewUser()` --calls--> `NewAggregateRoot()`  [EXTRACTED]
  domain/users/domain_models/user.go → pkg/aggregate_root.go
- `NewMemoryUserRepo()` --references--> `UserRepository`  [EXTRACTED]
  persistence/memory/users/memory_user_repo.go → domain/users/user_repository.go

## Import Cycles
- None detected.

## Communities (14 total, 3 thin omitted)

### Community 0 - "User"
Cohesion: 0.13
Nodes (15): User, NewUser(), TestNewUserPreservesID(), NewEmail(), GetIdentifier(), ParseIdentifier(), NewPhone(), GenerateUserID() (+7 more)

### Community 1 - "Permission"
Cohesion: 0.15
Nodes (7): NewPolicy(), OwnershipRule(), TenantRule(), CheckContext, Permission, Policy, Rule

### Community 2 - "main.go"
Cohesion: 0.12
Nodes (7): HealthCheck(), NewUserHandler(), NewGinEngine(), RegisterRoutes(), NewHTTPServer(), UserHandler, RegisterUserHandler

### Community 3 - "aggregate_root.go"
Cohesion: 0.13
Nodes (9): NewAggregateRoot(), ExampleAggregateRoot(), newBaseEvent(), NewOrder(), AggregateRoot, baseEvent, DomainEvent, Order (+1 more)

### Community 4 - "register_user_handler.go"
Cohesion: 0.30
Nodes (5): NewRegisterUserHandler(), NewAccessService(), NewMemoryUserRepo(), AccessService, UserRepository

### Community 5 - "main.go"
Cohesion: 0.09
Nodes (9): RegisterUserCommand, main(), NewHMACPasswordHasher(), ExampleHMACPasswordHasher(), TestPasswordHasherRejectsInvalidInput(), CreateUserResponse, HMACPasswordHasher, TestAccessCheck() (+1 more)

### Community 6 - "role.go"
Cohesion: 0.13
Nodes (8): NewPermission(), NewRole(), RoleRepository, NewRoleId(), NewMemoryRoleRepo(), TestSaveRole(), MemoryRoleRepo, RoleID

### Community 7 - "Value Objects in DDD with Go"
Cohesion: 0.14
Nodes (13): 1. The Problem with Primitive Types, 2. The Solution: Typed Value Objects, 3.1. Validation During Construction, 3.2. Multiple Related Fields, 3.3. Domain Behavior, 3. When to Wrap a Value in a Struct, 4. Decision Guide, 5. Equality (+5 more)

### Community 8 - "Airport"
Cohesion: 0.25
Nodes (3): AirportRepository, NewAirport(), Airport

### Community 10 - "Agent instructions"
Cohesion: 0.33
Nodes (5): Agent instructions, Graphify, Important Rules, Read All Sub Rules, When implementing a new feature, use the following variable:

### Community 11 - "AI Development Instructions"
Cohesion: 0.50
Nodes (3): AI Development Instructions, Domain Layer, Project Architecture Rules

## Knowledge Gaps
- **1 isolated node(s):** `clean_ddd_module`
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 55 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **3 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `User` connect `User` to `Permission`, `aggregate_root.go`, `register_user_handler.go`?**
  _High betweenness centrality (0.118) - this node is a cross-community bridge._
- **What connects `clean_ddd_module` to the rest of the system?**
  _1 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `User` be split into smaller, more focused modules?**
  _Cohesion score 0.12802275960170698 - nodes in this community are weakly interconnected._
- **Why does `Permission` connect `Permission` to `User`, `role.go`?**
  _High betweenness centrality (0.060) - this node is a cross-community bridge._
- **Should `main.go` be split into smaller, more focused modules?**
  _Cohesion score 0.12280701754385964 - nodes in this community are weakly interconnected._
- **Why does `AggregateRoot` connect `aggregate_root.go` to `User`?**
  _High betweenness centrality (0.051) - this node is a cross-community bridge._
- **Should `aggregate_root.go` be split into smaller, more focused modules?**
  _Cohesion score 0.13405797101449277 - nodes in this community are weakly interconnected._