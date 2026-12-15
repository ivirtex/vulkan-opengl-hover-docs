[**BaryCoordNoPerspCentroidAMD**](https://docs.vulkan.org/refpages/latest/refpages/source/BaryCoordNoPerspCentroidAMD.html) — Barycentric coordinates of a fragment centroid in screen-space

## Description

`BaryCoordNoPerspCentroidAMD`

The `BaryCoordNoPerspCentroidAMD` decoration **can** be used to decorate a fragment shader input variable. This variable will contain the (I,J) pair of the barycentric coordinates corresponding to the fragment evaluated using linear interpolation at the centroid. The K coordinate of the barycentric coordinates **can** be derived given the identity I + J + K = 1.0.

### Valid Usage

- The `BaryCoordNoPerspCentroidAMD` decoration **must** be used only within the `Fragment` `Execution` `Model`
- The variable decorated with `BaryCoordNoPerspCentroidAMD` **must** be declared using the `Input` `Storage` `Class`
- The variable decorated with `BaryCoordNoPerspCentroidAMD` **must** be declared as a three-component vector of 32-bit floating-point values
