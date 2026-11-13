#!/usr/bin/env bash
# Regenerate licenses/deps and THIRD_PARTY_NOTICES.md.
set -euo pipefail
cd "$(dirname "$0")/.."
exec python3 packaging/scan-licenses.py
