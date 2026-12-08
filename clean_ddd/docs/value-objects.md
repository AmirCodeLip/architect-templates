# Value Objects in DDD with Go

## 1. The Problem with Primitive Types

When every identifier in your domain is represented by a primitive type such as `string`, the compiler cannot help you catch certain mistakes.

For example:

```go
func AssignRole(userID string, roleID string) error {
    // ...
}
```

Nothing prevents you from accidentally passing the arguments in the wrong order:

```go
AssignRole(roleID, userID) // Compiles successfully, but may cause a bug.
```

Both parameters are strings, so the compiler cannot distinguish between a user ID and a role ID.

## 2. The Solution: Typed Value Objects

Define a distinct type for each domain concept, even when they share the same underlying primitive type.

```go
type UserID string
type RoleID string
type Email string
```

Now, the compiler enforces type safety at call sites:

```go
func AssignRole(userID UserID, roleID RoleID) error {
    // ...
}
```

Passing the arguments in the wrong order now produces a compilation error:

```go
var userID UserID = "user-123"
var roleID RoleID = "role-456"

AssignRole(roleID, userID) // Compile error: RoleID cannot be used as UserID.
```

**Key takeaway:** Distinct domain types help prevent accidental misuse of values and make your code more expressive.

## 3. When to Wrap a Value in a Struct

A simple defined type, such as `type UserID string`, is often sufficient when a value has no complex structure or behavior.

Use a struct when your value object requires one or more of the following:

- Validation during construction
- Multiple related fields
- Domain-specific behavior
- Controlled access to its internal state

### 3.1. Validation During Construction

Consider an `Email` value object.

```go
package domain

import (
    "errors"
    "strings"
)

type Email struct {
    value string
}

func NewEmail(raw string) (Email, error) {
    raw = strings.TrimSpace(raw)

    if raw == "" || !strings.Contains(raw, "@") {
        return Email{}, errors.New("invalid email format")
    }

    return Email{value: raw}, nil
}

func (e Email) String() string {
    return e.value
}
```

The internal `value` field is unexported, so other packages cannot modify it directly.

Consumers must use the constructor to create an `Email` value from outside the `domain` package.

This supports the DDD principle of maintaining valid domain objects.

> Note: This example performs only basic validation. Checking for `@` does not guarantee that an email address is valid.

### 3.2. Multiple Related Fields

Some value objects represent a concept that requires multiple pieces of information.

For example, `Money` requires both an amount and a currency.

```go
package domain

import "errors"

type Money struct {
    amount   int64  // Amount in minor units, such as cents.
    currency string // ISO 4217 currency code.
}

func NewMoney(amount int64, currency string) (Money, error) {
    if amount < 0 {
        return Money{}, errors.New("amount cannot be negative")
    }

    if len(currency) != 3 {
        return Money{}, errors.New("invalid currency code")
    }

    return Money{
        amount:   amount,
        currency: currency,
    }, nil
}
```

A single primitive type would not naturally represent both the amount and currency while keeping them together as one domain concept.

A struct provides a suitable representation.

> Note: Production code should also validate currency codes against an authoritative list and consider currency-specific minor units.

### 3.3. Domain Behavior

Value objects can encapsulate behavior that belongs to the domain concept itself.

For example, `Money` can implement addition and zero-value checks.

```go
func (m Money) Add(other Money) (Money, error) {
    if m.currency != other.currency {
        return Money{}, errors.New("currency mismatch")
    }

    return Money{
        amount:   m.amount + other.amount,
        currency: m.currency,
    }, nil
}

func (m Money) IsZero() bool {
    return m.amount == 0
}
```

Now, currency compatibility rules are enforced by the `Money` type rather than being scattered across application services.

For production use, also consider integer overflow when adding amounts.

## 4. Decision Guide

| Scenario | Recommended approach |
|---|---|
| Simple identifier or code without complex behavior | `type UserID string` |
| Requires validation during construction | Struct with unexported fields and a constructor |
| Contains multiple related fields | Struct |
| Has domain operations such as `Add`, `Compare`, or `Format` | Struct with methods |
| Requires controlled access to internal state | Struct with unexported fields |

Choose the simplest representation that protects the domain rules.

## 5. Equality

In Go, structs whose fields are all comparable can be compared using `==`.

For example:

```go
type Money struct {
    amount   int64
    currency string
}

a := Money{amount: 100, currency: "USD"}
b := Money{amount: 100, currency: "USD"}

fmt.Println(a == b) // true
```

The comparison returns `true` because both values have identical comparable fields.

This aligns with the DDD concept of value objects: their identity comes from their values, rather than from a unique identifier.

However, if a struct contains slices or maps, it cannot be compared using `==` (except against `nil` for those fields). In that case, implement an explicit equality method, such as:

```go
func (m Money) Equal(other Money) bool {
    return m.amount == other.amount &&
        m.currency == other.currency
}
```

For value objects containing more complex data, define equality according to the domain's actual semantics.

## 6. Important Go Considerations

### Defined Types vs. Type Aliases

These declarations are different:

```go
type UserID string  // A distinct, defined type.
type UserIDAlias = string // An alias for string.
```

A defined type provides a distinct type identity. A type alias does not; it refers to the same type.

For domain modeling, prefer defined types when you want the compiler to distinguish between domain concepts.

### Immutability

Go does not provide built-in immutable structs. Unexported fields and value-oriented methods help protect value objects, but they do not automatically guarantee immutability.

A well-designed value object should avoid exposing mutable internal state and should return new values when domain operations change its value.

## 7. Summary

The goal of value objects in Domain-Driven Design is to give each domain concept a clear representation while enforcing its invariants.

Use a simple defined type for straightforward concepts such as IDs. Use a struct when you need validation, multiple fields, encapsulation, or domain behavior.

By modeling domain concepts explicitly, you can:

- Prevent common programming mistakes at compile time.
- Centralize validation and business rules.
- Improve readability and maintainability.
- Reduce the risk of invalid domain states.
- Express the domain more clearly in your Go code.

**The principle:** Make invalid states difficult to represent, and let the compiler enforce as many domain distinctions as possible.
