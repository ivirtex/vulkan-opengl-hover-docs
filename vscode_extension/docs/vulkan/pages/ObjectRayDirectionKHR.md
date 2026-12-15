[**ObjectRayDirectionKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/ObjectRayDirectionKHR.html) — Ray direction in object space

## Description

`ObjectRayDirectionKHR`

A variable decorated with the `ObjectRayDirectionKHR` decoration will specify the direction of the ray being processed, in object space.

### Valid Usage

- The `ObjectRayDirectionKHR` decoration **must** be used only within the `IntersectionKHR`, `AnyHitKHR`, or `ClosestHitKHR` `Execution` `Model`
- The variable decorated with `ObjectRayDirectionKHR` **must** be declared using the `Input` `Storage` `Class`
- The variable decorated with `ObjectRayDirectionKHR` **must** be declared as a three-component vector of 32-bit floating-point values
