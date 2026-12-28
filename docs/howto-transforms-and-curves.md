# How to Build 3D Transforms, Rotations, and Curves

Task-oriented recipes for the most common `go3d` workflows: Model-View-Projection pipelines, camera view matrices, quaternion rotations and Slerp, and curve evaluation.

## Prerequisites

- Go 1.23+
- `go get github.com/ungerik/go3d`
- Familiarity with Go packages and basic 3D coordinates (see [Getting Started Tutorial](./tutorial-getting-started.md) if you are new to `go3d`).

---

## How to Compose a Model-View-Projection (MVP) Matrix

Compose `Model = T * R * S` using separate matrices and `AssignMul` (avoid calling `ScaleVec3` on a rotated matrix, which only multiplies diagonal elements).

1. Build the **Model** matrix from scale, rotation, and translation:

   ```go
   package main

   import (
   	"fmt"

   	math "github.com/chewxy/math32"
   	"github.com/ungerik/go3d/mat4"
   	"github.com/ungerik/go3d/quaternion"
   	"github.com/ungerik/go3d/vec3"
   	"github.com/ungerik/go3d/vec4"
   )

   func buildModel(pos vec3.T, rot quaternion.T, scale vec3.T) mat4.T {
   	s := mat4.Ident
   	s.ScaleVec3(&scale)

   	var r mat4.T
   	r.AssignQuaternion(&rot)

   	var model mat4.T
   	model.AssignMul(&r, &s) // scale first, then rotate
   	model.SetTranslation(&pos)
   	return model
   }
   ```

2. Build a right-handed OpenGL **View** matrix (`lookAt`) using `AssignCoordinateSystem` and translation:

   ```go
   func buildLookAt(eye, target, worldUp vec3.T) mat4.T {
   	// Camera looks down -Z, so +Z points from target toward eye
   	zAxis := vec3.Sub(&eye, &target)
   	zAxis.Normalize()

   	xAxis := vec3.Cross(&worldUp, &zAxis)
   	xAxis.Normalize()

   	yAxis := vec3.Cross(&zAxis, &xAxis)

   	var orient mat4.T
   	orient.AssignCoordinateSystem(&xAxis, &yAxis, &zAxis)

   	negEye := eye.Inverted()
   	trans := mat4.Ident
   	trans.SetTranslation(&negEye)

   	var view mat4.T
   	view.AssignMul(&orient, &trans) // translate by -eye, then rotate into camera basis
   	return view
   }
   ```

3. Combine **Projection**, **View**, and **Model** (`MVP = P * V * M`) and transform a vertex:

   ```go
   func main() {
   	model := buildModel(
   		vec3.T{0, 0, 0},
   		quaternion.FromYAxisAngle(math.Pi/4),
   		vec3.T{2, 2, 2},
   	)
   	view := buildLookAt(vec3.T{0, 2, 5}, vec3.Zero, vec3.UnitY)

   	var proj mat4.T
   	proj.AssignPerspective(math.Pi/4, 16.0/9.0, 0.1, 100.0)

   	var vp, mvp mat4.T
   	vp.AssignMul(&proj, &view)
   	mvp.AssignMul(&vp, &model)

   	// Option A: clip-space vec4 (for GPU / shader pipelines)
   	clip := mvp.MulVec4(&vec4.T{1, 0, 0, 1})

   	// Option B: perspective-divided NDC vec3
   	ndc := mvp.MulVec3(&vec3.T{1, 0, 0})

   	fmt.Println("Clip:", clip)
   	fmt.Println("NDC: ", ndc)
   }
   ```

### Verification

Run the program with `go run main.go`. Because the object sits at the origin in front of the camera at `(0, 2, 5)`, `ndc[0]` and `ndc[1]` should be in `[-1, 1]` and `ndc[2]` should lie strictly between `-1` (near plane) and `+1` (far plane).

### Troubleshooting

- **Object is clipped or behind the camera:** OpenGL cameras look down `-Z`. Ensure `znear > 0`, `zfar > znear`, and objects in view space have negative `z` between `-znear` and `-zfar`.
- **`mat4.Ident` behaves weirdly in later code:** Never call mutating methods (`Scale`, `SetTranslation`, `AssignMul`) directly on `mat4.Ident`. Copy it first (`m := mat4.Ident`).
- **Distorted/sheared mesh after scaling a rotated matrix:** Do not call `rotMat.ScaleVec3(&s)` on a non-diagonal matrix; build a separate scale matrix and compose with `AssignMul`.

---

## How to Interpolate Camera or Object Rotations with Quaternions

Use `quaternion.Slerp` to smoothly interpolate between two orientations along the shortest arc without gimbal lock.

1. Construct start and end orientations:

   ```go
   start := quaternion.FromYAxisAngle(0)
   end := quaternion.FromAxisAngle(&vec3.T{1, 1, 0}, math.Pi/2) // axis is normalized automatically
   ```

2. Interpolate at `t ∈ [0, 1]` and rotate a vector or convert to a matrix:

   ```go
   q := quaternion.Slerp(&start, &end, 0.5)

   dir := vec3.UnitZ
   rotated := q.RotatedVec3(&dir)

   var rotMat mat4.T
   rotMat.AssignQuaternion(&q)
   ```

3. Combine two rotations in sequence (`q2` first, then `q1`):

   ```go
   combined := quaternion.Mul(&q1, &q2)
   ```

4. Compute the shortest rotation that aligns vector `a` onto vector `b`:

   ```go
   align := quaternion.Vec3Diff(&a, &b) // works for any non-zero vector lengths
   ```

### Verification

Check `q.IsUnitQuat(1e-4)` is `true`, and `rotated.Length()` equals `dir.Length()` within floating-point tolerance.

### Troubleshooting

- **`Slerp` returns `-end` at `t = 1`:** Quaternions `q` and `-q` represent the exact same 3D rotation. When `Dot(start, end) < 0`, `Slerp` negates `end` to take the shortest arc rather than rotating the long way around.
- **Wrong rotation order:** `quaternion.Mul(&a, &b)` applies `b` first and `a` second, matching matrix multiplication `A * B * v`.

---

## How to Evaluate 2D and 3D Curves (Bézier & Hermite)

1. **2D quadratic or cubic Bézier (`qbezier2`, `bezier2`)**:

   ```go
   curve := bezier2.T{
   	P0: vec2.T{0, 0},
   	P1: vec2.T{1, 2},
   	P2: vec2.T{2, 2},
   	P3: vec2.T{3, 0},
   }
   pt := curve.Point(0.5)
   tan := curve.Tangent(0.5)
   arcLen := curve.Length(1.0) // total arc length from t=0 to t=1
   ```

2. **3D cubic Hermite spline (`hermit3`, imported as package `hermit`)**:

   ```go
   import (
   	hermit3 "github.com/ungerik/go3d/hermit3"
   	"github.com/ungerik/go3d/vec3"
   )

   spline := hermit3.T{
   	A: hermit3.PointTangent{Point: vec3.T{0, 0, 0}, Tangent: vec3.T{1, 2, 0}},
   	B: hermit3.PointTangent{Point: vec3.T{3, 0, 0}, Tangent: vec3.T{1, -2, 0}},
   }
   mid := spline.Point(0.5)
   vel := spline.Tangent(0.5)
   halfLen := spline.Length(0.5)
   ```

### Verification

Verify `spline.Point(0) == spline.A.Point`, `spline.Point(1) == spline.B.Point`, `spline.Tangent(0) == spline.A.Tangent`, and `spline.Tangent(1) == spline.B.Tangent`.

### Troubleshooting

- **Import error on `hermit3`:** `hermit3` declares `package hermit` inside its source file. Alias the import as `hermit3 "github.com/ungerik/go3d/hermit3"` (or refer to it as `hermit`).
- **Panic in `bezier2.Tangent` / `qbezier2.Tangent`:** Both functions panic when the derivative is exactly `(0, 0)` (for example, `P0 == P1` at `t = 0`). `Length` computes the derivative internally without panicking.

---

## How to Switch Between `float32` and `float64`

Replace root imports with the `float64/` prefix and swap `math32` for the standard `math` package:

```go
// float32 (graphics / games)
import (
	math "github.com/chewxy/math32"
	"github.com/ungerik/go3d/vec3"
	"github.com/ungerik/go3d/mat4"
)

// float64 (CAD / scientific computing)
import (
	"math"
	"github.com/ungerik/go3d/float64/vec3"
	"github.com/ungerik/go3d/float64/mat4"
)
```

> **Note:** Check the [Vectors and Matrices Reference](./reference-vectors-and-matrices.md#mat4-float64mat4) if you use `mat4.Invert()`, `Determinant()`, or `MultMatrix()`, which are currently only implemented in `float32` `mat4`.

## Related

- [Getting Started Tutorial](./tutorial-getting-started.md)
- [Vectors, Matrices, and Generic Interfaces Reference](./reference-vectors-and-matrices.md)
- [Quaternions and Curves Reference](./reference-quaternions-and-curves.md)
- [Design and Mathematical Conventions](./explanation-design-and-conventions.md)
