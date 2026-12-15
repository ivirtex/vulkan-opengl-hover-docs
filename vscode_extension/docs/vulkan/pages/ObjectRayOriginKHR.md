[**ObjectRayOriginKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/ObjectRayOriginKHR.html) — Ray origin in object space

## Description

`ObjectRayOriginKHR`

A variable decorated with the `ObjectRayOriginKHR` decoration will specify the origin of the ray being processed, in object space.

### Valid Usage

- The `ObjectRayOriginKHR` decoration **must** be used only within the `IntersectionKHR`, `AnyHitKHR`, or `ClosestHitKHR` `Execution` `Model`
- The variable decorated with `ObjectRayOriginKHR` **must** be declared using the `Input` `Storage` `Class`
- The variable decorated with `ObjectRayOriginKHR` **must** be declared as a three-component vector of 32-bit floating-point values
