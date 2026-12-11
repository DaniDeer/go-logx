#!/usr/bin/env bash

set -euo pipefail

ROOT="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)"

if [[ $# -ne 1 ]]; then
    echo "Usage: $0 {code|tests|security|native}" >&2
    exit 1
fi

mode="$1"

case "$mode" in
    code | tests | security | native)
        ;;
    *)
        echo "ERROR: Unknown verification mode: $mode" >&2
        exit 1
        ;;
esac

modules=(
    examples/pkg-errors
    integration/pkg-errors
)

build_dir="$(mktemp -d)"
trap 'rm -rf -- "$build_dir"' EXIT

for module in "${modules[@]}"; do
    printf '\n=== External module: %s (%s) ===\n' \
        "$module" "$mode"

    if [[ ! -f "$ROOT/$module/go.mod" ]]; then
        echo "ERROR: Missing module: $module" >&2
        exit 1
    fi

    (
        cd "$ROOT/$module"

        case "$mode" in
            code)
                echo "=== Dependency integrity ==="
                go mod verify

                if [[ "$module" == examples/* ]]; then
                    echo "=== Example build ==="
                    go build -mod=readonly \
                        -o "$build_dir/" ./...
                fi

                echo "=== Test compilation ==="
                go test -mod=readonly \
                    -run '^$' \
                    -timeout=90s \
                    ./...

                echo "=== Native static analysis ==="
                go vet -mod=readonly ./...

                echo "=== Windows static analysis ==="
                GOOS=windows GOARCH=amd64 CGO_ENABLED=0 \
                    go vet -mod=readonly ./...

                echo "=== Extended linting ==="
                golangci-lint run \
                    --config "$ROOT/.golangci.yaml" \
                    ./...
                ;;

            tests)
                echo "=== Race-enabled regression ==="
                go test -mod=readonly \
                    -race \
                    -count=3 \
                    -timeout=90s \
                    ./...
                ;;

            security)
                echo "=== Native vulnerability analysis ==="
                GOFLAGS=-mod=readonly \
                    govulncheck -test ./...

                echo "=== Windows vulnerability analysis ==="
                GOOS=windows GOARCH=amd64 CGO_ENABLED=0 \
                    GOFLAGS=-mod=readonly \
                    govulncheck -test ./...
                ;;

            native)
                echo "=== Dependency integrity ==="
                go mod verify

                if [[ "$module" == examples/* ]]; then
                    echo "=== Native example build ==="
                    go build -mod=readonly \
                        -o "$build_dir/" ./...
                fi

                echo "=== Native static analysis ==="
                go vet -mod=readonly ./...

                echo "=== Native race-enabled regression ==="
                go test -mod=readonly \
                    -race \
                    -count=3 \
                    -timeout=90s \
                    ./...
                ;;
        esac
    )
done

echo "All external module checks passed ($mode)."
