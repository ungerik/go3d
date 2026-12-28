# Changelog

## [v1.0.0] - 2026-12-28

First tagged release of `go3d`.

### Changed

- **Breaking:** Minimum required Go version raised from 1.23 to 1.26 (`go 1.26.0` in `go.mod`). Build with Go 1.26 or newer; no exported API changed.
- Faster `float32` square roots across `vec2`, `vec3`, `mat3`, `mat4`, `quaternion`, and `qbezier2`, producing identical results.
