#!/usr/bin/env bash
# Check that migration version prefixes are unique.
# Fails if any numeric prefix appears more than once.
set -euo pipefail

cd "$(dirname "$0")/.."

prefixes=$(ls migrations/*.up.sql 2>/dev/null | sed -E 's#^.*/##; s/_.*$//' | sort)

duplicates=$(echo "$prefixes" | uniq -d)
if [ -n "$duplicates" ]; then
    echo "ERROR: duplicate migration version prefixes detected:"
    echo "$duplicates"
    echo "Affected files:"
    for p in $duplicates; do
        ls migrations/"$p"_*.sql
    done
    exit 1
fi

echo "OK: all migration version prefixes are unique."
