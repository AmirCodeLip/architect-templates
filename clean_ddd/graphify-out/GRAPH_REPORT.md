# Graph Report - clean_ddd  (2026-12-11)

## Corpus Check
- 76 files · ~10,241 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 1 file(s) not represented in the graph (top: .mmd 1)

## Summary
- 385 nodes · 952 edges · 19 communities (16 shown, 3 thin omitted)
- Extraction: 93% EXTRACTED · 7% INFERRED · 0% AMBIGUOUS · INFERRED: 63 edges (avg confidence: 0.83)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `04ab901d`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- User
- Add New Feature
- IUserRepository
- aggregate_root.go
- register_user_handler.go
- jwt_token_issuer.go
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
- Product
- Q: Are persistence and infrastructure both required, and are there DDD layer problems?
- go_pkg_context

## God Nodes (most connected - your core abstractions)
1. `Product` - 24 edges
2. `Permission` - 15 edges
3. `IProductRepository` - 14 edges
4. `UserID` - 13 edges
5. `ProductID` - 12 edges
6. `RoleID` - 12 edges
7. `Email` - 11 edges
8. `MemoryUserRepo` - 11 edges
9. `MemoryProductRepo` - 10 edges
10. `TestAuthEndpointsRejectInvalidRequests()` - 10 edges

## Surprising Connections (you probably didn't know these)
- `DeleteProductHandler` --references--> `IProductRepository`  [EXTRACTED]
  application/products/delete_product_handler.go → domain/products/product_repository.go
- `NewDeleteProductHandler()` --references--> `IProductRepository`  [EXTRACTED]
  application/products/delete_product_handler.go → domain/products/product_repository.go
- `NewProduct()` --calls--> `NewAggregateRoot()`  [EXTRACTED]
  domain/products/domain_models/product.go → pkg/aggregate_root.go
- `NewMemoryRoleRepo()` --references--> `RoleRepository`  [EXTRACTED]
  infrastructure/persistence/memory/roles/memory_role_repo.go → domain/roles/role_repository.go
- `MemoryRoleRepo` --references--> `RoleID`  [EXTRACTED]
  infrastructure/persistence/memory/roles/memory_role_repo.go → domain/roles/value_objects/role_id.go

## Import Cycles
- None detected.

## Communities (19 total, 3 thin omitted)

### Community 0 - "User"
Cohesion: 0.07
Nodes (23): LoginUserCommand, RegisterUserCommand, NewAccessService(), RoleRepository, NewUser(), TestNewUserPreservesID(), NewEmail(), GetIdentifier() (+15 more)

### Community 1 - "Add New Feature"
Cohesion: 0.15
Nodes (12): 1. Read Project Instructions, 2. Collect Input Variables, 3. Validate Inputs, 4. Implementation, 5. Verify, Add New Feature, Example, Expected Output (+4 more)

### Community 2 - "IUserRepository"
Cohesion: 0.09
Nodes (23): requestJSON(), TestAuthEndpointsRejectInvalidRequests(), TestRegisterAndLoginEndpoints(), HealthCheck(), NewLoginHandler(), LoginHandler, NewUserHandler(), NewGinEngine() (+15 more)

### Community 3 - "aggregate_root.go"
Cohesion: 0.13
Nodes (8): NewAggregateRoot(), ExampleAggregateRoot(), newBaseEvent(), NewOrder(), baseEvent, DomainEvent, Order, OrderSubmitted

### Community 4 - "register_user_handler.go"
Cohesion: 0.19
Nodes (3): LoginUserRequest, RegisterUserRequest, CreateUserResponse

### Community 5 - "jwt_token_issuer.go"
Cohesion: 0.09
Nodes (12): apiTestPasswordHasher, main(), requiredSecret(), NewJWTTokenIssuer(), TestJWTTokenIssuerSignsExpiringUserToken(), TestNewJWTTokenIssuerRejectsWeakConfiguration(), NewHMACPasswordHasher(), ExampleHMACPasswordHasher() (+4 more)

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

### Community 16 - "Product"
Cohesion: 0.09
Nodes (22): TestProductWriteReadDeleteHandlers(), NewReadProductHandler(), NewReadProductResponse(), NewWriteProductHandler(), ReadProductCommand, WriteProductCommand, Product, NewProduct() (+14 more)

### Community 17 - "Q: Are persistence and infrastructure both required, and are there DDD layer problems?"
Cohesion: 0.40
Nodes (4): Answer, Outcome, Q: Are persistence and infrastructure both required, and are there DDD layer problems?, Source Nodes

### Community 18 - "go_pkg_context"
Cohesion: 0.25
Nodes (5): NewDeleteProductHandler(), DeleteProductCommand, NewProductID(), DeleteProductHandler, DeleteProductResponse

## Knowledge Gaps
- **1 isolated node(s):** `clean_ddd_module`
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 93 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **3 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Permission` connect `role.go` to `User`?**
  _High betweenness centrality (0.037) - this node is a cross-community bridge._
- **What connects `clean_ddd_module` to the rest of the system?**
  _1 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `User` be split into smaller, more focused modules?**
  _Cohesion score 0.06939890710382514 - nodes in this community are weakly interconnected._
- **Why does `Product` connect `Product` to `go_pkg_context`?**
  _High betweenness centrality (0.036) - this node is a cross-community bridge._
- **Should `IUserRepository` be split into smaller, more focused modules?**
  _Cohesion score 0.09268292682926829 - nodes in this community are weakly interconnected._
- **Why does `RoleID` connect `role.go` to `User`?**
  _High betweenness centrality (0.025) - this node is a cross-community bridge._
- **Should `aggregate_root.go` be split into smaller, more focused modules?**
  _Cohesion score 0.13405797101449277 - nodes in this community are weakly interconnected._