# AI Development Instructions

## Project Architecture Rules

Follow these rules whenever creating or modifying code, inside domain.

### Domain Layer

- When creating a new Domain model, always place it inside: `{FeatureName}/domain_models/`.
- When creating a Value Object, place it inside `{FeatureName}/value_objectss/`.
- When creating an Enum, place it inside `{FeatureName}/enums/`.
- When creating Domain Events, place them inside `{FeatureName}/events/`.
- Domain interfaces must be placed inside `{FeatureName}/interfaces/`.
