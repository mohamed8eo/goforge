# justfile

binary := "goforge"
cmd_path := "./cmd/goforge"

# build the binary
build:
    go build -o bin/{{ binary }} {{ cmd_path }}

# run the project
run flage:
    go run {{ cmd_path }}/main.go {{ flage }}

# add a new cobra command to internal/cli
# Usage: just cmd init
cmd name:
    cobra-cli add {{ name }}
    mv cmd/{{ name }}.go internal/cli/{{ name }}.go
    sed -i 's/^package cmd/package cli/' internal/cli/{{ name }}.go
    echo "✅  created internal/cli/{{ name }}.go"

# tidy dependencies
tidy:
    go mod tidy

# run tests
test:
    go test ./...

# clean build artifacts
clean:
    rm -rf bin/
