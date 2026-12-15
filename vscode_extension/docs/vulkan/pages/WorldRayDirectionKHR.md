[**WorldRayDirectionKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/WorldRayDirectionKHR.html) — Ray direction in world space

## Description

`WorldRayDirectionKHR`

A variable decorated with the `WorldRayDirectionKHR` decoration will specify the direction of the ray being processed, in world space. The value is the parameter passed into the [pipeline trace ray](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#glossary-pipeline-trace-ray) instruction.

### Valid Usage

- The `WorldRayDirectionKHR` decoration **must** be used only within the `IntersectionKHR`, `AnyHitKHR`, `ClosestHitKHR`, or `MissKHR` `Execution` `Model`
- The variable decorated with `WorldRayDirectionKHR` **must** be declared using the `Input` `Storage` `Class`
- The variable decorated with `WorldRayDirectionKHR` **must** be declared as a three-component vector of 32-bit floating-point values
