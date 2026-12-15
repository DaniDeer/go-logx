#!/usr/bin/env bash

set -euo pipefail

ROOT="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)"

if [[ "${GO_LOGX_MERMAID_RUNTIME_STAGED:-}" != "1" ]]; then
    exec "$ROOT/scripts/with-mermaid-runtime.sh" \
        env GO_LOGX_MERMAID_RUNTIME_STAGED=1 "$0" "$@"
fi

cd "$ROOT"

echo "=== Markdown linting ==="
markdownlint-cli2

echo "=== Local documentation links ==="
files=()
file_list="$(mktemp)"
trap 'rm -f -- "$file_list"' EXIT

git ls-files -z \
    --cached \
    --others \
    --exclude-standard \
    -- '*.md' >"$file_list"

while IFS= read -r -d '' file; do
    if [[ -f "$file" ]]; then
        files+=("$file")
    fi
done <"$file_list"

if ((${#files[@]} == 0)); then
    echo "ERROR: No Markdown files found."
    exit 1
fi

lychee \
    --offline \
    --include-fragments=anchor-only \
    --no-progress \
    --root-dir "$ROOT" \
    "${files[@]}"

echo "=== Strict Zensical site build ==="
nix run --no-update-lock-file "path:$ROOT#zensical" -- build --clean --strict

echo "=== Verify bundled Mermaid runtime and notices ==="
runtime="$(nix build --no-update-lock-file --no-link --print-out-paths \
    "path:$ROOT#mermaid-runtime")"
site_runtime="$ROOT/site/assets/javascripts/mermaid-12.4.1.min.js"
test -s "$site_runtime"
cmp "$runtime/share/mermaid/mermaid-12.4.1.min.js" "$site_runtime"
cmp "$runtime/share/mermaid/LICENSE" \
    "$ROOT/site/third-party/mermaid-LICENSE.txt"
cmp "$runtime/share/mermaid/THIRD_PARTY_NOTICES" \
    "$ROOT/site/third-party/mermaid-THIRD_PARTY_NOTICES.txt"

bundle="$(find "$ROOT/site/assets/javascripts" -maxdepth 1 \
    -type f -name 'bundle.*.min.js' -print -quit)"
test -n "$bundle"
grep -Fq \
    'lt(new URL("assets/javascripts/mermaid-12.4.1.min.js",__md_scope))' \
    "$bundle"
if grep -Fq 'https://unpkg.com/mermaid@12/dist/mermaid.min.js' "$bundle"; then
    echo "ERROR: Generated UI bundle still points Mermaid at unpkg." >&2
    exit 1
fi

source_diagram_count="$(grep -Rho '^```mermaid[[:space:]]*$' "$ROOT/docs" \
    --include='*.md' | wc -l | tr -d ' ')"
diagram_count="$(grep -Rho '<pre class="mermaid"><code>' "$ROOT/site" \
    --include='*.html' | wc -l | tr -d ' ')"
if [[ "$source_diagram_count" -eq 0 || "$diagram_count" -ne "$source_diagram_count" ]]; then
    echo "ERROR: Mermaid source/generated diagram counts differ ($source_diagram_count source, $diagram_count generated)." >&2
    exit 1
fi

test -s "$ROOT/site/index.html"
for page in \
    getting-started structured-logging attributes structured-errors \
    sinks-lifecycle architecture quality integrations performance roadmap; do
    test -s "$ROOT/site/$page/index.html"
done

echo "=== Generated-site links ==="
html_files=()
while IFS= read -r -d '' page; do
    html_files+=("$page")
done < <(find "$ROOT/site" -type f -name '*.html' -print0)
if ((${#html_files[@]} == 0)); then
    echo "ERROR: Zensical generated no HTML pages." >&2
    exit 1
fi
(
    cd "$ROOT/site"
    if [[ -e go-logx || -L go-logx ]]; then
        echo "ERROR: Unexpected path at the Pages base URL test location." >&2
        exit 1
    fi
    # Zensical emits pretty URLs below /go-logx/. Mirror those routes to the
    # generated HTML and assets while checking the Pages subpath locally.
    mkdir go-logx
    trap 'rm -rf -- go-logx' EXIT
    ln -s ../index.html go-logx/index.html
    ln -s ../assets go-logx/assets
    for page in \
        getting-started structured-logging attributes structured-errors \
        sinks-lifecycle architecture quality integrations performance roadmap; do
        ln -s "../$page/index.html" "go-logx/$page"
    done
    lychee \
        --offline \
        --include-fragments=anchor-only \
        --no-progress \
        --root-dir "$ROOT/site" \
        "${html_files[@]}"
)

echo "=== Mermaid runtime staging ownership regression ==="
"$ROOT/scripts/test-mermaid-runtime-lock.sh"

echo "All documentation checks passed."
