#!/usr/bin/env bash
set -euo pipefail
cd "$1"
gofmt -w canonical/{ast,validate,dot_guard_plan,dot_consequence_route}.go \
         compiler/{canonical_bridge,canonical_consequence_admission,storage,dot_compound_guard,dot_plan_ownership,dot_plan_ownership_test,dot_capacity_profile_test,dot_prepared_guard_test}.go
