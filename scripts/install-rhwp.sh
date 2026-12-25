#!/usr/bin/env bash
# Install the rhwp CLI that hwpxbridge shells out to.
set -euo pipefail

RHWP_VERSION="${RHWP_VERSION:-0.9.2}"
RHWP_LOCKED="${RHWP_LOCKED:-1}"

if ! command -v cargo >/dev/null 2>&1; then
  echo "cargo is required to install rhwp ${RHWP_VERSION}" >&2
  exit 1
fi

args=(install rhwp --version "${RHWP_VERSION}" --bin rhwp)
if [[ "${RHWP_LOCKED}" == "1" ]]; then
  args+=(--locked)
fi

echo "installing rhwp ${RHWP_VERSION}"
cargo "${args[@]}"
echo "installed: $(command -v rhwp)"
rhwp --version
