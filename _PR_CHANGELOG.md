<!-- ship-request: {"bump": "patch", "reason": "fixes inaccurate angles without API changes"} -->
## Unreleased (ungerik/small-angles-test-ci)

### Changed

- `Angle` in `vec2`, `vec3`, and `vec4` (both precisions) now computes the angle via `Atan2` instead of `Acos`. Results for ordinary angles can differ from `v1.0.0` in the last digits, and calls are slightly slower (about 3–6 ns more per call in `float32` on Apple Silicon, most noticeably in `vec4`).

### Fixed

- `Angle` in `vec2`, `vec3`, and `vec4` (both precisions) is now accurate for small angles and angles near `π` instead of rounding to `0` or `π` (absolute error below `1e-6` radians in `float32` and `1e-14` in `float64`).
- `vec4.Angle` (both precisions) now returns the right angle for very long vectors whose lengths overflow to infinity, instead of returning `NaN` (when both overflow) or `π/2` (when only one overflows).
