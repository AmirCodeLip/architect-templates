# AI Development Instructions

## Project Architecture Rules

Follow these rules whenever creating or modifying code, inside applicationss.

### Application Layer
- Create a separate `application/{feature}` folder for each feature.
- Implement a separate handler for each operation (Read, Write, Delete).
- Define a dedicated command for each action inside `application/{feature}/commands` (e.g., `{FeatureName}_command.go`).
- Define a dedicated response model for each action inside `application/{feature}/responses`.
- Create handlers inside `application/{feature}/` using the naming convention `{FeatureName}Handler struct {}`. Import the required repository interfaces.
- Implement a `Handle()` method for each handler that accepts the appropriate command, executes the required repository operation, and returns the corresponding response.