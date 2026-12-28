# Quaternions and Curves Reference

Complete API reference for `quaternion`, `bezier2`, `qbezier2`, `hermit2`, and `hermit3` (and their `float64/` counterparts) in `github.com/ungerik/go3d`.

All five package pairs have full API parity between `float32` and `float64`.

---

## `quaternion` (`float64/quaternion`)

Import: `"github.com/ungerik/go3d/quaternion"` (or `"github.com/ungerik/go3d/float64/quaternion"`).

### Types and Package Variables

| Symbol | Type | Value / Description |
|---|---|---|
| `T` | `[4]float32` / `[4]float64` | Quaternion `{x, y, z, w}` representing `xi + yj + zk + w` |
| `Zero` | `T` | `{0, 0, 0, 0}` |
| `Ident` | `T` | `{0, 0, 0, 1}` (identity rotation) |
| `Epsilon` | `float32` / `float64` | `1e-8` (`float32`), `1e-14` (`float64`) — used by `Normalize` / `Normalized` |

### Constructors and Functions

| Signature | Behavior |
|---|---|
| `FromAxisAngle(axis *vec3.T, angle F) T` | Unit quaternion for right-handed CCW rotation by `angle` radians around `axis` (normalizes `axis` automatically; returns `Ident` if `axis` is zero). |
| `FromXAxisAngle(angle F) T`, `FromYAxisAngle(angle F) T`, `FromZAxisAngle(angle F) T` | Unit quaternion for rotation around X, Y, or Z axis (radians). |
| `FromEulerAngles(yHead, xPitch, zRoll F) T` | Intrinsic Y-X-Z Euler rotation (`qy * qx * qz`), matching `mat3`/`mat4.AssignEulerRotation`. |
| `FromVec4(v *vec4.T) T` | Converts `vec4.T` to `quaternion.T` with identical `{x, y, z, w}` layout. |
| `Parse(s string) (r T, err error)` | Parses 4 space-separated components. |
| `Dot(a, b *T) F` | 4D dot product `a[0]*b[0] + a[1]*b[1] + a[2]*b[2] + a[3]*b[3]`. |
| `IsShortestRotation(a, b *T) bool` | Returns `Dot(a, b) >= 0`. |
| `MulRaw(a, b *T) T` | Unnormalized Hamilton product `a * b`. |
| `Mul(a, b *T) T`, `Mul3(a, b, c *T) T`, `Mul4(a, b, c, d *T) T` | Normalized Hamilton product. Applying `Mul(&q1, &q2)` rotates by `q2` first, then `q1`. |
| `Slerp(a, b *T, t F) T` | Spherical linear interpolation between unit quaternions `a` and `b` at `t ∈ [0, 1]` along the shortest arc (negates `b` if `Dot(a, b) < 0`; falls back to normalized linear interpolation when `Dot > 0.9995`). |
| `Vec3Diff(a, b *vec3.T) T` | Unit quaternion rotating direction `a` onto direction `b` (works for any non-zero vector lengths; handles 180° opposite vectors; returns `Ident` if either vector is zero). |

### Methods on `*T`

| Signature | Behavior |
|---|---|
| `String() string` | Space-separated `{x, y, z, w}`. |
| `Vec4() vec4.T` | Converts to `vec4.T`. |
| `AxisAngle() (axis vec3.T, angle F)` | Extracts unit rotation axis and angle in `[0, 2π)` radians via `2*Atan2(\|xyz\|, w)`. Returns `vec3.UnitX` for near-zero rotation (`\|xyz\| < 0.0005`). |
| `ToEulerAngles() (yHead, xPitch, zRoll F)` | Extracts intrinsic Y-X-Z Euler angles (radians) from a unit quaternion; handles gimbal lock at `xPitch = ±π/2`. |
| `Norm() F` | Returns **squared** norm `x² + y² + z² + w²`. |
| `Normalize() *T`, `Normalized() T` | Divides by `Sqrt(Norm())` unless `Norm() < Epsilon` or `\|Norm()-1\| < Epsilon`. |
| `IsUnitQuat(tolerance F) bool` | Returns `\|Norm() - 1\| < tolerance`. |
| `Negate() *T`, `Negated() T` | Negates all 4 components `(-x, -y, -z, -w)` (same 3D rotation, opposite hemisphere). |
| `Invert() *T`, `Inverted() T` | Computes the **conjugate** `(-x, -y, -z, w)` (exact inverse for unit quaternions). |
| `SetShortestRotation(other *T) *T` | Negates `quat` in-place if `Dot(quat, other) < 0`. |
| `RotateVec3(v *vec3.T)`, `RotatedVec3(v *vec3.T) vec3.T` | Rotates `v` by unit quaternion `quat` (in-place / copy). |

---

## `bezier2` (`float64/bezier2`)

Import: `"github.com/ungerik/go3d/bezier2"` (or `"github.com/ungerik/go3d/float64/bezier2"`).

Represents a single 2D **cubic Bézier** curve segment parameterized by `t ∈ [0, 1]`:

```
B(t) = (1-t)³ P0 + 3(1-t)²t P1 + 3(1-t)t² P2 + t³ P3
```

### Type

```go
type T struct {
    P0, P1, P2, P3 vec2.T
}
```

### Functions and Methods

| Signature | Behavior |
|---|---|
| `Parse(s string) (r T, err error)`, `(*T).String() string` | Parses / formats 8 numbers (`P0..P3`). |
| `Point(p0, p1, p2, p3 *vec2.T, t F) vec2.T`, `(*T).Point(t F) vec2.T` | Evaluates `B(t)`. |
| `Tangent(p0, p1, p2, p3 *vec2.T, t F) vec2.T`, `(*T).Tangent(t F) vec2.T` | Evaluates derivative `B'(t)`. **Panics** if `B'(t) == {0, 0}` (e.g. a cusp or `P0 == P1` at `t = 0`). |
| `Length(p0, p1, p2, p3 *vec2.T, t F) F`, `(*T).Length(t F) F` | Arc length `∫_0^t \|\|B'(u)\|\| du` via 16-point Gauss-Legendre quadrature (zero allocations; returns `0` for `t <= 0`; does not panic on zero tangents). |

---

## `qbezier2` (`float64/qbezier2`)

Import: `"github.com/ungerik/go3d/qbezier2"` (or `"github.com/ungerik/go3d/float64/qbezier2"`).

Represents a single 2D **quadratic Bézier** curve segment parameterized by `t ∈ [0, 1]`:

```
B(t) = (1-t)² P0 + 2(1-t)t P1 + t² P2
```

### Type

```go
type T struct {
    P0, P1, P2 vec2.T
}
```

### Functions and Methods

| Signature | Behavior |
|---|---|
| `Parse(s string) (r T, err error)`, `(*T).String() string` | Parses / formats 6 numbers (`P0..P2`). |
| `Point(p0, p1, p2 *vec2.T, t F) vec2.T`, `(*T).Point(t F) vec2.T` | Evaluates `B(t)`. |
| `Tangent(p0, p1, p2 *vec2.T, t F) vec2.T`, `(*T).Tangent(t F) vec2.T` | Evaluates derivative `B'(t)`. **Panics** if `B'(t) == {0, 0}`. |
| `Length(p0, p1, p2 *vec2.T, t F) F`, `(*T).Length(t F) F` | Arc length `∫_0^t \|\|B'(u)\|\| du` (returns `0` for `t <= 0`), using a closed form or 5-point Gauss-Legendre quadrature when speed is nearly constant; handles straight lines, collinear fold-back curves, and extreme scales (`float32` computes via `float64/qbezier2`). |

---

## `hermit2` (`float64/hermit2`) and `hermit3` (`float64/hermit3`)

Imports:
- 2D: `"github.com/ungerik/go3d/hermit2"` (package name `hermit2`) and `"github.com/ungerik/go3d/float64/hermit2"`
- 3D: `"github.com/ungerik/go3d/hermit3"` (note: declares **`package hermit`**, not `hermit3`!) and `"github.com/ungerik/go3d/float64/hermit3"` (also **`package hermit`**)

Represents a single 2D or 3D **cubic Hermite** spline segment parameterized by `t ∈ [0, 1]`:

```
H(t)  = (2t³ - 3t² + 1) P_A + (t³ - 2t² + t) T_A + (t³ - t²) T_B + (-2t³ + 3t²) P_B
H'(t) = (6t² - 6t) P_A      + (3t² - 4t + 1) T_A + (3t² - 2t) T_B + (-6t² + 6t) P_B
```

### Types

```go
type PointTangent struct {
    Point   vec2.T // vec3.T in hermit3
    Tangent vec2.T // vec3.T in hermit3
}

type T struct {
    A PointTangent
    B PointTangent
}
```

### Functions and Methods

| Signature | Behavior |
|---|---|
| `Parse(s string) (r T, err error)`, `(*T).String() string` | Parses / formats `A.Point`, `A.Tangent`, `B.Point`, `B.Tangent`. |
| `Point(pointA, tangentA, pointB, tangentB *V, t F) V`, `(*T).Point(t F) V` | Evaluates `H(t)` (`H(0) == pointA`, `H(1) == pointB`). |
| `Tangent(pointA, tangentA, pointB, tangentB *V, t F) V`, `(*T).Tangent(t F) V` | Evaluates exact derivative `H'(t)` (`H'(0) == tangentA`, `H'(1) == tangentB`). |
| `Length(pointA, tangentA, pointB, tangentB *V, t F) F`, `(*T).Length(t F) F` | Arc length `∫_0^t \|\|H'(u)\|\| du` via 16-point Gauss-Legendre quadrature (returns `0` for `t <= 0`). |

---

## Examples

```go
package main

import (
	"fmt"

	math "github.com/chewxy/math32"
	"github.com/ungerik/go3d/bezier2"
	"github.com/ungerik/go3d/quaternion"
	"github.com/ungerik/go3d/vec2"
	"github.com/ungerik/go3d/vec3"
)

func main() {
	// Smoothly interpolate between two 3D orientations
	start := quaternion.Ident
	end := quaternion.FromYAxisAngle(math.Pi / 2)
	mid := quaternion.Slerp(&start, &end, 0.5)

	v := vec3.UnitX
	fmt.Println("Rotated:", mid.RotatedVec3(&v))

	// Evaluate a 2D cubic Bezier curve
	curve := bezier2.T{
		P0: vec2.T{0, 0},
		P1: vec2.T{1, 2},
		P2: vec2.T{2, 2},
		P3: vec2.T{3, 0},
	}
	fmt.Printf("Midpoint: %v, Length: %.4f\n", curve.Point(0.5), curve.Length(1.0))
}
```

## Related

- [Vectors, Matrices, and Generic Interfaces Reference](./reference-vectors-and-matrices.md)
- [Design and Mathematical Conventions](./explanation-design-and-conventions.md)
- [How to Build 3D Transforms, Rotations, and Curves](./howto-transforms-and-curves.md)
- [Getting Started Tutorial](./tutorial-getting-started.md)
