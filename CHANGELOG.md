# Changelog

## Unreleased

### Added

- Add IARU Region 1 VHF Handbook 11.01 reference tests for encoding, grid centers and corners, plus mixed-case and round-trip checks.
- Add `UppercaseLocator` for uppercase IARU notation alongside the existing mixed-case `Locator`.
- Support exact latitudes of +90 and -90 degrees in `Locator`. Both poles use the first longitude column for any valid longitude.

### Fixed

- Return an empty locator and an error for NaN coordinates to prevent an index panic.
- Keep latitudes immediately below +90 degrees in the northernmost field (R).
- Avoid assigning coordinates to adjacent cells when rounding near internal grid boundaries.

## v1.0.3 (2026-12-24)

### Changed

- Run the Go workflow when a tag starting with `v` is pushed.

### Fixed

- Keep longitudes immediately below +180 degrees in the final longitude field.
- Reject letters outside A–R in the first pair passed to `GridCenter` or `Square`.
