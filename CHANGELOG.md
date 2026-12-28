# Changelog

## [v1.0.0] - 2026-12-28

First tagged release of `go3d`.

### Changed

- **Breaking:** Minimum required Go version raised from 1.23 to 1.26 (`go 1.26.0` in `go.mod`). Build with Go 1.26 or newer; no exported API changed.
- Faster `float32` square roots across `vec2`, `vec3`, `mat3`, `mat4`, and `quaternion`, producing identical results.

### Fixed

- `qbezier2.Length` (both precisions) now stays accurate for almost straight curves with a nearly centered middle control point, at extreme scales, and for ordinary `float32` curves (computed via `float64/qbezier2`).
- `Sinus`, `Cosine`, and `Angle` in `vec2` and `vec3` (both precisions) now rescale very long vectors instead of overflowing, including when paired with a very short vector.
- `quaternion.Vec3Diff` (both precisions) now returns the right rotation for extremely long or short vectors instead of `NaN` or `Ident`.
