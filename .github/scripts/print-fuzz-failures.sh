#!/usr/bin/env bash
set -euo pipefail

# Print the failing inputs that "make fuzz" wrote, which are not committed yet.
git ls-files --others -- testdata/fuzz | while IFS= read -r file; do
  echo "== ${file}"
  cat "${file}"
done
