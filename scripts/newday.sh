#!/usr/bin/env bash
# Usage: scripts/newday.sh <day number>   e.g. scripts/newday.sh 3  -> day03/
set -euo pipefail

if [ $# -ne 1 ]; then
  echo "usage: $0 <day>" >&2
  exit 1
fi

root="$(cd "$(dirname "$0")/.." && pwd)"
dir="$root/$(printf 'day%02d' "$((10#$1))")"

if [ -e "$dir" ]; then
  echo "$dir already exists" >&2
  exit 1
fi

mkdir -p "$dir"
cp "$root/template/main.go" "$root/template/main_test.go" "$dir/"
touch "$dir/input.txt"
echo "Created $dir — paste your puzzle input into $dir/input.txt"
