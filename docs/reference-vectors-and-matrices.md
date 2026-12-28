# Vectors, Matrices, and Generic Interfaces Reference

Complete API reference for the vector packages (`vec2`, `vec3`, `vec4`), matrix packages (`mat2`, `mat3`, `mat4`), and `generic` interface in `github.com/ungerik/go3d`.

Every root package uses `float32` (with [github.com/chewxy/math32](https://github.com/chewxy/math32)). Identical `float64` packages live under `float64/` (using standard `math`); exact parity differences between `float32` and `float64` are called out in each section.

---

## `generic` (`float64/generic`)

Import: `"github.com/ungerik/go3d/generic"` (or `"github.com/ungerik/go3d/float64/generic"`).

```go
type T interface {
    Cols() int
    Rows() int
    Size() int
    Slice() []float32        // []float64 in float64/generic
    Get(col, row int) float32 // float64 in float64/generic
    IsZero() bool
}
```

Implemented by `*vec2.T`, `*vec3.T`, `*vec4.T`, `*mat2.T`, `*mat3.T`, and `*mat4.T` (and their `float64/` counterparts).

---

## `vec2` (`float64/vec2`)

Import: `"github.com/ungerik/go3d/vec2"` (or `"github.com/ungerik/go3d/float64/vec2"`).

### Types and Package Variables

| Symbol | Type | Value / Description |
|---|---|---|
| `T` | `[2]float32` | 2D vector `{x, y}` (`[2]float64` in `float64/vec2`) |
| `Rect` | `struct { Min, Max T }` | Axis-aligned 2D rectangle |
| `Zero` | `T` | `{0, 0}` |
| `UnitX`, `UnitY`, `UnitXY` | `T` | `{1, 0}`, `{0, 1}`, `{1, 1}` |
| `MinVal`, `MaxVal` | `T` | `{-MaxFloat, -MaxFloat}`, `{+MaxFloat, +MaxFloat}` |
| `Epsilon` | `float32` / `float64` | `1e-8` (`float32`), `1e-14` (`float64`) — used by `Normalize` / `Normalized` |

### `vec2.T` Functions

| Signature | Behavior |
|---|---|
| `From(other generic.T) T` | Copies elements `(0,0)` and `(0,1)` from `other`. |
| `Parse(s string) (r T, err error)` | Parses 2 space-separated numbers via `fmt.Sscan`. |
| `PracticallyEquals(v1, v2, allowedDelta F) bool` | Returns `\|v1 - v2\| <= allowedDelta`. |
| `Add(a, b *T) T`, `Sub(a, b *T) T`, `Mul(a, b *T) T` | Component-wise addition, subtraction, multiplication. |
| `Dot(a, b *T) F` | Dot product `a[0]*b[0] + a[1]*b[1]`. |
| `Cross(a, b *T) F` | 2D scalar cross product `a[0]*b[1] - a[1]*b[0]`. |
| `Sinus(a, b *T) F` | Signed sine of the angle from `a` to `b` in `[-1, 1]` (positive CCW). Rescales very long vectors to avoid overflow; returns `0` if `\|a\|²*\|b\|² < 1e-10` (`1e-20` in `float64`, after rescaling if applied). |
| `Cosine(a, b *T) F` | Cosine of the angle between `a` and `b` in `[-1, 1]`. Rescales very long vectors to avoid overflow; returns `0` if `\|a\|²*\|b\|² < 1e-10` (`1e-20` in `float64`, after rescaling if applied). |
| `Angle(a, b *T) F` | Unsigned angle in `[0, π]` radians via `Atan2`, also accurate near `0` and `π` (absolute error of a few rounding errors: below `1e-6` in `float32`, `1e-14` in `float64`). Returns `π/2` if `Cosine` returns `0` because of the cutoff. |
| `IsLeftWinding(a, b *T) bool` | `true` if `Cross(a, b) > 0` (counter-clockwise). |
| `IsRightWinding(a, b *T) bool` | `true` if `Cross(a, b) < 0` (clockwise). |
| `Min(a, b *T) T`, `Max(a, b *T) T` | Component-wise minimum / maximum. |
| `Interpolate(a, b *T, t F) T` | Linear interpolation `(1-t)*a + t*b` (does not clamp `t`). |

### `vec2.T` Methods (Pointer Receiver `*T`)

| Signature | Behavior |
|---|---|
| `String() string` | Space-separated components. |
| `Rows() int`, `Cols() int`, `Size() int` | Returns `2`, `1`, `2`. |
| `Slice() []F` | Returns `vec[:]` (aliases `vec`). |
| `Get(col, row int) F` | Returns `vec[row]` (`col` is ignored). |
| `IsZero() bool`, `IsZeroEps(epsilon F) bool` | Exact zero check / component-wise `\|v[i]\| <= epsilon`. |
| `Length() F`, `LengthSqr() F` | Euclidean length via `Hypot` / squared length `x² + y²`. |
| `Scale(f F) *T`, `Scaled(f F) T` | Multiply by scalar `f` (in-place / copy). |
| `Invert() *T`, `Inverted() T` | Negate components `-x, -y` (in-place / copy). |
| `Abs() *T`, `Absed() T` | Component-wise absolute value (in-place / copy). |
| `Normalize() *T`, `Normalized() T` | Scale to unit length; leaves vector unchanged if `LengthSqr() < Epsilon`. |
| `Normal() T`, `NormalCCW() T` | Unit orthogonal vector clockwise `{y, -x}` / counter-clockwise `{-y, x}`. |
| `Add(v *T) *T`, `Added(v *T) T` | Component-wise add (in-place / copy). |
| `Sub(v *T) *T`, `Subed(v *T) T` | Component-wise subtract (in-place / copy). |
| `Mul(v *T) *T`, `Muled(v *T) T` | Component-wise multiply (in-place / copy). |
| `Rotate(angle F) *T`, `Rotated(angle F) T` | Counter-clockwise rotation by `angle` radians (in-place / copy). |
| `RotateAroundPoint(point *T, angle F) *T` | Counter-clockwise rotation around `point` (safe if `point == vec`). |
| `Rotate90DegLeft() *T`, `Rotate90DegRight() *T` | In-place 90° CCW `{-y, x}` / CW `{y, -x}`. |
| `Angle() F` | Counter-clockwise angle from `+X` axis via `Atan2(y, x)` in `[-π, π]`. |
| `Clamp(min, max *T) *T`, `Clamped(min, max *T) T` | Component-wise clamp to `[min, max]`. |
| `Clamp01() *T`, `Clamped01() T` | Component-wise clamp to `[0, 1]`. |
| `PracticallyEquals(compareVector *T, allowedDelta F) bool` | Component-wise tolerance comparison. |

### `vec2.Rect` Functions and Methods

| Signature | Availability | Behavior |
|---|---|---|
| `ParseRect(s string) (r Rect, err error)` | Both | Parses 4 numbers (`Min.X Min.Y Max.X Max.Y`). |
| `(*Rect).String() string` | Both | Formats `Min` and `Max`. |
| `(*Rect).ContainsPoint(p *T) bool` | Both | Inclusive point-in-rectangle test. |
| `(*Rect).Contains(other *Rect) bool` | Both | Inclusive rectangle-in-rectangle test. |
| `(*Rect).Intersects(other *Rect) bool` | `vec2` only | Inclusive AABB overlap test. |
| `NewRect(a, b *T) Rect` | `float64/vec2` only | Builds `Rect` from any two opposite corners. |
| `(*Rect).Area() float64` | `float64/vec2` only | `(Max[0]-Min[0]) * (Max[1]-Min[1])`. |
| `(*Rect).Join(other *Rect)`, `Joined(a, b *Rect) Rect` | `float64/vec2` only | Minimal bounding rectangle containing both inputs. |

---

## `vec3` (`float64/vec3`)

Import: `"github.com/ungerik/go3d/vec3"` (or `"github.com/ungerik/go3d/float64/vec3"`).

### Types and Package Variables

| Symbol | Type | Value / Description |
|---|---|---|
| `T` | `[3]float32` | 3D vector `{x, y, z}` (`[3]float64` in `float64/vec3`) |
| `Box` | `struct { Min, Max T }` | Axis-aligned 3D bounding box |
| `Zero`, `UnitX`, `UnitY`, `UnitZ`, `UnitXYZ` | `T` | Standard basis and zero vectors |
| `Red`, `Green`, `Blue`, `Black`, `White` | `T` | RGB color constants (`{1,0,0}`, ..., `{1,1,1}`) |
| `MinVal`, `MaxVal` | `T` | Extreme finite coordinate vectors |
| `MaxBox` | `Box` | `Box{MinVal, MaxVal}` |
| `Epsilon` | `float32` / `float64` | `1e-8` (`float32`), `1e-14` (`float64`) |

### `vec3.T` Functions and Methods

Same core set as `vec2.T` (with `Rows() == 3`, `Size() == 3`), plus:

| Signature | Behavior |
|---|---|
| `Distance(a, b *T) F`, `SquareDistance(a, b *T) F` | Euclidean distance / squared distance between `a` and `b`. |
| `Cross(a, b *T) T` | Right-handed 3D cross product `a × b` (`UnitX × UnitY == UnitZ`). |
| `Sinus(a, b *T) F` | Unsigned sine `\|a × b\| / (\|a\|\|b\|)` in `[0, 1]`. Rescales very long vectors to avoid overflow; returns `0` if `\|a\|²*\|b\|² < 1e-10` (`1e-20` in `float64`, after rescaling if applied). |
| `Cosine(a, b *T) F`, `Angle(a, b *T) F` | Cosine in `[-1, 1]` (with the same rescaling and zero cutoff as `Sinus`) and angle in `[0, π]` radians via `Atan2`, also accurate near `0` and `π` (absolute error of a few rounding errors: below `1e-6` in `float32`, `1e-14` in `float64`; `π/2` below the cutoff). |
| `(*T).Normal() T` | Returns a unit vector orthogonal to `vec`. Falls back to `UnitX` if `vec` is zero or parallel to `UnitZ`. |

*(3D rotations live in [`mat3`/`mat4`](#mat3-float64mat3) and [`quaternion`](./reference-quaternions-and-curves.md#quaternion-float64quaternion), not on `vec3.T`.)*

### `vec3.Box` Functions and Methods

| Signature | Behavior |
|---|---|
| `ParseBox(s string) (r Box, err error)` | Parses 6 numbers (`Min` then `Max`). |
| `(*Box).String() string` | Formats `Min` and `Max`. |
| `(*Box).ContainsPoint(p *T) bool` | Inclusive point-in-box test. |
| `(*Box).Center() T` | Overflow-safe midpoint `Min*0.5 + Max*0.5`. |
| `(*Box).Diagonal() T` | Extent vector `Max - Min`. |
| `(*Box).Intersects(other *Box) bool` | Exact, overflow-safe inclusive AABB overlap test. |
| `(*Box).Join(other *Box)`, `Joined(a, b *Box) Box` | Expands in-place / returns minimal bounding box containing both boxes. |

---

## `vec4` (`float64/vec4`)

Import: `"github.com/ungerik/go3d/vec4"` (or `"github.com/ungerik/go3d/float64/vec4"`).

`vec4.T` (`[4]float32` / `[4]float64`) represents **homogeneous 3D points** `{x, y, z, w}`: methods like `Length`, `Normalize`, `Dot`, `Cross`, `Angle`, `Add`, and `Sub` operate in homogeneous 3D coordinates (dividing by `w`), while `Dot4`, `Scale`, `Invert`, `Clamp`, and `Interpolate` operate on all 4 raw components.

> **Warning:** Do not call `Length`, `Normalize`, `Dot`, `Cross`, `Angle`, or `DivideByW` on a vector with `w == 0` (such as `vec4.Zero` or a direction vector `{x, y, z, 0}`), because dividing by `w` produces `Inf`/`NaN`. Use `Dot4` or convert to `vec3.T` instead.

### Types and Package Variables

- `type T [4]F`
- `type ShuffleMask int` with 512 constants covering all 256 `{X,Y,Z,W}^4` (`XXXX`..`WWWW`) and 256 `{R,G,B,A}^4` (`RRRR`..`AAAA`) permutations.
- Package vars: `Zero`, `UnitXW`, `UnitYW`, `UnitZW`, `UnitW`, `UnitXYZW`, `Red`, `Green`, `Blue`, `Black`, `White`, `MinVal`, `MaxVal`.

### `vec4.T` Functions and Methods

| Signature | Behavior |
|---|---|
| `From(other generic.T) T`, `FromVec3(other *vec3.T) T` | Converts from `generic.T` or `{v[0], v[1], v[2], 1}`. |
| `Parse(s string) (r T, err error)`, `(*T).String() string` | Space-separated 4-element parse/format. |
| `(*T).Shuffle(mask ShuffleMask) *T`, `(*T).Shuffled(mask ShuffleMask) T` | Reorders components using a `ShuffleMask` constant (e.g. `vec4.ZYXW`). |
| `(*T).DivideByW() *T`, `(*T).DividedByW() T` | Divides `x, y, z` by `w` and sets `w = 1`. |
| `(*T).Vec3() vec3.T`, `(*T).Vec3DividedByW() vec3.T` | Extracts `{x, y, z}` directly or `{x/w, y/w, z/w}`. |
| `(*T).AssignVec3(v *vec3.T) *T` | Sets `{v[0], v[1], v[2], 1}`. |
| `(*T).Add(v *T) *T`, `(*T).Sub(v *T) *T` | Homogeneous add/sub: keeps common `w` when `vec[3] == v[3]`, otherwise divides both by `w` and sets `w = 1`. |
| `Add(a, b *T) T`, `Sub(a, b *T) T` | Package-level homogeneous add/sub with the same `w` semantics. |
| `Dot(a, b *T) F`, `Dot4(a, b *T) F` | 3D dot product after dividing by `w` (`Dot`) vs raw 4D dot product (`Dot4`). |
| `Cross(a, b *T) T` | 3D cross product after dividing by `w`, returned with `w = 1`. |
| `Angle(a, b *T) F` | Angle in `[0, π]` radians between `a.Vec3DividedByW()` and `b.Vec3DividedByW()`, also accurate near `0` and `π` (absolute error of a few rounding errors: below `1e-6` in `float32`, `1e-14` in `float64`). Returns `0` if either length is `0`. |
| `(*T).Length() F`, `(*T).LengthSqr() F` | Length / squared length of `Vec3DividedByW()`. |
| `(*T).Normalize() *T`, `(*T).Normalized() T`, `(*T).Normal() T` | Divides by `w` and normalizes 3D part (`Normalize`/`Normalized`); `Normal()` returns orthogonal vector to raw `Vec3()` with `w = 1`. |
| `(*T).Scale(f F) *T`, `(*T).Scaled(f F) T` | Scales all 4 components by `f`. |
| `(*T).Invert() *T` (`vec4`) / `(*T).Invert()` (`float64/vec4`), `(*T).Inverted() T` | Negates all 4 components. *(Note signature drift: `float64/vec4`'s `Invert()` has no return value.)* |
| `(*T).Clamp(min, max *T) *T`, `(*T).Clamped(min, max *T) T`, `(*T).Clamp01() *T`, `(*T).Clamped01() T` | Component-wise clamp on all 4 elements. |
| `Interpolate(a, b *T, t F) T` | Linear interpolation across all 4 components. |

---

## Matrix Layout Convention (`mat2`, `mat3`, `mat4`)

All matrix types are **column-major** (`mat[col][row]`), matching OpenGL:

- `mat2.T` is `[2]vec2.T` (16 bytes in `float32`, 32 bytes in `float64`).
- `mat3.T` is `[3]vec3.T` (36 bytes in `float32`, 72 bytes in `float64`).
- `mat4.T` is `[4]vec4.T` (64 bytes in `float32`, 128 bytes in `float64`).
- Every matrix package provides `Zero` and `Ident` package variables, `From(other generic.T) T`, `Parse(s string) (T, error)`, and `(*T).String() string`.
- `Array() *[N]F` and `Slice() []F` return contiguous column-major views:
  - Default build (`!netgo`, `*_unsafe.go`): zero-copy view aliasing `mat`'s memory via `unsafe.Pointer`.
  - Pure-Go build (`-tags netgo`, `*_safe.go`): allocates and returns a copy.

---

## `mat2` (`float64/mat2`)

Import: `"github.com/ungerik/go3d/mat2"` (or `"github.com/ungerik/go3d/float64/mat2"`). Full parity between `float32` and `float64`.

| Method on `*T` | Behavior |
|---|---|
| `Rows() int`, `Cols() int`, `Size() int`, `Array() *[4]F`, `Slice() []F`, `Get(col, row int) F` | Metadata and column-major accessors. |
| `IsZero() bool`, `IsZeroEps(epsilon F) bool`, `PracticallyEquals(m *T, allowedDelta F) bool` | Zero and tolerance comparisons. |
| `Scale(f F) *T`, `Scaled(f F) T` | Multiplies **diagonal** elements `[0][0], [1][1]` by `f`. |
| `Scaling() vec2.T`, `SetScaling(s *vec2.T) *T` | Gets/sets diagonal elements `[0][0], [1][1]`. |
| `Trace() F`, `Determinant() F` | `m[0][0]+m[1][1]` and `m[0][0]*m[1][1] - m[1][0]*m[0][1]`. |
| `AssignMul(a, b *T) *T` | Computes `a * b` into `mat` (safe when `mat == a` or `mat == b`). |
| `MulVec2(v *vec2.T) vec2.T`, `TransformVec2(v *vec2.T)` | Computes `mat * v` (copy / in-place). |
| `Transpose() *T`, `Transposed() T` | Swaps `m[0][1]` and `m[1][0]`. |
| `Invert() (*T, error)`, `Inverted() (T, error)` | Inverts matrix; returns `nil, err` (or uninverted copy + `err`) if `Determinant() == 0`. |

---

## `mat3` (`float64/mat3`)

Import: `"github.com/ungerik/go3d/mat3"` (or `"github.com/ungerik/go3d/float64/mat3"`). Full parity between `float32` and `float64`.

| Method on `*T` | Behavior |
|---|---|
| `Rows() int`, `Cols() int`, `Size() int`, `Array() *[9]F`, `Slice() []F`, `Get(col, row int) F` | Metadata and column-major accessors. |
| `IsZero() bool`, `IsZeroEps(epsilon F) bool`, `PracticallyEquals(m *T, allowedDelta F) bool` | Zero and tolerance comparisons. |
| `Scale(f F) *T`, `Scaled(f F) T`, `ScaleVec2(s *vec2.T) *T` | Multiplies diagonal elements (`[0][0],[1][1]` for `Scale`/`ScaleVec2`). |
| `Scaling() vec3.T`, `SetScaling(s *vec3.T) *T` | Gets/sets all 3 diagonal elements. |
| `Mul(f F) *T`, `Muled(f F) T` | Multiplies **all 9** elements by `f`. |
| `SetTranslation(v *vec2.T) *T`, `Translate(v *vec2.T) *T`, `TranslateX(dx F) *T`, `TranslateY(dy F) *T` | Sets or adds to 2D homogeneous translation column `mat[2][0..1]`. |
| `AssignMul(a, b *T) *T` | Computes `a * b` into `mat` (aliasing-safe). |
| `AssignMat2x2(m *mat2.T) *T` | Embeds `m` in upper-left 2×2 (preserving column-major order) with `mat[2][2] = 1`. |
| `MulVec3(v *vec3.T) vec3.T`, `TransformVec3(v *vec3.T)` | Computes `mat * v` (copy / in-place). |
| `AssignXRotation(angle F) *T`, `AssignYRotation(angle F) *T`, `AssignZRotation(angle F) *T` | Right-handed counter-clockwise axis rotation matrices (radians). |
| `AssignEulerRotation(yHead, xPitch, zRoll F) *T`, `ExtractEulerAngles() (yHead, xPitch, zRoll F)` | Intrinsic Y-X-Z Euler rotation (`Rz * Rx * Ry`) and extraction (clamps `sin(xPitch)` to `[-1, 1]`). |
| `AssignQuaternion(q *quaternion.T) *T`, `Quaternion() quaternion.T` | Converts unit quaternion to/from 3×3 rotation matrix (Shepperd's method). |
| `AssignCoordinateSystem(x, y, z *vec3.T) *T` | Sets rows to `x, y, z` (world-to-local change-of-basis matrix). |
| `Trace() F`, `Determinant() F`, `IsReflective() bool` | Trace, 3×3 determinant, and `Determinant() < 0`. |
| `Transpose() *T`, `Transposed() T` | Matrix transpose (in-place / copy). |
| `Adjugate() *T`, `Adjugated() T` | Transposed cofactor matrix. |
| `Invert() (*T, error)`, `Inverted() (T, error)` | Inverts matrix; returns `nil, err` if `Determinant() == 0`. |

---

## `mat4` (`float64/mat4`)

Import: `"github.com/ungerik/go3d/mat4"` (or `"github.com/ungerik/go3d/float64/mat4"`).

> **Parity note:** `float64/mat4` currently omits 9 methods present in `mat4`: `Mul`, `Muled`, `MultMatrix`, `Determinant`, `Transposed`, `Adjugate`, `Adjugated`, `Invert`, and `Inverted`. They are marked **`[mat4 only]`** below.

| Method on `*T` | Behavior |
|---|---|
| `Rows() int`, `Cols() int`, `Size() int`, `Array() *[16]F`, `Slice() []F`, `Get(col, row int) F` | Metadata and column-major accessors. |
| `IsZero() bool`, `IsZeroEps(epsilon F) bool` | Exact / tolerance zero checks. |
| `Scale(f F) *T`, `Scaled(f F) T`, `ScaleVec3(s *vec3.T) *T` | Multiplies upper-left 3×3 diagonal `[0][0], [1][1], [2][2]`. |
| `Scaling() vec4.T`, `SetScaling(s *vec4.T) *T` | Gets/sets all 4 diagonal elements. |
| `Mul(f F) *T`, `Muled(f F) T` **`[mat4 only]`** | Multiplies all 16 elements by `f`. |
| `MultMatrix(m *T) *T` **`[mat4 only]`** | In-place `mat = mat * m` (aliasing-safe). |
| `AssignMul(a, b *T) *T` | Computes `a * b` into `mat` (aliasing-safe). |
| `AssignMat2x2(m *mat2.T) *T`, `AssignMat3x3(m *mat3.T) *T` | Embeds sub-matrix in upper-left (preserving column-major order), rest identity. |
| `MulVec4(v *vec4.T) vec4.T`, `TransformVec4(v *vec4.T)` | Full 4×4 matrix-vector product `mat * v` (no perspective divide). |
| `MulVec3(v *vec3.T) vec3.T`, `TransformVec3(v *vec3.T)` | Treats `v` as `{x, y, z, 1}` and performs perspective divide by output `w`. |
| `MulVec3W(v *vec3.T, w F) vec3.T`, `TransformVec3W(v *vec3.T, w F)` | Affine transform with explicit `w` (`1` for points, `0` for directions); **no** perspective divide. |
| `SetTranslation(v *vec3.T) *T`, `Translate(v *vec3.T) *T`, `TranslateX/Y/Z(d F) *T` | Sets or adds to translation column `mat[3][0..2]`. |
| `AssignXRotation(angle F) *T`, `AssignYRotation(angle F) *T`, `AssignZRotation(angle F) *T` | Right-handed CCW axis rotations in upper-left 3×3, rest identity. |
| `AssignEulerRotation(yHead, xPitch, zRoll F) *T`, `ExtractEulerAngles() (yHead, xPitch, zRoll F)` | Intrinsic Y-X-Z Euler rotation (`Rz * Rx * Ry`) and extraction. |
| `AssignQuaternion(q *quaternion.T) *T`, `Quaternion() quaternion.T` | Converts unit quaternion to/from upper-left 3×3 rotation. |
| `AssignCoordinateSystem(x, y, z *vec3.T) *T` | Sets upper-left 3×3 rows to `x, y, z` (world-to-local basis), rest identity. |
| `AssignPerspective(fovy, aspect, znear, zfar F) *T` | OpenGL symmetric perspective projection (`fovy` in radians, camera looks down `-Z`, NDC `z ∈ [-1, 1]`). |
| `AssignFrustum(left, right, bottom, top, znear, zfar F) *T` | OpenGL asymmetric frustum projection. |
| `AssignOrthogonalProjection(left, right, bottom, top, znear, zfar F) *T` | OpenGL orthographic projection. |
| `Trace() F`, `Trace3() F` | 4×4 trace / upper-left 3×3 trace. |
| `Determinant3x3() F`, `IsReflective() bool` | Upper-left 3×3 determinant and `Determinant3x3() < 0`. |
| `Determinant() F` **`[mat4 only]`** | Full 4×4 determinant. |
| `Transpose() *T`, `Transpose3x3() *T`, `Transposed() T` **`[mat4 only]`** | Full 4×4 transpose / upper-left 3×3 transpose. |
| `Adjugate() *T`, `Adjugated() T` **`[mat4 only]`** | 4×4 adjugate matrix. |
| `Invert() *T`, `Inverted() T` **`[mat4 only]`** | Full 4×4 inverse (`Adjugate() / Determinant()`); does not return an error on singular matrices. |

---

## Examples

```go
package main

import (
	"fmt"

	math "github.com/chewxy/math32"
	"github.com/ungerik/go3d/mat4"
	"github.com/ungerik/go3d/vec3"
)

func main() {
	var rot, proj, mvp mat4.T
	rot.AssignYRotation(math.Pi / 2)
	rot.SetTranslation(&vec3.T{0, 0, -5})
	proj.AssignPerspective(math.Pi/4, 16.0/9.0, 0.1, 100.0)
	mvp.AssignMul(&proj, &rot)

	p := vec3.T{1, 0, 0}
	ndc := mvp.MulVec3(&p) // perspective-divided NDC coordinates
	fmt.Println(ndc)
}
```

## Related

- [Quaternions and Curves Reference](./reference-quaternions-and-curves.md)
- [Design and Mathematical Conventions](./explanation-design-and-conventions.md)
- [How to Build 3D Transforms, Rotations, and Curves](./howto-transforms-and-curves.md)
- [Getting Started Tutorial](./tutorial-getting-started.md)
