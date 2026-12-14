
---
name: add-new-feature
description: Creates a new feature, including its Domain Entity, repository interface, and Infrastructure repository implementation. Use when the user requests a new domain feature.
argument-hint: "FeatureName and Properties"
---

# Add New Feature

## Workflow

Follow these steps in order. Do not skip any step.

### 1. Read Project Instructions

- Read `AGENTS.md` before making any changes.
- Read relevant scoped instructions, especially (`domain/AGENTS.md`, `infrastructure/persistence/AGENTS.md`, `application/AGENTS.md`).
- Follow the project's existing architecture and naming conventions.

### 2. Collect Input Variables

You MUST collect the following variables before implementing anything.

| Variable | Required | Description |
|---|---|---|
| FeatureName | Yes | Name of the feature/entity |
| Properties | Yes | Entity properties and their types |
| Description | No | Optional description of the feature |

#### Input Rules

- If the user provides both variables, proceed to validation.
- If the user provides only FeatureName, ask for Properties.
- If the user provides only Properties, ask for FeatureName.
- If neither is provided, ask the user for both.
- Never start implementation until all required variables are provided.
- If a property has no type, ask the user to specify its type.
- If a property has no type set correct type for it.

Use an interactive question tool if the coding agent supports one. Otherwise, ask directly in the conversation.

### 3. Validate Inputs

Before implementation:

- Confirm FeatureName is valid.
- Confirm all properties have names and types.
- Inspect the existing feature and neighboring features before creating files.
- Reuse existing entities and repository interfaces. If only part of the feature exists, implement only the missing pieces; do not create duplicates.
- Check the existing Domain and Persistence folder structures and mirror their Go package, type, and constructor naming.

If something is ambiguous, ask the user before proceeding.

### 4. Implementation

Implement only:

**Domain**
- Create the entity under `domain/{feature}/domain_models/` only if it does not already exist.
- Create the repository interface under `domain/{feature}/` only if it does not already exist.

**Persistence**
- Create the in-memory repository under `infrastructure/persistence/memory/{feature}/`.
- Implement the existing domain repository interface; keep business rules in the Domain layer.
- Follow neighboring repositories for concurrency safety, error behavior, and method naming.
- Add focused tests for the repository behavior.

**Application**
- Create a separate `application/{feature}` folder for each feature.
- Implement separate handler methods for each operation: `Read`, `Write`, and `Delete`.

For example, the Airport feature uses `domain/airports/domain_models/airport.go`, `domain/airports/airport_repository.go`, and `infrastructure/persistence/memory/airports/`. In Go, use the project's `IAirportRepository` naming for repository.

**HTTP Delivery**
- After the application layer is implemented, add the HTTP delivery layer.
- Create `internal/delivery/http/handlers/{feature}/` for the feature.
- Create one handler file per action, for example `internal/delivery/http/handlers/{feature}/add_handler.go`, `edit_handler.go`, and `delete_handler.go`.
- Register the handlers and their routes in `internal/delivery/http/router.go`.

### 5. Verify

- Run `gofmt` on changed Go files and targeted `go test` commands for the affected packages.
- Check package names, folder structures, and that the memory repository satisfies the domain interface.
- Ensure no unrelated files were modified.
- After code changes, run `graphify update .` from the project root.

## Scope

- Implement Domain and Persistence.
- Implement Application layer handlers for the new feature.
- Do implement API layers.
- Do not modify unrelated files.

## Input Variables

FeatureName: string

Properties: List of property names and types.

## Example

FeatureName: Airport

Properties:
- Name: string
- Code: string

## Expected Output

- Airport entity.
- AirportRepository interface.
- In-memory AirportRepository implementation and focused tests.
