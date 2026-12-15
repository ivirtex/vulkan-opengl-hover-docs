[**ObjectToWorldKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/ObjectToWorldKHR.html) — Transformation matrix from object to world space

## Description

`ObjectToWorldKHR`

A variable decorated with the `ObjectToWorldKHR` decoration will contain the current object-to-world transformation matrix, which is determined by the instance of the current intersection.

### Valid Usage

- The `ObjectToWorldKHR` decoration **must** be used only within the `IntersectionKHR`, `AnyHitKHR`, or `ClosestHitKHR` `Execution` `Model`
- The variable decorated with `ObjectToWorldKHR` **must** be declared using the `Input` `Storage` `Class`
- The variable decorated with `ObjectToWorldKHR` **must** be declared as a matrix with four columns of three-component vectors of 32-bit floating-point values
