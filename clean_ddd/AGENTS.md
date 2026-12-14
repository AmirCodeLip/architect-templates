# Agent instructions

## Graphify

- Use the Graphify skill for codebase architecture and relationship questions when the graph is available; verify details against source files.
- After modifying code, run `graphify update .` from the project root to keep `graphify-out/` current.

## When implementing a new feature, use the following variable:

{FeatureName}: The name of the feature (e.g., Airports, Flights, Hotels).

## Read All Sub Rules

Read all sub dirs and rules before start.
1. internal\domain\AGENTS.md
2. internal\infrastructure\persistence\AGENTS.md
3. internal\application\AGENTS.md 

## Important Rules

1. Always inspect the existing project structure before creating files.
2. Follow existing naming conventions and coding styles.
3. Do not create duplicate classes or files.
4. Do not put business logic inside persistence.
5. Domain entities must not depend on persistence or application.
6. Do not move or modify unrelated files.
7. If the requested implementation conflicts with these rules, explain the conflict before proceeding.
8. Never create a new folder if an appropriate existing folder already exists.
9. After implementing the application layer, add the HTTP delivery layer for the feature.
10. For each feature, create a folder under `internal/delivery/http/handlers/<feature>/`.
11. For each HTTP action, create a separate handler file in that feature folder, for example `handlers/products/add_handler.go`, `handlers/products/edit_handler.go`, and `handlers/products/delete_handler.go`.
12. Register every new feature handler with the application routes in `internal/delivery/http/router.go` after the handler files are created.