# The version of golangci-lint that formats and checks the code. CI uses the
# same one. It is built with Go 1.27 because the laravel module needs it.
GOLANGCI_LINT_VERSION = v2.16.0

.PHONY: check fmt lint test tools

# Everything that must pass before a pull request is merged.
check: lint test

tools:
	GOTOOLCHAIN=go1.27.3 go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION)

# Rewrites the files: gofumpt, and imports in groups.
fmt:
	golangci-lint fmt
	cd laravel && golangci-lint fmt

# Fails when a file is not formatted or a linter reports something.
lint:
	golangci-lint fmt --diff
	golangci-lint run ./...
	cd laravel && golangci-lint fmt --diff && golangci-lint run ./...

test:
	go test -race -count=1 ./...
	cd laravel && go test -race -count=1 ./...
