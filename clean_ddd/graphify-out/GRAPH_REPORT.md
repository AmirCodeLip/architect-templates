# Graph Report - clean_ddd  (2026-12-14)

## Corpus Check
- 60 files · ~9,028 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 1 file(s) not represented in the graph (top: .mmd 1)

## Summary
- 315 nodes · 744 edges · 17 communities (15 shown, 2 thin omitted)
- Extraction: 93% EXTRACTED · 7% INFERRED · 0% AMBIGUOUS · INFERRED: 53 edges (avg confidence: 0.81)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `9b493892`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- User
- Add New Feature
- testing.T
- aggregate_root.go
- register_handler.go
- main.go
- Role
- Value Objects in DDD with Go
- Add New Feature
- AI Development Instructions
- Agent instructions
- AI Development Instructions
- copilot-instructions.md
- clean_ddd_module
- AI Development Instructions
- .Handle
- Q: Are persistence and infrastructure both required, and are there DDD layer problems?

## God Nodes (most connected - your core abstractions)
1. `User` - 25 edges
2. `Role` - 21 edges
3. `Permission` - 15 edges
4. `UserID` - 13 edges
5. `RoleID` - 12 edges
6. `IUserRepository` - 12 edges
7. `Email` - 11 edges
8. `MemoryUserRepo` - 11 edges
9. `TestRegisterAndLoginEndpoints()` - 10 edges
10. `TestAuthEndpointsRejectInvalidRequests()` - 10 edges

## Surprising Connections (you probably didn't know these)
- `loadConfig()` --references--> `Config`  [EXTRACTED]
  cmd/main.go → internal/domain/config.go
- `TestRegisterAndLoginEndpoints()` --calls--> `NewLoginUserHandler()`  [EXTRACTED]
  api/auth_handlers_test.go → internal/application/users/login_user_handler.go
- `TestRegisterAndLoginEndpoints()` --calls--> `NewRegisterUserHandler()`  [EXTRACTED]
  api/auth_handlers_test.go → internal/application/users/register_user_handler.go
- `TestRegisterAndLoginEndpoints()` --calls--> `NewMemoryUserRepo()`  [EXTRACTED]
  api/auth_handlers_test.go → internal/infrastructure/persistence/memory/users/memory_user_repo.go
- `TestAuthEndpointsRejectInvalidRequests()` --calls--> `NewLoginUserHandler()`  [EXTRACTED]
  api/auth_handlers_test.go → internal/application/users/login_user_handler.go

## Import Cycles
- 2-file cycle: `internal/infrastructure/security/jwt_token_issuer_test.go -> internal/infrastructure/security/password_hasher_test.go -> internal/infrastructure/security/jwt_token_issuer_test.go`

## Communities (17 total, 2 thin omitted)

### Community 0 - "User"
Cohesion: 0.09
Nodes (21): LoginUserCommand, RegisterUserCommand, User, NewUser(), TestNewUserPreservesID(), NewEmail(), GetIdentifier(), ParseIdentifier() (+13 more)

### Community 1 - "Add New Feature"
Cohesion: 0.15
Nodes (12): 1. Read Project Instructions, 2. Collect Input Variables, 3. Validate Inputs, 4. Implementation, 5. Verify, Add New Feature, Example, Expected Output (+4 more)

### Community 2 - "testing.T"
Cohesion: 0.18
Nodes (19): requestJSON(), TestAuthEndpointsRejectInvalidRequests(), TestRegisterAndLoginEndpoints(), NewLoginHandler(), LoginHandler, NewUserHandler(), NewGinEngine(), RegisterRoutes() (+11 more)

### Community 3 - "aggregate_root.go"
Cohesion: 0.14
Nodes (9): NewAggregateRoot(), ExampleAggregateRoot(), newBaseEvent(), NewOrder(), AggregateRoot, baseEvent, DomainEvent, Order (+1 more)

### Community 4 - "register_handler.go"
Cohesion: 0.32
Nodes (3): LoginUserRequest, RegisterUserRequest, CreateUserResponse

### Community 5 - "main.go"
Cohesion: 0.06
Nodes (18): apiTestTokenIssuer, HealthCheck(), NewHTTPServer(), loadConfig(), main(), TestLoadConfig(), TestLoadConfigRequiresSecretsOfAtLeast32Bytes(), Config (+10 more)

### Community 6 - "Role"
Cohesion: 0.08
Nodes (18): CheckContext, Permission, Policy, Role, Rule, NewPolicy(), OwnershipRule(), TenantRule() (+10 more)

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

### Community 15 - ".Handle"
Cohesion: 0.22
Nodes (3): apiTestPasswordHasher, HMACPasswordHasher, testPasswordHasher

### Community 17 - "Q: Are persistence and infrastructure both required, and are there DDD layer problems?"
Cohesion: 0.40
Nodes (4): Answer, Outcome, Q: Are persistence and infrastructure both required, and are there DDD layer problems?, Source Nodes

## Knowledge Gaps
- **1 isolated node(s):** `clean_ddd_module`
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 86 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **2 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `User` connect `User` to `aggregate_root.go`, `register_handler.go`, `Role`?**
  _High betweenness centrality (0.076) - this node is a cross-community bridge._
- **What connects `clean_ddd_module` to the rest of the system?**
  _1 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `User` be split into smaller, more focused modules?**
  _Cohesion score 0.08653061224489796 - nodes in this community are weakly interconnected._
- **Why does `Role` connect `Role` to `User`, `aggregate_root.go`?**
  _High betweenness centrality (0.067) - this node is a cross-community bridge._
- **Should `aggregate_root.go` be split into smaller, more focused modules?**
  _Cohesion score 0.1383399209486166 - nodes in this community are weakly interconnected._
- **Why does `Permission` connect `Role` to `User`?**
  _High betweenness centrality (0.035) - this node is a cross-community bridge._
- **Should `main.go` be split into smaller, more focused modules?**
  _Cohesion score 0.057859703020993344 - nodes in this community are weakly interconnected._