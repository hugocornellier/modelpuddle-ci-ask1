#!/bin/sh
# Usage: run.sh <folder made by setup.sh> <puddle program> [more flags, for example --model qwen4:35b-a3b]
cd "$1/repo" || exit 2
puddle=$2
shift 2
exec "$puddle" work --brief ../brief.md --check "go test ./..." \
  --protect "*_test.go" --verify "go test ./..." --hide join_hidden_test.go "$@"
