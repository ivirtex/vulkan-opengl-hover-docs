[**RayTminKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/RayTminKHR.html) — Minimum T value of a ray

## Description

`RayTminKHR`

A variable decorated with the `RayTminKHR` decoration will contain the parametric tmin value of the ray being processed. The value is independent of the space in which the ray origin and direction exist. The value is the parameter passed into the [pipeline trace ray](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#glossary-pipeline-trace-ray) instruction.

The tmin value remains constant for the duration of the ray query.

### Valid Usage

- The `RayTminKHR` decoration **must** be used only within the `IntersectionKHR`, `AnyHitKHR`, `ClosestHitKHR`, or `MissKHR` `Execution` `Model`
- The variable decorated with `RayTminKHR` **must** be declared using the `Input` `Storage` `Class`
- The variable decorated with `RayTminKHR` **must** be declared as a scalar 32-bit floating-point value
