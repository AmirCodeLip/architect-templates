---
type: "query"
date: "2026-12-11T18:53:35.123727+00:00"
question: "Are persistence and infrastructure both required, and are there DDD layer problems?"
contributor: "graphify"
outcome: "useful"
source_nodes: ["MemoryUserRepo", "MemoryRoleRepo", "PasswordHasher", "TokenIssuer", "DomainEvent"]
---

# Q: Are persistence and infrastructure both required, and are there DDD layer problems?

## Answer

Expanded via graph vocabulary: application domain persistence repository memory security handler password token. Verified against source: persistence contains memory repository adapters; infrastructure/security contains hashing and JWT adapters; domain repository interfaces and application security interfaces point inward. Keeping sibling persistence and infrastructure folders is valid; persistence is conceptually infrastructure. Application command binding tags couple input models to Gin validation; recommend API request models mapped to plain commands. NewUser currently validates no invariants and always returns nil error. AggregateRoot and DomainEvent in pkg are pure domain primitives, optional organization cleanup only. No source moves authorized or performed.

## Outcome

- Signal: useful

## Source Nodes

- MemoryUserRepo
- MemoryRoleRepo
- PasswordHasher
- TokenIssuer
- DomainEvent