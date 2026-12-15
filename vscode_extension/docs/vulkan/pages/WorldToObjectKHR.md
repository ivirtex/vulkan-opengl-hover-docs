[**WorldToObjectKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/WorldToObjectKHR.html) — Transformation matrix from world to object space

## Description

`WorldToObjectKHR`

A variable decorated with the `WorldToObjectKHR` decoration will contain the current world-to-object transformation matrix, which is determined by the instance of the current intersection.

### Valid Usage

- The `WorldToObjectKHR` decoration **must** be used only within the `IntersectionKHR`, `AnyHitKHR`, or `ClosestHitKHR` `Execution` `Model`
- The variable decorated with `WorldToObjectKHR` **must** be declared using the `Input` `Storage` `Class`
- The variable decorated with `WorldToObjectKHR` **must** be declared as a matrix with four columns of three-component vectors of 32-bit floating-point values
