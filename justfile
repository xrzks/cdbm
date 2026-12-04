version := `git describe --tags --always --dirty 2>/dev/null || echo "(devel)"`

# Build cdbm into bin/, stamped with the git version.
build:
    CGO_ENABLED=0 go build -trimpath -ldflags "-X main.version={{version}}" -o bin/cdbm .

# Install cdbm into GOBIN (or $GOPATH/bin) with the standard Go install path.
install:
    go install .

test:
    go test ./...

# Lint and format with golangci-lint (gofmt, go vet and more).
lint:
    golangci-lint run --max-same-issues=0 --max-issues-per-linter=0 ./...

# Format Go (gofmt via golangci-lint) and Markdown (rumdl).
fmt:
    golangci-lint fmt ./...
    rumdl fmt .

# Everything that must pass before a commit.
check: lint
    rumdl check .
    go test -race ./...
