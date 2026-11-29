---
name: go-nethttp-microservice
description: Implement or modify an individual Go microservice using the standard net/http package. Use when building service layers, repositories, handlers, middleware, routes, or integrations such as PostgreSQL, payment providers, and HSM/SoftHSM2. Focuses on service-level code, not system-wide microservice architecture.
---

# Go net/http Microservice Implementation

## Purpose and scope

Implement the requested work within **one service** in an existing Go microservices system. Follow the repository's established conventions when they are sound. This skill does not authorize redesigning the whole system, adding unrelated features, changing other services, or introducing infrastructure.

Use Go's standard `net/http` package for HTTP handling. Do not introduce an HTTP framework unless the user explicitly requests one or the existing service already depends on one and replacing it is outside the task.

## Non-negotiable working rules

1. **Inspect before changing.** Read `go.mod`, the relevant source files, existing tests, and nearby package conventions. Identify the service entry point and current dependency wiring before proposing a structure.
2. **Make the smallest complete change.** Implement only the requested behavior and the code strictly required to support it.
3. **Reuse before adding.** Prefer the Go standard library and dependencies already present in `go.mod`. Add a dependency only when it solves a concrete requirement that cannot reasonably be met with the existing code or standard library. Explain the reason before adding it.
4. **No speculative features.** Do not add caching, retries, circuit breakers, queues, background workers, metrics, tracing, health endpoints, pagination, extra CRUD operations, configuration systems, Docker files, or deployment manifests unless requested or required by the existing service contract.
5. **No speculative abstractions.** Do not create interfaces, factories, base types, generic helpers, or extra layers merely for theoretical flexibility. Introduce an abstraction when it separates a real external boundary, enables a meaningful test seam, or is required by the design.
6. **Preserve scope.** Do not modify shared contracts, other services, database schemas, API behavior, or infrastructure unless the task explicitly requires it. If a necessary cross-service change is unclear, stop and ask.
7. **Do not guess business rules.** If an unspecified rule affects correctness, ask one focused question. Otherwise make the narrowest conventional assumption and state it.
8. **Do not claim verification you did not perform.** Run relevant tests and checks when possible; report exactly what passed, failed, or could not be run.

## Repository structure

First follow the existing project structure. Do not reorganize a working repository just to match this example.

For a new, standalone service with no established layout, use this as a starting point:

```text
service-name/
├── cmd/
│   └── service-name/
│       └── main.go              # Process entry point and dependency wiring
├── internal/
│   ├── model/                   # Domain entities and value types
│   ├── repository/              # Persistence adapters and repository implementations
│   ├── service/                 # Use cases and business rules
│   ├── handler/                 # HTTP handlers: decode, validate, call service, respond
│   ├── middleware/              # HTTP middleware
│   └── route/                   # Route registration and handler wiring
├── go.mod
└── go.sum
```

Add files and folders only when they are needed. For a small service, fewer packages or files may be clearer; do not split code solely to fill every directory.

### Package responsibilities

- `model`: Domain entities, value objects, and domain-level errors. Keep this package independent of HTTP, SQL drivers, payment SDKs, HSM libraries, and transport-specific types.
- `repository`: Persistence-facing contracts where appropriate and concrete storage adapters. SQL queries and database-specific mapping belong here, not in business logic.
- `service`: Application use cases and business rules. It coordinates domain behavior and depends on narrow interfaces, not on concrete infrastructure SDKs or HTTP request/response types.
- `handler`: HTTP boundary. Parse path/query parameters, decode request bodies, perform transport-level validation, call services, and map results/errors to HTTP responses. Do not put business rules or SQL queries here.
- `middleware`: Cross-cutting HTTP request/response behavior needed by this service, such as authentication or request logging, only when requested or already part of the service contract. Keep middleware focused.
- `route`: Register endpoints and attach the appropriate handlers/middleware. Avoid business logic in route registration.
- `cmd/service-name`: Construct concrete dependencies and start the HTTP server. Keep wiring here rather than inside business packages.

Avoid package cycles. Prefer dependency direction from outer layers toward inner business logic:

```text
cmd -> route/handler -> service -> interfaces
                         adapters implement interfaces
```

The service/domain layers must not import `handler`, `route`, database drivers, Stripe SDKs, or HSM/PKCS#11 packages.

## External tools and infrastructure boundaries

Treat databases, payment gateways, HSMs, message brokers, and other vendor-specific systems as external boundaries.

### Dependency inversion

- Business logic must not depend directly on a vendor SDK, driver, network client, or hardware library.
- Define a **small interface at the point of use**, usually in the package that consumes it (often `service`). Do not define broad interfaces pre-emptively.
- Implement that interface in an adapter using the concrete tool/library. Keep vendor-specific code and type conversions inside the adapter package.
- Inject the adapter into the service through a constructor. Wire concrete implementations in `cmd`.
- Pass domain types or simple application-level input/output types across the boundary. Do not leak `*sql.DB`, Stripe SDK types, PKCS#11 handles, or vendor-specific errors into business logic.
- Keep interfaces focused on methods the consumer actually needs. Prefer one or a few small interfaces over a large "provider" interface.
- If an external library already exposes a suitable interface and using it does not leak vendor concerns into higher layers, reuse it rather than wrapping it automatically.
- Do not create an interface for every struct. Concrete types are fine inside a layer when substitution is not useful.

### Example: database boundary

The service consumes a narrow interface:

```go
// In internal/service (or a domain/application package).
type UserRepository interface {
    GetByID(ctx context.Context, id string) (model.User, error)
    Create(ctx context.Context, user model.User) error
}
```

A PostgreSQL adapter implements it:

```go
// In internal/repository/postgres.
type UserRepository struct {
    db *sql.DB
}
```

The adapter owns SQL statements, scanning, transactions, and conversion between database rows and domain models. The service knows only `UserRepository`, not `*sql.DB`, SQL syntax, or a PostgreSQL driver.

Do not introduce a repository interface if the service does not need persistence abstraction or a test seam; choose the simplest design that fits the actual task.

### Example: payment and HSM boundaries

Use the same approach for Stripe or another payment provider, and for SoftHSM2/PKCS#11:

```go
// In the consuming application/service package.
type PaymentGateway interface {
    CreatePayment(ctx context.Context, in CreatePaymentInput) (PaymentResult, error)
}

type Signer interface {
    Sign(ctx context.Context, data []byte) ([]byte, error)
}
```

Concrete adapters may live in packages such as `internal/integration/stripe` and `internal/integration/pkcs11` if the service needs them. The adapter owns SDK calls, token/session handling, vendor errors, and conversion to application-level results.

For HSM-backed signing, private-key operations must remain behind the signer boundary. Higher-level code should request a signing operation; it should not receive or export private-key material. Do not invent key provisioning, certificate authority, user authentication, PIN management, or key lifecycle behavior unless the task specifies it.

These are examples, not a requirement to create these integrations in every service.

## HTTP implementation with net/http

- Use `http.Handler`, `http.HandlerFunc`, and `http.ServeMux` unless the existing service has an explicit reason to use something else.
- Keep handlers thin: decode input, validate transport requirements, call a service method, and write the response.
- Use `context.Context` for request-scoped cancellation and deadlines. Pass `r.Context()` into service and repository calls.
- Set response headers deliberately, including `Content-Type` for JSON responses.
- Handle malformed JSON, missing fields, invalid path/query values, and unsupported methods with appropriate HTTP status codes.
- Do not expose stack traces, SQL errors, SDK errors, secrets, tokens, or internal implementation details in client responses. Log or wrap internal details only where the existing logging approach supports it.
- Use a consistent error-to-status mapping within the service. Do not add a new error framework unless necessary.
- Limit request body size when accepting bodies, using standard-library facilities such as `http.MaxBytesReader`, where appropriate.
- Avoid global mutable state. Pass dependencies explicitly to handlers and services.
- Configure server timeouts when creating the server if the service's operational requirements are known. Do not invent timeout values without context.

## Error handling and data contracts

- Return errors from lower layers; handle them at the appropriate boundary.
- Wrap errors with context using `%w` when callers need to inspect the underlying error.
- Use sentinel or typed errors only when callers need to distinguish specific failure cases. Avoid string matching on error messages.
- Keep HTTP status codes and JSON response shapes in the handler/transport layer, not in domain models.
- Do not silently swallow errors or return success-shaped zero values after failures.
- Validate at the boundary and enforce business invariants in the service/domain layer. Avoid duplicating the same validation without a reason.

## Configuration and secrets

- Read only configuration required by the requested service behavior and existing deployment contract.
- Follow the repository's current configuration approach. Do not add a configuration library when environment variables and the standard library are sufficient.
- Never hardcode credentials, API keys, database passwords, HSM PINs, or private-key material.
- Do not log secrets or sensitive payment/signing data.
- Do not add `.env` files containing real secrets or change deployment secret management unless requested.

## Testing

- Add or update tests for the behavior being changed.
- Prefer standard-library `testing` and `net/http/httptest` unless the repository already uses another test library.
- Unit-test service behavior through its narrow interfaces and fakes/stubs where useful.
- Test handlers for status codes, response bodies, headers, malformed input, and relevant error paths.
- Test repository adapters against the project's existing database-test setup when available. Do not add Testcontainers or a new database stack unless requested.
- Do not make tests depend on live Stripe accounts, real payment transactions, physical HSM devices, or external services by default. Use test doubles or the vendor's established test mode when appropriate.
- Do not add mocks or mocking frameworks if a small hand-written fake is sufficient.

## Implementation workflow

For each task:

1. **Understand the request.** Identify the exact endpoint/use case, expected inputs and outputs, business rules, and affected service.
2. **Inspect the codebase.** Read relevant packages, `go.mod`, existing routes, error conventions, tests, and dependency wiring.
3. **State a short plan** if the task spans multiple files or has architectural choices. Ask only about missing information that blocks a correct implementation.
4. **Choose the smallest design.** Reuse current packages and libraries. Add an interface only at a real external boundary or useful test seam.
5. **Implement vertically.** Connect only the necessary model, adapter/repository, service, handler, and route pieces. Do not create unused scaffolding.
6. **Test and format.** Run `gofmt` on changed Go files and relevant tests. Run focused tests first, then `go test ./...` when practical. Run `go vet ./...` when appropriate and available.
7. **Review the diff.** Check for unrelated edits, leaked infrastructure dependencies, unnecessary packages, secrets, TODO placeholders, and behavior not requested.
8. **Report completion.** Summarize changed behavior, important design choices, dependencies added (with reasons), and verification results. Mention anything not tested.

## Definition of done

A task is complete when:

- The requested behavior is implemented and connected to the relevant route, if applicable.
- Business logic does not depend on concrete infrastructure tools.
- The HTTP layer uses the service's established `net/http` conventions.
- No unrelated feature, service, tool, or dependency was added.
- Changed code is formatted and relevant tests/checks have been run or their omission is explained.
- The final report accurately describes the changes and verification.

## Codex behavior

- Work directly in the current service repository; do not generate a generic sample project unless asked.
- Do not replace existing architecture merely because another layout is possible.
- Do not install packages, run migrations, modify cloud resources, provision payment/HSM resources, or perform destructive operations unless the user explicitly requests that action.
- If the requested change requires a new dependency or an external side effect, explain why and ask for approval when the action is not clearly authorized.
- If the user asks only for a plan or explanation, do not edit files.
