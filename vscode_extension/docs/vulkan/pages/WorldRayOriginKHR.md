[**WorldRayOriginKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/WorldRayOriginKHR.html) — Ray origin in world space

## Description

`WorldRayOriginKHR`

A variable decorated with the `WorldRayOriginKHR` decoration will specify the origin of the ray being processed, in world space. The value is the parameter passed into the [pipeline trace ray](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#glossary-pipeline-trace-ray) instruction.

### Valid Usage

- The `WorldRayOriginKHR` decoration **must** be used only within the `IntersectionKHR`, `AnyHitKHR`, `ClosestHitKHR`, or `MissKHR` `Execution` `Model`
- The variable decorated with `WorldRayOriginKHR` **must** be declared using the `Input` `Storage` `Class`
- The variable decorated with `WorldRayOriginKHR` **must** be declared as a three-component vector of 32-bit floating-point values
