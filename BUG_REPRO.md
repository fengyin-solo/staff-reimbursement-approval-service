# Bug reproduction

## Bug

Reading a missing employee, expense type, expense, receipt, or approval returns HTTP 500 instead of HTTP 404.

## Trigger

Run `go test ./internal/handler -run TestMissingResourcesReturnNotFound -count=20` from the repository root.

## Error

Each missing-resource request reports `status = 500, want 404`.
