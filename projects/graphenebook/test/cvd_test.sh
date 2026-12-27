#!/bin/bash
set -euo pipefail

"$1" version | grep -E '^version: [0-9]+\.[0-9]+\.[0-9]+$'
"$1" help | grep -E '^[[:space:]]*create[[:space:]]+-'
