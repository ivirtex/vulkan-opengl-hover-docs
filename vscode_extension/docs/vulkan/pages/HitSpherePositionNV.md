[**HitSpherePositionNV**](https://docs.vulkan.org/refpages/latest/refpages/source/HitSpherePositionNV.html) — Contains the position of the hit sphere

## Description

`HitSpherePositionNV`

A variable decorated with the `HitSpherePositionNV` decoration will contain the position of the sphere primitive intersected by the current ray.

### Valid Usage

- The `HitSpherePositionNV` decoration **must** be used only within the `AnyHitKHR`, or `ClosestHitKHR` `Execution` `Model`
- The variable decorated with `HitSpherePositionNV` **must** be declared using the `Input` `Storage` `Class`
- The variable decorated with `HitSpherePositionNV` **must** be declared as a three-component vector of 32-bit floating-point values
