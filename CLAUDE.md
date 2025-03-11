# Go Project Commands and Guidelines

## Build Commands
- Build: `go build ./...`
- Run: `go run .`
- Test all: `go test ./...`
- Test single: `go test ./path/to/package -run TestName`
- Benchmark: `go test -bench=. ./...`
- Lint: `go tool golangci-lint run`
- Format: `gofmt -s -w .`

## Code Style Guidelines
- Follow Go naming conventions (CamelCase for exported, camelCase for local)
- Use tabs for indentation
- Group imports: standard library, third-party, local packages
- Always check errors: `if err != nil { return fmt.Errorf("context: %w", err) }`
- Use table-driven tests with descriptive names
- Prefer composition over inheritance
- Document all exported functions and types
- Keep functions small and focused