[**BaryCoordNoPerspAMD**](https://docs.vulkan.org/refpages/latest/refpages/source/BaryCoordNoPerspAMD.html) — Barycentric coordinates of a fragment center in screen-space

## Description

`BaryCoordNoPerspAMD`

The `BaryCoordNoPerspAMD` decoration **can** be used to decorate a fragment shader input variable. This variable will contain the (I,J) pair of the barycentric coordinates corresponding to the fragment evaluated using linear interpolation at the fragment’s center. The K coordinate of the barycentric coordinates **can** be derived given the identity I + J + K = 1.0.

### Valid Usage

- The `BaryCoordNoPerspAMD` decoration **must** be used only within the `Fragment` `Execution` `Model`
- The variable decorated with `BaryCoordNoPerspAMD` **must** be declared using the `Input` `Storage` `Class`
- The variable decorated with `BaryCoordNoPerspAMD` **must** be declared as a two-component vector of 32-bit floating-point values
