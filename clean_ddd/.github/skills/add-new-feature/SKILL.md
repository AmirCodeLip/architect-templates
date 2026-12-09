---
name: add-new-feature
description: Creates a new feature e.g(authentication, checkout)
---

# Create Domain Entity

## Instructions

1. Read AGENTS.md before making changes.
2. Identify the requested feature name and properties.
3. Create the entity inside the appropriate domain directory.
4. Create the repository interface.
5. Inside persistence create repository implemention.

## Scope

- Implement Domain, Infrastructure.
- Do not implement Application, or API layers.
- Do not modify unrelated files.

## Input Variables

- FeatureName: Name of the entity.
- Properties: Entity properties.

## Example

FeatureName: Airport

Properties:
- Name: string
- Code: string

## Expected Output

- airport entity.
- airport-repository interface.
- airport-repository implemention.
