# Getting Started with `go3d`

In this tutorial, you will build a small Go program that manipulates 3D vectors, rotates an object with quaternions, and projects a 3D point onto a 2D screen using a perspective camera. By the end, you will understand `go3d`'s package layout, in-place vs. copy method naming, and matrix multiplication order.

## What You'll Need

- Go 1.26 or newer (`go version`)
- A terminal and text editor

---

## Step 1: Create a Go Module and Install `go3d`

Create a new directory, initialize a Go module, and add `go3d` and `math32`:

```bash
mkdir go3d-tutorial && cd go3d-tutorial
go mod init example.com/go3d-tutorial
go get github.com/ungerik/go3d github.com/chewxy/math32
```

`go3d` uses `github.com/chewxy/math32` for `float32` math functions like `Pi`, `Sin`, and `Cos` without converting to `float64`.

---

## Step 2: Run Your First Vector Operations

Create `main.go` with your first vector calculations:

```go
package main

import (
	"fmt"

	"github.com/ungerik/go3d/vec3"
)

func main() {
	// Every type is named T in its own package.
	pos := vec3.T{1, 2, 3}
	offset := vec3.UnitX // {1, 0, 0}

	// Past tense returns a new copy without modifying pos.
	shifted := pos.Added(&offset)

	// Present tense modifies in-place and returns *T for chaining.
	pos.Add(&offset).Scale(2)

	fmt.Println("shifted (copy):   ", shifted)
	fmt.Println("pos (in-place):   ", pos)
	fmt.Println("distance:         ", vec3.Distance(&shifted, &pos))
}
```

Run it:

```bash
go run main.go
```

Expected output:

```text
shifted (copy):    [2 2 3]
pos (in-place):    [4 4 6]
distance:          4.1231055
```

Notice two core `go3d` habits already in action:
- **Pointer arguments**: `pos.Add(&offset)` and `vec3.Distance(&shifted, &pos)` take `*vec3.T` to avoid copying.
- **Present vs. past tense**: `Added` kept `pos` intact, while `Add` and `Scale` mutated `pos` in-place.

---

## Step 3: Rotate a Vector with a Quaternion

Replace `main.go` to rotate a point 90° counter-clockwise around the Y axis (right-hand rule):

```go
package main

import (
	"fmt"

	math "github.com/chewxy/math32"
	"github.com/ungerik/go3d/quaternion"
	"github.com/ungerik/go3d/vec3"
)

func main() {
	point := vec3.T{1, 0, 0} // along +X

	// 90° CCW around +Y maps +X to -Z (right-handed coordinates)
	q := quaternion.FromYAxisAngle(math.Pi / 2)
	rotated := q.RotatedVec3(&point)

	fmt.Printf("original: %v\n", point)
	fmt.Printf("rotated:  [%.3f %.3f %.3f]\n", rotated[0], rotated[1], rotated[2])
}
```

Run it:

```bash
go run main.go
```

Expected output:

```text
original: [1 0 0]
rotated:  [-0.000 0.000 -1.000]
```

---

## Step 4: Project a 3D Point Through a Perspective Camera

Now combine a model transform (rotation + translation) with an OpenGL perspective projection matrix. Update `main.go`:

```go
package main

import (
	"fmt"

	math "github.com/chewxy/math32"
	"github.com/ungerik/go3d/mat4"
	"github.com/ungerik/go3d/quaternion"
	"github.com/ungerik/go3d/vec3"
)

func main() {
	// 1. Place an object 5 units in front of the camera (along -Z) and rotate it 45° around Y.
	q := quaternion.FromYAxisAngle(math.Pi / 4)
	var model mat4.T
	model.AssignQuaternion(&q)
	model.SetTranslation(&vec3.T{0, 0, -5})

	// 2. Build a 45° vertical FOV perspective projection (16:9 aspect, near=0.1, far=100).
	var proj mat4.T
	proj.AssignPerspective(math.Pi/4, 16.0/9.0, 0.1, 100.0)

	// 3. Multiply P * M (right-to-left: model applies first, then projection).
	var mvp mat4.T
	mvp.AssignMul(&proj, &model)

	// 4. Transform a local vertex into Normalized Device Coordinates (NDC in [-1, 1]).
	vertex := vec3.T{1, 0.5, 0}
	ndc := mvp.MulVec3(&vertex) // performs perspective divide by w

	fmt.Printf("local vertex: %v\n", vertex)
	fmt.Printf("screen NDC:   [%.3f %.3f %.3f]\n", ndc[0], ndc[1], ndc[2])
}
```

Run it:

```bash
go run main.go
```

Expected output:

```text
local vertex: [1 0.5 0]
screen NDC:   [0.168 0.212 0.967]
```

Because `ndc` is inside `[-1, 1]` on all three axes, the vertex is visible on screen, slightly to the right (`+0.168`) and above center (`+0.212`), well within the near-to-far depth range (`-1` to `+1`).

---

## What You Built

You built a working 3D math pipeline that:
- Uses `vec3.T` with both immutable (past-tense) and zero-allocation in-place (present-tense) methods.
- Rotates 3D points using right-handed `quaternion.T` rotations.
- Composes a column-major `mat4.T` transform and projects a 3D vertex into OpenGL Normalized Device Coordinates.

### Next Steps

- **Task recipes:** [How to Build 3D Transforms, Rotations, and Curves](./howto-transforms-and-curves.md) (including building a camera `lookAt` view matrix, Slerp interpolation, and Bézier/Hermite splines).
- **Complete API reference:** [Vectors and Matrices](./reference-vectors-and-matrices.md) and [Quaternions and Curves](./reference-quaternions-and-curves.md).
- **Architecture & trade-offs:** [Design and Mathematical Conventions](./explanation-design-and-conventions.md).
