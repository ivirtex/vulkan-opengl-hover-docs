[**BaryCoordNoPerspKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/BaryCoordNoPerspKHR.html) — Barycentric coordinates of a fragment in screen-space

## Description

`BaryCoordNoPerspKHR`

The `BaryCoordNoPerspKHR` decoration **can** be used to decorate a fragment shader input variable. This variable will contain a three-component floating-point vector with barycentric weights that indicate the location of the fragment relative to the screen-space locations of vertices of its primitive, obtained using linear interpolation.

### Valid Usage

- The `BaryCoordNoPerspKHR` decoration **must** be used only within the `Fragment` `Execution` `Model`
- The variable decorated with `BaryCoordNoPerspKHR` **must** be declared using the `Input` `Storage` `Class`
- The variable decorated with `BaryCoordNoPerspKHR` **must** be declared as a three-component vector of 32-bit floating-point values
