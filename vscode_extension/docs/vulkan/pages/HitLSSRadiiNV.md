[**HitLSSRadiiNV**](https://docs.vulkan.org/refpages/latest/refpages/source/HitLSSRadiiNV.html) — Contains the radii of the hit LSS primitive

## Description

`HitLSSRadiiNV`

A variable decorated with the `HitLSSRadiiNV` decoration will contain the radii of the LSS primitive intersected by the current ray.

### Valid Usage

- The `HitLSSRadiiNV` decoration **must** be used only within the `AnyHitKHR`, or `ClosestHitKHR` `Execution` `Model`
- The variable decorated with `HitLSSRadiiNV` **must** be declared using the `Input` `Storage` `Class`
- The variable decorated with `HitLSSRadiiNV` **must** be declared as an array of size two, containing 32-bit floating-point values
