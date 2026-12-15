[**HitSphereRadiusNV**](https://docs.vulkan.org/refpages/latest/refpages/source/HitSphereRadiusNV.html) — Contains the radius of the hit sphere

## Description

`HitSphereRadiusNV`

A variable decorated with the `HitSphereRadiusNV` decoration will contain the radius of the sphere primitive intersected by the current ray.

### Valid Usage

- The `HitSphereRadiusNV` decoration **must** be used only within the `AnyHitKHR`, or `ClosestHitKHR` `Execution` `Model`
- The variable decorated with `HitSphereRadiusNV` **must** be declared using the `Input` `Storage` `Class`
- The variable decorated with `HitSphereRadiusNV` **must** be declared as a scalar 32-bit floating-point value
