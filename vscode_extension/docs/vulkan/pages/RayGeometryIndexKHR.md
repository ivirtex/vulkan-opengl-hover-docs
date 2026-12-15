[**RayGeometryIndexKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/RayGeometryIndexKHR.html) — Geometry index in a ray shader

## Description

`RayGeometryIndexKHR`

A variable decorated with the `RayGeometryIndexKHR` decoration will contain the [geometry index](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#acceleration-structure-geometry-index) for the acceleration structure geometry currently being shaded.

### Valid Usage

- The `RayGeometryIndexKHR` decoration **must** be used only within the `IntersectionKHR`, `AnyHitKHR`, or `ClosestHitKHR` `Execution` `Model`
- The variable decorated with `RayGeometryIndexKHR` **must** be declared using the `Input` `Storage` `Class`
- The variable decorated with `RayGeometryIndexKHR` **must** be declared as a scalar 32-bit integer value
