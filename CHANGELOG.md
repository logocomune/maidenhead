# Changelog

## v1.0.3 (2026-12-24)

### Changed

- Run the Go workflow when a tag starting with `v` is pushed.

### Fixed

- Keep longitudes immediately below +180 degrees in the final longitude field.
- Reject letters outside A–R in the first pair passed to `GridCenter` or `Square`.
