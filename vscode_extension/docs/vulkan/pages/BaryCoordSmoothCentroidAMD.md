[**BaryCoordSmoothCentroidAMD**](https://docs.vulkan.org/refpages/latest/refpages/source/BaryCoordSmoothCentroidAMD.html) — Barycentric coordinates of a fragment centroid

## Description

`BaryCoordSmoothCentroidAMD`

The `BaryCoordSmoothCentroidAMD` decoration **can** be used to decorate a fragment shader input variable. This variable will contain the (I,J) pair of the barycentric coordinates corresponding to the fragment evaluated using perspective interpolation at the centroid. The K coordinate of the barycentric coordinates **can** be derived given the identity I + J + K = 1.0.

### Valid Usage

- The `BaryCoordSmoothCentroidAMD` decoration **must** be used only within the `Fragment` `Execution` `Model`
- The variable decorated with `BaryCoordSmoothCentroidAMD` **must** be declared using the `Input` `Storage` `Class`
- The variable decorated with `BaryCoordSmoothCentroidAMD` **must** be declared as a two-component vector of 32-bit floating-point values
