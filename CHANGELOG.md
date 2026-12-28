# Changelog

## [v1.0.1] - 2026-12-28

### Changed

- `Angle` in `vec2`, `vec3`, and `vec4` (both precisions) now computes the angle via `Atan2` instead of `Acos`. Results for ordinary angles can differ from `v1.0.0` in the last digits, and calls are slightly slower (about 3–6 ns more per call in `float32` on Apple Silicon, most noticeably in `vec4`).

### Fixed

- `Angle` in `vec2`, `vec3`, and `vec4` (both precisions) is now accurate for small angles and angles near `π` instead of rounding to `0` or `π` (absolute error below `1e-6` radians in `float32` and `1e-14` in `float64`).
- `vec4.Angle` (both precisions) now returns the right angle for very long vectors whose lengths overflow to infinity, instead of returning `NaN` (when both overflow) or `π/2` (when only one overflows).

## [v1.0.0] - 2026-12-28

First tagged release of `go3d`.

### Changed

- **Breaking:** Minimum required Go version raised from 1.23 to 1.26 (`go 1.26.0` in `go.mod`). Build with Go 1.26 or newer; no exported API changed.
- Faster `float32` square roots across `vec2`, `vec3`, `mat3`, `mat4`, and `quaternion`, producing identical results.

### Fixed

- `qbezier2.Length` (both precisions) now stays accurate for almost straight curves with a nearly centered middle control point, at extreme scales, and for ordinary `float32` curves (computed via `float64/qbezier2`).
- `Sinus`, `Cosine`, and `Angle` in `vec2` and `vec3` (both precisions) now rescale very long vectors instead of overflowing, including when paired with a very short vector.
- `quaternion.Vec3Diff` (both precisions) now returns the right rotation for extremely long or short vectors instead of `NaN` or `Ident`.
