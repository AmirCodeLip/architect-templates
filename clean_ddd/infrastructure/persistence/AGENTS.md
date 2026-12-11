# AI Development Instructions

## Project Architecture Rules

Follow these rules whenever creating or modifying code, inside persistence.

### Persistence Layer

- When creating a new Persistence repository, always place it inside: `memory/{FeatureName}`.
- One feature can have multiple repository.
- Implement repository in memory.