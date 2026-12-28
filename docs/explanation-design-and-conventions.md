# Design and Mathematical Conventions

`go3d` is built for graphics engines, simulations, and geometry pipelines where millions of vector and matrix operations run every frame. Several of its API choices look unusual compared to idiomatic general-purpose Go libraries because they optimize for CPU cache locality, zero heap allocations, and direct GPU upload.

---

## Why One Package per Type (`vec3.T`, `mat4.T`)

### The problem

Putting `Vec2`, `Vec3`, `Vec4`, `Mat2`, `Mat3`, `Mat4`, and `Quaternion` into a single package forces prefixes onto every helper (`Vec3Dot`, `Vec3Cross`, `Vec2Cross`, `Mat4Ident`, `Vec3UnitX`). That clutters call sites and prevents consistent naming across dimensions.

### The approach

Each mathematical type lives in its own sub-package and is named `T`:

```
github.com/ungerik/go3d/
├── vec2, vec3, vec4         (float32 vectors, Rect, Box)
├── mat2, mat3, mat4         (float32 column-major matrices)
├── quaternion               (float32 unit quaternions)
├── bezier2, qbezier2        (float32 2D Bezier curves)
├── hermit2, hermit3         (float32 2D/3D Hermite splines)
├── generic                  (float32 common interface)
└── float64/                 (float64 mirror of all packages above)
```

This keeps package-level helpers short and uniform: `vec3.Dot`, `vec3.Cross`, `vec3.UnitX`, `mat4.Ident`, `quaternion.Slerp`.

### Trade-offs

- **Gained:** Short, readable math expressions and clean separation between `float32` and `float64` (switching precision is an import-path change).
- **Given up:** More import lines at the top of a file, and a historical naming quirk where `hermit3` declares `package hermit` rather than `package hermit3`.

---

## Value Types, Pointer Arguments, and Tense Conventions

### The problem

In Go, passing a `mat4.T` (64 bytes in `float32`, 128 bytes in `float64`) by value copies the entire struct on every call, while allocating return values on the heap creates GC pressure in tight render loops.

### The approach

1. **Fixed-size array value types**: `vec3.T` is `[3]float32` (12 bytes), `mat4.T` is `[4]vec4.T` (64 bytes — one CPU cache line). Structs stay inline in slices and on the stack.
2. **Pointer receivers and pointer arguments**: Functions take `*T` (e.g. `vec3.Dot(&a, &b)`) to avoid copying structs into registers/stack frames.
3. **Verb tense distinguishes mutation from copying**:
   - **Present tense** mutates the receiver in-place and returns `*T` for chaining: `v.Add(&other).Scale(2)`.
   - **Past tense** returns a new value copy without mutating the receiver: `v1 := v.Added(&other); v2 := v1.Scaled(2)`.

### Trade-offs

- **Gained:** Zero heap allocations in hot loops, predictable stack layout, and fluent chaining.
- **Given up:** You cannot pass a function return value directly to a `*T` parameter without binding it to a local variable first, and package globals (`vec3.UnitX`, `mat4.Ident`) are mutable `var`s — never call a present-tense mutating method directly on `mat4.Ident` or `vec3.UnitX`!

---

## Column-Major Matrices and Right-Handed Coordinates

### The problem

Graphics APIs disagree on matrix memory layout (OpenGL uses column-major; DirectX uses row-major) and handedness. Mixing them silently transposes transforms or mirrors scenes.

### The approach

`go3d` follows **OpenGL right-handed conventions** throughout:

```
Column-major storage: mat[col][row]

    col 0    col 1    col 2    col 3
  [ m[0][0]  m[1][0]  m[2][0]  m[3][0] ]  row 0   (tx = m[3][0])
  [ m[0][1]  m[1][1]  m[2][1]  m[3][1] ]  row 1   (ty = m[3][1])
  [ m[0][2]  m[1][2]  m[2][2]  m[3][2] ]  row 2   (tz = m[3][2])
  [ m[0][3]  m[1][3]  m[2][3]  m[3][3] ]  row 3
```

- **Memory layout**: `mat[0]` is column 0, `mat[1]` is column 1, etc. A `mat4.T` can be uploaded directly to OpenGL via `mat.Slice()` without transposing. For row-major APIs (DirectX), call `mat.Transpose()` or `mat.Transposed()`.
- **Multiplication order**: Column vectors multiply on the right (`v' = P * V * M * v`). In `AssignMul(&a, &b)`, `b` is applied first, then `a`.
- **Right-handed axes**: `X × Y = Z`, `Y × Z = X`, `Z × X = Y`. Positive rotation angles follow the right-hand rule (counter-clockwise when looking down the positive axis toward the origin).
- **Camera & OpenGL NDC**: `AssignPerspective`, `AssignFrustum`, and `AssignOrthogonalProjection` assume the camera looks down `-Z`, mapping `z = -znear` to NDC `z = -1` and `z = -zfar` to NDC `z = +1`.

### Why `Scale` and `Translate` behave the way they do

- `mat4.Scale` / `ScaleVec3` multiply only the **diagonal** elements `[0][0], [1][1], [2][2]`. They do **not** perform full matrix multiplication `M * S` — on an already rotated matrix, mutating only the diagonal shears the basis. Compose separate scale, rotation, and translation matrices with `AssignMul` when combining transforms.
- `mat4.Translate` adds directly to the translation column `mat[3][0..2]`, equivalent to world-space translation `T * M` (assuming an affine bottom row `[0, 0, 0, 1]`).
- `AssignCoordinateSystem(x, y, z)` places `x, y, z` into the **rows** of the matrix, forming the world-to-local (view) change-of-basis matrix `(dot(x,v), dot(y,v), dot(z,v))`.

### Trade-offs

- **Gained:** Direct zero-copy GPU upload for OpenGL/WebGL and exact alignment with GLSL math.
- **Given up:** Callers targeting Vulkan/Metal (NDC `z ∈ [0, 1]`) or DirectX (left-handed, row-major) must adjust projection depth range or transpose.

---

## Homogeneous `vec4.T` Semantics

### The problem

4D vectors in 3D graphics are used both as raw 4-tuples (RGBA colors, clip-space coordinates) and as homogeneous 3D points `{x, y, z, w}` representing `(x/w, y/w, z/w)`.

### The approach

`vec4` treats `T` primarily as a **homogeneous 3D point**: `Length`, `Normalize`, `Dot`, `Cross`, `Angle`, `Add`, and `Sub` divide by `w` when needed. Raw 4-component operations are explicitly separate (`Dot4`, `Scale`, `Invert`, `Clamp`, `Interpolate`).

### Trade-offs

- **Gained:** Projective points behave mathematically consistently even after perspective transforms where `w != 1`.
- **Given up:** Direction vectors with `w = 0` (including `vec4.Zero`) divide by zero if passed to `Length`, `Dot`, `Cross`, or `Angle`. Keep directions in `vec3.T` and use `mat4.MulVec3W(&dir, 0)` when transforming them.

---

## Dual Precision (`float32` + `math32` vs `float64`) and `unsafe` Slice Views

- **Why `github.com/chewxy/math32`:** Go's standard `math` package only operates on `float64`. Converting back and forth for `float32` trigonometry adds overhead; `math32` computes directly in `float32`. Square roots are the exception: `internal/float32math.Sqrt` wraps the standard `math.Sqrt`, because the compiler replaces that conversion with a single inlined `float32` instruction on most CPUs.
- **Why `*_unsafe.go` vs `*_safe.go`:** Under default builds (`!netgo`), `mat2/mat3/mat4.Array()` and `Slice()` cast `unsafe.Pointer(mat)` to `*[N]F` with zero allocations. Passing `-tags netgo` selects `*_safe.go`, which allocates a safe copy for restricted environments (such as App Engine / pure-Go sandboxes).

## Related

- [Vectors, Matrices, and Generic Interfaces Reference](./reference-vectors-and-matrices.md)
- [Quaternions and Curves Reference](./reference-quaternions-and-curves.md)
- [How to Build 3D Transforms, Rotations, and Curves](./howto-transforms-and-curves.md)
- [Getting Started Tutorial](./tutorial-getting-started.md)
